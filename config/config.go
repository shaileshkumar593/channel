package config

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"swallow-channel/Product/Content/common/constant"

	"cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	"go.uber.org/zap"
	"google.golang.org/api/cloudresourcemanager/v3"
)

type ChannelCreds struct {
	ChannelName string `json:"channelName"`
	AccountID   string `json:"accountId"`
	SignKey     string `json:"signKey"`
	AESKey      string `json:"aesKey"`
	AESIV       string `json:"aesIv"`
}

var (
	once            sync.Once
	configErr       error
	useGCPSecrets   bool
	secretClient    *secretmanager.Client
	secretCache     = make(map[string]string)
	mutex           sync.Mutex
	credsMu         sync.RWMutex
	channelCredsMap = map[string]*ChannelCreds{}

	projectNumber string // Cached project number

	GCPProjectID string

	// SwallowUrl Non-secret Configurations (Environment Variables)
	SwallowUrl              string
	ServerPort              int
	PriceNotifyURL          string
	InventoryNotifyURL      string
	TripOrderNotifyURL      string
	GlobalTixOrderNotifyURL string
	ProductSyncURL          string
	PackageSyncURL          string
	ImageSyncURL            string
	MaxUploadRate           int
	ContractID              int64
	VendorID                int64

	EverlandOrderNotifyURL string

	// AesKey Fetched from GCP Secret Manager
	AesKey    string
	AesIV     string
	SignKey   string
	AccountID string

	// ChannelCredsMap stores the loaded credentials keyed by AccountID
	ChannelCredsMap map[string]*ChannelCreds

	MongodbURI string
	OdooDbURI  string
)

// LoadEnv ensures that configuration is loaded only once.
func LoadEnv(logger *zap.Logger) error {
	once.Do(func() {
		configErr = loadConfig(logger)
		if configErr != nil {
			logger.Fatal("Failed to load configuration", zap.Error(configErr))
		}
	})
	return configErr
}

// loadConfig loads environment variables and secrets from GCP Secret Manager if enabled.
func loadConfig(logger *zap.Logger) error {
	// Determine if GCP Secret Manager should be used
	useGCPSecrets = os.Getenv("USE_GCP_SECRETS") == "true"
	logger.Info("Using GCP secrets", zap.Bool("use_gcp_secrets", useGCPSecrets))

	if useGCPSecrets {
		var err error
		secretClient, err = secretmanager.NewClient(context.Background())
		if err != nil {
			return fmt.Errorf("failed to create Secret Manager client: %v", err)
		}
	}

	env := os.Getenv("GO_ENV")
	logger.Info("GO_ENV", zap.String("GO_ENV", env))
	if env == "" {
		env = constant.GoDevEnv
		logger.Warn("GO_ENV not set, defaulting to 'dev'")
	}

	// Load Non-Secret Configuration from Environment Variables
	GCPProjectID = getEnv("GCP_PROJECT_ID", true, logger)
	SwallowUrl = getEnv("SWALLOW_URL_"+strings.ToUpper(env), true, logger)
	ServerPort = getEnvAsInt("SERVER_PORT", 8080, logger)

	PriceNotifyURL = getEnv("TRIP_PRICE_NOTIFY_URL_"+strings.ToUpper(env), true, logger)
	InventoryNotifyURL = getEnv("TRIP_INVENTORY_NOTIFY_URL_"+strings.ToUpper(env), true, logger)
	TripOrderNotifyURL = getEnv("TRIP_ORDER_NOTIFY_URL_"+strings.ToUpper(env), true, logger)

	GlobalTixOrderNotifyURL = getEnv("GLOBALTIX_ORDER_NOTIFY_URL_"+strings.ToUpper(env), true, logger)

	ProductSyncURL = getEnv("TRIP_PRODUCT_SYNC_URL_"+strings.ToUpper(env), true, logger)
	PackageSyncURL = getEnv("TRIP_PACKAGE_SYNC_URL_"+strings.ToUpper(env), true, logger)
	ImageSyncURL = getEnv("TRIP_IMAGE_SYNC_URL_"+strings.ToUpper(env), true, logger)

	//EverlandOrderNotifyURL = getEnv("EVERLAND_ORDER_NOTIFY_URL_"+strings.ToUpper(env), true, logger)

	MaxUploadRate = getEnvAsInt("TRIP_MAX_UPLOAD_RATE_"+strings.ToUpper(env), 20, logger)
	ContractID = int64(getEnvAsInt("TRIP_CONTRACT_ID", 200952, logger))
	VendorID = int64(getEnvAsInt("TRIP_VENDOR_ID", 2049720, logger))

	// Unmarshal JSON map of accountID -> ChannelCreds
	raw := GetSecretJSONOrEnv("ALL_CHANNELS_CREDS_"+strings.ToUpper(env), true, logger)
	ChannelCredsMap = make(map[string]*ChannelCreds)
	if err := json.Unmarshal(raw, &ChannelCredsMap); err != nil {
		logger.Fatal("invalid JSON in channel creds secret", zap.Error(err))
	}

	// Load Secrets (Either from GCP Secret Manager or Environment Variables)
	AesKey = getSecretOrEnv("TRIP_AES_KEY_"+strings.ToUpper(env), true, logger)
	AesIV = getSecretOrEnv("TRIP_AES_IV_"+strings.ToUpper(env), true, logger)
	SignKey = getSecretOrEnv("TRIP_SIGN_KEY_"+strings.ToUpper(env), true, logger)
	AccountID = getSecretOrEnv("TRIP_ACCOUNT_ID_"+strings.ToUpper(env), true, logger)

	MongodbURI = getSecretOrEnv("MONGO_DB_URI_"+strings.ToUpper(env), true, logger)
	// OdooDbURI = getSecretOrEnv("ODOO_DB_URI_"+strings.ToUpper(env), true, logger)

	logger.Info("Configuration loaded successfully", zap.String("GO_ENV", env), zap.Bool("USE_GCP_SECRETS", useGCPSecrets))
	return nil
}

func GetProjectNumber(ctx context.Context, logger *zap.Logger) string {
	if projectNumber != "" {
		return projectNumber // Return cached project number
	}

	projectID := os.Getenv("GCP_PROJECT_ID")
	if projectID == "" {
		logger.Fatal("GCP_PROJECT_ID environment variable is required")
	}

	// Initialize Cloud Resource Manager client
	cloudResourceManagerService, err := cloudresourcemanager.NewService(ctx)
	if err != nil {
		logger.Fatal("Failed to initialize Cloud Resource Manager client", zap.Error(err))
	}

	// Build the proper resource name: "projects/{project_id}"
	projectResourceName := "projects/" + projectID

	// Fetch project details using the proper resource name
	projectResp, err := cloudResourceManagerService.Projects.Get(projectResourceName).Do()
	if err != nil {
		logger.Fatal("Failed to retrieve project details", zap.String("projectID", projectID), zap.Error(err))
	}

	// Extract project number from the 'Name' field (e.g. "projects/409931392284")
	projectNumber = extractProjectNumber(projectResp.Name)
	if projectNumber == "" {
		logger.Fatal("Failed to extract Project Number", zap.Any("projectResponse", projectResp))
	}

	logger.Info("✅ Retrieved Project Number", zap.String("projectNumber", projectNumber))
	return projectNumber
}

// extractProjectNumber parses "projects/409931392284" and returns "409931392284"
func extractProjectNumber(resourceName string) string {
	parts := strings.Split(resourceName, "/")
	if len(parts) > 1 {
		return parts[1] // Extract project number
	}
	return ""
}

// getSecret fetches a secret from GCP Secret Manager and caches it.
func getSecret(secretName string, required bool, logger *zap.Logger) string {
	mutex.Lock()
	if val, found := secretCache[secretName]; found {
		mutex.Unlock()
		return val
	}
	mutex.Unlock()

	ctx := context.Background()
	projectNum := GetProjectNumber(ctx, logger) // Ensure we use PROJECT_NUMBER

	secretPath := fmt.Sprintf("projects/%s/secrets/%s/versions/latest", projectNum, secretName)

	req := &secretmanagerpb.AccessSecretVersionRequest{Name: secretPath}
	result, err := secretClient.AccessSecretVersion(ctx, req)
	if err != nil {
		if required {
			logger.Fatal("Failed to fetch required secret", zap.String("secret", secretName), zap.Error(err))
		}
		return ""
	}

	secretValue := strings.TrimSpace(string(result.Payload.Data))

	mutex.Lock()
	secretCache[secretName] = secretValue
	mutex.Unlock()

	return secretValue
}

// getSecretOrEnv fetches secrets from GCP Secret Manager if enabled, otherwise from environment variables.
func getSecretOrEnv(secretName string, required bool, logger *zap.Logger) string {
	if !useGCPSecrets {
		return getEnv(secretName, required, logger)
	}
	return getSecret(secretName, required, logger)
}

// getEnv retrieves an environment variable and logs an error if required and missing.
func getEnv(key string, required bool, logger *zap.Logger) string {
	value := os.Getenv(key)
	if value == "" && required {
		logger.Fatal("Missing required environment variable", zap.String("key", key))
	}
	return value
}

// getEnvAsInt retrieves an environment variable as an integer.
func getEnvAsInt(key string, defaultValue int, logger *zap.Logger) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		logger.Fatal("Invalid integer environment variable", zap.String("key", key), zap.String("value", valueStr))
	}

	return value
}

// getSecretBytes fetches a secret (via getSecret) and returns its raw bytes.
// This is safe for multi-line JSON payloads.
func getSecretBytes(secretName string, required bool, logger *zap.Logger) []byte {
	raw := getSecret(secretName, required, logger)
	if raw == "" && required {
		logger.Fatal("Failed to fetch required secret", zap.String("secret", secretName))
		return nil
	}
	logger.Info("successfully fetched secret", zap.String("secret", secretName), zap.String("raw", raw))
	return []byte(raw)
}

// GetSecretJSONOrEnv behaves like getSecretOrEnv, but hands you back the
// raw []byte so you can json.Unmarshal(...) it into your map[string]ChannelCreds.
func GetSecretJSONOrEnv(secretName string, required bool, logger *zap.Logger) []byte {
	if !useGCPSecrets {
		str := getEnv(secretName, required, logger)
		return []byte(str)
	}
	return getSecretBytes(secretName, required, logger)
}

// GetChannelCreds looks up the creds for one key.
// Returns an error if the accountID is not known.
// The actual key is in the form of accountId_channelName, but
// the parameter passed to this function always contains either of them
func GetChannelCreds(partialKey string) (*ChannelCreds, error) {
	credsMu.RLock()
	defer credsMu.RUnlock()

	if ChannelCredsMap == nil {
		return nil, fmt.Errorf("channel credentials not loaded")
	}

	// Exact match wins immediately.
	if creds, ok := ChannelCredsMap[partialKey]; ok {
		return creds, nil
	}

	// Otherwise, look for keys matching either side of the underscore.
	var foundCreds *ChannelCreds

	for fullKey, creds := range ChannelCredsMap {
		parts := strings.SplitN(fullKey, "_", 2)
		if len(parts) != 2 {
			// skip malformed keys
			continue
		}
		accountID, channelName := parts[0], parts[1]
		if partialKey == accountID || partialKey == channelName {
			foundCreds = creds
		}
	}

	if foundCreds == nil {
		return nil, fmt.Errorf("no credentials found matching %q", partialKey)
	}
	return foundCreds, nil
}
