package translate

import (
	"fmt"
	"maps"
	"strings"
)

// numerals says how each language writes numbers in words. Chinese and Korean
// are in amountcharacters.go.
var numerals = map[string]*numeralWords{
	"ko": {lang: "ko"}, "zh": {lang: "zh"},

	"en": newNumerals("en", minutes("one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen",
		"twenty thirty forty|fourty fifty sixty seventy eighty ninety", "_"),
		numeralList{
			many:    "hundred:100 thousand|k|grand:1000 million:1e6 billion:1e9 lakh|lakhs:1e5 crore|crores:1e7",
			article: "a|an", and: "and", half: "and_a_half", part: "half_a_million|half_million:.5e6",
			before: "few several many half quarter point couple zero oh minus", between: "between",
			after: "point hundredth* thousandth* millionth* first second third fourth fifth sixth seventh eighth ninth tenth eleventh twelfth twentieth thirtieth fortieth fiftieth half quarter",
		}),
	"de": newNumerals("de", minutes("ein|eins|eine|einen|einem|einer zwei|zwo drei vier fünf sechs sieben acht neun zehn elf zwölf dreizehn vierzehn fünfzehn sechzehn siebzehn achtzehn neunzehn",
		"zwanzig dreißig vierzig fünfzig sechzig siebzig achtzig neunzig", "_").with(germanTens()),
		numeralList{
			scale: "hundert:100 tausend:1000", many: "tsd:1000 million|millionen|mio:1e6 milliarde|milliarden|mrd:1e9",
			and: "und", part: "anderthalb|eineinhalb:1.5 zweieinhalb:2.5 dreieinhalb:3.5 viereinhalb:4.5 fünfeinhalb:5.5 eine_halbe_million|halbe_million:.5e6",
			before: "paar einige einigen mehrere mehreren wenige viele vielen halbe halben komma punkt null", between: "zwischen", after: "komma punkt",
		}),
	"es": newNumerals("es", minutes("un|uno|una dos tres cuatro cinco seis siete ocho nueve diez once doce trece catorce quince dieciséis|diez_y_seis diecisiete dieciocho diecinueve",
		"veinte treinta cuarenta cincuenta sesenta setenta ochenta noventa", "_y_").
		with(count("un|uno|una dos tres cuatro cinco seis siete ocho nueve").joined(20, "veinti")),
		numeralList{
			hundreds: "cien|ciento:100 doscientos|doscientas:200 trescientos|trescientas:300 cuatrocientos|cuatrocientas:400 quinientos|quinientas:500 seiscientos|seiscientas:600 setecientos|setecientas:700 ochocientos|ochocientas:800 novecientos|novecientas:900",
			scale:    "mil:1000", many: "cientos:100 millón|millones:1e6 lakh:1e5",
			and: "y", half: "y_medio|y_media", part: "medio_millón:.5e6",
			before: "medio media coma punto algunos varios pocos cuantos cuantas por cero", between: "entre", after: "coma punto",
		}),
	"fr": newNumerals("fr", frenchNumbers(),
		numeralList{
			scale: "cent|cents:100 mille|mil:1000", many: "million|millions:1e6 milliard|milliards:1e9",
			and: "et", half: "et_demi|et_demie", part: "un_demi_million|demi_million:.5e6",
			before: "demi quelques plusieurs virgule point pour zéro", between: "entre", after: "virgule point *ième *ièmes",
		}),
	"it": newNumerals("it", minutes("un|uno|una due tre|tré quattro cinque sei sette otto nove dieci undici dodici tredici quattordici quindici sedici diciassette diciotto diciannove",
		"venti|vent trenta|trent quaranta|quarant cinquanta|cinquant sessanta|sessant settanta|settant ottanta|ottant novanta|novant", ""),
		numeralList{
			scale: "cento:100 mille:1000", many: "mila:1000 milione|milioni:1e6 miliardo|miliardi:1e9",
			and: "e", half: "e_mezzo", part: "mezzo_milione:.5e6",
			before: "mezzo mezza qualche alcuni virgola punto per zero", between: "tra", after: "virgola punto",
		}),
	"pt": newNumerals("pt", minutes("um|uma dois|duas três quatro cinco seis sete oito nove dez onze doze treze quatorze|catorze quinze dezesseis|dezasseis dezessete|dezassete dezoito dezenove|dezanove",
		"vinte trinta quarenta cinquenta|cinqüenta sessenta setenta oitenta noventa", "_e_"),
		numeralList{
			hundreds: "cem|cento:100 duzentos|duzentas:200 trezentos|trezentas:300 quatrocentos|quatrocentas:400 quinhentos|quinhentas:500 seiscentos|seiscentas:600 setecentos|setecentas:700 oitocentos|oitocentas:800 novecentos|novecentas:900",
			scale:    "mil:1000", many: "milhão|milhões:1e6 bilhão|bilhões|mil_milhões:1e9",
			and: "e", half: "e_meio|e_meia", part: "meio_milhão:.5e6",
			before: "meio meia alguns algumas vários vírgula ponto por zero", between: "entre", after: "vírgula ponto",
		}),
	"cs": newNumerals("cs", czechNumbers(),
		numeralList{
			scale: "sto:100 tisíc:1000 milion|milión:1e6 miliarda|miliardu:1e9",
			many:  "sta|stě|set:100 tisíce|tisíci|tisícům|tis:1000 miliony|milionů|milionu|milióny|miliónů|miliónu|mil:1e6 miliardy|miliard|mld:1e9",
			half:  "a_půl", part: "půl_milionu:.5e6 půldruhého:1.5",
			before: "pár několik půl celá celé celých čárka tečka nula", between: "mezi",
			after: "celá celé celých čárka prvn* druh* třet* čtvrt* pát* šest* sedm* osm* devát* desát*",
		}),
	"ru": newNumerals("ru", slavicNumbers("один|одна|одну|одно|одного|одной два|две|двух три|трёх четыре|четырёх пять|пяти шесть|шести семь|семи восемь|восьми девять|девяти",
		"десять|десяти одиннадцать|одиннадцати двенадцать|двенадцати тринадцать|тринадцати четырнадцать|четырнадцати пятнадцать|пятнадцати шестнадцать|шестнадцати семнадцать|семнадцати восемнадцать|восемнадцати девятнадцать|девятнадцати",
		"двадцать|двадцати тридцать|тридцати сорок|сорока пятьдесят|пятидесяти шестьдесят|шестидесяти семьдесят|семидесяти восемьдесят|восьмидесяти девяносто|девяноста"),
		numeralList{
			hundreds: "сто|ста:100 двести|двухсот:200 триста|трёхсот:300 четыреста|четырёхсот:400 пятьсот|пятисот:500 шестьсот|шестисот:600 семьсот|семисот:700 восемьсот|восьмисот:800 девятьсот|девятисот:900 полтораста:150",
			scale:    "тысяча|тысячу:1000 миллион:1e6 миллиард:1e9", many: "тысячи|тысяч|тыс:1000 миллиона|миллионов|млн:1e6 миллиарда|миллиардов|млрд:1e9",
			half: "с_половиной", part: "полтора|полторы:1.5 полмиллиона|пол_миллиона:.5e6",
			before: "несколько пару пол целых целая целые запятая ноль", between: "между",
			after: "целых целая целые запятая перв* втор* трет* четверт* пят* шест* седьм* восьм* девят* десят*",
		}),
	"uk": newNumerals("uk", slavicNumbers("один|одна|одну|одне|одного|однієї два|дві|двох три|трьох чотири|чотирьох п'ять|п'яти|п'ятьох шість|шести|шістьох сім|семи|сімох вісім|восьми|вісьмох дев'ять|дев'яти|дев'ятьох",
		"десять|десяти одинадцять|одинадцяти дванадцять|дванадцяти тринадцять|тринадцяти чотирнадцять|чотирнадцяти п'ятнадцять|п'ятнадцяти шістнадцять|шістнадцяти сімнадцять|сімнадцяти вісімнадцять|вісімнадцяти дев'ятнадцять|дев'ятнадцяти",
		"двадцять|двадцяти тридцять|тридцяти сорок|сорока п'ятдесят|п'ятдесяти шістдесят|шістдесяти сімдесят|сімдесяти вісімдесят|вісімдесяти дев'яносто|дев'яноста"),
		numeralList{
			hundreds: "сто|ста:100 двісті|двохсот:200 триста|трьохсот:300 чотириста|чотирьохсот:400 п'ятсот|п'ятисот:500 шістсот|шестисот:600 сімсот|семисот:700 вісімсот|восьмисот:800 дев'ятсот|дев'ятисот:900",
			scale:    "тисяча|тисячу:1000 мільйон:1e6 мільярд:1e9", many: "тисячі|тисяч|тис:1000 мільйони|мільйона|мільйонів|млн:1e6 мільярди|мільярда|мільярдів|млрд:1e9",
			half: "з_половиною", part: "півтора|півтори:1.5 півмільйона|пів_мільйона:.5e6",
			before: "кілька декілька пару пів цілих ціла цілі кома нуль", between: "між",
			after: "цілих ціла цілі кома перш* друг* трет* четверт* п'ят* шост* сьом* восьм* дев'ят* десят*",
		}),
	"ar": newNumerals("ar", arabicNumbers(),
		numeralList{
			hundreds: "مئتين|مئتان|مائتين|مائتان|ميتين|مئتي|مائتي:200 ثلاثمئة|ثلاثمائة|ثلثمية|تلتمية:300 أربعمئة|أربعمائة|ربعمية:400 خمسمئة|خمسمائة|خمسمية:500 ستمئة|ستمائة|ستمية:600 سبعمئة|سبعمائة|سبعمية:700 ثمانمئة|ثمانمائة|ثمانيمئة|تمنمية:800 تسعمئة|تسعمائة|تسعمية:900",
			scale:    "مئة|مائة|مية:100 ألف|ألفا:1000 مليون|مليونا:1e6 مليار:1e9", many: "آلاف:1000 ملايين:1e6 مليارات:1e9",
			dual: "ألفين|ألفان|ألفي:2000 مليونين|مليونان:2e6",
			half: "ونصف|و_نصف|ونص", part: "نصف_مليون|نص_مليون:.5e6",
			before: "بضع بضعة عدة نصف نص فاصلة بعد كل", between: "بين", after: "فاصلة ونصف ونص وربع وثلث إلا",
		}),
	"fa": newNumerals("fa", minutes("یک دو سه چهار|چار پنج شش|شیش هفت هشت نه ده یازده دوازده سیزده چهارده پانزده|پونزده شانزده|شونزده هفده|هیفده هجده|هیجده|هژده نوزده",
		"بیست سی چهل پنجاه شصت هفتاد هشتاد نود", "_و_"),
		numeralList{
			hundreds: "صد|یکصد:100 دویست:200 سیصد:300 چهارصد|چارصد:400 پانصد|پونصد:500 ششصد|شیشصد:600 هفتصد:700 هشتصد:800 نهصد:900",
			many:     "هزار:1000 میلیون|ملیون:1e6 میلیارد:1e9",
			and:      "و", half: "و_نیم", part: "نیم_میلیون:.5e6",
			before: "چند نیم ممیز صفر", between: "بین", after: "ممیز یکم دوم سوم چهارم پنجم ششم هفتم هشتم نهم دهم ربع دی",
		}),
	"hi": newNumerals("hi", hindiNumbers(),
		numeralList{
			many: "सौ:100 हज़ार:1000 लाख:1e5 करोड़:1e7 मिलियन:1e6",
			part: hindiParts(), before: "कुछ कई पौने साढ़े सवा डेढ़ ढाई दशमलव आधा ज़ीरो शून्य", after: "दशमलव",
		}),
}

// numeralList has words with their values, as "word|other:1000 word:1e6". An _
// is a space.
type numeralList struct {
	hundreds, scale, many, dual, part string
	article, and, half                string // only words, separated by |
	before, after, between            string
}

func newNumerals(lang string, smalls numbers, list numeralList) *numeralWords {
	l := &numeralWords{lang: lang, words: map[string]numeral{}, between: plainLetters(list.between)}
	add := func(forms string, k kind, v int64) {
		for form := range strings.SplitSeq(forms, "|") {
			key := strings.ReplaceAll(plainLetters(form), "_", " ")
			if key == "" {
				continue
			}
			l.words[key] = numeral{k, v}
			// Hyphens are not counted as words, but do take a place.
			l.longest = max(l.longest, 2*len(strings.Fields(key)))
		}
	}
	for v, forms := range smalls {
		add(forms, small, int64(v)*one)
	}
	for k, group := range map[kind]string{hundreds: list.hundreds, scale: list.scale, many: list.many, dual: list.dual, part: list.part} {
		for entry := range strings.FieldsSeq(group) {
			forms, number, _ := strings.Cut(entry, ":")
			var v float64
			if _, err := fmt.Sscan(number, &v); err != nil {
				panic(entry)
			}
			k := k
			if k == part && v >= 1000 {
				k = hundreds // half a million is complete
			}
			add(forms, k, int64(v*one))
		}
	}
	add(list.article, article, 0)
	add(list.and, and, 0)
	add(list.half, halfWord, 0)
	l.before, l.after = strings.Fields(plainLetters(list.before)), strings.Fields(plainLetters(list.after))
	switch lang {
	case "de":
		l.compound = l.german
	case "it":
		l.compound = l.italian
	}
	return l
}

// joined adds a start to each number, as in "veintidós".
func (n numbers) joined(add int, start string) numbers {
	out := numbers{}
	for v, forms := range n {
		out[v+add] = start + strings.ReplaceAll(forms, "|", "|"+start)
	}
	return out
}

func germanTens() numbers {
	out := numbers{}
	for i, ten := range strings.Fields("zwanzig dreißig vierzig fünfzig sechzig siebzig achtzig neunzig") {
		for one, word := range strings.Fields("ein zwei drei vier fünf sechs sieben acht neun") {
			out[(i+2)*10+one+1] = word + "und" + ten
		}
	}
	return out
}

func frenchNumbers() numbers {
	const under20 = "un|une|et_un|et_une deux trois quatre cinq six sept huit neuf dix onze|et_onze douze treize quatorze quinze seize dix_sept dix_huit dix_neuf"
	n := minutes(under20, "vingt trente quarante cinquante soixante septante huitante|octante nonante", "_")
	for v, forms := range count(under20) {
		for form := range strings.SplitSeq(forms, "|") {
			if v >= 10 {
				n[60+v] += "|soixante_" + form
			}
			n[80+v] += "|quatre_vingt_" + form
		}
	}
	n[80] += "|quatre_vingt|quatre_vingts"
	return n
}

func czechNumbers() numbers {
	ones := "jeden|jedna|jednu|jedno|jednoho|jedné dva|dvě|dvou tři|tří|třech čtyři|čtyř|čtyřech pět|pěti šest|šesti sedm|sedmi osm|osmi devět|devíti"
	teens := " deset|deseti jedenáct|jedenácti dvanáct|dvanácti třináct|třinácti čtrnáct|čtrnácti patnáct|patnácti šestnáct|šestnácti sedmnáct|sedmnácti osmnáct|osmnácti devatenáct|devatenácti"
	tens := "dvacet|dvaceti třicet|třiceti čtyřicet|čtyřiceti padesát|padesáti šedesát|šedesáti sedmdesát|sedmdesáti osmdesát|osmdesáti devadesát|devadesáti"
	n := slavicNumbers(ones, teens, tens)
	for i, ten := range strings.Fields(tens) {
		for one, word := range strings.Fields("jedn dva tři čtyři pět šest sedm osm devět") {
			for t := range strings.SplitSeq(ten, "|") {
				n[(i+2)*10+one+1] += "|" + word + "a" + t // "pětadvacet"
			}
		}
	}
	return n
}

func slavicNumbers(ones, teens, tens string) numbers { return minutes(ones+" "+teens, tens, "_") }

func arabicNumbers() numbers {
	const and = "و"
	ones := strings.Fields("واحد|واحدة|أحد|إحدى اثنين|اثنان|اثنتين|اثنتان|اتنين|اثنا|اثني ثلاثة|ثلاث|تلاتة|تلات أربعة|أربع خمسة|خمس ستة|ست سبعة|سبع ثمانية|ثماني|ثمان|تمانية|تمان تسعة|تسع")
	n := count(strings.Join(ones, " "))
	n[10] = "عشرة|عشر"
	for i, forms := range ones {
		for form := range strings.SplitSeq(forms, "|") {
			n[11+i] += "|" + form + "_عشر|" + form + "_عشرة"
		}
	}
	n[12] += "|اثنتا_عشرة|اثنتي_عشرة"
	for i, form := range strings.Fields("حداشر اتناشر|اطناشر تلتاشر|تلاتاشر أربعتاشر خمستاشر ستاشر سبعتاشر تمنتاشر تسعتاشر") {
		n[11+i] += "|" + form
	}
	for i, tens := range strings.Fields("عشرين|عشرون ثلاثين|ثلاثون|تلاتين أربعين|أربعون خمسين|خمسون ستين|ستون سبعين|سبعون ثمانين|ثمانون|تمانين تسعين|تسعون") {
		n[(i+2)*10] = tens
		for j, forms := range ones {
			for ten := range strings.SplitSeq(tens, "|") {
				for form := range strings.SplitSeq(forms, "|") {
					n[(i+2)*10+j+1] += "|" + form + "_" + and + ten + "|" + form + "_" + and + "_" + ten
				}
			}
		}
	}
	return n
}

func hindiNumbers() numbers {
	return count(`एक दो तीन चार पाँच छह|छः|छे|छ सात आठ नौ दस
		ग्यारह बारह तेरह चौदह पंद्रह|पन्द्रह सोलह सत्रह अठारह|अट्ठारह उन्नीस बीस
		इक्कीस बाईस|बाइस तेईस|तेइस चौबीस पच्चीस छब्बीस सत्ताईस|सत्ताइस अट्ठाईस|अठाईस|अट्ठाइस उनतीस|उन्तीस तीस
		इकतीस|इकत्तीस बत्तीस तैंतीस|तेंतीस चौंतीस पैंतीस छत्तीस सैंतीस अड़तीस उनतालीस|उन्तालीस चालीस
		इकतालीस बयालीस|ब्यालीस तैंतालीस|तेंतालीस चौवालीस|चवालीस|चौंवालीस पैंतालीस छियालीस|छयालीस सैंतालीस अड़तालीस उनचास|उन्चास पचास
		इक्यावन बावन तिरपन|तिरेपन चौवन|चौअन पचपन छप्पन सत्तावन अट्ठावन|अठावन उनसठ साठ
		इकसठ बासठ तिरसठ|तिरेसठ चौंसठ|चौसठ पैंसठ छियासठ सड़सठ|सरसठ अड़सठ उनहत्तर|उनसत्तर सत्तर
		इकहत्तर बहत्तर तिहत्तर चौहत्तर पचहत्तर|पिचहत्तर छिहत्तर सतहत्तर अठहत्तर उनासी|उन्यासी अस्सी
		इक्यासी बयासी तिरासी चौरासी पचासी छियासी सत्तासी|सतासी अट्ठासी|अठासी नवासी नब्बे
		इक्यानवे|इक्यानबे बानवे|बानबे तिरानवे|तिरानबे चौरानवे|चौरानबे पचानवे|पंचानवे|पंचानबे छियानवे|छियानबे सत्तानवे|सत्तानबे अट्ठानवे|अठानवे|अट्ठानबे निन्यानवे|निन्यानबे`)
}

// hindiParts has the words for a half and a quarter more or less, which are
// common in prices: "डेढ़ लाख" is 150,000.
func hindiParts() string {
	parts := []string{"डेढ़:1.5", "ढाई:2.5", "सवा:1.25"}
	for v, forms := range maps.All(hindiNumbers()) {
		for form := range strings.SplitSeq(forms, "|") {
			if v > 1 {
				parts = append(parts, fmt.Sprintf("सवा_%s:%g", form, float64(v)+.25), fmt.Sprintf("पौने_%s:%g", form, float64(v)-.25))
			}
			if v > 2 {
				parts = append(parts, fmt.Sprintf("साढ़े_%s:%g", form, float64(v)+.5))
			}
		}
	}
	return strings.Join(parts, " ")
}

// german reads joined words: "fünfzehntausend", "zweihundertfünfzig".
func (l *numeralWords) german(w string) (int64, bool) {
	if a, b, ok := strings.Cut(w, "tausend"); ok {
		return l.parts(a, b, 1000, l.german)
	}
	if a, b, ok := strings.Cut(w, "hundert"); ok {
		return l.parts(a, b, 100, l.german)
	}
	return 0, false
}

// italian reads joined words: "quindicimila", "duecentocinquanta".
func (l *numeralWords) italian(w string) (int64, bool) {
	if b, ok := strings.CutPrefix(w, "mille"); ok {
		return l.parts("", b, 1000, l.italian)
	}
	if a, b, ok := strings.Cut(w, "mila"); ok && a != "" {
		return l.parts(a, b, 1000, l.italian)
	}
	for _, hundred := range []string{"cento", "cent"} { // "centottanta"
		if a, b, ok := strings.Cut(w, hundred); ok {
			if v, ok := l.parts(a, b, 100, l.italian); ok {
				return v, true
			}
		}
	}
	return 0, false
}

// parts reads the words before and after a hundred or thousand.
func (l *numeralWords) parts(before, after string, scale int64, compound func(string) (int64, bool)) (int64, bool) {
	read := func(w string) (int64, bool) {
		if n, ok := l.words[w]; ok && n.kind == small {
			return n.value / one, true
		}
		if scale == 1000 && (w == "hundert" || w == "cento") {
			return 100, true
		}
		return compound(w)
	}
	times, rest := int64(1), int64(0)
	ok := true
	if before != "" {
		if times, ok = read(before); !ok {
			return 0, false
		}
	}
	if l.lang == "de" {
		after = strings.TrimPrefix(after, "und")
	}
	if after != "" {
		rest, ok = read(after)
	}
	return times*scale + rest, ok && rest < scale && times < 1000
}
