// Measure runs a fixed list of made-up sentences through a translation model
// and reports how long each took and what came back.
package main

import (
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/brennanMKE/Hearsay/internal/translate"
)

//go:embed sentences.json
var sentences []byte

type sentence struct {
	Name, From, To, Text string
	Earlier              []translate.Turn
	// Keep lists what must survive; any one spelling in each group will do.
	Keep [][]string
	// Avoid lists words that would offend or are too familiar here, or too
	// stiff when someone talks to a child or a friend.
	Avoid []string
}

// heldBack marks sentences that nothing may be tuned on. They are counted
// apart, to show how the rest of the results hold up on new sentences.
const heldBack = "held back"

func missing(text string, keep [][]string) []string {
	var out []string
	text = strings.ToLower(text)
	for _, group := range keep {
		if !slices.ContainsFunc(group, func(s string) bool { return contains(text, strings.ToLower(s)) }) {
			out = append(out, group[0])
		}
	}
	return out
}

// contains is strings.Contains, but does not find 2:30 in 12:30, or 15 in 150.
func contains(text, s string) bool {
	for {
		i := strings.Index(text, s)
		if i < 0 {
			return false
		}
		before, _ := utf8.DecodeLastRuneInString(text[:i])
		first, _ := utf8.DecodeRuneInString(s)
		last, _ := utf8.DecodeLastRuneInString(s)
		after, _ := utf8.DecodeRuneInString(text[i+len(s):])
		if !(unicode.IsDigit(before) && unicode.IsDigit(first)) && !(unicode.IsDigit(last) && unicode.IsDigit(after)) {
			return true
		}
		text = text[i+utf8.RuneLen(first):]
	}
}

// offending returns the words from avoid that are in text.
func offending(text, to string, avoid []string) []string {
	var out []string
	for _, w := range avoid {
		if hasWord(text, w, to) {
			out = append(out, w)
		}
	}
	return out
}

// hasWord finds whole words, so German "du" is not found in "durch". Korean
// and Chinese attach other words directly, so there any match counts.
func hasWord(text, word, lang string) bool {
	if lang == "ko" || lang == "zh" {
		return strings.Contains(text, word)
	}
	// A capital matters: German "Sie" is a polite "you", but "sie" is "she".
	if word == strings.ToLower(word) {
		text = strings.ToLower(text)
	}
	inWord := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsMark(r) }
	for i := 0; ; {
		j := strings.Index(text[i:], word)
		if j < 0 {
			return false
		}
		start, end := i+j, i+j+len(word)
		before, _ := utf8.DecodeLastRuneInString(text[:start])
		after, _ := utf8.DecodeRuneInString(text[end:])
		if !inWord(before) && !inWord(after) {
			return true
		}
		i = end
	}
}

const localServer = "http://127.0.0.1:1234/v1"

func main() {
	url := flag.String("url", localServer, "OpenAI-compatible server")
	model := flag.String("model", "", "model to measure")
	extra := flag.String("extra", "", `more request fields as JSON, such as '{"reasoning_effort":"none"}'`)
	skip := flag.Bool("skip-thinking", false, "send a ChatML prompt with the thinking already closed")
	claude := flag.Bool("anthropic", false, "use Anthropic's API, with the key in HEARSAY_MODEL_TOKEN")
	plain := flag.Bool("plain", false, "send clock times and amounts as they were said, but still check them")
	pause := flag.Duration("pause", 0, "wait between requests, as people do between turns")
	runs := flag.Int("runs", 3, "times to run the whole list")
	only := flag.String("only", "", "measure only the sentences with this in their name")
	flag.Parse()
	if err := run(*url, *model, *extra, *only, *skip, *claude, *plain, *pause, *runs); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(url, model, extra, only string, skip, claude, plain bool, pause time.Duration, runs int) error {
	if model == "" || runs < 1 {
		return fmt.Errorf("give a -model, and at least 1 for -runs")
	}
	// The token comes from the environment so it stays out of the shell history.
	s := &translate.Server{URL: url, Model: model, Token: os.Getenv("HEARSAY_MODEL_TOKEN"), SkipThinking: skip}
	if extra != "" {
		if err := json.Unmarshal([]byte(extra), &s.Extra); err != nil {
			return fmt.Errorf("-extra: %w", err)
		}
	}
	var translator translate.Translator = s
	if claude {
		var err error
		if translator, err = anthropic(s); err != nil {
			return err
		}
	}
	if !plain {
		translator = translate.KeepTimes{Translator: translate.KeepAmounts{Translator: translator}}
	}
	var list []sentence
	if err := json.Unmarshal(sentences, &list); err != nil {
		return err
	}
	more, err := readAmounts(amounts)
	if err != nil {
		return err
	}
	list = append(list, more...)
	if only != "" {
		list = slices.DeleteFunc(list, func(c sentence) bool { return !strings.Contains(c.Name, only) })
	}
	if len(list) == 0 {
		return fmt.Errorf("no sentence has %q in its name", only)
	}
	ask := func(c sentence) (translate.Result, time.Duration, error) {
		time.Sleep(pause)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		start := time.Now()
		out, err := translator.Translate(ctx, translate.Request{Text: c.Text, From: c.From, To: c.To, Earlier: c.Earlier})
		took := time.Since(start)
		if plain && err == nil {
			out.MissingTimes = translate.MissingTimes(c.Text, c.From, out.Text, c.To)
			out.MissingAmounts = translate.MissingAmounts(translate.WriteTimes(c.Text, c.From), c.From, out.Text, c.To)
		}
		return out, took, err
	}

	_, took, err := ask(list[0])
	if err != nil {
		return fmt.Errorf("first request: %w", err)
	}
	fmt.Printf("# %s\n\nFirst request, not counted below: %.2f s\n\n", model, took.Seconds())
	fmt.Println("| Sentence | Median s | Said | Translation | Check |\n|---|---|---|---|---|")

	var all []time.Duration
	flagged := 0
	var groups []string // names of held-back sentences, in order
	held, heldFlagged := map[string]int{}, map[string]int{}
	for _, c := range list {
		var times []time.Duration
		var texts, notes []string
		for range runs {
			out, took, err := ask(c)
			if err != nil {
				// Stop at once: retrying can make a sign-in or a limit worse.
				return fmt.Errorf("%s %s→%s: %w", c.Name, c.From, c.To, err)
			}
			times = append(times, took)
			texts = append(texts, out.Text)
			for _, m := range missing(out.Text, c.Keep) {
				notes = append(notes, "missing "+m)
			}
			for _, w := range offending(out.Text, c.To, c.Avoid) {
				notes = append(notes, "avoid "+w)
			}
			for _, m := range out.MissingTimes {
				notes = append(notes, "time "+m+" not found")
			}
			for _, m := range out.MissingAmounts {
				notes = append(notes, "amount "+m+" not found")
			}
			if !translate.RightScript(out.Text, c.To) {
				notes = append(notes, "wrong alphabet")
			}
			if out.Reasoned {
				notes = append(notes, "reasoned")
			}
		}
		all = append(all, times...)
		slices.Sort(texts)
		slices.Sort(notes)
		texts, notes = slices.Compact(texts), slices.Compact(notes)
		if strings.Contains(c.Name, heldBack) {
			if held[c.Name] == 0 {
				groups = append(groups, c.Name)
			}
			held[c.Name]++
			if len(notes) > 0 {
				heldFlagged[c.Name]++
			}
		}
		if len(notes) > 0 {
			flagged++
		}
		fmt.Printf("| %s %s→%s | %.2f | %s | %s | %s |\n", c.Name, c.From, c.To,
			at(times, 0.5).Seconds(), c.Text, strings.Join(texts, " **or** "), strings.Join(notes, ", "))
	}
	fmt.Printf("\n%d requests answered: median %.2f s, 90%% within %.2f s, slowest %.2f s. %d of %d sentences flagged.\n",
		len(all), at(all, 0.5).Seconds(), at(all, 0.9).Seconds(), at(all, 1).Seconds(), flagged, len(list))
	for _, g := range groups {
		fmt.Printf("Of those, %d of %d sentences named %q were flagged.\n", heldFlagged[g], held[g], g)
	}
	fmt.Println("The checks only catch missing words and words known to be wrong. A person who speaks the language has to judge the rest.")
	return nil
}

// at gives the time that the fraction f of times are within, or 0 for none.
func at(times []time.Duration, f float64) time.Duration {
	if len(times) == 0 {
		return 0
	}
	t := slices.Clone(times)
	slices.SortFunc(t, cmp.Compare[time.Duration])
	i := int(f*float64(len(t))+0.999999) - 1
	return t[min(max(i, 0), len(t)-1)]
}
