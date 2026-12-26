package translate

import "strings"

// clocks holds the common ways to say a time in each language. Phrases that
// are often a length of time, a score or a price need a word such as "at"
// before them, or are left out.
var clocks = map[string]clock{
	"ar": arabic().clock(),
	"cs": czech.clock(),
	"de": german.clock(),
	"en": english.clock(),
	"es": spanish.clock(),
	"fa": persian.clock(),
	"fr": french.clock(),
	"hi": hindi.clock(),
	"it": italian.clock(),
	"ko": korean.clock(),
	"pt": portuguese.clock(),
	"ru": russian.clock(),
	"uk": ukrainian.clock(),
	"zh": chinese.clock(),
}

var englishEnd = ends(`in|on|am|pm|a\.m|p\.m|at|and|but|or|not|so|sharp|if|because|for|with|please|then|tomorrow|today|tonight|every|outside|near`)

var english = words{
	hours: "one two three four five six seven eight nine ten eleven twelve",
	mins: minutes("one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen",
		"twenty thirty forty fifty", "_"),
	not: `people|persons?|seconds?|minutes?|hours?|days?|weeks?|months?|years?|dollars?|euros?|pounds?|percent|degrees?|milligrams?|mg|pills?|tablets?|times|half|third`,
	rules: []say{
		{"(?:a )?quarter (?:to|till|til|before) H", -15, 0},
		{"(?:a )?quarter (?:past|after) H", 15, 0},
		{"half past H", 30, 0},
		{"M (?:minutes? )?past H", 0, 1},
		{"at <M (?:minutes? )?after H>" + englishEnd, 0, 1},
		{"(?:at|until|till|before) <M (?:minutes? )?(?:to|till|til) H>" + englishEnd, 0, -1},
	},
	maybe: []say{
		{"H (?:oh )?M", 0, 1},
		{"M (?:minutes? )?(?:to|till|til|before) H", 0, -1},
		{"M (?:minutes? )?after H", 0, 1},
		{"(?:a )?quarter of H", -15, 0},
		{"half past (?:noon|midnight)", 12*60 + 30, 0},
		{"quarter past (?:noon|midnight)", 12*60 + 15, 0},
		{"quarter to (?:noon|midnight)", 11*60 + 45, 0},
	},
}

var german = words{
	hours: "eins|ein zwei drei vier fünf sechs sieben acht neun zehn elf zwölf dreizehn vierzehn fünfzehn sechzehn siebzehn achtzehn neunzehn zwanzig einundzwanzig zweiundzwanzig dreiundzwanzig vierundzwanzig",
	mins: minutes("eins|eine zwei drei vier fünf sechs sieben acht neun zehn elf zwölf dreizehn vierzehn fünfzehn sechzehn siebzehn achtzehn neunzehn",
		"zwanzig dreißig|dreissig vierzig fünfzig", "_").
		with(numbers{25: "fünfundzwanzig", 35: "fünfunddreißig|fünfunddreissig", 45: "fünfundvierzig", 55: "fünfundfünfzig"}),
	not: `sekunden?|minuten?|stunden?|tagen?|wochen?|monaten?|jahren?|personen|leuten?|euro|grad|prozent|kilo\S*|gramm|milligramm|liter|meter|tabletten`,
	rules: []say{
		{"halb H", -30, 0},
		{"M (?:minuten? )?vor halb H", -30, -1},
		{"M (?:minuten? )?nach halb H", -30, 1},
		{"viertel vor H", -15, 0},
		{"viertel nach H", 15, 0},
		{"drei~viertel H", -15, 0},
		{"um <viertel H>", -45, 0},
		{"(?:um|bis|gegen|ab|ist) <M (?:minuten? )?vor H>", 0, -1},
		{"(?:um|bis|gegen|ab|ist) <M (?:minuten? )?nach H>", 0, 1},
		{"H uhr M", 0, 1},
	},
	maybe: []say{
		{"M (?:minuten? )?vor H", 0, -1},
		{"M (?:minuten? )?nach H", 0, 1},
		{"viertel H", -45, 0},
	},
}

var spanish = words{
	hours: "una dos tres cuatro cinco seis siete ocho nueve diez once doce",
	mins: minutes("uno dos tres cuatro cinco seis siete ocho nueve diez once doce trece catorce quince dieciséis|dieciseis diecisiete dieciocho diecinueve",
		"veinte treinta cuarenta cincuenta", "_y_").with(numbers{25: "veinticinco"}),
	not: `segundos?|minutos?|horas?|días?|semanas?|meses|años?|personas?|euros?|dólares|pesos|grados|por ciento|tazas?|pastillas?|más`,
	rules: []say{
		{"las? <H menos (?:un )?cuarto>", -15, 0},
		{"las? <H y (?:un )?cuarto>", 15, 0},
		{"las? <H y media>", 30, 0},
		{"las? <H menos M>", 0, -1},
		// "entre las cinco y diez" is between five and ten, so this needs "a".
		{"(?:a|son|es|hasta|desde) las? <H y M>", 0, 1},
		{"al? <(?:un )?cuarto para las? H>", -15, 0},
		{"a <M (?:minutos? )?para las? H>", 0, -1},
	},
	maybe: []say{
		{"H y (?:un )?cuarto", 15, 0},
		{"H y media", 30, 0},
		{"H (?:y )?M", 0, 1},
		{"H menos M", 0, -1},
		{"cuarto para las? H", -15, 0},
		{"M (?:minutos? )?para las? H", 0, -1},
	},
}

var french = words{
	hours: "une deux trois quatre cinq six sept huit neuf dix onze douze treize quatorze quinze seize dix_sept dix_huit dix_neuf vingt vingt_et_une vingt_deux vingt_trois vingt_quatre",
	mins: minutes("un|une|et_un|et_une deux trois quatre cinq six sept huit neuf dix onze douze treize quatorze quinze seize dix_sept dix_huit dix_neuf",
		"vingt trente quarante cinquante", "_"),
	// "à deux heures et demie de Paris" is a distance.
	not: `de|d['’]\S*|secondes?|minutes?|jours?|personnes?|euros?|kilomètres?`,
	rules: []say{
		{"(?:à|vers|dès|est) <H~(?:heures?|h) et demie?>", 30, 0},
		{"(?:à|vers|dès|est) <H~(?:heures?|h) et quart>", 15, 0},
		{"(?:à|vers|dès|est) <H~(?:heures?|h)~M>", 0, 1},
		{"H~(?:heures?|h) moins (?:le |un )?quart", -15, 0},
		{"H~(?:heures?|h) moins M", 0, -1},
	},
	maybe: []say{
		{"H heures? et demie?", 30, 0},
		{"H heures? et quart", 15, 0},
		{"H heures? M", 0, 1},
		{"(?:midi|minuit) et demie?", 12*60 + 30, 0},
		{"(?:midi|minuit) et quart", 12*60 + 15, 0},
		{"(?:midi|minuit) moins (?:le |un )?quart", 11*60 + 45, 0},
	},
}

var italian = words{
	hours: "una due tre quattro cinque sei sette otto nove dieci undici dodici tredici quattordici quindici sedici diciassette diciotto diciannove venti ventuno ventidue ventitré|ventitre ventiquattro",
	mins: minutes("uno due tre|tré quattro cinque sei sette otto nove dieci undici dodici tredici quattordici quindici sedici diciassette diciotto diciannove",
		"venti|vent trenta|trent quaranta|quarant cinquanta|cinquant", ""),
	not: `secondi|minuti|ore|giorni|settimane|mesi|anni|persone|euro|gradi|per cento`,
	rules: []say{
		{"(?:d?alle |le |d?all['’]|l['’])<H e mezz[ao]>", 30, 0},
		{"(?:d?alle |le |d?all['’]|l['’])<H e (?:un )?quarto>", 15, 0},
		{"(?:d?alle |le |d?all['’]|l['’])<H e tre quarti>", 45, 0},
		{"(?:d?alle |le |d?all['’]|l['’])<H meno (?:un )?quarto>", -15, 0},
		{"(?:d?alle |le |d?all['’]|l['’])<H meno M>", 0, -1},
		{"(?:alle |all['’])<H e M>", 0, 1}, // "tra le cinque e dieci" is between
		{"un quarto alle H", -15, 0},
	},
	maybe: []say{
		{"H e mezz[ao]", 30, 0},
		{"H (?:e )?M", 0, 1},
		{"M (?:minuti )?alle H", 0, -1},
	},
}

var portuguese = words{
	hours: "uma duas três|tres quatro cinco seis sete oito nove dez onze doze treze quatorze|catorze quinze dezesseis|dezasseis dezessete|dezassete dezoito dezenove|dezanove vinte vinte_e_uma vinte_e_duas vinte_e_três vinte_e_quatro",
	mins: minutes("um dois três|tres quatro cinco seis sete oito nove dez onze doze treze quatorze|catorze quinze dezesseis|dezasseis dezessete|dezassete dezoito dezenove|dezanove",
		"vinte trinta quarenta cinquenta", "_e_"),
	not: `segundos?|minutos?|horas?|dias?|semanas?|meses|anos?|pessoas?|euros?|reais|graus|por cento`,
	rules: []say{
		{"(?:às|à|as) <H(?: horas?)? e meia>", 30, 0},
		{"(?:às|à|as) <H(?: horas?)? e (?:um )?quarto>", 15, 0},
		{"(?:às|à|as) <H(?: horas?)? menos (?:um )?quarto>", -15, 0},
		{"(?:às|à|as) <H(?: horas?)? menos M>", 0, -1},
		{"(?:às|à) <H(?: horas?)? e M>", 0, 1}, // "entre as cinco e dez" is between
		{"(?:às|aos?|são) <(?:um )?quarto para (?:as?|às|à) H>", -15, 0},
		{"(?:às|aos?|são) <M (?:minutos? )?para (?:as?|às|à) H>", 0, -1},
	},
	maybe: []say{
		{"H(?: horas?)? e meia", 30, 0},
		{"H(?: horas?)? e (?:um )?quarto", 15, 0},
		{"H(?: horas?)? (?:e )?M", 0, 1},
		{"quarto para (?:as?|às|à) H", -15, 0},
		{"M (?:minutos? )?para (?:as?|às|à) H", 0, -1},
		{"(?:meio dia|meia noite) e meia", 12*60 + 30, 0},
	},
}

var czechEnd = ends(`ráno|dopoledne|odpoledne|večer|zítra|dnes|a|ale|nebo|v|ve|u|před`)

var czech = words{
	hours:    "jedna|jednu|jedné dvě|dvou tři|třech čtyři|čtyřech pět|pěti šest|šesti sedm|sedmi osm|osmi devět|devíti deset|deseti jedenáct|jedenácti dvanáct|dvanácti třináct čtrnáct patnáct šestnáct sedmnáct osmnáct devatenáct dvacet dvacet_jedna dvacet_dva|dvacet_dvě dvacet_tři dvacet_čtyři",
	ordinals: "jedné|jednu druhé|druhou třetí čtvrté|čtvrtou páté|pátou šesté|šestou sedmé|sedmou osmé|osmou deváté|devátou desáté|desátou jedenácté|jedenáctou dvanácté|dvanáctou",
	mins: minutes("jedna|jednu dvě tři čtyři pět šest sedm osm devět deset jedenáct dvanáct třináct čtrnáct patnáct šestnáct sedmnáct osmnáct devatenáct",
		"dvacet třicet čtyřicet padesát", "_"),
	// "půl druhé hodiny" is an hour and a half.
	not: `hodin\S*|minut\S*|dn[íůy]|dnech|týdn\S*|měsíc\S*|rok\S*|let|lid[íé]|korun\S*|stup\S*|procent\S*|kil\S*|tablet\S*`,
	rules: []say{
		{"čtvrt na H", -45, 0},
		{"půl O", -30, 0},
		{"tři~čtvrt[ěi] na H", -15, 0},
		{"<za M (?:minut[uy]? )?H>" + czechEnd, 0, -1},
		{"za M (?:minut[uy]? )?čtvrt na H", -45, -1},
		{"za M (?:minut[uy]? )?půl O", -30, -1},
		{"za M (?:minut[uy]? )?tři~čtvrt[ěi] na H", -15, -1},
		{"ve? <H hodin[uy]? M(?: minut[uy]?)?>", 0, 1},
	},
	maybe: []say{
		{"H (?:hodin[uy]? )?(?:a )?M", 0, 1},
		{"H a čtvrt", 15, 0},
		{"H a půl", 30, 0},
		{"za M (?:minut[uy]? )?H", 0, -1},
		{"za čtvrt (?:hodiny )?H", -15, 0},
	},
}

var russian = words{
	hours:    "час|один два|двух три|трёх|трех четыре|четырёх|четырех пять|пяти шесть|шести семь|семи восемь|восьми девять|девяти десять|десяти одиннадцать|одиннадцати двенадцать|двенадцати тринадцать четырнадцать пятнадцать шестнадцать семнадцать восемнадцать девятнадцать двадцать двадцать_один двадцать_два двадцать_три двадцать_четыре",
	ordinals: "первого второго третьего четвёртого|четвертого пятого шестого седьмого восьмого девятого десятого одиннадцатого двенадцатого",
	mins: minutes("одна|одну|одной две|двух три|трёх|трех четыре|четырёх|четырех пять|пяти шесть|шести семь|семи восемь|восьми девять|девяти десять|десяти одиннадцать|одиннадцати двенадцать|двенадцати тринадцать|тринадцати четырнадцать|четырнадцати пятнадцать|пятнадцати шестнадцать|шестнадцати семнадцать|семнадцати восемнадцать|восемнадцати девятнадцать|девятнадцати",
		"двадцать|двадцати тридцать|тридцати сорок|сорока пятьдесят|пятидесяти", "_"),
	not: `секунд\S*|минут\S*|час\S*|дней|недел\S*|месяц\S*|лет|год\S*|раз|раза|числа|этаж\S*|человек\S*|рубл\S*|градус\S*|процент\S*|таблет\S*|январ\S*|феврал\S*|марта|апрел\S*|мая|июн\S*|июл\S*|август\S*|сентябр\S*|октябр\S*|ноябр\S*|декабр\S*`,
	rules: []say{
		{"без четверт[иь] H", -15, 0},
		{"без M (?:минут\\pL* )?H", 0, -1},
		{"половин[аеуы] O", -30, 0},
		{"пол~W", -30, 0},
		{"четверть W", -45, 0},
		{"M минут\\pL* W", -60, 1},
		{"в <H час\\pL* M(?: минут\\pL*)?>", 0, 1},
	},
	maybe: []say{
		{"H (?:час\\pL* )?(?:и )?M", 0, 1},
		{"H без четверти", -15, 0},
		{"H без M", 0, -1},
		{"H с половиной", 30, 0},
		{"M W", -60, 1},
	},
}

var ukrainianEnd = ends(`ранку|дня|вечора|ночі|завтра|сьогодні|і|та|але|або|в|у|на|біля`)

// ukrainianHours gives each hour the four endings used to tell the time.
func ukrainianHours() string {
	var hours []string
	for stem := range strings.FieldsSeq("перш друг трет четверт п'ят шост сьом восьм дев'ят десят одинадцят дванадцят тринадцят чотирнадцят п'ятнадцят шістнадцят сімнадцят вісімнадцят дев'ятнадцят двадцят двадцять_перш двадцять_друг двадцять_трет двадцять_четверт") {
		endings := []string{"а", "ої", "у", "ій"}
		if strings.HasSuffix(stem, "трет") {
			endings = []string{"я", "ьої", "ю", "ій"}
		}
		var forms []string
		for _, e := range endings {
			forms = append(forms, stem+e)
		}
		hours = append(hours, strings.Join(forms, "|"))
	}
	return strings.Join(hours, " ")
}

var ukrainian = words{
	hours:    ukrainianHours(),
	ordinals: ukrainianHours(),
	mins: minutes("одна|одну дві три чотири п'ять шість сім вісім дев'ять десять одинадцять дванадцять тринадцять чотирнадцять п'ятнадцять шістнадцять сімнадцять вісімнадцять дев'ятнадцять",
		"двадцять тридцять сорок п'ятдесят", "_"),
	not: `секунд\S*|хвилин\S*|днів|тижн\S*|місяц\S*|рок\S*|раз|рази|разів|поверх\S*|людей|осіб|грив\S*|градус\S*|відсотк\S*|таблет\S*`,
	rules: []say{
		{"(?:за|без) чверт[ьі] H", -15, 0},
		{"чверть на H", -45, 0},
		{"чверть по H", 15, 0},
		{"чверть до H", -15, 0},
		{"пів (?:на|до) H", -30, 0},
		{"пів по H", 30, 0},
		{"о <пів W>", -30, 0},
		{"<за M (?:хвилин\\pL* )?W>" + ukrainianEnd, 0, -1},
		{"M (?:хвилин\\pL* )?на W", -60, 1},
		{"M (?:хвилин\\pL* )?по W", 0, 1},
		{"M (?:хвилин\\pL* )?до W", 0, -1},
		{"об? <H (?:годин\\pL* )?M(?: хвилин\\pL*)?>", 0, 1},
	},
	maybe: []say{
		{"H (?:годин\\pL* )?(?:і )?M", 0, 1},
		{"за M (?:хвилин\\pL* )?W", 0, -1},
		{"H з половиною", 30, 0},
	},
}

var korean = words{
	hours: "한 두 세 네 다섯 여섯 일곱 여덟 아홉 열 열한|열_한 열두|열_두",
	mins:  minutes("일 이 삼 사 오 육 칠 팔 구 십 십일 십이 십삼 십사 십오 십육 십칠 십팔 십구", "이십 삼십 사십 오십", ""),
	not:   `전\S*`,
	rules: []say{
		{"H~시~반", 30, 0},
		{"H~시~M~분", 0, 1},
		// "세 시 십 분 전에" is either 2:50 or before 3:10, so it is left alone.
		{"<H~시~M~분~전>(?:[^에까]|$)", 0, -1},
	},
	maybe: []say{
		{"<H~시~M~분>~전[에까]", 0, 1},
		{"H~시~M~분~전", 0, -1},
	},
}

var chinese = words{
	hours: "一 二|两|兩 三 四 五 六 七 八 九 十 十一 十二",
	mins:  chineseMinutes(),
	rules: []say{
		{"H[点點]半", 30, 0},
		{"H[点點][过過]?一刻", 15, 0},
		{"H[点點][过過]?三刻", 45, 0},
		{"H[点點]差一刻", -15, 0},
		{"差一刻H[点點]", -15, 0},
		{"H[点點][过過]?M分", 0, 1},
		{"H[点點]差M分", 0, -1},
		{"差M分[钟鐘]?H[点點]", 0, -1},
		{"差M分[钟鐘]?H[点點]半", 30, -1},
	},
	maybe: []say{
		{"H[点點时時]M", 0, 1},
	},
}

var persian = words{
	hours: "یک دو سه چهار پنج شش هفت هشت نه ده یازده دوازده",
	mins: minutes("یک دو سه چهار پنج شش هفت هشت نه ده یازده دوازده سیزده چهارده پانزده شانزده هفده هجده|هیجده نوزده",
		"بیست سی چهل پنجاه", "_و_"),
	not: `ثانیه|دقیقه|ساعت|روز|هفته|ماه|سال|نفر|کیلو\S*|درجه|درصد|قرص|تومان`,
	rules: []say{
		{"ساعت <H و~نیم>", 30, 0},
		{"<H و~نیم> (?:صبح|ظهر|بعدازظهر|عصر|شب)", 30, 0},
		{"ساعت <H و~ربع>", 15, 0},
		{"<H و~ربع> (?:صبح|ظهر|بعدازظهر|عصر|شب)", 15, 0},
		{"(?:یک )?ربع به H", -15, 0},
		{"ساعت <H و~M دقیقه>", 0, 1},
		{"M دقیقه به H", 0, -1},
	},
	maybe: []say{
		{"H و~نیم", 30, 0},
		{"H و~ربع", 15, 0},
		{"H و~M", 0, 1},
		{"M به H", 0, -1},
	},
}

// The letter ढ़ can be written as one character or two.
const hindiHalf = `सा(?:\x{95d}|\x{922}\x{93c}?)े`

var hindi = words{
	hours: "एक दो तीन चार पाँच|पांच छह|छः|छे|छ सात आठ नौ दस ग्यारह बारह",
	mins: numbers{5: "पाँच|पांच", 10: "दस", 15: "पंद्रह|पन्द्रह", 20: "बीस", 25: "पच्चीस", 30: "तीस",
		35: "पैंतीस", 40: "चालीस", 45: "पैंतालीस", 50: "पचास", 55: "पचपन"},
	rules: []say{
		// Without "o'clock" after them, these are amounts: 3½ kilos.
		{"<" + hindiHalf + " H> बजे", 30, 0},
		{"<सवा H> बजे", 15, 0},
		{"<पौने H> बजे", -15, 0},
		{`<डे(?:\x{95d}|\x{922}\x{93c}?)> बजे`, 90, 0},
		{"<ढाई> बजे", 150, 0},
		{"H बजकर M मिनट", 0, 1},
		{"H बजने में M मिनट(?: (?:बाकी|बाक़ी|कम))?", 0, -1},
	},
	maybe: []say{
		{hindiHalf + " H", 30, 0},
		{"सवा H", 15, 0},
		{"पौने H", -15, 0},
		{"H (?:बजकर )?M", 0, 1},
	},
}

func arabic() words {
	const (
		and     = "و~(?:ال)?"
		less    = " (?:إلا|الا|إلّا|إلاّ) (?:ال)?"
		quarter = "ربع(?:ًا|اً|ا)?"
		third   = "ثلث(?:ًا|اً|ا)?"
	)
	w := words{
		hours:    "واحدة|وحدة|الواحدة اثنين|ثنتين|اثنتين|الثانية ثلاثة|تلاتة|الثالثة أربعة|اربعة|الرابعة خمسة|الخامسة ستة|السادسة سبعة|السابعة ثمانية|تمانية|الثامنة تسعة|التاسعة عشرة|العاشرة أحد_عشر|الحادية_عشرة|الحادية_عشر اثني_عشر|الثانية_عشرة|الثانية_عشر",
		ordinals: "الواحدة الثانية الثالثة الرابعة الخامسة السادسة السابعة الثامنة التاسعة العاشرة الحادية_عشرة|الحادية_عشر الثانية_عشرة|الثانية_عشر",
		mins: numbers{5: "خمس", 10: "عشر", 15: "خمس_عشرة|خمسة_عشر", 20: "عشرين|عشرون",
			25: "خمس_وعشرين|خمس_وعشرون|خمسة_وعشرين", 30: "ثلاثين|ثلاثون", 35: "خمس_وثلاثين|خمس_وثلاثون|خمسة_وثلاثين",
			40: "أربعين|أربعون", 45: "خمس_وأربعين|خمس_وأربعون|خمسة_وأربعين", 50: "خمسين|خمسون", 55: "خمس_وخمسين|خمس_وخمسون|خمسة_وخمسين"},
	}
	parts := []say{
		{" " + and + "(?:نصف|نص)", 30, 0},
		{" " + and + "(?:نصف|نص)" + less + "M(?: دقائق| دقيقة)?", 30, -1},
		{" " + and + "(?:نصف|نص) وM(?: دقائق| دقيقة)?", 30, 1},
		{" " + and + quarter, 15, 0},
		{" " + and + third, 20, 0},
		{less + quarter, -15, 0},
		{less + third, -20, 0},
		{less + "M (?:دقائق|دقيقة)", 0, -1},
		{" وM (?:دقائق|دقيقة)", 0, 1},
	}
	for _, p := range parts {
		w.rules = append(w.rules,
			say{"W" + p.phrase, p.offset, p.sign},
			say{"الساعة <H" + p.phrase + ">", p.offset, p.sign})
		w.maybe = append(w.maybe, say{"H" + p.phrase, p.offset, p.sign})
	}
	w.maybe = append(w.maybe, say{"H وM", 0, 1}, say{"H" + less + "M", 0, -1})
	return w
}
