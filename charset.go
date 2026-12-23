package subtitlematch

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
)

// legacy is an encoding from before Unicode, for one script.
type legacy struct {
	enc encoding.Encoding
	// langs are what a text in it may turn out to be.
	langs map[string]bool
	// common are the script's most frequent letters, and share how much of a
	// text they make up. Read with the wrong table, a text is made of rare ones.
	common string
	share  float64
}

const (
	cyrillicLetters = "оеаинтслвр"
	hanLetters      = "的我是不你了在一有他人这這们們个個"
	kanaLetters     = "のにはいたるしてをがとでなかすま"
)

var legacyScripts = []legacy{
	{charmap.Windows1251, wordSet("ru uk bg"), cyrillicLetters, 0.6},
	{charmap.KOI8R, wordSet("ru uk"), cyrillicLetters, 0.6},
	{japanese.ShiftJIS, wordSet("ja"), kanaLetters, 0.35},
	{japanese.EUCJP, wordSet("ja"), kanaLetters, 0.35},
	{simplifiedchinese.GB18030, wordSet("zh"), hanLetters, 0.2},
	{traditionalchinese.Big5, wordSet("zh"), hanLetters, 0.2},
	{korean.EUCKR, wordSet("ko"), "이다는에을가하고지은그나을도", 0.25},
	{charmap.Windows1253, wordSet("el"), "αοιετσνηυρ", 0.6},
	{charmap.Windows1255, wordSet("he"), "יוהלאתרםבמ", 0.6},
	{charmap.Windows1256, wordSet("ar fa"), "اليمونترب", 0.55},
	{charmap.Windows874, wordSet("th"), "านรอกเงมยลวด", 0.5},
}

var legacyLatin = []legacy{
	{enc: charmap.Windows1252, langs: wordSet("en es pt fr de it nl sv da no fi id")},
	{enc: charmap.Windows1250, langs: wordSet("pl cs sk hu ro")},
	{enc: charmap.Windows1254, langs: wordSet("tr")},
}

// detectLegacy finds the language of a text that is not UTF-8, by trying what
// else it could be.
func detectLegacy(raw string) (lang string, confidence float64) {
	best := 0.0
	for _, l := range legacyScripts {
		text, ok := l.decode(raw)
		if !ok {
			continue
		}
		got, found := detectScript(text)
		if !found {
			continue
		}
		// A better reading in an unknown language beats a worse in a known one.
		if fit := l.fit(text); fit > best {
			if best, lang = fit, got; !l.langs[got] {
				lang = ""
			}
		}
	}
	// Half as many of the frequent letters as usual is still far from chance.
	if best >= 0.5 {
		if lang == "" {
			return "", 0
		}
		return lang, 1
	}
	lang = ""
	for _, l := range legacyLatin {
		text, ok := l.decode(raw)
		if !ok {
			continue
		}
		if got, margin := detectWords(text); l.langs[got] && margin > confidence {
			lang, confidence = got, margin
		}
	}
	return lang, confidence
}

// decode fails for bytes the encoding does not have. One may be missing: the
// sample can end in the middle of a letter.
func (l legacy) decode(raw string) (string, bool) {
	text, err := l.enc.NewDecoder().String(raw)
	return text, err == nil && strings.Count(text, string(utf8.RuneError)) <= 1+len(raw)/500
}

// fit compares how much of the text its script's frequent letters make up with
// the usual share. Capitals count against it a little: KOI8 has them where other
// tables have the small letters.
func (l legacy) fit(text string) float64 {
	var common, capitals, all int
	for _, r := range text {
		if r < 0x250 || !unicode.IsLetter(r) && !unicode.IsMark(r) {
			continue
		}
		all++
		if unicode.IsUpper(r) {
			capitals++
		}
		if strings.ContainsRune(l.common, unicode.ToLower(r)) {
			common++
		}
	}
	if all == 0 {
		return 0
	}
	n := float64(all)
	return float64(common) / n / l.share * (1 - 0.2*float64(capitals)/n)
}
