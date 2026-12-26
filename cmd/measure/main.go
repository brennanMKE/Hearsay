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

	"github.com/brennanMKE/Hearsay/internal/translate"
)

//go:embed sentences.json
var sentences []byte

type sentence struct {
	Name, From, To, Text string
	Earlier              []translate.Turn
	// Keep lists what must survive; any one spelling in each group will do.
	Keep [][]string
}

func missing(text string, keep [][]string) []string {
	var out []string
	text = strings.ToLower(text)
	for _, group := range keep {
		if !slices.ContainsFunc(group, func(s string) bool { return strings.Contains(text, strings.ToLower(s)) }) {
			out = append(out, group[0])
		}
	}
	return out
}

const localServer = "http://127.0.0.1:1234/v1"

func main() {
	url := flag.String("url", localServer, "OpenAI-compatible server")
	model := flag.String("model", "", "model to measure")
	extra := flag.String("extra", "", `more request fields as JSON, such as '{"reasoning_effort":"none"}'`)
	skip := flag.Bool("skip-thinking", false, "send a ChatML prompt with the thinking already closed")
	claude := flag.Bool("anthropic", false, "use Anthropic's API, with the key in HEARSAY_MODEL_TOKEN")
	pause := flag.Duration("pause", 0, "wait between requests, as people do between turns")
	runs := flag.Int("runs", 3, "times to run the whole list")
	flag.Parse()
	if err := run(*url, *model, *extra, *skip, *claude, *pause, *runs); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(url, model, extra string, skip, claude bool, pause time.Duration, runs int) error {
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
	var list []sentence
	if err := json.Unmarshal(sentences, &list); err != nil {
		return err
	}
	ask := func(c sentence) (translate.Result, time.Duration, error) {
		time.Sleep(pause)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		start := time.Now()
		out, err := translator.Translate(ctx, translate.Request{Text: c.Text, From: c.From, To: c.To, Earlier: c.Earlier})
		return out, time.Since(start), err
	}

	_, took, err := ask(list[0])
	if err != nil {
		return fmt.Errorf("first request: %w", err)
	}
	fmt.Printf("# %s\n\nFirst request, not counted below: %.2f s\n\n", model, took.Seconds())
	fmt.Println("| Sentence | Median s | Said | Translation | Check |\n|---|---|---|---|---|")

	var all []time.Duration
	flagged := 0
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
		if len(notes) > 0 {
			flagged++
		}
		fmt.Printf("| %s %s→%s | %.2f | %s | %s | %s |\n", c.Name, c.From, c.To,
			at(times, 0.5).Seconds(), c.Text, strings.Join(texts, " **or** "), strings.Join(notes, ", "))
	}
	fmt.Printf("\n%d requests answered: median %.2f s, 90%% within %.2f s, slowest %.2f s. %d of %d sentences flagged.\n",
		len(all), at(all, 0.5).Seconds(), at(all, 0.9).Seconds(), at(all, 1).Seconds(), flagged, len(list))
	fmt.Println("The checks only catch missing words. A person who speaks the language has to judge the rest.")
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
