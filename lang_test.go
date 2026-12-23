package subtitlematch

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf16"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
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
		{"one repeated word", "No.\nNo no no.\nMmm.\nNo no.\nNo.\n", ""},
		{"spanish or portuguese", "que de que de que de por que como", ""},
		{"polish", "Nie wiem, co to jest. Ja tu mam to, co mi dasz. Ona ma te same buty. Tak, to jest na pewno jego dom. Co ty tu robisz? Nie ma go w domu, on jest na mieście. To nie ja, to on mi to dał.", "pl"},
		{"indonesian", "Saya tidak tahu apa itu. Kamu di sini dengan saya dan itu bagus. Dia mau pergi ke rumah.", ""},
		{"russian", "Привет, как дела? Мы не знаем, что это такое.", "ru"},
		{"ukrainian", "Привіт, як справи? Я не знаю, що це таке. Він іде додому.", "uk"},
		{"czech", "Nevím, co to je. Jdeme do domu, my to víme. Co tu děláš? Pojď ke mně, to je dobré. Dej mi to, prosím. Jdu do práce, my se uvidíme.", "cs"},
		{"norwegian", "Jeg vet ikke hva det er. Kom her, du er så fin. Vi går hjem nå, for det er sent. Her er det godt å være. To av dem er her.", "no"},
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

// Each text in UTF-8 and in the encoding old files of its language come in.
func TestDetectLanguage_EachLanguage(t *testing.T) {
	for _, tc := range []struct {
		want, text string
		old        encoding.Encoding
	}{
		{"en", "I don’t know what you want from me. Come here and tell him about the café.", charmap.Windows1252},
		{"es", "No sé qué quieres de mí. Ven aquí y dile que mañana no puedo ir a la casa.", charmap.Windows1252},
		{"pt", "Não sei o que você quer de mim. Vem aqui e diz para ele que eu não posso ir.", charmap.Windows1252},
		{"fr", "Je ne sais pas ce que tu veux. Viens ici et dis-lui que je suis très fatigué.", charmap.Windows1252},
		{"de", "Ich weiß nicht, was du von mir willst. Komm her und sag ihm, dass es zu spät ist.", charmap.Windows1252},
		{"it", "Non so che cosa vuoi da me. Vieni qui e digli che non è la mia casa, perché no?", charmap.Windows1252},
		{"nl", "Ik weet niet wat je van me wilt. Kom hier en zeg hem dat het één dag te laat is.", charmap.Windows1252},
		{"sv", "Jag vet inte vad du vill. Kom hit och säg till honom att det är för sent.", charmap.Windows1252},
		{"da", "Jeg ved ikke hvad du vil. Kom her og sig til ham at det er for sent, og så går vi.", charmap.Windows1252},
		{"no", "Jeg vet ikke hva du vil. Kom hit og si til ham at det er for sent, så går vi nå.", charmap.Windows1252},
		{"fi", "Minä en tiedä mitä sinä haluat. Tule tänne ja kerro että hän ei ole täällä.", charmap.Windows1252},
		{"pl", "Nie wiem, czego ode mnie chcesz. Chodź tu i powiedz mu, że to już jest za późno.", charmap.Windows1250},
		{"cs", "Nevím, co ode mě chceš. Pojď sem a řekni mu, že už je pozdě a že to není můj dům.", charmap.Windows1250},
		{"sk", "Neviem, čo odo mňa chceš. Poď sem a povedz mu, že už je veľmi neskoro a že to nie je môj dom.", charmap.Windows1250},
		{"hu", "Nem tudom, mit akarsz. Gyere ide, és mondd meg neki, hogy ez már nem az én házam.", charmap.Windows1250},
		{"ro", "Nu ştiu ce vrei de la mine. Vino aici şi spune-i că nu mai este casa mea, te rog să pleci.", charmap.Windows1250},
		{"tr", "Benden ne istediğini bilmiyorum. Buraya gel ve ona bu çok geç oldu de, çünkü o benim için iyi değil.", charmap.Windows1254},
		{"id", "Aku tidak tahu apa yang kamu mau. Dia ada di rumah dan saya akan pergi ke sana.", nil},
		{"vi", "Tôi không biết anh muốn gì. Hãy đến đây và nói với anh ấy là tôi không có nhà.", nil},
		{"ru", "Я не знаю, чего ты хочешь. Иди сюда и скажи ему, что мы уже опоздали.", charmap.Windows1251},
		{"ru", "Я не знаю, чего ты хочешь. Иди сюда и скажи ему, что мы уже опоздали.", charmap.KOI8R},
		{"ru", "Я НЕ ЗНАЮ, ЧЕГО ТЫ ХОЧЕШЬ. ИДИ СЮДА И СКАЖИ ЕМУ, ЧТО МЫ УЖЕ ОПОЗДАЛИ.", charmap.Windows1251},
		{"uk", "Я не знаю, чого ти хочеш. Іди сюди і скажи йому, що ми вже запізнилися.", charmap.Windows1251},
		{"bg", "Не знам какво искаш от мен. Ела тук и му кажи, че вече е късно и съм вкъщи.", charmap.Windows1251},
		{"", "Не знам шта хоћеш од мене. Дођи овамо и реци му да је већ касно, љубави.", charmap.Windows1251},
		{"", "Я не ведаю, чаго ты хочаш. Ідзі сюды і скажы яму, што ўжо позна і што ў хаце нікога.", charmap.Windows1251},
		{"", "No sé què vols de mi. Vine aquí i digues-li que és massa tard i que no hi ha ningú amb ell.", charmap.Windows1252},
		{"el", "Δεν ξέρω τι θέλεις από μένα. Έλα εδώ και πες του ότι είναι αργά.", charmap.Windows1253},
		{"he", "אני לא יודע מה אתה רוצה ממני. בוא הנה ותגיד לו שכבר מאוחר.", charmap.Windows1255},
		{"ar", "لا أعرف ماذا تريد مني. تعال إلى هنا وقل له إن الوقت متأخر.", charmap.Windows1256},
		{"fa", "من نمی دانم چه می خواهی. بیا اینجا و به او بگو که دیر شده است.", nil},
		{"th", "ฉันไม่รู้ว่าคุณต้องการอะไร มานี่แล้วบอกเขาว่ามันสายเกินไปแล้ว", charmap.Windows874},
		{"ja", "何が欲しいのか分からない。ここに来て、もう遅いと彼に言ってください。", japanese.ShiftJIS},
		{"ja", "何が欲しいのか分からない。ここに来て、もう遅いと彼に言ってください。", japanese.EUCJP},
		{"zh", "我不知道你想要什么。你到这里来，告诉他我们已经太晚了。", simplifiedchinese.GBK},
		{"zh", "我不知道你想要什麼。你到這裡來，告訴他我們已經太晚了。", traditionalchinese.Big5},
		{"ko", "네가 나에게 무엇을 원하는지 모르겠다. 이리 와서 그에게 너무 늦었다고 말해.", korean.EUCKR},
	} {
		check := func(kind, text string) {
			got, _, err := DetectLanguage(strings.NewReader(text))
			if got != tc.want || (err == nil) != (tc.want != "") {
				t.Errorf("%s: DetectLanguage = (%q, %v), want %q: %s", kind, got, err, tc.want, tc.text)
			}
		}
		check("UTF-8", tc.text)
		// A caller names the file after it, and reads that name again later.
		if base, lang := SplitLang("clip." + tc.want); tc.want != "" && (base != "clip" || lang != tc.want) {
			t.Errorf("SplitLang does not know %q", tc.want)
		}
		if tc.old != nil {
			old, err := encoding.ReplaceUnsupported(tc.old.NewEncoder()).String(tc.text)
			if err != nil {
				t.Fatal(err)
			}
			check("old encoding", old)
		}
	}
}

func TestUTF16WithoutMark(t *testing.T) {
	text := "1\r\n00:00:01,000 --> 00:20:04,000\r\nI know that you have it here.\r\n"
	var little, big []byte
	for _, u := range utf16.Encode([]rune(text)) {
		little = append(little, byte(u), byte(u>>8))
		big = append(big, byte(u>>8), byte(u))
	}
	for _, raw := range [][]byte{little, big} {
		if d, err := Runtime(strings.NewReader(string(raw))); err != nil || d != mins(20, 4) {
			t.Errorf("Runtime = (%v, %v)", d, err)
		}
		if got, _, err := DetectLanguage(strings.NewReader(string(raw))); got != "en" {
			t.Errorf("DetectLanguage = (%q, %v), want en", got, err)
		}
	}
}
