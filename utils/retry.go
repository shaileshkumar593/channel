package utils

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math/rand"
	"net"
	"net/http"
	"strconv"
	"syscall"
	"time"

	"go.uber.org/zap"
)

// Configure your httpClient elsewhere with sensible timeouts.
var httpClient = &http.Client{Timeout: 60 * time.Second}

type RetryConfig struct {
	MaxRetries         int           // total attempts = MaxRetries
	InitialBackoff     time.Duration // first backoff (e.g., 1s)
	MaxBackoff         time.Duration // cap backoff
	MaxResponseBytes   int64         // cap response read (e.g., 2<<20 = 2 MiB)
	RetryNonIdempotent bool          // retry POST/PUT/etc on 5xx/429/network errors
}

func defaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:         3,
		InitialBackoff:     1 * time.Second,
		MaxBackoff:         8 * time.Second,
		MaxResponseBytes:   2 << 20, // 2 MiB
		RetryNonIdempotent: true,    // keep behavior similar to your original POST helper
	}
}

// RequestWithRetry sends an HTTP request with retries, exponential backoff, jitter,
// and respect for Retry-After on 429/5xx. Success is any 2xx status.
func RequestWithRetry(
	ctx context.Context,
	client *http.Client,
	method string,
	url string,
	body []byte, // nil for GET
	headers map[string]string, // nil or map of headers
	log *zap.Logger,
	cfg *RetryConfig, // nil => defaults
) (respBody []byte, statusCode int, err error) {

	if cfg == nil {
		d := defaultRetryConfig()
		cfg = &d
	}
	if cfg.MaxRetries < 1 {
		cfg.MaxRetries = 1
	}
	if cfg.InitialBackoff <= 0 {
		cfg.InitialBackoff = time.Second
	}
	if cfg.MaxBackoff < cfg.InitialBackoff {
		cfg.MaxBackoff = cfg.InitialBackoff * 4
	}
	if cfg.MaxResponseBytes <= 0 {
		cfg.MaxResponseBytes = 2 << 20
	}

	// Local RNG for jitter (no global state).
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	backoff := cfg.InitialBackoff

	isIdempotent := func(m string) bool {
		switch m {
		case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
			return true
		default:
			return false
		}
	}

	shouldRetry := func(m string, status int) bool {
		// 429 and 5xx (except 501) are retryable by default.
		if status == http.StatusTooManyRequests {
			return true
		}
		if status >= 500 && status != http.StatusNotImplemented {
			return true
		}
		// Optionally block non-idempotent method retries on server errors.
		if !cfg.RetryNonIdempotent && !isIdempotent(m) {
			return false
		}
		return status == 0 // network error path translates to status==0 in our logic
	}

	parseRetryAfter := func(v string) (time.Duration, bool) {
		if v == "" {
			return 0, false
		}
		// Seconds
		if secs, err := strconv.Atoi(v); err == nil && secs >= 0 {
			return time.Duration(secs) * time.Second, true
		}
		// HTTP-date
		if when, err := http.ParseTime(v); err == nil {
			d := time.Until(when)
			if d < 0 {
				d = 0
			}
			return d, true
		}
		return 0, false
	}

	sleepWithContext := func(ctx context.Context, d time.Duration) bool {
		if d <= 0 {
			return true
		}
		t := time.NewTimer(d)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return false
		case <-t.C:
			return true
		}
	}

	isRetryableNetErr := func(e error) bool {
		if e == nil {
			return false
		}
		if errors.Is(e, context.Canceled) || errors.Is(e, context.DeadlineExceeded) {
			return false
		}
		var ne net.Error
		if errors.As(e, &ne) && (ne.Timeout()) {
			return true
		}
		// Common transient syscall errors.
		return errors.Is(e, syscall.ECONNRESET) ||
			errors.Is(e, syscall.ECONNABORTED) ||
			errors.Is(e, syscall.EPIPE) ||
			errors.Is(e, io.ErrUnexpectedEOF)
	}

	// Attempt loop
	for attempt := 1; attempt <= cfg.MaxRetries; attempt++ {
		log.Info("HTTP request",
			zap.String("method", method),
			zap.String("url", url),
			zap.Int("attempt", attempt),
		)

		var reqBody io.Reader
		if len(body) > 0 {
			reqBody = bytes.NewReader(body)
		}
		req, reqErr := http.NewRequestWithContext(ctx, method, url, reqBody)
		if reqErr != nil {
			log.Error("failed to create HTTP request", zap.Error(reqErr))
			return nil, http.StatusInternalServerError, reqErr
		}
		// Headers
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		if len(body) > 0 && req.Header.Get("Content-Type") == "" {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, doErr := client.Do(req)
		if doErr != nil {
			// Network/transport layer error
			if isRetryableNetErr(doErr) && attempt < cfg.MaxRetries {
				log.Warn("transport error, will retry", zap.Error(doErr), zap.Int("attempt", attempt))
				// Backoff with jitter
				j := time.Duration(rng.Int63n(int64(backoff / 2)))
				wait := backoff/2 + j
				if !sleepWithContext(ctx, wait) {
					return nil, 0, ctx.Err()
				}
				// Exponential backoff (capped)
				backoff *= 2
				if backoff > cfg.MaxBackoff {
					backoff = cfg.MaxBackoff
				}
				continue
			}
			// No retry
			log.Error("transport error, giving up", zap.Error(doErr), zap.Int("attempt", attempt))
			return nil, 0, doErr
		}

		// Ensure body closed each attempt.
		func() {
			defer resp.Body.Close()
			// Limit read to protect memory.
			limit := cfg.MaxResponseBytes
			if limit < 0 {
				limit = 0
			}
			var reader io.Reader = resp.Body
			if limit > 0 {
				reader = io.LimitReader(resp.Body, limit+1) // +1 to detect truncation
			}
			b, readErr := io.ReadAll(reader)
			if readErr != nil {
				log.Error("failed to read response", zap.Error(readErr))
				respBody = nil
				statusCode = http.StatusInternalServerError
				err = readErr
				return
			}
			if limit > 0 && int64(len(b)) > limit {
				// Truncated
				err = errors.New("response exceeds max allowed size")
				respBody = nil
				statusCode = http.StatusRequestEntityTooLarge
				return
			}
			respBody = b
			statusCode = resp.StatusCode
			err = nil
		}()
		if err != nil {
			return nil, statusCode, err
		}

		// Success?
		if statusCode >= 200 && statusCode < 300 {
			return respBody, statusCode, nil
		}

		// Decide retry for this status.
		retry := shouldRetry(method, statusCode) && attempt < cfg.MaxRetries
		if !retry {
			// Return last response as-is.
			return respBody, statusCode, nil
		}

		// Respect Retry-After if present.
		wait := backoff
		if ra, ok := parseRetryAfter(resp.Header.Get("Retry-After")); ok {
			wait = ra
		} else {
			// Add jitter
			j := time.Duration(rng.Int63n(int64(backoff / 2)))
			wait = backoff/2 + j
		}
		if !sleepWithContext(ctx, wait) {
			return respBody, statusCode, ctx.Err()
		}

		// Exponential backoff (capped)
		backoff *= 2
		if backoff > cfg.MaxBackoff {
			backoff = cfg.MaxBackoff
		}
	}

	// Exhausted retries; return last observed body/status.
	return respBody, statusCode, nil
}

// --- Thin wrappers for convenience ---

// SendWithRetry Backward-compatible POST wrapper
func SendWithRetry(ctx context.Context, url string, requestBody []byte, log *zap.Logger) ([]byte, int) {
	b, sc, _ := RequestWithRetry(ctx, httpClient, http.MethodPost, url, requestBody, map[string]string{
		"Content-Type": "application/json",
	}, log, nil)
	return b, sc
}

// GetWithRetry GET with retries.
func GetWithRetry(ctx context.Context, url string, headers map[string]string, log *zap.Logger) ([]byte, int, error) {
	return RequestWithRetry(ctx, httpClient, http.MethodGet, url, nil, headers, log, nil)
}

// Send performs a single HTTP POST request to the specified URL with the provided JSON request body.
// It returns the response body and HTTP status code.
func Send(ctx context.Context, url string, requestBody []byte, log *zap.Logger) ([]byte, int) {
	// Create a new HTTP POST request with the provided context and JSON body.
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(requestBody))
	if err != nil {
		log.Error("Failed to create HTTP request", zap.Error(err))
		return nil, http.StatusInternalServerError
	}
	req.Header.Set("Content-Type", "application/json")

	// Execute the HTTP request.
	resp, err := httpClient.Do(req)
	if err != nil {
		log.Error("HTTP request failed", zap.Error(err))
		return nil, http.StatusInternalServerError
	}
	defer resp.Body.Close()

	// Read the response body.
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error("Failed to read HTTP response", zap.Error(err))
		return nil, http.StatusInternalServerError
	}

	return respBody, resp.StatusCode
}
