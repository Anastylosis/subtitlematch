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
	"golang.org/x/text/unicode/norm"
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
	// noCaps is for a table whose capitals are the letters of another script.
	noCaps bool
}

const (
	cyrillicLetters = "оеаинтслвр"
	hanLetters      = "的我是不你了在一有他人这這们們个個"
	kanaLetters     = "のにはいたるしてをがとでなかすま"
)

var legacyScripts = []legacy{
	{charmap.Windows1251, wordSet("ru uk bg"), cyrillicLetters, 0.6, false},
	{charmap.KOI8U, wordSet("ru uk"), cyrillicLetters, 0.6, false},
	{charmap.CodePage866, wordSet("ru uk bg"), cyrillicLetters, 0.6, true},
	{charmap.ISO8859_5, wordSet("ru uk bg"), cyrillicLetters, 0.6, false},
	{japanese.ShiftJIS, wordSet("ja"), kanaLetters, 0.35, false},
	{japanese.EUCJP, wordSet("ja"), kanaLetters, 0.35, false},
	{simplifiedchinese.GB18030, wordSet("zh"), hanLetters, 0.2, false},
	{traditionalchinese.Big5, wordSet("zh"), hanLetters, 0.2, false},
	{korean.EUCKR, wordSet("ko"), "이다는에을가하고지은그나을도", 0.25, false},
	{charmap.Windows1253, wordSet("el"), "αοιετσνηυρ", 0.6, false},
	{charmap.Windows1255, wordSet("he"), "יוהלאתרםבמ", 0.6, false},
	{charmap.Windows1256, wordSet("ar fa"), "اليمونترب", 0.55, false},
	{charmap.Windows874, wordSet("th"), "านรอกเงมยลวด", 0.5, false},
}

// minFit is how close to the usual share of frequent letters a text has to come.
const minFit = 0.8

var legacyLatin = []legacy{
	{enc: charmap.Windows1252, langs: wordSet("en es pt fr de it nl sv da no fi id")},
	{enc: charmap.Windows1250, langs: wordSet("pl cs sk hu ro")},
	{enc: charmap.Windows1254, langs: wordSet("tr")},
	{enc: charmap.Windows1258, langs: wordSet("vi")},
}

// detectLegacy finds the language of a text that is not UTF-8, by trying what
// else it could be.
func detectLegacy(raw string) (lang string, confidence float64) {
	// Latin first: a wrong table hits hardly any of a language's frequent words.
	high := 0
	for i := range len(raw) {
		if raw[i] >= utf8.RuneSelf {
			high++
		}
	}
	for _, l := range legacyLatin {
		// No Latin alphabet but the Vietnamese has so many letters of its own.
		if high*5 > len(raw) && !l.langs["vi"] {
			continue
		}
		text, ok := l.decode(raw)
		if !ok {
			continue
		}
		if got, sure := detectWords(norm.NFC.String(text)); l.langs[got] && sure > confidence {
			lang, confidence = got, sure
		}
	}
	if lang != "" {
		return lang, confidence
	}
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
		if !l.langs[got] {
			got = ""
		}
		if fit, rank := l.fit(text); fit >= minFit && rank > best {
			best, lang = rank, got
		}
	}
	if lang == "" {
		return "", 0
	}
	return lang, 1
}

// decode fails for bytes the encoding does not have. One may be missing: the
// sample can end in the middle of a letter.
func (l legacy) decode(raw string) (string, bool) {
	text, err := l.enc.NewDecoder().String(raw)
	if err != nil || strings.Count(text, string(utf8.RuneError)) > 1+len(raw)/500 {
		return "", false
	}
	// Lines and boxes in dialogue are letters of another table.
	boxes := 0
	for _, r := range text {
		if r >= 0x2500 && r < 0x25A0 {
			boxes++
		}
	}
	return text, boxes <= 1+len(raw)/500
}

// fit compares how much of the text its script's frequent letters make up with
// the usual share. In the rank capitals count against it a little: KOI8 has them
// where other tables have the small letters.
func (l legacy) fit(text string) (fit, rank float64) {
	var common, capitals, all, mixed int
	var last rune
	for _, r := range text {
		if r >= 0x250 && r < 0x3000 && unicode.IsLetter(r) && last < utf8.RuneSelf && unicode.IsLetter(last) {
			mixed++
		}
		last = r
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
		return 0, 0
	}
	n := float64(all)
	// No script goes on in the middle of a Latin word.
	if mixed*20 > all || l.noCaps && capitals*2 > all {
		return 0, 0
	}
	fit = float64(common) / n / l.share
	return fit, fit * (1 - 0.2*float64(capitals)/n)
}
