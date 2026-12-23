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
	"golang.org/x/text/unicode/norm"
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
		{"id", "Kamu mau pergi ke mana? Aku tidak bisa ikut karena sedang bekerja. Bagaimana kalau besok kita bertemu di rumah saya?", nil},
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

// Exclamations are no language, and neighbours must not pass for one we know.
func TestDetectLanguage_NotFooled(t *testing.T) {
	for want, texts := range map[string][]string{
		"es": {"Oh.\nOh, sí.\nOh.\nNo pares.\nOh, Dios.\nAsí, así.\nOh.\nMe gusta mucho.\nOh. Oh.\nNo, no.\nQué rico.\nOh sí.\nMás.\nOh."},
		"de": {"Oh ja, das war so gut. Oh. Oh. Oh Gott. Will mehr. Oh ja. In mir. Oh. Oh."},
		"pl": {strings.Repeat("Oh.\nNo.\nMmm.\n", 20) + "Nie wiem, co mam zrobić. Chodź tutaj, bo tak jest dobrze."},
		"": {
			strings.Repeat("Oh.\nNo.\nAh.\nMmm.\nOk.\n", 20),
			"Мен қазір не істерімді білмеймін. Сен маған көмектесе аласың ба? Менің телефоным қайда?",
			"Би одоо юу хийхээ мэдэхгүй байна. Чи надад тусалж чадах уу? Миний утас хаана байна?",
			"Ман ҳоло намедонам чӣ кор кунам. Ту ба ман кӯмак карда метавонӣ? Эй, ин ҷо биё.",
			"Я не ведаю, што рабіць. Гэта вельмі міла. Дзе мой тэлефон? Калі ты прыйдзеш?",
			"איך ווייס נישט וואס צו טאן יעצט. קענסטו מיר העלפן? א דאנק זייער",
			"مجھے نہیں معلوم کہ اب کیا کرنا ہے۔ کیا آپ میری مدد کر سکتے ہیں؟",
			"Ne znam šta sada da radim. Možeš li da mi pomogneš? Gde je moj telefon?",
		},
	} {
		for _, text := range texts {
			if got, _, _ := DetectLanguage(strings.NewReader(text)); got != want {
				t.Errorf("%q, want %q: %.60s", got, want, text)
			}
		}
	}
}

func TestDetectLanguage_LegacyCodePages(t *testing.T) {
	const (
		russian   = "Я не знаю, что мне теперь делать. Ты можешь мне помочь? Где мой телефон, это был он? Мы были там вчера."
		ukrainian = "Я не знаю, що мені тепер робити. Ти можеш мені допомогти? Де мій телефон, він їхав із нею?"
		macedon   = "Не знам што да правам сега. Можеш ли да ми помогнеш? Каде е мојот телефон? Љубовта ќе дојде."
		hebrew    = "אני לא יודע מה לעשות עכשיו. אתה יכול לעזור לי? איפה הטלפון שלי? היא הייתה שם אתמול. את רוצה לבוא איתי הביתה? לא תודה, אני עייפה. בוא נלך מכאן, הוא מחכה לנו בחוץ."
	)
	vietnamese := "Tôi không biết phải làm gì bây giờ. Bạn có thể giúp tôi không? Điện thoại của tôi ở đâu? Tôi đã ở đó."
	for _, tc := range []struct {
		name, text, want string
		enc              encoding.Encoding
	}{
		{"866", russian, "ru", charmap.CodePage866},
		{"8859-5", russian, "ru", charmap.ISO8859_5},
		{"8859-5", ukrainian, "uk", charmap.ISO8859_5},
		{"KOI8-U", ukrainian, "uk", charmap.KOI8U},
		{"8859-5", macedon, "", charmap.ISO8859_5},
		{"862", hebrew, "", charmap.CodePage862},
		{"half English", russian + " I do not know what you want from me. Where have you been? This is what we have.", "ru", charmap.Windows1251},
	} {
		raw, err := tc.enc.NewEncoder().String(tc.text)
		if err != nil {
			t.Fatal(tc.name, err)
		}
		if got, _, _ := DetectLanguage(strings.NewReader(raw)); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
	// This table has accents apart from their letters.
	raw, err := encoding.ReplaceUnsupported(charmap.Windows1258.NewEncoder()).String(decompose1258(vietnamese))
	if err != nil {
		t.Fatal(err)
	}
	if got, _, _ := DetectLanguage(strings.NewReader(raw)); got != "vi" {
		t.Errorf("1258: %q", got)
	}
}

// decompose1258 takes the five tone marks off, as the table has them.
func decompose1258(s string) string {
	var b strings.Builder
	for _, r := range s {
		var tone []rune
		var rest []rune
		for _, x := range norm.NFD.String(string(r)) {
			if strings.ContainsRune("\u0300\u0301\u0303\u0309\u0323", x) {
				tone = append(tone, x)
			} else {
				rest = append(rest, x)
			}
		}
		b.WriteString(norm.NFC.String(string(rest)) + string(tone))
	}
	return b.String()
}

func TestDetectLanguage_Rules(t *testing.T) {
	for _, tc := range []struct{ name, text, want string }{
		{"two languages", "I do not know what you want from me. Where have you been? This is what we have. " +
			"Nie wiem, co mam teraz zrobić. Gdzie jest mój telefon? To jest to, co mamy, i nic więcej nie ma.", ""},
		{"two languages, near relatives", "I do not know what you want from me. Where have you been? This is what we have. " +
			"Não sei o que você quer de mim. Onde está o carro? Eu não tenho mais nada, mas ela tem.", ""},
		{"two languages, long words", "I do not know what you want from me. Where have you been? " +
			"En tiedä, mitä sinä haluat. Missä hän on? Minä olen täällä, mutta hän ei ole. Se on nyt niin.", ""},
		{"one own word", "It is in. It is in me. It is in. It is in.", ""},
		{"Persian without its letters", "من نمي دانم حالا بايد كار كنم. تو مي تواني به من كمك كني", ""},
		{"Belarusian, few of its letters", "Вы тут? Ты быстры. Гэта добры дзень, мы тут адны. Калі ты прыйдзеш, сынок? Мы з табой, мілы.", ""},
		{"one Ukrainian letter", "Там мама і папа. Она не знает, где они.", ""},
		{"one Russian letter", "Там мама, папа, ты. Она не знает, где они.", ""},
		{"hard signs and one Russian letter", "Там подъезд, объезд, съезд. Ты там.", ""},
		{"Bulgarian", "Не знам какво да правя сега. Можеш ли да ми помогнеш? Къде е телефонът ми? Ще дойда утре вечер.", "bg"},
		{"Russian with a hard sign", "Он объявил, что съел всё. Подъезд был пуст, и мы вышли. Это объяснение.", "ru"},
		{"said again and again", strings.Repeat("Fuego, fuego. ", 40) + "No sé qué quieres de mí. ¿Dónde está el coche? Yo lo tengo.", "es"},
	} {
		if got, _, _ := DetectLanguage(strings.NewReader(tc.text)); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

// The confidence says how far behind the next language is, the same each time.
func TestDetectLanguage_Confidence(t *testing.T) {
	const text = "I do not know what you want from me. Where have you been? This is what we have."
	_, first, _ := DetectLanguage(strings.NewReader(text))
	if first < 0.75 || first > 1 {
		t.Errorf("confidence %v", first)
	}
	for range 50 {
		if _, again, _ := DetectLanguage(strings.NewReader(text)); again != first {
			t.Fatalf("%v and %v", first, again)
		}
	}
}

// What gives a wrong table away.
func TestLegacyFit(t *testing.T) {
	dos := legacy{enc: charmap.CodePage866, common: cyrillicLetters, share: 0.6, noCaps: true}
	for text, want := range map[string]bool{
		"привет от него и от нее": true, "ПРИВЕТ ОТ НЕГО И ОТ НЕЕ": false, "sоlо tаnтo bеnе": false,
	} {
		if fit, _ := dos.fit(text); (fit >= minFit) != want {
			t.Errorf("%q: %v", text, fit)
		}
	}
	raw, err := charmap.ISO8859_5.NewEncoder().String("Не знам што да правам сега. Каде е мојот телефон?")
	if err != nil {
		t.Fatal(err)
	}
	if text, ok := dos.decode(raw); ok {
		t.Errorf("boxes taken for text: %q", text)
	}
}
