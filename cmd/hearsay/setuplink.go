package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/brennanMKE/Hearsay/internal/accounts"
	"github.com/brennanMKE/Hearsay/internal/signin"
)

// serverEnv is where the server's variables are if nobody says otherwise.
const serverEnv = "/etc/hearsay/hearsay.env"

// setupLink prints a link that works once, for the first account or, with
// -recover, for an owner who lost theirs. Being able to change the accounts file
// is what allows it.
func setupLink(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("setup-link", flag.ContinueOnError)
	again := flags.Bool("recover", false, "make a link for another owner, although there are accounts: a way back in for an owner who lost access")
	envFile := flags.String("env", "", "the file with the server's environment variables (default: the environment, then "+serverEnv+")")
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		return nil
	} else if err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return errors.New("setup-link takes only flags: see hearsay setup-link -h")
	}
	variable, err := serverVariables(*envFile)
	if err != nil {
		return err
	}
	place, err := signin.Place(variable)
	if err != nil {
		return fmt.Errorf("%w\nThey must be the same as the server's: name its file with -env", err)
	}
	if os.Geteuid() == 0 {
		// The server runs as another user and must be able to use the files.
		uid, gid, err := owner(filepath.Dir(place.Accounts))
		if err != nil {
			return err
		}
		if uid != 0 {
			return runAs(uid, gid, place, *again, out)
		}
	}
	file, err := accounts.Open(place.Accounts)
	switch {
	case errors.Is(err, fs.ErrPermission):
		return fmt.Errorf("%w\nRun this with sudo, or as the user that runs Hearsay", err)
	case errors.Is(err, fs.ErrNotExist):
		return noFolder(filepath.Dir(place.Accounts))
	case err != nil:
		return err
	}
	code, err := file.SetupLink(*again)
	if errors.Is(err, accounts.ErrHasAccounts) {
		return errors.New("Hearsay has an account already. An owner can invite people at " + place.BaseURL + signin.AccountsPath +
			"\nIf no owner can get in any more: hearsay setup-link -recover")
	} else if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Open this link within an hour, and sign in. That account becomes the owner:\n\n  %s\n\n"+
		"It works once. Anyone with the link can use it, so keep it to yourself.\nIt replaces any setup link from before.\n", place.SetupAddress(code))
	return err
}

func noFolder(folder string) error {
	return fmt.Errorf("the folder %s does not exist: start Hearsay's service once, or make the folder for the user that runs it", folder)
}

// serverVariables looks variables up in a file, or in the environment if that
// has all that are needed.
func serverVariables(file string) (func(string) string, error) {
	if file == "" {
		complete := true
		for _, name := range signin.PlaceVariables {
			complete = complete && os.Getenv(name) != ""
		}
		if complete {
			return os.Getenv, nil
		}
		file = serverEnv
	}
	content, err := os.ReadFile(file)
	switch {
	case errors.Is(err, fs.ErrPermission):
		return nil, fmt.Errorf("can't read %s: run this with sudo", file)
	case errors.Is(err, fs.ErrNotExist):
		return nil, fmt.Errorf("%s does not exist: name the file with the server's variables with -env, or set %s", file, strings.Join(signin.PlaceVariables, " and "))
	case err != nil:
		return nil, err
	}
	values := parseEnv(string(content))
	return func(name string) string { return values[name] }, nil
}

// parseEnv reads NAME=value lines as systemd and a shell both do for simple
// values: comments, empty lines and one pair of quotes.
func parseEnv(content string) map[string]string {
	values := map[string]string{}
	for line := range strings.Lines(content) {
		name, value, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(line), "export "), "=")
		if name = strings.TrimSpace(name); !ok || name == "" || strings.HasPrefix(name, "#") || strings.HasPrefix(name, ";") {
			continue
		}
		value = strings.TrimSpace(value)
		if n := len(value); n >= 2 && (value[0] == '"' || value[0] == '\'') && value[n-1] == value[0] {
			value = value[1 : n-1]
		}
		values[name] = value
	}
	return values
}

// owner returns the user and group that a folder belongs to.
func owner(folder string) (uid, gid uint32, err error) {
	info, err := os.Stat(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, 0, noFolder(folder)
	} else if err != nil {
		return 0, 0, err
	}
	s, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, errors.New("can't find out who owns " + folder)
	}
	return s.Uid, s.Gid, nil
}

// runAs runs this command again as the user that owns the accounts. So root
// never writes in a folder that somebody else controls, and leaves no file there
// that the server can't use. The rest of the environment, such as other secrets,
// is not passed on.
func runAs(uid, gid uint32, place *signin.Config, again bool, out io.Writer) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	c := exec.Command(program, "setup-link", fmt.Sprintf("-recover=%t", again))
	c.Env = place.Environment()
	c.Dir, c.Stdout, c.Stderr = "/", out, os.Stderr
	c.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uid, Gid: gid}}
	err = c.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.Exited() {
		os.Exit(exit.ExitCode()) // it has said why
	}
	if err != nil {
		return fmt.Errorf("running %s as the user that owns %s: %w", program, filepath.Dir(place.Accounts), err)
	}
	return nil
}
