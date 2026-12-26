package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/brennanMKE/Hearsay/internal/runner"
	"github.com/brennanMKE/Hearsay/internal/settings"
	"github.com/brennanMKE/Hearsay/internal/turn"
)

// modelTime is how long a runner's model may take. It is longer than on the
// server, because a local model may have to be loaded first.
const modelTime = 25 * time.Second

const runnerUsage = `hearsay runner key                make this computer's key, and print what the server needs
hearsay runner run -server URL    translate for a server, with the translators in this computer's settings
hearsay runner install -server URL  keep that running while you are logged in (macOS)
hearsay runner status             say whether it runs
hearsay runner uninstall          stop it for good
`

func runnerCommand(args []string, out io.Writer) error {
	what := ""
	if len(args) > 0 {
		what, args = args[0], args[1:]
	}
	flags := flag.NewFlagSet("runner "+what, flag.ContinueOnError)
	address := flags.String("server", "", "the server's address, such as https://hearsay.example.com")
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		return nil
	} else if err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return errors.New("too many words\n" + runnerUsage)
	}
	switch what {
	case "key":
		return printKey(out)
	case "status", "uninstall":
		return service(what, out)
	case "run", "install":
	case "", "-h", "-help", "--help", "help":
		fmt.Fprint(out, runnerUsage)
		return nil
	default:
		return errors.New("unknown command\n" + runnerUsage)
	}
	server, err := runner.CheckServer(*address)
	if err != nil {
		return err
	}
	c, err := newRunner(server, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if err != nil {
		return err
	}
	if what == "install" {
		return install(server, out)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	c.Log.Info("translating for a server", "version", version, "server", server)
	c.Run(ctx)
	return nil
}

func newRunner(server string, log *slog.Logger) (*runner.Client, error) {
	key, err := runnerKey(false)
	if err != nil {
		return nil, err
	}
	path, err := settings.Path()
	if err != nil {
		return nil, err
	}
	s, err := settings.Load(path)
	if err != nil {
		return nil, err
	}
	models, hub := turn.Models(s.Translator, modelTime)
	if hub != nil {
		return nil, errors.New("this computer's settings name a runner as a translator: a runner needs models")
	}
	return &runner.Client{Server: server, Key: key, Hosted: s.Hosted(), Translator: models, Log: log}, nil
}

// printKey shows only the hash, which is no secret: it can be sent to whoever
// runs the server.
func printKey(out io.Writer) error {
	key, err := runnerKey(true)
	if err != nil {
		return err
	}
	hash := sha256.Sum256([]byte(key))
	fmt.Fprintf(out, "Add this to the translators in the server's settings. It is not secret:\n\n  {\"kind\": \"runner\", \"key_sha256\": \"%s\"}\n", hex.EncodeToString(hash[:]))
	return nil
}

func keyPath() (string, error) {
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".config", "hearsay", "runner.key"), err
}

// runnerKey reads the key, and makes one first if it may and there is none.
func runnerKey(create bool) (string, error) {
	path, err := keyPath()
	if err != nil {
		return "", err
	}
	if create {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return "", err
		}
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			_, err = file.WriteString(rand.Text() + rand.Text() + "\n")
			err = errors.Join(err, file.Close())
		}
		if err != nil && !errors.Is(err, fs.ErrExist) {
			return "", err
		}
	}
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", errors.New("there is no key yet: run hearsay runner key")
	} else if err != nil {
		return "", err
	}
	if info.Mode().Perm()&0o077 != 0 {
		return "", fmt.Errorf("other people can read %s: run chmod 600 on it", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	key := strings.TrimSpace(string(data))
	if len(key) < 32 {
		return "", fmt.Errorf("%s holds no good key: delete it, and run hearsay runner key", path)
	}
	return key, nil
}
