package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed amounts.txt
var amounts string

// readAmounts reads amounts.txt. Each line is "from to 15000|what was said",
// under a [name].
func readAmounts(file string) ([]sentence, error) {
	var out []sentence
	name := ""
	for line := range strings.Lines(file) {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		if line[0] == '[' {
			name = strings.Trim(line, "[]")
			continue
		}
		head, said, ok := strings.Cut(line, "|")
		fields := strings.Fields(head)
		if !ok || len(fields) < 2 {
			return nil, fmt.Errorf("amounts.txt: %q", line)
		}
		s := sentence{Name: name, From: fields[0], To: fields[1], Text: said}
		for _, f := range fields[2:] {
			v, err := strconv.Atoi(f)
			if err != nil {
				return nil, fmt.Errorf("amounts.txt: %w", err)
			}
			s.Keep = append(s.Keep, spellings(v, s.To))
		}
		out = append(out, s)
	}
	return out, nil
}

// spellings lists ways to write a number with digits. It shares nothing with
// the translate package, whose reading of numbers is what is being measured. An
// answer in words is flagged, and has to be read by a person.
func spellings(v int, lang string) []string {
	plain := strconv.Itoa(v)
	group := func(digits, sep string, size int) string {
		out := digits[max(0, len(digits)-3):]
		for rest := digits[:len(digits)-len(out)]; rest != ""; {
			cut := max(0, len(rest)-size)
			out = rest[cut:] + sep + out
			rest = rest[:cut]
		}
		return out
	}
	out := []string{plain}
	for _, sep := range []string{",", ".", " ", "\u00a0", "\u202f"} {
		out = append(out, group(plain, sep, 3))
	}
	scaled := func(scale int, word string) {
		if v >= scale {
			f := strconv.FormatFloat(float64(v)/float64(scale), 'f', -1, 64)
			out = append(out, f+word, f+" "+word, strings.Replace(f, ".", ",", 1)+" "+word)
		}
	}
	zero := map[string]rune{"ar": '٠', "fa": '۰', "hi": '०'}[lang]
	switch lang {
	case "hi":
		out = append(out, group(plain, ",", 2))
		scaled(100_000, "लाख")
		scaled(1000, "हज़ार")
	case "ko", "zh":
		ten, one := "만", "천"
		if lang == "zh" {
			ten, one = "万", "千"
		}
		scaled(10_000, ten)
		scaled(1000, one)
		if a, b := v/10_000, v%10_000; a > 0 && b > 0 {
			for _, sep := range []string{"", " "} {
				out = append(out, fmt.Sprint(a, ten, sep, b), fmt.Sprint(a, ten, sep, group(strconv.Itoa(b), ",", 3)))
				if b%1000 == 0 {
					out = append(out, fmt.Sprint(a, ten, sep, b/1000, one))
				}
			}
		}
	default:
		scaled(1_000_000, "")
	}
	if zero != 0 {
		for _, s := range out {
			out = append(out, strings.Map(func(r rune) rune {
				if r >= '0' && r <= '9' {
					return zero + r - '0'
				}
				return r
			}, s))
		}
	}
	return out
}
