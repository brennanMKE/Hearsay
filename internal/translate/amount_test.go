package translate

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestWriteAmounts(t *testing.T) {
	for _, c := range []struct{ lang, said, want string }{
		{"en", "It costs fifteen thousand won.", "It costs 15,000 won."},
		{"en", "A hundred and twenty thousand, or two and a half million.", "120,000, or 2,500,000."},
		{"en", "Fifteen hundred dollars and a thousand euros.", "1500 dollars and 1000 euros."},
		{"en", "It has 1.5 million people and 15 thousand cars.", "It has 1,500,000 people and 15,000 cars."},
		{"en", "Half a million dollars, between two hundred and five hundred.", "500,000 dollars, between 200 and 500."},
		{"en", "That is twenty-two thousand five hundred and six.", "That is 22,506."},
		{"es", "Cuesta quince mil euros o un millón y medio de pesos.", "Cuesta 15.000 euros o 1.500.000 pesos."},
		{"es", "Mil quinientos, cien mil, dos mil millones.", "1500, 100.000, 2.000.000.000."},
		{"fr", "Quinze mille euros, deux cent soixante-quinze, quatre-vingt-quinze mille.", "15\u00a0000 euros, 275, 95\u00a0000."},
		{"de", "Fünfzehntausend, hundertachtundzwanzigtausend, zweieinhalb Millionen.", "15.000, 128.000, 2.500.000."},
		{"de", "Achthundertfünfzig Euro und zwei tausend Euro.", "850 Euro und 2000 Euro."},
		{"it", "Dodicimilacinquecento, millenovecento, duecentottanta, centosessantamila.", "12.500, 1900, 280, 160.000."},
		{"it", "Due milioni e mezzo.", "2.500.000."},
		{"pt", "Mil duzentos e cinquenta, dezesseis mil, dois milhões e meio.", "1250, 16.000, 2.500.000."},
		{"cs", "Dvě stě padesát tisíc korun a pětadvacet tisíc.", "250\u00a0000 korun a 25\u00a0000."},
		{"ru", "Сто тридцать тысяч, полторы тысячи. Пятьсот. Две с половиной тысячи.", "130\u00a0000, 1500. 500. 2500."},
		{"uk", "Двадцять п’ять тисяч, півтори тисячі, триста сорок тисяч.", "25\u00a0000, 1500, 340\u00a0000."},
		{"ar", "خمسة عشر ألف جنيه، مئتان وخمسون، ألف وثلاثمئة، ألفين.", "15,000 جنيه، 250، 1300، 2000."},
		{"ar", "دفعت بخمسة وعشرين ألف.", "دفعت ب25,000."},
		{"fa", "پانزده هزار تومان، دویست و سی هزار، چهل و پنج هزار.", "15,000 تومان، 230,000، 45,000."},
		{"hi", "डेढ़ लाख रुपये, साढ़े तीन लाख, पंद्रह हज़ार, सवा सौ, पौने दो लाख।", "150,000 रुपये, 350,000, 15,000, 125, 175,000।"},
		{"ko", "만 오천 원, 십오만 원, 삼천이백만 원, 2만 5천원.", "15,000 원, 150,000 원, 32,000,000 원, 25,000원."},
		{"ko", "만 원만 주세요. 사만 팔천 원이에요.", "10,000 원만 주세요. 48,000 원이에요."},
		{"zh", "一万五千块，三十五万元，两万五，三千五，一千零一十。", "15,000块，350,000元，25,000，3500，1010。"},
		{"zh", "一百二十万，1.5万，3百块。", "1,200,000，15,000，300块。"},
	} {
		if got := WriteAmounts(c.said, c.lang); got != c.want {
			t.Errorf("%s: %q became\n%q, want\n%q", c.lang, c.said, got, c.want)
		}
	}
}

// These are not amounts, or not surely, so they must not be changed or checked.
func TestNotAmounts(t *testing.T) {
	for _, c := range []struct{ lang, said string }{
		{"en", "One of us told you a hundred times. Thanks a million, wait a second."},
		{"en", "A few hundred dollars, a couple of thousand, thousands of people."},
		{"en", "Two or three thousand came. Fifteen to twenty thousand."},
		{"en", "In nineteen eighty-five, at eight forty-five, on the twenty-first floor, the two hundred and first."},
		{"en", "Two point five million. One million, two hundred thousand."},
		{"en", "Call 415-555-0137, 020 7946 0958 or +442079460958. Room A15, COVID-19, 24/7."},
		{"en", "I am 100% sure, it has 50 cents. Come at 15:30 on 3/14/2026, the 14th. In 15 days or 90 minutes."},
		{"es", "Mil gracias, un amigo. Te lo he dicho mil veces, en quince días. Cien por cien."},
		{"es", "Nació en los años ochenta. Varios miles de euros. Cien o doscientos mil."},
		{"fr", "Un ami, dans quinze jours, mille et une raisons, cent pour cent. Prenez 2 500 mg."},
		{"fr", "Deux euros vingt-cinq cents. Le vingt-deuxième étage. À quinze heures."},
		{"de", "Eine Freundin, tausend Dank, ein paar hundert Euro, um 17.30 Uhr, am 21. März."},
		{"de", "Zwei- bis dreitausend Leute. Millionen Menschen."},
		{"it", "Mille grazie, cento volte, tra quindici giorni."},
		{"pt", "Uma amiga, mil vezes, cem por cento, alguns milhares."},
		{"cs", "Jedna paní, pár tisíc korun, sto let, dvacet první."},
		{"ru", "Один человек, сто раз, тысячи людей, несколько тысяч рублей, двадцать первого, две-три тысячи."},
		{"uk", "Одна жінка, сто років, кілька тисяч гривень, двадцять першого."},
		{"ar", "ألف شكر، آلاف الناس، بضعة آلاف، الخمسة عشر ألف."},
		{"fa", "هزار بار، یک نفر، چند هزار تومان، بیست و یکم."},
		{"hi", "हज़ारों लोग, कुछ हज़ार रुपये, एक आदमी, सौ बार, साढ़े तीन किलो, दो-तीन हज़ार।"},
		{"ko", "천만에요. 이만 가 볼게요. 저만 만나서 천천히 이 사람 일 해요. 몇만 원, 수천 명, 이삼만 원."},
		{"ko", "버스가 만원이에요. 만원 버스. 만 오 세. 백 번 말했어요. 이 만 원."},
		{"zh", "千万别忘，万一下雨，十分高兴，几千块，三四百人，第二十五，两千克，一百多块，一个人，百分之百。"},
		{"zh", "他是二百五。三零五号房，二零二五年，二十一点。"},
	} {
		if got := WriteAmounts(c.said, c.lang); got != c.said {
			t.Errorf("%s: %q became\n%q", c.lang, c.said, got)
		}
		if got := MissingAmounts(c.said, c.lang, "?", "en"); got != nil {
			t.Errorf("%s: a false alarm for %q: %v", c.lang, c.said, got)
		}
	}
}

func TestMissingAmounts(t *testing.T) {
	// Each is a right way to say 15,000 and 1,250,000 and 2.5.
	for lang, all := range map[string][]string{
		"ar": {"15,000 و 1,250,000 و 2.5", "١٥٬٠٠٠ و١٬٢٥٠٬٠٠٠ و٢٫٥", "خمسة عشر ألف، مليون ومئتان وخمسون ألف، اثنان ونصف"},
		"cs": {"15 000, 1 250 000, 2,5", "patnáct tisíc, milion dvě stě padesát tisíc, dva a půl", "patnácti tisíc, 1,25 milionu, 2,5"},
		"de": {"15.000, 1.250.000, 2,5", "fünfzehntausend, eine Million zweihundertfünfzigtausend, zweieinhalb", "15 000, 1,25 Millionen, 2,5"},
		"en": {"15,000, 1,250,000, 2.5", "Fifteen thousand; one million two hundred fifty thousand; two and a half", "15 thousand, 1.25 million, 2.5"},
		"es": {"15.000, 1.250.000, 2,5", "15,000, 1,250,000, 2.5", "quince mil; un millón doscientos cincuenta mil; dos y medio"},
		"fa": {"۱۵٬۰۰۰، ۱٬۲۵۰٬۰۰۰، ۲٫۵", "پانزده هزار، یک میلیون و دویست و پنجاه هزار، دو و نیم"},
		"fr": {"15 000, 1 250 000, 2,5", "quinze mille ; un million deux cent cinquante mille ; deux et demi"},
		"hi": {"15,000, 12,50,000, 2.5", "पंद्रह हज़ार, साढ़े बारह लाख, ढाई", "१५,०००, १२.५ लाख, २.५"},
		"it": {"15.000, 1.250.000, 2,5", "quindicimila; un milione duecentocinquantamila; due e mezzo"},
		"ko": {"15,000, 1,250,000, 2.5", "만 오천 원, 백이십오만 원, 두 개 반", "1만 5천 원, 125만 원, 2.5"},
		"pt": {"15.000, 1.250.000, 2,5", "quinze mil; um milhão duzentos e cinquenta mil; dois e meio"},
		"ru": {"15 000, 1 250 000, 2,5", "пятнадцать тысяч, миллион двести пятьдесят тысяч, два с половиной", "15 тыс., 1,25 млн, 2,5"},
		"uk": {"15 000, 1 250 000, 2,5", "п'ятнадцять тисяч, мільйон двісті п'ятдесят тисяч, два з половиною"},
		"zh": {"15,000，1,250,000，2.5", "一万五千，一百二十五万，两个半", "1.5万，125万，2.5", "一万五，一百二十五萬，兩個半"},
	} {
		for _, text := range all {
			if got := MissingAmounts("Fifteen thousand won, 1,250,000 won and 2.5 mg.", "en", text, lang); got != nil {
				t.Errorf("%s: %q was not understood: %v", lang, text, got)
			}
		}
	}
	for _, c := range [][3]string{
		{"It costs 89 dollars and 50 cents.", "es", "Cuesta 89,50 dólares."},
		{"It costs $89.50.", "es", "Cuesta 89 dólares con 50 centavos."},
		{"Take half a tablet of 500 mg.", "fr", "Prenez 2 500 mg."},
	} {
		if got := MissingAmounts(c[0], "en", c[2], c[1]); got != nil {
			t.Errorf("%q as %q: a false alarm: %v", c[0], c[2], got)
		}
	}
	// And these are mistakes, most of them from a real model.
	for _, c := range []struct{ said, from, text, to, want string }{
		{"Fifteen thousand won.", "en", "십오만 원입니다.", "ko", "15,000"},
		{"Ninety thousand won.", "en", "아흔만 원을 주셨어요.", "ko", "90,000"},
		{"Die Behandlung kostet hundertachtundzwanzigtausend Yuan.", "de", "治疗费用为十八万八千元。", "zh", "128.000"},
		{"이거 만 오천 원이에요.", "ko", "This is 25,000 won.", "en", "15,000"},
		{"Il a payé dix-sept mille yuans.", "fr", "他付了十七万元。", "zh", "17\u00a0000"},
		{"इसकी कीमत साढ़े तीन लाख वॉन है।", "hi", "이것의 가격은 삼십삼만 원입니다.", "ko", "350,000"},
		{"Fifty thousand.", "en", "cent cinquante mille", "fr", "50,000"},
		{"Take 5 mg.", "en", "Tome 50 mg.", "es", "5"},
		{"Take 2.5 mg.", "en", "Tome 25 mg.", "es", "2.5"},
		{"She is seventeen.", "en", "Sie ist siebzig.", "de", "17"},
	} {
		if got := MissingAmounts(c.said, c.from, c.text, c.to); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%q as %q: got %q, want %s", c.said, c.text, got, c.want)
		}
	}
}

// Every number from 1 to 99 must be known once, or a longer one could be read
// as a shorter one.
func TestNumeralsAreComplete(t *testing.T) {
	for lang, l := range numerals {
		if len(l.words) == 0 {
			continue
		}
		seen := map[int64]bool{}
		for w, n := range l.words {
			if n.kind == small {
				seen[n.value/one] = true
				if got := l.runs(w, true); len(got) != 1 || got[0].value != n.value || !got[0].ok {
					t.Errorf("%s: %q is %+v, want %d", lang, w, got, n.value/one)
				}
			}
		}
		if len(seen) != 99 {
			t.Errorf("%s has %d numbers up to 99", lang, len(seen))
		}
	}
	if len(numerals) != len(Languages) {
		t.Errorf("%d languages", len(numerals))
	}
}

func TestKeepAmountsWithTimes(t *testing.T) {
	s := &stub{answer: "아홉 시 십오 분에 십오만 원을 가져오세요."}
	r := Request{Text: "Bring fifteen thousand won at a quarter to nine.", From: "en", To: "ko"}
	keep := KeepTimes{KeepAmounts{s}}
	out, err := keep.Translate(context.Background(), r)
	if err != nil || !strings.Contains(s.got, "Bring 15,000 won at 8:45") ||
		!slices.Equal(out.MissingTimes, []string{"8:45"}) || !slices.Equal(out.MissingAmounts, []string{"15,000"}) {
		t.Errorf("sent %q, got %+v, %v", s.got, out, err)
	}
	s.answer = "여덟 시 사십오 분에 만 오천 원을 가져오세요."
	if out, _ = keep.Translate(context.Background(), r); out.MissingTimes != nil || out.MissingAmounts != nil {
		t.Errorf("a right answer was reported: %+v", out)
	}
}

// Anyone can type 4,000 characters, so no text may take long.
func TestLongTextsAreQuick(t *testing.T) {
	for _, s := range []string{"1.500 ", "1.500, ", "one hundred and ", "two thousand, ", "fifteen. ", "un cent ", "zweihundert ", "وخمسة ", "ألف و", "만 ", "一万", "五", "1万", "15 thousand ", "एक सौ ", "-", "2 500 ", "дві тисячі "} {
		text := strings.Repeat(s, 4000/len([]rune(s)))
		start := time.Now()
		for _, lang := range []string{"en", "ar", "zh"} {
			WriteAmounts(text, lang)
			MissingAmounts(text, lang, text, lang)
			MissingAmounts("15,000 won", "en", text, lang)
		}
		if took := time.Since(start); took > 10*time.Second { // usually under 1 s
			t.Errorf("%q took %v", s, took)
		}
	}
}
