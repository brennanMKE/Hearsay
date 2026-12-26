package translate

import (
	"maps"
	"regexp"
	"slices"
	"strings"
)

// clock is how one language says the time.
type clock struct {
	rules []rule // surely a time
	maybe []rule // often a time; only used to read translations
}

// say is one phrase. In it, H is an hour, O an hour in the language's second
// form, such as "ninth" in Russian, and M is minutes. All three can be digits.
// W is O without digits, for phrases like "ten to nine" that would otherwise be
// found in "10 to 9". A space is one or more spaces or a hyphen, and ~ is an
// optional space. If the time is only part of the phrase, < and > mark it: the
// rest must be there but is left alone.
type say struct {
	phrase string
	offset int // minutes added to the hour
	sign   int // +1 or -1: what to do with M
}

// words is what a language's phrases are built from.
type words struct {
	hours, ordinals string // from one, separated by spaces; _ is a space
	mins            numbers
	not             string // what follows an amount or a length of time
	rules, maybe    []say
}

func (w words) clock() clock {
	hours, ordinals := count(w.hours), count(w.ordinals)
	build := func(list []say, not string) (out []rule) {
		for _, s := range list {
			out = append(out, newRule(s, hours, ordinals, w.mins, not))
		}
		return out
	}
	return clock{build(w.rules, w.not), build(w.maybe, "")}
}

func newRule(s say, hours, ordinals, mins numbers, not string) rule {
	r := rule{offset: s.offset, sign: s.sign, hours: hours, mins: mins}
	if strings.ContainsAny(s.phrase, "OW") {
		r.hours = ordinals
	}
	p := s.phrase
	if !strings.Contains(p, "<") {
		p = "<" + p + ">"
	}
	p = strings.NewReplacer(
		"<", "(?P<time>", ">", ")",
		"H", "(?P<hour>"+hours.any()+")",
		"O", "(?P<hour>"+ordinals.any()+")",
		"W", "(?P<hour>"+ordinals.words()+")",
		"M", "(?P<min>"+mins.any()+")",
		"T", "(?P<min>"+digit+"{2})",
		" ", `[\s\-]+`, "~", `[\s\-]*`,
	).Replace(p)
	r.pattern = regexp.MustCompile("(?i)" + p)
	r.pattern.Longest()
	if not != "" {
		r.not = regexp.MustCompile(`(?i)^\s*(?:` + not + `)(?:[^\p{L}\p{M}]|$)`)
	}
	return r
}

// words matches every way to write any of the numbers in words.
func (n numbers) words() string {
	forms := slices.Sorted(maps.Values(n))
	return strings.NewReplacer("_", `[\s\-]+`, "'", "['’ʼ]").Replace(strings.Join(forms, "|"))
}

// any matches words and digits.
func (n numbers) any() string {
	if len(n) == 0 {
		return digit + "{1,2}"
	}
	return digit + "{1,2}|" + n.words()
}

// count numbers a list of words from one.
func count(list string) numbers {
	n := numbers{}
	for i, w := range strings.Fields(list) {
		n[i+1] = w
	}
	return n
}

// minutes builds 1 to 59 from the words for 1 to 19 and for 20, 30, 40 and 50.
// Without all of them, "twenty past eight" would be found in "twenty-two past
// eight".
func minutes(small, tens, join string) numbers {
	n := count(small)
	for i, ten := range strings.Fields(tens) {
		value := (i + 2) * 10
		n[value] = ten
		for one := 1; one <= 9; one++ {
			var forms []string
			for t := range strings.SplitSeq(ten, "|") {
				for o := range strings.SplitSeq(n[one], "|") {
					forms = append(forms, t+join+o)
				}
			}
			n[value+one] = strings.Join(forms, "|")
		}
	}
	return n
}

// chineseMinutes builds 1 to 59, such as 五, 零五, 十五 and 四十五.
func chineseMinutes() numbers {
	ones := []string{"", "一", "二", "三", "四", "五", "六", "七", "八", "九"}
	n := numbers{}
	for i := 1; i < 60; i++ {
		switch ten, one := i/10, ones[i%10]; ten {
		case 0:
			n[i] = one + "|零" + one
		case 1:
			n[i] = "十" + one
		default:
			n[i] = ones[ten] + "十" + one
		}
	}
	n[2] += "|两"
	return n
}

// written is a time in digits, in any language.
var written = newRule(say{"H:T", 0, 1}, nil, nil, nil, "")

// anyMaybe is digits with something else between them, in any language, such
// as 8.45, 8h45, "8 Uhr 45", 8시 45분 and 8点45.
var anyMaybe = []rule{newRule(say{
	`H~(?:[.:٫：]|h|horas?|heures?|e|y|et|и|و|और|uhr|시|点|點|час\pL*|годин\pL*|hodin\pL*|बजकर)~M`, 0, 1}, nil, nil, nil, "")}

// with adds irregular numbers to a list.
func (n numbers) with(more numbers) numbers {
	maps.Copy(n, more)
	return n
}

// ends is a phrase's end: the end of a sentence, or one of these words. It is
// for phrases that are a time in "at ten to seven." but not in "at ten to seven
// people".
func ends(words string) string {
	return `(?:\s*(?:[,;!?]|\.\s|\.?$)|\s+(?:` + words + `)(?:\P{L}|$))`
}
