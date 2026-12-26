package speech

import (
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestSentencesInEveryLanguage(t *testing.T) {
	for _, c := range []struct {
		name, language string
		want           []string // joined with spaces, this is the text
	}{
		{"Arabic", "ar", []string{"هل يمكنك أن تخبرني أين تقع محطة القطار؟", "أنا أبحث عنها منذ ساعة كاملة.", "شكراً جزيلاً لك!"}},
		{"Chinese", "zh", []string{"请问去火车站应该怎么走？", "我已经找了一个小时了。", "谢谢你的帮助！"}},
		{"Czech", "cs", []string{"Můžete mi říct, kde je nádraží?", "Hledám ho už celou hodinu.", "Děkuji vám!"}},
		{"English", "en", []string{"Could you tell me where the station is?", "I have been looking for an hour.", "Thank you!"}},
		{"French", "fr", []string{"Pouvez-vous me dire où est la gare ?", "Je la cherche depuis une heure…", "Merci !"}},
		{"German", "de", []string{"Können Sie mir sagen, wo der Bahnhof ist?", "Ich suche ihn seit einer Stunde.", "Danke!"}},
		{"Hindi", "hi", []string{"क्या आप बता सकते हैं कि स्टेशन कहाँ है?", "मैं एक घंटे से ढूँढ रहा हूँ।", "धन्यवाद!"}},
		{"Italian", "it", []string{"Può dirmi dov'è la stazione?", "La sto cercando da un'ora.", "Grazie!"}},
		{"Korean", "ko", []string{"기차역이 어디에 있는지 알려 주시겠어요?", "한 시간 동안 찾고 있었어요.", "감사합니다!"}},
		{"Persian", "fa", []string{"می‌توانید بگویید ایستگاه قطار کجاست؟", "یک ساعت است که دنبالش می‌گردم.", "خیلی ممنون!"}},
		{"Portuguese", "pt", []string{"Pode me dizer onde fica a estação?", "Estou procurando há uma hora.", "Obrigado!"}},
		{"Russian", "ru", []string{"Скажите, пожалуйста, где находится вокзал?", "Я ищу его уже целый час подряд.", "Спасибо!"}},
		{"Spanish", "es", []string{"¿Puede decirme dónde está la estación?", "¡Llevo una hora buscándola!", "Gracias."}},
		{"Ukrainian", "uk", []string{"Скажіть, будь ласка, де знаходиться вокзал?", "Я шукаю його вже цілу годину.", "Дякую!"}},
	} {
		if got := Sentences(strings.Join(c.want, " "), c.language); !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

func TestSentencesThatGoOn(t *testing.T) {
	for _, c := range []struct{ language, text string }{
		{"en", "Take 2.5 milliliters of the syrup every day at 8.15 or 9:30 at night."},
		{"en", "I would like to see Dr. Garcia and Mrs. J. R. Smith at the U.S. Embassy."},
		{"en", "Come to the front desk at 5 p.m. on Monday and ask for room No. 12 please."},
		{"en", "The very loud neighbor shouted \"Stop it right now!\" and then he left."},
		{"en", "Please read the page at www.example.com/a.b?c=d!e before you come."},
		{"es", "Buenos días, le presento al Sr. García y a la Dra. Ana López de la clínica."},
		{"es", "La cita con el médico es a las 5 p. m. Traiga su tarjeta."},
		{"pt", "Bom dia, quero falar com o Sr. Silva e com a Sra. Costa hoje."},
		{"fr", "Je voudrais parler avec M. Dupont, s'il vous plaît, à propos du bail."},
		{"fr", "Il a crié très fort « Au secours ! » puis il est parti."},
		{"de", "Der Termin bei Dr. Weber ist am 3. Mai um 8.30 Uhr in der Hauptstr. 5."},
		{"de", "Bringen Sie bitte Unterlagen mit, z. B. Ihren Pass, d.h. Dokumente mit Foto."},
		{"cs", "Schůzka s panem Mgr. Novákem je ve středu 21. Května v osm hodin."},
		{"it", "Buongiorno, vorrei parlare con il Dott. Rossi e la Sig.ra Bianchi."},
		{"ru", "Он родился в г. Москве, т.е. далеко отсюда, на ул. Пушкина, д. 10."},
		{"uk", "Вона живе у місті Львів на вул. Франка, буд. 12, разом із сестрою."},
		{"ar", "أريد أن أرى د. أحمد في العيادة غداً صباحاً إذا كان ذلك ممكناً."},
		{"fa", "من می‌خواهم فردا صبح با د. احمدی در درمانگاه صحبت کنم."},
		{"hi", "मुझे कल सुबह डॉ. शर्मा से अस्पताल में मिलना है।"},
		{"zh", "这个药每天要吃2.5毫升，早上8:15吃，晚上9:30再吃一次。"},
		{"ko", "이 약은 매일 2.5밀리리터씩 아침 8:15에 드셔야 합니다."},
	} {
		if got := Sentences(c.text, c.language); !slices.Equal(got, []string{c.text}) {
			t.Errorf("%s: got %q", c.language, got)
		}
	}
}

func TestSentencesThatEnd(t *testing.T) {
	for _, c := range []struct {
		name, language, text string
		want                 []string
	}{
		{"after a number", "en", "The whole thing costs exactly 25. Do you want it?",
			[]string{"The whole thing costs exactly 25.", "Do you want it?"}},
		{"after p.m.", "en", "The pharmacy closes at 5 p.m. Please be there before.",
			[]string{"The pharmacy closes at 5 p.m.", "Please be there before."}},
		{"after a quotation", "de", "Der Mann sagte: „Ich komme morgen.“ Dann ging er.",
			[]string{"Der Mann sagte: „Ich komme morgen.“", "Dann ging er."}},
		{"with no space", "zh", "“请问火车站在哪里？”他问我。我说我不知道。",
			[]string{"“请问火车站在哪里？”", "他问我。 我说我不知道。"}},
		{"with no space in Spanish", "es", "¡Buenos días a todos ustedes!¿Cómo están hoy?",
			[]string{"¡Buenos días a todos ustedes!", "¿Cómo están hoy?"}},
		{"new lines", "en", "This line has no mark at its end\r\n\r\nand this is another one",
			[]string{"This line has no mark at its end", "and this is another one"}},
		{"short ones are joined", "en", "Yes. No. I can't come today.", []string{"Yes. No. I can't come today."}},
		{"marks alone", "en", "I really do not know what to say. … !!", []string{"I really do not know what to say. … !!"}},
		{"nothing", "en", " \n\t ", nil},
	} {
		if got := Sentences(c.text, c.language); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestLongSentencesAreCutAtACommaOrASpace(t *testing.T) {
	for name, c := range map[string]struct{ text, after string }{
		"commas":         {strings.Repeat("we paid 2,500 at 8:15 for it, ", 40), ","},
		"Chinese commas": {strings.Repeat("我们昨天去了火车站，", 60), "，"},
		"Arabic commas":  {strings.Repeat("ذهبنا أمس إلى المحطة، ", 40), "،"},
		"spaces":         {strings.Repeat("word ", 200), "word"},
	} {
		got := Sentences(c.text, "")
		if len(got) < 2 {
			t.Errorf("%s: not cut", name)
		}
		for _, piece := range got {
			if !strings.HasSuffix(piece, c.after) {
				t.Errorf("%s: cut in the wrong place: %q", name, piece)
			}
		}
	}
}

func withoutSpace(s string) string {
	return strings.Map(func(c rune) rune {
		if unicode.IsSpace(c) {
			return -1
		}
		return c
	}, s)
}

func checkPieces(t *testing.T, text, language string) {
	t.Helper()
	got := Sentences(text, language)
	if withoutSpace(strings.Join(got, "")) != withoutSpace(string([]rune(text))) {
		t.Errorf("text was lost or changed: %q became %q", text, got)
	}
	for _, piece := range got {
		if n := utf8.RuneCountInString(piece); n == 0 || n > longestPiece || n > MaxText || size([]rune(piece)) > longestPiece {
			t.Errorf("a piece has %d characters: %q", n, piece)
		}
	}
}

func TestNoTextIsLostAndNoPieceIsTooLong(t *testing.T) {
	for _, text := range []string{
		strings.Repeat("a", 3000), strings.Repeat("火", 3000), strings.Repeat("역", 3000),
		strings.Repeat("कि", 1500), strings.Repeat("\u0301", 1000), strings.Repeat("می‌", 1000),
		strings.Repeat("。", 1000), strings.Repeat(". ", 1000), strings.Repeat("Dr. ", 500),
		strings.Repeat("👩‍👩‍👧", 300), "\xff\xfe. \xff", "»", "! » «", "...", "a.\u2028b",
	} {
		checkPieces(t, text, "de")
	}
}

func FuzzSentences(f *testing.F) {
	f.Add("Dr. Kim said: « Oui ! » 2.5。你好！", "cs")
	f.Fuzz(func(t *testing.T, text, language string) { checkPieces(t, text, language) })
}
