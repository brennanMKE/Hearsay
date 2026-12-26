package translate

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func TestWriteTimes(t *testing.T) {
	for _, c := range []struct{ lang, said, want string }{
		{"en", "Come at a quarter to nine.", "Come at 8:45."},
		{"en", "Half past twelve, or a quarter to one.", "12:30, or 12:45."},
		{"en", "It's twenty-five past six.", "It's 6:25."},
		{"en", "Be here at ten to seven in the evening.", "Be here at 6:50 in the evening."},
		{"en", "The bus leaves at 10 to 7.", "The bus leaves at 6:50."},
		{"de", "Der Bus fährt um halb neun, nicht um neun.", "Der Bus fährt um 8:30, nicht um neun."},
		{"de", "Um fünf vor halb eins oder fünf nach halb acht.", "Um 12:25 oder 7:35."},
		{"de", "Um zehn vor sieben oder Viertel nach 7.", "Um 6:50 oder 7:15."},
		{"de", "Um acht Uhr fünfunddreißig.", "Um 8:35."},
		{"cs", "Přijďte ve čtvrt na devět.", "Přijďte ve 8:15."},
		{"cs", "V půl deváté nebo ve tři čtvrtě na jednu.", "V 8:30 nebo ve 12:45."},
		{"cs", "Vlak jede za pět minut osm.", "Vlak jede 7:55."},
		{"cs", "Za pět minut půl osmé.", "7:25."},
		{"es", "La cita es a las nueve menos cuarto.", "La cita es a las 8:45."},
		{"es", "A la una y media o a las tres y treinta y cinco.", "A la 1:30 o a las 3:35."},
		{"es", "Llega a un cuarto para las nueve.", "Llega a 8:45."},
		{"fr", "À huit heures et demie du matin.", "À 8:30 du matin."},
		{"fr", "À trois heures moins le quart, pas à 3 h 20.", "À 2:45, pas à 3:20."},
		{"fr", "Le train part à six heures vingt et un.", "Le train part à 6:21."},
		{"it", "Alle nove meno un quarto o all'una e mezza.", "Alle 8:45 o all'1:30."},
		{"it", "Alle sette e venticinque.", "Alle 7:25."},
		{"pt", "Às quinze para as nove ou às oito e meia.", "Às 8:45 ou às 8:30."},
		{"ru", "Без четверти девять, в половине третьего.", "8:45, в 2:30."},
		{"ru", "В полдевятого или в десять минут девятого.", "В 8:30 или в 8:10."},
		{"ru", "Без двадцати пяти час.", "12:35."},
		{"uk", "О пів на восьму або о чверть на дев’яту.", "О 7:30 або о 8:15."},
		{"uk", "За десять хвилин сьома.", "6:50."},
		{"uk", "За чверть дев'ята, двадцять по четвертій.", "8:45, 4:20."},
		{"uk", "Прийом о чотирнадцятій тридцять, о третій двадцять.", "Прийом о 14:30, о 3:20."},
		{"de", "Um neunzehn Uhr dreißig.", "Um 19:30."},
		{"fr", "À vingt et une heures quinze.", "À 21:15."},
		{"it", "Alle diciotto e trenta.", "Alle 18:30."},
		{"pt", "Às vinte e trinta, às vinte e cinco para as oito.", "Às 20:30, às 7:35."},
		{"cs", "Ve čtrnáct hodin třicet minut.", "Ve 14:30."},
		{"ru", "В девятнадцать часов тридцать минут.", "В 19:30."},
		{"ko", "내일 오후 세 시 반에 만나요.", "내일 오후 3:30에 만나요."},
		{"ko", "지금 일곱 시 십 분 전이에요.", "지금 6:50이에요."},
		{"ko", "열두 시 십오 분에 와요.", "12:15에 와요."},
		{"zh", "差五分八点，早上八点半，十一点一刻。", "7:55，早上8:30，11:15。"},
		{"ar", "الساعة التاسعة إلا ربعًا.", "الساعة 8:45."},
		{"ar", "بين الثامنة والنصف والحادية عشرة إلا عشر دقائق", "بين 8:30 و10:50"},
		{"ar", "الساعة ٨ ونصف", "الساعة 8:30"},
		{"fa", "ساعت هشت و نیم", "ساعت 8:30"},
		{"fa", "یک ربع به نه", "8:45"},
		{"hi", "साढ़े आठ बजे", "8:30 बजे"},
		{"hi", "सा\u0922\u093cे आठ बजे, सा\u095dे नौ बजे", "8:30 बजे, 9:30 बजे"},
		{"hi", "पौने नौ बजे या डेढ़ बजे", "8:45 बजे या 1:30 बजे"},
		{"hi", "सात बजने में दस मिनट पर", "6:50 पर"},
	} {
		if got := WriteTimes(c.said, c.lang); got != c.want {
			t.Errorf("%s: %q became %q, want %q", c.lang, c.said, got, c.want)
		}
	}
}

// Nothing here is surely a clock time, so it must not be changed or checked.
func TestNotTimes(t *testing.T) {
	for _, c := range []struct{ lang, said string }{
		{"en", "Wait half an hour, or an hour and a half."},
		{"en", "Ten to seven people came. Take five to ten pills."},
		{"en", "We won ten to seven."},
		{"en", "Keep it at five to eight degrees."},
		{"en", "Open from five to ten."},
		{"en", "It costs eight fifty. Take two thirty minutes before food."},
		{"en", "Take half a tablet, 2.5 milligrams, at nine."},
		{"de", "Das war vor sieben Jahren, zehn vor sieben Tagen."},
		{"de", "Eine halbe Stunde, anderthalb Stunden, zweieinhalb Kilo, zehn Minuten."},
		{"cs", "Počkejte půl hodiny nebo půl druhé hodiny."},
		{"cs", "Za pět minut dvě tablety."},
		{"es", "Entre las cinco y seis. Dos y media tazas. El cuarto para las nueve personas."},
		{"es", "Espere dos horas y media."},
		{"fr", "Attendez deux heures et demie. C'est à deux heures et demie de Paris."},
		{"it", "Aspetti due ore e mezza, tra le cinque e dieci."},
		{"pt", "Espere duas horas e meia. Entre as cinco e dez."},
		{"ru", "Подождите полтора часа. Через 10 минут 2 таблетки. Счёт десять семь."},
		{"uk", "Зачекайте півтори години. Розмір 10 на 8, рахунок 5 на 7."},
		{"ko", "두 시간 반 기다리세요. 십 분 전에 왔어요."},
		{"ko", "세 시 십 분 전에 오세요."}, // 2:50, or before 3:10
		{"zh", "等两个半小时，三点五公里，二十一点。"},
		{"ar", "انتظر ساعة ونصف. ثلاثة كيلو ونصف. ثلث ساعة."},
		{"fa", "دو ساعت و نیم صبر کنید. دو و نیم کیلو."},
		{"hi", "साढ़े तीन किलो, सवा दो घंटे, डेढ़ घंटा।"},
	} {
		if got := WriteTimes(c.said, c.lang); got != c.said {
			t.Errorf("%s: %q became %q", c.lang, c.said, got)
		}
		if got := MissingTimes(c.said, c.lang, "?", "en"); got != nil {
			t.Errorf("%s: a false alarm for %q: %v", c.lang, c.said, got)
		}
	}
}

func TestMissingTimes(t *testing.T) {
	// Each is a right way to say a quarter to nine.
	for lang, all := range map[string][]string{
		"ar": {"٨:٤٥", "الساعة التاسعة إلا ربع", "تسعة إلا ربعاً", "الثامنة وخمس وأربعون دقيقة"},
		"cs": {"v 8.45", "ve tři čtvrtě na devět", "v osm čtyřicet pět", "v osm hodin čtyřicet pět minut", "za čtvrt hodiny devět"},
		"de": {"um 8:45 Uhr", "um 20 Uhr 45", "um Viertel vor neun", "um drei viertel neun", "acht Uhr fünfundvierzig"},
		"en": {"at 8:45 PM", "a quarter to nine", "eight forty-five", "fifteen minutes to nine"},
		"es": {"a las 8:45", "a las nueve menos cuarto", "un cuarto para las nueve", "a las ocho y cuarenta y cinco", "a las ocho cuarenta y cinco"},
		"fa": {"ساعت ۸:۴۵", "یک ربع به نه", "هشت و چهل و پنج دقیقه"},
		"fr": {"à 20h45", "à 8 h 45", "à neuf heures moins le quart", "huit heures quarante-cinq"},
		"hi": {"८:४५ बजे", "पौने नौ बजे", "आठ बजकर पैंतालीस मिनट"},
		"it": {"alle 8.45", "alle nove meno un quarto", "alle otto e quarantacinque", "alle otto e tre quarti"},
		"ko": {"8시 45분에", "여덟 시 사십오 분", "아홉 시 십오 분 전에"},
		"pt": {"às 8h45", "às quinze para as nove", "às nove menos um quarto", "oito e quarenta e cinco"},
		"ru": {"в 8:45", "без четверти девять", "девять без четверти", "в восемь сорок пять"},
		"uk": {"о 8:45", "за чверть дев'ята", "чверть до дев'ятої", "о восьмій сорок п'ять"},
		"zh": {"八点四十五", "差一刻九点", "8点45分", "八点三刻", "八點四十五分"},
	} {
		for _, text := range all {
			if got := MissingTimes("Come at a quarter to nine.", "en", text, lang); got != nil {
				t.Errorf("%s: %q was not understood", lang, text)
			}
		}
	}
	// And these are mistakes, most of them seen from a real model.
	for _, c := range []struct{ said, from, text, to, want string }{
		{"At a quarter to nine.", "en", "a las ocho y cuarto", "es", "8:45"},
		{"At a quarter to nine.", "en", "в четверть девятого", "ru", "8:45"},
		{"Přijďte ve čtvrt na devět.", "cs", "Come at a quarter to nine.", "en", "8:15"},
		{"Um halb neun.", "de", "At half past nine.", "en", "8:30"},
		{"Let's meet at ten to seven.", "en", "일곱 시 십분에 만나요.", "ko", "6:50"},
		{"Meet at 3:30, not at half past four.", "en", "A las 3:30, no a las cinco y media.", "es", "4:30"},
		{"At half past two.", "en", "At 12:30.", "en", "2:30"},
	} {
		if got := MissingTimes(c.said, c.from, c.text, c.to); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%q as %q: got %v, want %s", c.said, c.text, got, c.want)
		}
	}
	if got := MissingTimes("At 17:40.", "en", "At 5:40 in the afternoon.", "en"); got != nil {
		t.Errorf("24 hours: %v", got)
	}
}

type stub struct{ got, answer string }

func (s *stub) Translate(_ context.Context, r Request) (Result, error) {
	s.got = r.Text
	return Result{Text: s.answer}, nil
}

func TestKeepTimes(t *testing.T) {
	s := &stub{answer: "Venga a las nueve y cuarto."}
	r := Request{Text: "Come at a quarter to nine.", From: "en", To: "es"}
	out, err := KeepTimes{s}.Translate(context.Background(), r)
	if err != nil || !strings.Contains(s.got, "at 8:45") || !slices.Equal(out.MissingTimes, []string{"8:45"}) {
		t.Errorf("sent %q, got %+v, %v", s.got, out, err)
	}
	s.answer = "Venga a las nueve menos cuarto."
	if out, _ = (KeepTimes{s}).Translate(context.Background(), r); out.MissingTimes != nil {
		t.Errorf("a right time was reported missing: %+v", out)
	}
}
