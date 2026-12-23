package subtitlematch

import "strings"

// langCodes are the language parts seen in <stem>.<lang>.srt.
var langCodes = map[string]string{
	"en": "en", "eng": "en", "es": "es", "spa": "es", "fr": "fr", "fre": "fr", "fra": "fr",
	"de": "de", "ger": "de", "deu": "de", "it": "it", "ita": "it", "pt": "pt", "por": "pt",
	"ru": "ru", "rus": "ru", "ja": "ja", "jp": "ja", "jpn": "ja",
	"zh": "zh", "cn": "zh", "chi": "zh", "zho": "zh", "ko": "ko", "kor": "ko",
	"nl": "nl", "dut": "nl", "nld": "nl", "pl": "pl", "pol": "pl", "sv": "sv", "swe": "sv",
	"da": "da", "dan": "da", "fi": "fi", "fin": "fi", "no": "no", "nb": "no", "nor": "no",
	"tr": "tr", "tur": "tr", "ar": "ar", "ara": "ar", "cs": "cs", "cze": "cs", "ces": "cs",
	"hu": "hu", "hun": "hu", "el": "el", "gre": "el", "ell": "el", "uk": "uk", "ukr": "uk",
	"ro": "ro", "rum": "ro", "ron": "ro", "he": "he", "heb": "he",
	"sk": "sk", "slk": "sk", "slo": "sk", "bg": "bg", "bul": "bg", "fa": "fa", "fas": "fa",
	"id": "id", "vi": "vi", "vie": "vi", "th": "th",
}

var (
	// sureLangs close no title, so any case and any separator will do. The rest
	// must be a small-letter part after a dot: "Tai-Chi", "Made.in.UK".
	sureLangs   = wordSet("en eng es fr de ru ja jp jpn zh cn ko kor nl")
	langRegions = wordSet("br pt us gb es mx 419 cn tw hk hans hant")
	langFlags   = wordSet("forced sdh cc hi")
)

// SplitLang takes the language part off a subtitle's stem, with a region and
// the flags forced, sdh, cc and hi: "clip.pt-BR.forced" gives "clip" and "pt".
// base is always the start of stem. Without a language part it is the whole
// stem and lang is empty, also when there is a flag.
func SplitLang(stem string) (base, lang string) {
	end := len(stem)
	for range 4 {
		i := strings.LastIndexByte(stem[:end], '.')
		if i <= 0 {
			break
		}
		part := stem[i+1 : end]
		// "clip.forced.en" has its flag in front; "say.hi.en" has none.
		if f := strings.ToLower(part); langFlags[f] && (lang == "" || len(f) > 2) {
			end = i
			continue
		}
		if lang != "" {
			break
		}
		if j := strings.IndexAny(part, "-_"); j > 0 && langRegions[strings.ToLower(part[j+1:])] {
			part = part[:j]
		}
		small := strings.ToLower(part)
		if !sureLangs[small] && small != part || langCodes[small] == "" {
			break
		}
		lang, end = langCodes[small], i
	}
	if lang == "" {
		end = strings.LastIndexAny(stem, "-_")
		if end <= 0 {
			return stem, ""
		}
		small := strings.ToLower(stem[end+1:])
		if !sureLangs[small] {
			return stem, ""
		}
		lang = langCodes[small]
	}
	if base = strings.TrimRight(stem[:end], " ._-"); base == "" {
		return stem, ""
	}
	return base, lang
}
