package translate

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// KeepAmounts wraps any Translator so that prices, doses and other amounts
// survive. Models turn "fifteen thousand" into 150,000 in languages that count
// in ten thousands, so it writes large numbers in digits first. Then it checks
// that the same numbers are in the translation, and lists the ones it can't
// find in Result.MissingAmounts. Put it inside KeepTimes, so that it sees times
// already in digits and leaves them alone.
type KeepAmounts struct{ Translator }

func (k KeepAmounts) Translate(ctx context.Context, r Request) (Result, error) {
	said := r.Text
	r.Text = WriteAmounts(said, r.From)
	out, err := k.Translator.Translate(ctx, r)
	if err == nil {
		out.MissingAmounts = MissingAmounts(said, r.From, out.Text, r.To)
	}
	return out, err
}

const (
	// one is how amounts are counted: in millionths, to have decimals.
	one = 1_000_000
	// writeFrom is the smallest number that is written in digits. Smaller ones
	// are often part of an idiom, and the model gets them right.
	writeFrom = 100 * one
	// checkFrom is the smallest number that is looked for in the translation,
	// unless it is a decimal or has a unit such as mg. Smaller ones are said in
	// too many ways: "twice", "a couple", "noon".
	checkFrom = 13 * one
)

// WriteAmounts replaces large numbers in words with digits: "fifteen thousand"
// becomes "15,000". Anything that could mean something else stays as it was.
func WriteAmounts(text, lang string) string {
	var b strings.Builder
	end := 0
	for _, a := range findAmounts(text, lang) {
		if a.digits || a.value < writeFrom || a.value%one != 0 {
			continue
		}
		b.WriteString(text[end:a.start])
		b.WriteString(a.write(lang))
		end = a.end
		if a.value >= 1_000_000*one && strings.Contains("es fr it pt", lang) {
			// "Un millón de pesos" is "1.000.000 pesos".
			if of := ofUnit.FindString(text[end:]); of != "" && unitAfter.MatchString(text[end:]) {
				b.WriteString(" ")
				end += len(of)
			}
		}
	}
	return b.String() + text[end:]
}

// MissingAmounts lists the numbers in text that are not in translation. It
// skips small ones, hours, and lengths of time that have another name, such as
// 15 days.
func MissingAmounts(text, from, translation, to string) []string {
	var got map[int64]bool
	var missing []string
	for _, a := range findAmounts(text, from) {
		if !a.check {
			continue
		}
		if got == nil {
			got = readNumbers(translation, to)
		}
		whole, cents := a.value/one*one, a.value%one*100
		if cents != 0 && got[whole] && got[cents] {
			continue // 89.50 is "89 dollars and 50 cents"
		}
		half := a.value%one == one/2 && halves.MatchString(plainLetters(translation))
		if s := a.write(from); !got[a.value] && !half && !slices.Contains(missing, s) {
			missing = append(missing, s)
		}
	}
	return missing
}

// amount is a number found in a text, at text[start:end].
type amount struct {
	start, end int
	value      int64
	digits     bool // already written like 15,000
	check      bool // whether to look for it in the translation
}

// write writes a number the way the language does, so "15.000" in German.
func (a amount) write(lang string) string {
	s := strconv.FormatInt(a.value/one, 10)
	thousands, point := ",", "."
	switch lang {
	case "de", "es", "it", "pt":
		thousands, point = ".", ","
	case "cs", "fr", "ru", "uk":
		thousands, point = "\u00a0", ","
	}
	if len(s) > 4 { // 1500 is never read as 1.5
		for i := len(s) - 3; i > 0; i -= 3 {
			s = s[:i] + thousands + s[i:]
		}
	}
	if f := a.value % one; f != 0 {
		s += point + strings.TrimRight(strconv.FormatInt(one+f, 10)[1:], "0")
	}
	return s
}

// findAmounts returns the numbers in text that are surely amounts, in order.
func findAmounts(text, lang string) []amount {
	l := numerals[lang]
	runs := l.runs(text, false)
	times := findTimes(text, lang)
	ranges := map[int]bool{}
	for i := 1; i < len(runs); i++ {
		a, b := runs[i-1], runs[i]
		// In "fifteen to twenty thousand", neither 15 nor 20,000 stands alone.
		if between := text[a.end:b.start]; rangeWord(between) && b.scaled && a.value < min(1000*one, b.value) {
			ranges[i-1], ranges[i] = true, true
		}
	}
	var out []amount
	for i, r := range runs {
		before, after := around(text, r.start, r.end)
		inTime := slices.ContainsFunc(times, func(t clockTime) bool { return r.start < t.end && t.start < r.end })
		if !r.ok || inTime || ranges[i] || l.unsure(r, before, after) {
			continue
		}
		a := amount{start: r.start, end: r.end, value: r.value, digits: r.plain}
		a.check = r.value >= checkFrom || r.plain && (r.value%one != 0 || symbolAfter.MatchString(after) || currencyBefore.MatchString(before))
		number := r.value / one
		switch {
		case number <= 24 && !unitAfter.MatchString(after) && !symbolAfter.MatchString(after) &&
			(hourAfter.MatchString(after) || hourBefore.MatchString(before)),
			slices.Contains(otherwiseNamed, number) && lengthAfter.MatchString(after),
			number%10 == 0 && decadeBefore.MatchString(before),
			// "A hundred percent sure" is "completely sure".
			number == 100 && percentAfter.MatchString(after),
			// "89 dollars and 50 cents" can be 89.50.
			centsAfter.MatchString(after),
			// "2 500 mg" can be two of 500.
			spacedDose.MatchString(text[r.start:r.end] + after):
			a.check = false
		}
		out = append(out, a)
	}
	return out
}

// around returns the text just before start and just after end. The checks only
// need a few words, and would be slow on a long text.
func around(text string, start, end int) (before, after string) {
	const most = 80
	from, to := max(0, start-most), min(len(text), end+most)
	for from > 0 && !utf8.RuneStart(text[from]) {
		from--
	}
	for to < len(text) && !utf8.RuneStart(text[to]) {
		to++
	}
	return text[from:start], text[end:to]
}

// otherwiseNamed are the lengths of time often said in another way: 15 days is
// two weeks, and 90 minutes is an hour and a half.
var otherwiseNamed = []int64{14, 15, 18, 24, 30, 36, 45, 48, 60, 72, 75, 90, 120}

var (
	// unitAfter shows that even "a thousand" is meant exactly.
	unitAfter = regexp.MustCompile(`(?i)^[\s\-]*(?:(?:of|de|di)\s+|d['’])?(?:dollar|dólar|dolar|dollari|euro|eur\b|pound|pfund|won\b|wons\b|wonů|yuan|jüan|juan|rupee|rupi|roupie|rúpia|peso|real\b|reais|crown|koru[nm]|krone|couronne|corona|coroa|hryv|hriv|griwna|rubel|ruble|rubl|rouble|rublo|yen\b|dirham|riyal|rial|dinar|toman|gram|kilo|kg\b|mg\b|ml\b|mil+igram|mil+ilit|lit(?:er|re|ro)|met(?:er|re|ro)|доллар|долар|евро|євро|рубл|гривен|гривн|гривень|юан|вон\b|вон |крон|фунт|тенге|грамм|грам|килограмм|кілограм|миллиграмм|міліграм|литр|літр|метр|دولار|يورو|جنيه|ريال|درهم|دينار|ليرة|يوان|وون|روبية|غرام|جرام|كيلو|متر|تومان|تومن|دلار|یورو|ریال|یوان|وون|گرم|کیلو|रुपये|रुपए|रुपया|रुपयों|डॉलर|यूरो|युआन|वॉन|ग्राम|किलो|मीटर|块|塊|元|美元|美金|欧元|韩元|人民币|日元|英镑|卢比|公斤|克|毫克|毫升|米|公里)`)

	ofUnit = regexp.MustCompile(`(?i)^\s+(?:de\s+|di\s+|d['’])`)

	symbolAfter    = regexp.MustCompile(`(?i)^\s*(?:[%€$£¥₩₹₴₽°]|(?:mg|mcg|µg|ml|cl|kg|km|cm|mm|g|мг|мл|кг|км|см|мм|г|мкг)(?:[^\p{L}]|$))`)
	currencyBefore = regexp.MustCompile(`[€$£¥₩₹₴₽]\s*$`)

	hourAfter  = regexp.MustCompile(`(?i)^\s*(?:h(?:\P{L}|$)|uhr|heures?|horas?|ore(?:\P{L}|$)|o['’]clock|[ap]\.?m(?:\P{L}|$)|час|годин|hodin|बजे|시(?:[^간]|$)|点|點|时|時)`)
	hourBefore = regexp.MustCompile(`(?i)(?:^|[^\p{L}])(?:at|um|gegen|à|vers|a las|alle|le|às|as|v|ve|в|о|об|الساعة|ساعت)\s+$`)

	// lengthAfter is a unit of time.
	lengthAfter = regexp.MustCompile(`(?i)^[\s\-]*(?:(?:de|di)\s+)?(?:sec|seg|sek|min|hour|hora|heure|ore(?:\P{L}|$)|ora(?:\P{L}|$)|stund|hodin|day|tag|jour|giorn|día|dia|dní|dnů|dny|week|month|monat|mois|mes|měsíc|секунд|хвилин|минут|час|годин|дней|дня|день|днів|дні|недел|тижн|месяц|місяц|ثانية|دقيقة|دقائق|ساعة|يوم|شهر|ثانیه|دقیقه|ساعت|روز|ماه|सेकंड|सेकेंड|मिनट|घंट|घण्ट|दिन|महीन|초|분|시간|일|개월|달|주|秒|分|小时|小時|个小时|个月|個月|天|日)`)

	percentAfter = regexp.MustCompile(`(?i)^\s*(?:%|per ?cent|por cien|por cento|pour cent|prozent|procent|процент|відсот|بالمئة|بالمائة|في المئة|في المائة|درصد|प्रतिशत|फ़ीसदी|फीसदी|퍼센트|프로)`)
	centsAfter   = regexp.MustCompile(`(?i)^\s*(?:cent(?:s|ime|imes|avos?|esimi)?(?:\P{L}|$)|céntimos?|cêntimos?|halé|копе|копій|سنت|قرش|هللة|सेंट|पैसे|센트|美分)`)
	spacedDose   = regexp.MustCompile(`(?i)^` + digit + ` ` + digit + `{3}\s*(?:mg|мг|mcg|µg|мкг)`)

	// decadeBefore is before "eighty" when it means the 1980s.
	decadeBefore = regexp.MustCompile(`(?i)(?:^|\P{L})(?:años|années|anni|anos)\s+$`)

	halves = regexp.MustCompile(`half|halb|medi[oa]|demi|mezz[oa]|mei[oa]|\bpul|полов|полтор|пол|пів|نصف|نص|نیم|साढे|डेढ|ढाई|आधा|आधी|半|반`)
)

// rangeWord reports whether text is a word like "to" or "or", or a dash.
func rangeWord(text string) bool {
	words := strings.FieldsFunc(plainLetters(text), func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune("-–—~", r) })
	if len(words) == 0 {
		return strings.TrimSpace(text) != ""
	}
	const all = " to or till bis oder a ou o u e az nebo do hasta ate до или чи або से या الی او تا یا 에서 到 至 或 "
	return len(words) == 1 && strings.Contains(all, " "+words[0]+" ")
}

// readNumbers returns every number that a translation may be read as. It is
// more generous than findAmounts: 1.500 is both 1500 and 1.5.
func readNumbers(text, lang string) map[int64]bool {
	got := map[int64]bool{}
	for _, r := range numerals[lang].runs(text, true) {
		if r.ok {
			got[r.value] = true
		}
	}
	return got
}

// figure matches a number in digits, with separators.
var figure = regexp.MustCompile(digit + `+(?:[.,٫٬'’\x{a0}\x{202f}]` + digit + `+)*`)

// spaced matches a number like 15 000.
var spaced = regexp.MustCompile(`^` + digit + `{1,3}(?: ` + digit + `{3})+`)

// figureAt returns the end of the number in digits at text[i:].
func figureAt(text string, i int, lang string, loose bool) int {
	m := figure.FindStringIndex(text[i:])
	end := i + m[1]
	if s := spaced.FindString(text[i:]); len(s) > m[1] && (loose || strings.Contains("cs fr ru uk", lang)) {
		if r, _ := utf8.DecodeRuneInString(text[i+len(s):]); !unicode.IsDigit(r) {
			end = i + len(s)
		}
	}
	return end
}

// figureValues reads a number in digits. If loose is false, there is at most
// one value, and none if it could be a time, a date or a different number.
func figureValues(s, lang string, loose, unit bool) []int64 {
	var parts []string
	var seps []rune
	part := ""
	for _, r := range s {
		if unicode.IsDigit(r) {
			v, _ := digitsValue(string(r))
			part += strconv.Itoa(v)
			continue
		}
		switch r {
		case '٫':
			r = '.'
		case '٬':
			r = ','
		case '\u00a0', '\u202f', '’':
			r = ' '
		}
		parts, seps, part = append(parts, part), append(seps, r), ""
	}
	parts = append(parts, part)
	last := parts[len(parts)-1]
	number := func(whole, fraction string) (int64, bool) {
		if len(whole) > 12 || len(fraction) > 6 {
			return 0, false
		}
		v, _ := strconv.ParseInt("0"+whole, 10, 64)
		f, _ := strconv.ParseInt((fraction + "000000")[:6], 10, 64)
		return v*one + f, true
	}
	var out []int64
	add := func(whole, fraction string) {
		if v, ok := number(whole, fraction); ok {
			out = append(out, v)
		}
	}
	if len(seps) == 0 {
		// A long one, or one that starts with 0, is a phone number or a code.
		if loose || len(s) == 1 || parts[0][0] != '0' && len(parts[0]) < 9 {
			add(parts[0], "")
		}
		return out
	}
	// groups reports whether these are thousands, or lakhs as in 1,50,000.
	groups := func(parts []string, seps []rune) bool {
		if len(parts) == 1 {
			return true
		}
		if len(parts[0]) > 3 || parts[0][0] == '0' || len(parts[len(parts)-1]) != 3 {
			return false
		}
		size := len(parts[1])
		for i, p := range parts[1:] {
			if seps[i] != seps[0] || i < len(parts)-2 && len(p) != size {
				return false
			}
		}
		return size == 3 || size == 2 && seps[0] == ',' && len(parts[0]) < 3
	}
	thousands := groups(parts, seps)
	decimal := seps[len(seps)-1] != ' ' && groups(parts[:len(parts)-1], seps[:len(seps)-1]) &&
		(len(seps) == 1 || seps[len(seps)-1] != seps[0])
	if !loose && thousands && decimal {
		// 1.500 is 1500 in German and 1.5 in English. Many people mix them up,
		// so only the usual way is sure.
		point := '.'
		if strings.Contains("cs de es fr it pt ru uk", lang) {
			point = ','
		}
		if seps[0] == point {
			return nil
		}
		decimal = false
	}
	if !loose && decimal && len(seps) == 1 && !unit && len(last) == 2 && last < "60" {
		if h, _ := strconv.Atoi(parts[0]); h <= 24 {
			return nil // 8.45 can be a time or a date
		}
	}
	if !loose && decimal && len(seps) == 1 && !unit && seps[0] == '.' && strings.Contains("cs de it pt ru uk", lang) {
		return nil // and so can 14.3
	}
	if thousands {
		add(strings.Join(parts, ""), "")
	}
	if decimal {
		add(strings.Join(parts[:len(parts)-1], ""), last)
	}
	if loose && (len(out) == 0 || decimal || strings.Contains(s, " ")) {
		for _, p := range parts {
			add(p, "")
		}
	}
	return out
}
