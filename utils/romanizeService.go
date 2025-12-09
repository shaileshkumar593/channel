package utils

import (
	"errors"
	"log"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"

	"github.com/mozillazg/go-unidecode"

	// Chinese
	mpinyin "github.com/mozillazg/go-pinyin"

	// Japanese
	"github.com/gojp/kana"
	ipadic "github.com/ikawaha/kagome-dict/ipa"
	kagome "github.com/ikawaha/kagome/v2/tokenizer"
	kanaTools "github.com/jamesbalcombe83/kana-tools"

	// Korean
	kr "github.com/srevinsaju/korean-romanizer-go"

	// Cyrillic
	ektranslit "github.com/essentialkaos/translit"
	"github.com/mehanizm/iuliia-go"
)

type RomanizeService interface {
	// Romanize returns the romanized form and ok=false if not possible.
	Romanize(original string) (string, bool)

	// DisplayName returns original if mostly Latin, otherwise "romanized (original)"
	// when WrapOriginalInParens is true, else just romanized.
	DisplayName(original string) string
}
type Options struct {
	// Chinese
	ChineseUseToneMarks bool // true -> "Zhōng Guó", false -> "Zhong Guo"

	// Japanese
	JapaneseUseKagome bool   // true -> tokenization and readings (recommended)
	JapaneseRomaji    string // "hepburn", "wapuro" (default "hepburn")

	// Korean
	// (Revised Romanization is default; no options required)

	// Cyrillic (ru/uk/bg/sr etc.)
	CyrillicSchema string // iuliia schema, e.g., "Wikipedia", "ISO9", "BGN_PCGN"
	UseEKTranslit  bool   // if true, use essentialkaos/translit instead of iuliia

	// ICU fallbacks (for other scripts)
	EnableICU bool // if false or ICU not built, non-covered scripts return original-only (no crash)

	// Presentation
	WrapOriginalInParens bool // for non-Latin scripts: "Romanized (原文)"
}

// Service is the romanization service.
type Service struct {
	tok **kagome.Tokenizer // Japanese
	opt Options
}

var initOnce sync.Once
var initErr error

// alias -> schema (use your constants; all keys are normalized to lowercase)
var cyrillicSchemaAliasMap = map[string]*iuliia.Schema{
	Ala_lc:      iuliia.Ala_lc,
	AlaHyphenlc: iuliia.Ala_lc,

	Bgn_pcgn: iuliia.Bgn_pcgn,
	Bgn:      iuliia.Bgn_pcgn,
	Pcgn:     iuliia.Bgn_pcgn,

	Bs:      iuliia.Bs_2979,
	Bs_2979: iuliia.Bs_2979,

	Gost_779:  iuliia.Gost_779,
	Iso9_1995: iuliia.Gost_779,
	Iso9:      iuliia.Gost_779,

	Gost_7034:  iuliia.Gost_7034,
	Gost_16876: iuliia.Gost_16876,
	Gost_1983:  iuliia.Gost_16876,
	Gost_52290: iuliia.Gost_52290,
	Gost_52535: iuliia.Gost_52535,

	Icao:         iuliia.Icao_doc_9303,
	IcaoDoc_9303: iuliia.Icao_doc_9303,

	Iso_9_1954: iuliia.Iso_9_1954,
	Iso_9_1968: iuliia.Iso_9_1968,

	Scientific: iuliia.Scientific,
	Telegram:   iuliia.Telegram,

	Ungegn:      iuliia.Ungegn_1987,
	Ungegn_1987: iuliia.Ungegn_1987,

	Yandex_Maps:  iuliia.Yandex_maps,
	Yandex_Money: iuliia.Yandex_money,

	Wikipedia: iuliia.Wikipedia,
	"":        iuliia.Wikipedia, // default fallback
}

func NewRomanizeService(opt Options) *Service {
	var t **kagome.Tokenizer
	if opt.JapaneseUseKagome {
		tok, err := kagome.New(ipadic.Dict())
		if err != nil {
			log.Fatalln(err)
		}
		t = &tok
	}
	// sane defaults
	if opt.CyrillicSchema == "" {
		opt.CyrillicSchema = Wikipedia
	}
	if opt.JapaneseRomaji == "" {
		opt.JapaneseRomaji = HepBurn
	}
	return &Service{tok: t, opt: opt}
}

// DisplayName returns a safe display string: either the original (if Latin),
// or "romanized (original)" for non-Latin. If romanization fails, returns original.
func (s *Service) DisplayName(original string) string {
	o := strings.TrimSpace(original)
	if o == "" {
		return ""
	}

	// Already Roman/ASCII? Nothing to display.
	if isAsciiLatin(o) || isRomanScript(o) || isMostlyLatin(o) {
		return ""
	}

	r, ok := s.Romanize(o)
	if !ok {
		return ""
	}
	r = strings.TrimSpace(r)
	if r == "" {
		return ""
	}

	// If romanization didn't change anything (case/space-insensitive), don't duplicate.
	if equalFoldNoSpace(r, o) {
		return ""
	}

	if s.opt.WrapOriginalInParens {
		return LeftParantheses + r + RightParantheses
	}
	return r
}

func equalFoldNoSpace(a, b string) bool {
	as := strings.Join(strings.Fields(a), "")
	bs := strings.Join(strings.Fields(b), "")
	return strings.EqualFold(as, bs)
}

// Romanize returns romanized + ok.
func (s *Service) Romanize(original string) (string, bool) {
	o := strings.TrimSpace(original)
	// return if already roman
	if o == "" || isRomanScript(o) || isAsciiLatin(o) || isMostlyLatin(o) || containsHangul(o) {
		return "", false
	}

	switch {
	case containsHan(o):
		return s.romanizeChinese(o), true
	case containsJapanese(o):
		out, err := s.romanizeJapanese(o)
		if err == nil && out != "" {
			return out, true
		}
		// soft fallback: ICU if available
		if s.opt.EnableICU {
			if out, err := icuAnyLatin(o); err == nil && out != "" {
				return out, true
			}
		}
		return "", false
	case containsCyrillic(o):
		return s.romanizeCyrillic(o), true
	default:
		// All other scripts → ICU (Arabic, Hebrew, Indic, Thai, Lao, Khmer, Ethiopic, etc.)
		if s.opt.EnableICU {
			if out, err := icuAnyLatin(o); err == nil && strings.TrimSpace(out) != "" {
				return out, true
			}
		}
		// No ICU available: give up safely
		return "", false
	}
}

// --------------------- Chinese (go-pinyin / struCoder) ---------------------

func (s *Service) romanizeChinese(in string) string {
	// Prefer mozillazg/go-pinyin (richer dictionary)
	args := mpinyin.NewArgs()
	if s.opt.ChineseUseToneMarks {
		args.Style = mpinyin.Tone // diacritic tones
	} else {
		args.Style = mpinyin.Normal // no tones
	}
	py := mpinyin.Pinyin(in, args)
	var parts []string
	for _, syls := range py {
		if len(syls) == 0 {
			continue
		}
		parts = append(parts, syls[0])
	}
	out := strings.Join(parts, WhiteSpace)
	if strings.TrimSpace(out) != "" {
		return compactSpaces(out)
	}
	return ""
}

// --------------------- Japanese (kagome + kana-tools / gojp/kana) ---------------------

func (s *Service) romanizeJapanese(in string) (string, error) {
	// If we have tokenizer: get reading (katakana) per token, then romaji
	if s.tok != nil {
		tokens := (*s.tok).Analyze(in, kagome.Normal)
		var kat []string
		for _, tk := range tokens {
			if tk.Class == kagome.DUMMY { // BOS/EOS
				continue
			}
			if rdg, ok := tk.Reading(); ok && rdg != "" {
				// katakana reading from IPA dict
				kat = append(kat, rdg)
			} else {
				// If token lacks reading (punctuation, ASCII, etc.), keep literal
				kat = append(kat, tk.Surface)
			}
		}
		katStr := strings.Join(kat, "")
		// Convert Katakana → Romaji
		switch strings.ToLower(s.opt.JapaneseRomaji) {
		case Wapuro:
			// kana-tools: reversible wāpuro; enable phonetic mode to handle づ/じ etc.
			return kanaTools.ToRomaji(katStr, true), nil
		default:
			// Hepburn-ish via gojp/kana (robust, common)
			return kana.KanaToRomaji(katStr), nil
		}
	}

	// No tokenizer → assume input already kana; convert kana→romaji
	if hasKana(in) && !hasKanji(in) {
		switch strings.ToLower(s.opt.JapaneseRomaji) {
		case Wapuro:
			return kanaTools.ToRomaji(in, true), nil
		default:
			return kana.KanaToRomaji(in), nil
		}
	}

	// Kanji present but no tokenizer: can’t safely romanize
	return "", errors.New("kanji requires tokenizer for readings")
}

// --------------------- Korean (Revised Romanization) ---------------------

// Korean romanization using github.com/srevinsaju/korean-romanizer-go
func (s *Service) romanizeKorean(in string) string {
	if strings.TrimSpace(in) == "" {
		return ""
	}
	rz := kr.NewRomanizer(in)
	out := rz.Romanize() // Non-Hangul is preserved by the lib
	return compactSpaces(out)
}

// --------------------- Cyrillic (iuliia-go or essentialkaos/translit) ----

// --------------------- Cyrillic (iuliia-go or essentialkaos/translit) ----
// Drop-in replacement for your function.
func (s *Service) romanizeCyrillic(in string) string {
	if s.opt.UseEKTranslit {
		// Essential Kaos ICAO (passport-friendly)
		return ektranslit.EncodeToICAO(in) // NOTE: use ektranslit.ICAO, not EncodeToICAO
	}

	key := strings.ToLower(strings.TrimSpace(s.opt.CyrillicSchema))
	if schema, ok := cyrillicSchemaAliasMap[key]; ok {
		return schema.Translate(in)
	}
	return iuliia.Wikipedia.Translate(in)
}

// --------------------- ICU fallback (Any-Latin; Latin-ASCII) --------------

func icuAnyLatin(s string) (string, error) {
	// This is implemented in (cgo) or (noicu tag).
	return icuAnyLatinBridge(s)
}

// --------------------- Helpers -------------------------------------------

func compactSpaces(s string) string { return strings.Join(strings.Fields(s), " ") }

func isMostlyLatin(s string) bool {
	if s == "" {
		return true
	}
	var latin, total int
	for _, r := range s {
		if r == TokenWhitespace || r == TokenHyphen || r ==
			TokenEscapedSingleQuote || r == TokenEscapedLeftInvertedComma {
			continue
		}
		total++
		if unicode.Is(unicode.Latin, r) {
			latin++
		}
	}
	return total > 0 && float64(latin)/float64(total) >= 0.9
}

// isRomanScript returns true iff the string contains letters and all letters are in the Latin script.
// - Ignores spaces, punctuation, symbols, digits, and combining marks.
// - Treats diacritics as fine (e.g., “José”, “Łukasz” are Roman).
// - Any presence of non-Latin letters (Han, Kana, Hangul, Cyrillic, Arabic, Indic, etc.) => false.
func isRomanScript(s string) bool {
	if strings.TrimSpace(s) == "" {
		return true // empty -> no romanization needed
	}

	sawLetter := false
	for _, r := range s {
		switch {
		case unicode.IsSpace(r) || unicode.IsDigit(r) || unicode.IsPunct(r) || unicode.IsSymbol(r):
			continue
		case unicode.In(r, unicode.Mn): // combining marks
			continue
		// Explicit fast-fail on common non-Latin scripts
		case unicode.In(r,
			unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul,
			unicode.Cyrillic, unicode.Greek, unicode.Arabic, unicode.Hebrew,
			unicode.Devanagari, unicode.Bengali, unicode.Gurmukhi, unicode.Gujarati,
			unicode.Oriya, unicode.Tamil, unicode.Telugu, unicode.Kannada, unicode.Malayalam,
			unicode.Sinhala, unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar,
			unicode.Tibetan, unicode.Ethiopic, unicode.Georgian, unicode.Armenian, unicode.Yi,
			unicode.Thaana,
		):
			return false
		default:
			if unicode.IsLetter(r) {
				sawLetter = true
				if !unicode.In(r, unicode.Latin) {
					return false
				}
			}
		}
	}
	return sawLetter
}

// isAsciiLatin returns true iff, after removing diacritics, all letters are ASCII A–Z/a–z.
func isAsciiLatin(s string) bool {
	if strings.TrimSpace(s) == "" {
		return true
	}
	// Fold accents
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	if folded, _, err := transform.String(t, s); err == nil {
		s = folded
	}
	for _, r := range s {
		switch {
		case unicode.IsSpace(r) || unicode.IsDigit(r) || unicode.IsPunct(r) || unicode.IsSymbol(r):
			continue
		default:
			if unicode.IsLetter(r) && !((r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')) {
				return false
			}
		}
	}
	return true
}

func containsHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}
func containsHangul(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Hangul, r) {
			return true
		}
	}
	return false
}
func containsCyrillic(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Cyrillic, r) {
			return true
		}
	}
	return false
}
func hasKanji(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}
func hasKana(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Hiragana, unicode.Katakana) {
			return true
		}
	}
	return false
}
func containsJapanese(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) || unicode.In(r, unicode.Hiragana, unicode.Katakana) {
			return true
		}
	}
	return false
}

func icuAnyLatinBridge(s string) (string, error) {
	initOnce.Do(func() {
		// no ICU transliterator available in your bindings; nothing to init
	})
	if initErr != nil {
		return "", initErr
	}
	if strings.TrimSpace(s) == "" {
		return "", nil
	}

	// 1) Transliterate many scripts to ASCII-ish (pure Go)
	out := unidecode.Unidecode(s)

	// 2) Fold diacritics safely: NFD → remove Mn → NFC
	t := transform.Chain(
		norm.NFD,
		runes.Remove(runes.In(unicode.Mn)),
		norm.NFC,
	)
	if folded, _, err := transform.String(t, out); err == nil {
		out = folded
		// if err != nil, keep original `out` (best-effort fallback)
	}

	// 3) Normalize whitespace
	return compactSpaces(out), nil

}
