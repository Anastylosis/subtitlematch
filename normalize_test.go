package subtitlematch

import (
	"strings"
	"testing"
	"time"
)

func TestTokens(t *testing.T) {
	for in, want := range map[string]string{
		"Name+(transcribed+on+25-Jul-2024+00-23-01)(1)": "name",
		"My-New-Roommate":                           "new roommate",
		"A Day at the Spa":                          "day spa",
		"clip-hwAFtAGB.en":                          "clip",
		"clip_hKlU6KJT":                             "clip",
		"Mommy's, Mommys, Mommy-s":                  "mom",
		"Princess Kiss Catches":                     "catches kiss princess",
		"Caf_C3_A9 Señora":                          "cafe senora",
		"Cafe\u0301":                                "cafe",
		"Show_01_02":                                "show",
		"Stephanie stepping, step-son stepMom":      "mom son stephanie stepping",
		"Quiet.Harbor.2019.WEB-DL.DDP5.1.H.264-GRP": "harbor quiet",
		"Quiet_Harbor_1080p_x265":                   "harbor quiet",
		"Charlotte Web":                             "charlotte web",
		"夏の海 01":                                    "の海 夏の",
		"がぎ":                                        "がぎ",
		"Тихая гавань":                              "гавань тихая",
		"Quiet.Harbor.Compilation":                  "compilation harbor quiet",
		"Stepsisters Share":                         "share sis",
		"Mountain.Diary.S02E05":                     "diary mountain",
		"Mountain Diary Season 02 Episode 05":       "diary mountain",
		"Mountain Diary 1x05":                       "diary mountain",
		"Nesting Season":                            "nesting season",
		"Harbor [dQw4w9WgXcQ]":                      "harbor",
		"Harbor [Compilation]":                      "compilation harbor",
		"Harbor-iPhone15":                           "harbor iphone15",
		"Quiet.Harbor.2160p.UHD.HDR10.DTS-HD.MA":    "harbor quiet",
		"Tai-Chi":                                   "chi tai",
		"Quiet Harbor.pt-BR.forced":                 "harbor quiet",
		"":                                          "",
	} {
		if got := strings.Join(Tokens(in), " "); got != want {
			t.Errorf("Tokens(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCodes_Shapes(t *testing.T) {
	for in, want := range map[string]string{
		"QZX-123C":                          "QZX-123",
		"qzx-123 Some Title":                "QZX-123",
		"QZX_123_1080p":                     "QZX-123",
		"FC2-PPV-1234567":                   "FC2-1234567",
		"T28-123":                           "T28-123",
		"3DQZX-0123":                        "DQZX-123",
		"13qzx00367hhb":                     "QZX-367",
		"example.com@13qzx00367hhb":         "QZX-367",
		"QZX-123ch":                         "QZX-123",
		"QZX-123.Compass.Hidden":            "QZX-123",
		"Harbor.UHD.HDR10.x265-GRP":         "",
		"Harbor Lights Day 12":              "",
		"Silent Night 2019":                 "",
		"Mountain Diary Season 02":          "",
		"thehousenextdoor2024 - Clip":       "",
		"Top 10 moments":                    "",
		"Best of 2024":                      "",
		"Agent 47 returns":                  "",
		"web1080p rip":                      "",
		"Clip (transcribed on 25-Jul-2024)": "",
		"25-Jul-2024 clip":                  "",
		"Diary 2023-05-23":                  "",
		"010123-001":                        "010123-001",
		"Studio 010123_01 1080p":            "010123_01",
		"010123-001-en":                     "010123-001",
		"clip 991323-001":                   "",
		"IMG_20230101-123456":               "",
		"Diary 01-01-23":                    "",
	} {
		if got := strings.Join(Codes(in), " "); got != want {
			t.Errorf("Codes(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]strength{
		"QZX-123": strongCode, "010123-001": strongCode, "Clip 010123-001": weakCode, "QZX 123": strongCode, "qzx-123": strongCode,
		"Quiet-harbor-120": weakCode, "PAPER_HARBOR_120": weakCode, "SUMMER-2024": weakCode, "qzx123": weakCode,
	} {
		for code, got := range findCodes(in) {
			if got != want {
				t.Errorf("%q: %s has strength %d, want %d", in, code, got, want)
			}
		}
	}
}

func TestSplitLang(t *testing.T) {
	for in, want := range map[string][2]string{
		"clip.en":           {"clip", "en"},
		"clip.eng":          {"clip", "en"},
		"clip-jp":           {"clip", "ja"},
		"clip.pl":           {"clip", "pl"},
		"clip.pt-BR.forced": {"clip", "pt"},
		"clip.zh_Hans.sdh":  {"clip", "zh"},
		"clip.en.hi":        {"clip", "en"},
		"clip.forced.en":    {"clip", "en"},
		"clip.forced":       {"clip.forced", ""},
		"clip.hi":           {"clip.hi", ""},
		"Say.Hi.en":         {"Say.Hi", "en"},
		"Tai-Chi":           {"Tai-Chi", ""},
		"Love-It":           {"Love-It", ""},
		"Made.in.UK":        {"Made.in.UK", ""},
		"clip":              {"clip", ""},
		".en":               {".en", ""},
		"-en":               {"-en", ""},
		"":                  {"", ""},
	} {
		if base, lang := SplitLang(in); base != want[0] || lang != want[1] {
			t.Errorf("SplitLang(%q) = %q, %q, want %q", in, base, lang, want)
		}
	}
}

func TestVocab_SameSpellingAsTokens(t *testing.T) {
	v := NewVocab([]string{"Stephanie Example", "Quinn Marks", "Zoë Señora"})
	for _, name := range []string{"stephanieexample", "QuinnMarks", "zoesenora"} {
		if _, creator := v.split(tokensOf(stripTail(name))); len(creator) != 1 {
			t.Errorf("%q is not recognised as a creator", name)
		}
	}
}

func FuzzMatch(f *testing.F) {
	for _, s := range []string{"QZX-123 Quiet Harbor", "Caf_C3_A9 (1)", "夏の海 - 01", "\xff_", "S02E05"} {
		f.Add(s, s)
	}
	f.Fuzz(func(t *testing.T, a, b string) {
		ix := NewIndex([]SceneRef{{ID: "1", Stem: a, Title: b}, {ID: "2", Stem: b}}, IndexOptions{Vocab: NewVocab([]string{a, b})})
		one, two := ix.Match(Subtitle{Stem: a, Date: b}, MatchOptions{}), ix.Match(Subtitle{Stem: a, Date: b}, MatchOptions{Candidates: 1})
		if one.Verdict != two.Verdict {
			t.Errorf("%s with five candidates, %s with one", one.Verdict, two.Verdict)
		}
	})
}

func FuzzSubtitleText(f *testing.F) {
	f.Add([]byte("1\n00:00:01,000 --> 00:00:04,000\nHi\n"))
	f.Add([]byte("\xff\xfe1\x00"))
	f.Fuzz(func(t *testing.T, data []byte) {
		a, errA := Runtime(strings.NewReader(string(data)))
		if b, errB := Runtime(strings.NewReader(string(data))); a != b || (errA == nil) != (errB == nil) || a < 0 {
			t.Errorf("Runtime = %v and %v", a, b)
		}
		la, _, _ := DetectLanguage(strings.NewReader(string(data)))
		if lb, _, _ := DetectLanguage(strings.NewReader(string(data))); la != lb {
			t.Errorf("DetectLanguage = %q and %q", la, lb)
		}
	})
}

// Names come from strangers in some callers, so cost must follow length.
// Growing with its square, the cost would be minutes.
func TestMatch_HostileNamesStayCheap(t *testing.T) {
	for _, unit := range []string{".en", "(1)", "(transcribed", "QZX-123 ", "part 1 ", "a", "夏", "_C3_A9", "-hwAFtAGB"} {
		s := "x" + strings.Repeat(unit, 1<<18/len(unit))
		start := time.Now()
		NewIndex([]SceneRef{{Stem: s}}, IndexOptions{Vocab: testVocab()}).Match(Subtitle{Stem: s}, MatchOptions{})
		if took := time.Since(start); took > 10*time.Second {
			t.Errorf("a 256 KB name of %q took %v", unit, took)
		}
	}
}
