// Interpret takes recordings to spoken translations, one after the other, and
// reports how long each step took. It prints what was said and its translation,
// and keeps nothing unless -save says where.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/brennanMKE/Hearsay/internal/settings"
	"github.com/brennanMKE/Hearsay/internal/speech"
	"github.com/brennanMKE/Hearsay/internal/turn"
)

func main() {
	from := flag.String("from", "", "language code of the recordings, such as es; without it, it is detected")
	to := flag.String("to", "en", "language code to translate into")
	voice := flag.String("voice", "", "female or male")
	save := flag.String("save", "", "folder to save the spoken translations in; without it, they are thrown away")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: interpret [flags] recording ...")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	path, err := settings.Path()
	var s settings.Settings
	if err == nil {
		s, err = settings.Load(path)
	}
	if err == nil {
		err = run(ctx, os.Stdout, s, turn.Request{From: *from, To: *to, Voice: *voice}, *save, flag.Args())
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run interprets each file. It goes on after a file that fails.
func run(ctx context.Context, w io.Writer, s settings.Settings, r turn.Request, save string, files []string) error {
	i := turn.New(s)
	// A server does this when it starts, so it is not part of a turn.
	start := time.Now()
	if _, err := i.Languages(ctx); err != nil {
		fmt.Fprintf(w, "The voices could not be listed: %v\n", err)
	} else {
		fmt.Fprintf(w, "Listing the voices took %.2f s. That is not counted below.\n", time.Since(start).Seconds())
	}
	rows := []string{
		"| Recording | Length | Listen | Translate | Speak, all | First sound | Total |",
		"|---|---|---|---|---|---|---|",
	}
	var failed []error
	for _, file := range files {
		fmt.Fprintf(w, "\n%s\n", filepath.Base(file))
		length, out, err := one(ctx, w, i, r, save, file)
		if err != nil {
			fmt.Fprintf(w, "  Failed: %v\n", err)
			failed = append(failed, fmt.Errorf("%s: %w", filepath.Base(file), err))
		}
		t := out.Times
		rows = append(rows, fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %s |", filepath.Base(file),
			seconds(length), seconds(t.Listen), seconds(t.Translate), seconds(t.Speak), seconds(t.FirstSound), seconds(t.Total)))
		if ctx.Err() != nil {
			break
		}
	}
	fmt.Fprintf(w, "\n%s\n\nFirst sound and total count from sending the recording. Playing the sound is not included.\n", strings.Join(rows, "\n"))
	return errors.Join(failed...)
}

func one(ctx context.Context, w io.Writer, i *turn.Interpreter, r turn.Request, save, file string) (length time.Duration, out turn.Result, err error) {
	f, err := os.Open(file)
	if err != nil {
		return 0, out, err
	}
	defer f.Close()
	// One byte too many is enough for it to be refused.
	if r.Recording, err = io.ReadAll(io.LimitReader(f, speech.MaxRecording+1)); err != nil {
		return 0, out, err
	}
	length = wavLength(r.Recording)
	var sounds []turn.Sound
	out, err = i.Run(ctx, r, turn.Progress{
		Heard: func(out turn.Result) { fmt.Fprintf(w, "  Heard (%s): %s\n", out.From, out.Text) },
		Translated: func(out turn.Result) {
			fmt.Fprintf(w, "  Translation (%s): %s\n", r.To, out.Translation)
			if len(out.MissingTimes) > 0 {
				fmt.Fprintf(w, "  Warning: this time may be wrong or missing: %s\n", strings.Join(out.MissingTimes, ", "))
			}
			if len(out.MissingAmounts) > 0 {
				fmt.Fprintf(w, "  Warning: this amount may be wrong or missing: %s\n", strings.Join(out.MissingAmounts, ", "))
			}
		},
		Sound: func(s turn.Sound) { sounds = append(sounds, s) },
	})
	switch out.Outcome {
	case turn.NothingHeard:
		fmt.Fprintln(w, "  Nothing was heard.")
	case turn.OtherLanguage:
		fmt.Fprintf(w, "  Hearsay does not translate the language %q.\n", out.From)
	case turn.SameLanguage:
		fmt.Fprintln(w, "  This is already the language to translate into.")
	}
	if out.NoVoice {
		fmt.Fprintf(w, "  There is no voice for %s, so there is only text.\n", r.To)
	}
	if save != "" {
		// After the turn, so that the disk is not part of its times.
		err = errors.Join(err, saveAll(w, save, file, sounds))
	}
	return length, out, err
}

// saveAll writes each sound to a new file. It never replaces one.
func saveAll(w io.Writer, dir, file string, sounds []turn.Sound) error {
	name := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	for n, s := range sounds {
		ending := ".mp3"
		if s.Type == "audio/wav" {
			ending = ".wav"
		}
		path := filepath.Join(dir, fmt.Sprintf("%s-spoken-%d%s", name, n+1, ending))
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		_, err = f.Write(s.Data)
		if err := errors.Join(err, f.Close()); err != nil {
			return err
		}
		fmt.Fprintf(w, "  Saved %s\n", path)
	}
	return nil
}

func seconds(d time.Duration) string {
	if d == 0 {
		return "–"
	}
	return fmt.Sprintf("%.2f s", d.Seconds())
}
