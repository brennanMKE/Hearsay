package translate

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Chinese and Korean write numbers in characters, and count in ten thousands.
var characterValues = map[string]map[rune]int64{
	"zh": {'零': 0, '〇': 0, '一': 1, '二': 2, '两': 2, '兩': 2, '三': 3, '四': 4, '五': 5, '六': 6, '七': 7, '八': 8, '九': 9,
		'十': 10, '百': 100, '千': 1000, '万': 1e4, '萬': 1e4, '亿': 1e8, '億': 1e8},
	"ko": {'일': 1, '이': 2, '삼': 3, '사': 4, '오': 5, '육': 6, '륙': 6, '칠': 7, '팔': 8, '구': 9,
		'십': 10, '백': 100, '천': 1000, '만': 1e4, '억': 1e8},
}

var (
	// koreanUnit follows a real amount. Without one, 이만 is "that's all", 천만에
	// is "you're welcome", and 만 is "only".
	koreanUnit = regexp.MustCompile(`^\s?(?:원|달러|유로|엔|위안|루피|루블|페소|파운드|바트|동|불|명|분|개|킬로|그램|밀리|미터|리터|센티|톤|평|도|퍼센트|프로|kg|mg|ml|g|km|cm|m|년|세|살|인분|장|권|마리|잔|병|대|통|부|건|층|호|쪽|페이지|시간|초|일|주|개월|칼로리|보|걸음|제곱)`)
	// fullBus is 만원, "full", and not 10,000 won.
	fullBus    = regexp.MustCompile(`^원\s?(?:버스|지하철|열차|전철|이라|이에|이었|이야|이고|사례)`)
	koreanAge  = regexp.MustCompile(`^\s?(?:세|살)`)
	chinaUnit  = regexp.MustCompile(`^(?:块|塊|元|圆|美元|美金|欧元|韩元|韓元|日元|人民币|公斤|公里|克|毫|米|度|人|个|名|天|年|岁|页|平)`)
	aboutAfter = "几幾数數多余餘来來半点點"
	// kilo is 千克: "两千克" is two kilos, not 2000.
	kilo = "克米瓦卡帕伏赫"
)

func characterRuns(text, lang string, loose bool) []run {
	values := characterValues[lang]
	var out []run
	previous := ' '
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		_, known := values[r]
		if !known && !isDigit(r) || lang == "ko" && !isDigit(r) && unicode.IsLetter(previous) {
			if lang == "ko" && !unicode.IsLetter(previous) {
				if n, v := nativeKorean(text[i:]); n > 0 {
					out = append(out, run{start: i, end: i + n, value: v * one, ok: loose})
					i += n
					previous = 'x'
					continue
				}
			}
			previous = r
			i += size
			continue
		}
		var tokens []numberToken
		end := i
		for j := i; j < len(text); {
			r, size := utf8.DecodeRuneInString(text[j:])
			v, ok := values[r]
			switch {
			case isDigit(r):
				e := figureAt(text, j, lang, loose)
				before, after := around(text, j, e)
				unit := loose || koreanUnit.MatchString(after) || chinaUnit.MatchString(after) || symbolAfter.MatchString(after) ||
					currencyBefore.MatchString(before) || unitAfter.MatchString(after) || strings.HasPrefix(after, "만") || strings.HasPrefix(after, "万")
				tokens = append(tokens, numberToken{numeral{kind: figures}, j, e, figureValues(text[j:e], lang, loose, unit)})
				j, end = e, e
				continue
			case ok:
				k := small
				if v >= 10 {
					k = scale
				}
				tokens = append(tokens, numberToken{numeral{k, v * one}, j, j + size, []int64{v * one}})
				j += size
				end = j
				continue
			case r == ' ' && len(tokens) > 0 && tokens[len(tokens)-1].kind == scale && lang == "ko":
				// "만 오천 원" is one number.
				j += size
				continue
			}
			break
		}
		if text[i:end] == "" {
			end = i + size
		}
		out = append(out, readCharacters(tokens, lang, loose)...)
		previous, _ = utf8.DecodeLastRuneInString(text[:end])
		i = end
	}
	return out
}

func readCharacters(tokens []numberToken, lang string, loose bool) []run {
	r := run{start: tokens[0].start, end: tokens[len(tokens)-1].end, plain: len(tokens) == 1 && tokens[0].kind == figures}
	for _, t := range tokens {
		r.scaled = r.scaled || t.kind == scale && t.value >= 100*one
	}
	r.bare = len(tokens) == 1 && tokens[0].kind == scale
	figure := -1
	for i, t := range tokens {
		if t.kind == figures && figure < 0 {
			figure = i
		}
	}
	readings := []int64{0}
	if figure >= 0 {
		readings = tokens[figure].values
	}
	var out []run
	for _, v := range readings {
		if v, ok := sumCharacters(tokens, figure, v, lang); ok {
			r.value, r.ok = v, true
			out = append(out, r)
		}
	}
	if out == nil {
		return []run{r}
	}
	return out
}

// sumCharacters reads tokens as one number. The digits at tokens[figure] mean
// value.
func sumCharacters(tokens []numberToken, figure int, value int64, lang string) (int64, bool) {
	const none = int64(1) << 62
	var total, section, digit int64
	have, zero := false, false
	lastSmall, lastBig := none, none
	for i, t := range tokens {
		v := t.value
		if t.kind == figures {
			if v = value; i != figure {
				if len(t.values) != 1 {
					return 0, false
				}
				v = t.values[0]
			}
		}
		switch {
		case t.kind != scale:
			if have || zero && v == 0 {
				return 0, false
			}
			if v == 0 && t.kind == small {
				zero = true
				continue
			}
			digit, have = v, true
		case v < 1e4*one:
			if v >= lastSmall || have && digit >= 1e4*one {
				return 0, false
			}
			if !have {
				if lang == "zh" && v != 10*one {
					return 0, false // 千万 is "be sure to"
				}
				digit = one
			}
			section += digit * (v / one)
			digit, have, zero, lastSmall = 0, false, false, v
		default:
			section += digit
			if section == 0 {
				if i > 0 || lang == "zh" {
					return 0, false // 万一 is "in case"
				}
				section = one
			}
			if v >= lastBig || float64(section)*float64(v/one) > 1e18 {
				return 0, false
			}
			total += section * (v / one)
			section, digit, have, zero, lastSmall, lastBig = 0, 0, false, false, none, v
		}
	}
	if n := len(tokens); have && n > 1 && lang == "zh" && !zero && digit < 10*one && tokens[n-2].kind == scale && tokens[n-2].value >= 100*one {
		digit *= tokens[n-2].value / (10 * one) // 两万五 is 25,000
	}
	section += digit
	if section >= lastBig || section+total == 0 {
		return 0, false
	}
	return total + section, true
}

// characterUnsure is unsure for Chinese and Korean.
func characterUnsure(r run, before, after, lang string) bool {
	previous, _ := utf8.DecodeLastRuneInString(before)
	next, _ := utf8.DecodeRuneInString(after)
	if r.plain {
		return strings.ContainsRune("第点點", previous) || strings.ContainsRune("几幾数數多余餘点點여몇", next)
	}
	if lang == "zh" {
		return r.bare || strings.ContainsRune("第几幾数數好点點之", previous) || strings.ContainsRune(aboutAfter+"分", next) && !strings.HasPrefix(after, "分钟") ||
			strings.ContainsRune(kilo, next) && r.value%(1000*one) == 0 || r.value == 250*one && !chinaUnit.MatchString(after)
	}
	words := strings.Fields(before)
	if len(words) > 0 && strings.HasSuffix(before, " ") {
		// "이 만 원" is "this 10,000 won" or 20,000 won.
		w := words[len(words)-1]
		if _, ok := characterValues["ko"][[]rune(w)[0]]; ok && len([]rune(w)) == 1 || strings.Contains(" 몇 수 제 약간 점 ", " "+w+" ") {
			return true
		}
	}
	return !koreanUnit.MatchString(after) || r.bare && fullBus.MatchString(after) || r.scaled && koreanAge.MatchString(after)
}

var koreanTens = []string{"", "열", "스물", "서른", "마흔", "쉰", "예순", "일흔", "여든", "아흔"}
var koreanOnes = []string{"", "하나|한", "둘|두", "셋|세", "넷|네", "다섯", "여섯", "일곱", "여덟", "아홉"}

// nativeKorean reads the other Korean numbers, from 11 to 99, which are used
// for ages and for counting. It returns how long the number is, or 0.
func nativeKorean(text string) (length int, value int64) {
	if strings.HasPrefix(text, "스무") {
		return len("스무"), 20
	}
	for ten := 1; ten < 10; ten++ {
		rest, ok := strings.CutPrefix(text, koreanTens[ten])
		if !ok {
			continue
		}
		rest = strings.TrimPrefix(rest, " ")
		for i := 1; i < 10; i++ {
			for form := range strings.SplitSeq(koreanOnes[i], "|") {
				if after, ok := strings.CutPrefix(rest, form); ok {
					return len(text) - len(after), int64(ten*10 + i)
				}
			}
		}
		return len(koreanTens[ten]), int64(ten * 10)
	}
	return 0, 0
}
