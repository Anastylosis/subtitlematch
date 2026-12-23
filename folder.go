package subtitlematch

import "strings"

// languageNames are the words a subtitle's whole name may consist of when the
// video's name is on the folder: Quiet.Harbor.2019/Subs/2_English.srt.
//
//nolint:misspell // português without its accent
var languageNames = wordSet(`english spanish espanol castellano latin america
	latino french francais german deutsch italian italiano portuguese portugues
	brazilian brazil russian japanese chinese simplified traditional korean dutch
	nederlands polish polski swedish svenska danish dansk finnish suomi norwegian
	norsk turkish turkce arabic czech cesky hungarian magyar greek ukrainian
	romanian hebrew forced sdh cc full`)

// genericFolders hold subtitles and name nothing.
var genericFolders = wordSet("sub subs subtitle subtitles srt vtt ass captions caption")

func onlyLanguage(stem string) bool {
	words := strings.Fields(stemKey(fold(stem)))
	named := false
	for _, w := range words {
		switch {
		case languageNames[w] || langCodes[w] != "":
			named = true
		case !isAllDigits(w):
			return false
		}
	}
	return named
}

// folderName is the folder that names the video of a subtitle called only
// after its language, or "". A folder that says little ("Season 1") ends the
// search: the one above it names many videos.
func (ix *Index) folderName(sub Subtitle) string {
	// A video can be called "Brazil".
	if !onlyLanguage(sub.Stem) || len(ix.byStem[stemKey(sub.Stem)]) > 0 {
		return ""
	}
	for i := len(sub.Dirs) - 1; i >= 0; i-- {
		dir := sub.Dirs[i]
		if genericFolders[squash(dir)] || onlyLanguage(dir) {
			continue
		}
		if specificName(dir, tokensOf(stripTail(dir))) {
			return dir
		}
		return ""
	}
	return ""
}
