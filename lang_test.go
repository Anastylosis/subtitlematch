package subtitlematch

import (
	"errors"
	"strings"
	"testing"
)

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{"english", `1
00:00:01,000 --> 00:00:03,000
Oh hey, brother. Thank you for letting me stay with you.

2
00:00:04,000 --> 00:00:06,000
I know it's not what you wanted, but I don't have anywhere else to go.`, "en"},

		{"spanish", `1
00:00:01,000 --> 00:00:03,000
Hola, ¿qué tal? Muy bien, gracias.

2
00:00:04,000 --> 00:00:06,000
No sé lo que quiero, pero es mi decisión y no la tuya.`, "es"},

		{"chinese", `1
00:00:01,000 --> 00:00:03,000
你好，我是你的朋友。

2
00:00:04,000 --> 00:00:06,000
今天天气很好，我们一起去吧。`, "zh"},

		{"japanese kana wins over han", `1
00:00:01,000 --> 00:00:03,000
こんにちは、元気ですか。

2
00:00:04,000 --> 00:00:06,000
今日はいい天気ですね。`, "ja"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, _, err := DetectLanguage(strings.NewReader(tc.text))
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("DetectLanguage = %q, want %q", got, tc.want)
			}
		})
	}
}

// Timestamps and cue numbers must not sway the result.
func TestDetectLanguage_IgnoresMarkup(t *testing.T) {
	only := `1
00:00:01,000 --> 00:00:03,000

2
00:00:04,000 --> 00:00:06,000
`
	if _, _, err := DetectLanguage(strings.NewReader(only)); !errors.Is(err, ErrUnknownLanguage) {
		t.Error("expected ok=false when the file has no dialogue")
	}
}

func TestDetectLanguage_Empty(t *testing.T) {
	if _, _, err := DetectLanguage(strings.NewReader("")); !errors.Is(err, ErrUnknownLanguage) {
		t.Error("expected ok=false for empty input")
	}
}

func TestDetectLanguage_Doubtful(t *testing.T) {
	english := strings.Repeat("I really think we should go home now because the weather is bad.\n", 12)
	for _, tc := range []struct{ name, text, want string }{
		{"short english", "Come here.\nCome on.\nOh my god.\nYes.\nCome closer.\nOh yes.\nSo good.\n", "en"},
		{"one repeated word", "Oh god.\nMore.\nPlease.\nMmm.\nNo no no.\nOkay.\n", ""},
		{"spanish or portuguese", "que de que de que de por que como", ""},
		{"polish", "Nie wiem, co to jest. Ja tu mam to, co mi dasz. Ona ma te same buty. Tak, to jest na pewno jego dom. Co ty tu robisz? Nie ma go w domu, on jest na mieście. To nie ja, to on mi to dał.", ""},
		{"indonesian", "Saya tidak tahu apa itu. Kamu di sini dengan saya dan itu bagus. Dia mau pergi ke rumah.", ""},
		{"russian", "Привет, как дела? Мы не знаем, что это такое.", "ru"},
		{"ukrainian", "Привіт, як справи? Я не знаю, що це таке. Він іде додому.", "uk"},
		{"czech", "Nevím, co to je. Jdeme do domu, my to víme. Co tu děláš? Pojď ke mně, to je dobré. Dej mi to, prosím. Jdu do práce, my se uvidíme.", ""},
		{"norwegian", "Jeg vet ikke hva det er. Kom her, du er så fin. Vi går hjem nå, for det er sent. Her er det godt å være. To av dem er her.", ""},
		{"bulgarian", "Здравей, как си? Не знам какво е това.", ""},
		{"english with a chinese credit", english + "字幕由某某字幕组提供翻译制作请勿转载谢谢\n", "en"},
		{"ass and markup", "[Events]\nDialogue: 0,0:01:02.50,0:01:04.25,Default,,0,0,0,,{\\i1}You know <i>what</i> this is\\Nand I have it here\n", "en"},
	} {
		for i := 0; i < 20; i++ {
			if got, _, err := DetectLanguage(strings.NewReader(tc.text)); got != tc.want || (err == nil) != (tc.want != "") {
				t.Errorf("%s: DetectLanguage = (%q, %v), want %q", tc.name, got, err, tc.want)
				break
			}
		}
	}
}
