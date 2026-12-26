// Hearsay serves the page, and listens, translates and speaks for it.
//
// It speaks plain HTTP, and only to this computer unless -addr says otherwise.
// A phone needs HTTPS, which a proxy in front has to provide.
//
// "hearsay setup-link" prints a link for the first account instead, and "hearsay
// runner" translates for a server from another computer.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/brennanMKE/Hearsay/internal/server"
	"github.com/brennanMKE/Hearsay/internal/settings"
	"github.com/brennanMKE/Hearsay/internal/signin"
	"github.com/brennanMKE/Hearsay/internal/turn"
	"github.com/brennanMKE/Hearsay/web"
)

// version is set by scripts/build-release.sh.
var version = "development"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "setup-link" {
		if err := setupLink(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "runner" {
		if err := runnerCommand(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(), "hearsay [flags]            run the server\nhearsay setup-link [flags]  make a link for the first account\nhearsay runner -h          translate for a server from this computer\n\nFlags of the server:\n")
		flag.PrintDefaults()
	}
	address := flag.String("addr", "127.0.0.1:8790", "address and port to listen on")
	hosts := flag.String("host", "", "names that people open the page with, such as hearsay.example.com, separated by commas; localhost always works")
	requireSignIn := flag.Bool("require-sign-in", false, "don't start unless sign-in is configured; use it wherever strangers could reach the address")
	showVersion := flag.Bool("version", false, "print the version and stop")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	if flag.NArg() > 0 {
		flag.Usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *address, names(*hosts), *requireSignIn, slog.New(slog.NewTextHandler(os.Stderr, nil))); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func names(list string) []string {
	return strings.FieldsFunc(list, func(r rune) bool { return r == ',' || r == ' ' })
}

// run serves until ctx ends.
func run(ctx context.Context, address string, hosts []string, requireSignIn bool, log *slog.Logger) error {
	account, err := signin.FromEnv(requireSignIn)
	if err != nil {
		return err
	}
	path, err := settings.Path()
	if err != nil {
		return err
	}
	s, err := settings.Load(path)
	if err != nil {
		return err
	}
	i := turn.New(s)
	config := server.Config{Interpreter: i, Files: web.Files, Hosts: hosts, Log: log, Hosted: s.Hosted(), Runner: i.Runner()}
	var guard *signin.Guard
	if account != nil {
		if guard, err = signin.New(account, log); err != nil {
			return err
		}
		defer guard.Close()
		config.SignIn = guard
		config.Hosts = append(config.Hosts, account.Host())
	}
	handler, err := server.New(config)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	log.Info("listening", "version", version, "address", listener.Addr().String())
	switch {
	case account == nil:
		log.Warn("sign-in is off: anyone who can reach this address can use Hearsay")
	case !guard.HasAccounts():
		log.Warn("sign-in is on, but there is no account yet: run hearsay setup-link")
	default:
		log.Info("sign-in is on")
	}
	if account != nil && !account.KeepsSignIns() {
		log.Warn("DATABASE_URL is not set: each restart signs everybody out")
	}
	if account != nil && account.OldList {
		log.Warn("HEARSAY_ALLOWED_ACCOUNTS no longer lets anybody in: remove it, and use hearsay setup-link and invites")
	}
	if guard != nil {
		guard.Start(ctx)
	}
	// Otherwise the first turn waits for the speech servers to list their voices.
	go func() { _, _ = i.Languages(ctx) }()

	program := server.HTTPServer(address, handler, log)
	if hub := i.Runner(); hub != nil {
		program.RegisterOnShutdown(hub.Close)
	}
	ended := make(chan error, 1)
	go func() { ended <- program.Serve(listener) }()
	select {
	case err := <-ended:
		return err
	case <-ctx.Done():
	}
	// Let a sentence that is nearly done finish.
	last, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := program.Shutdown(last); errors.Is(err, context.DeadlineExceeded) {
		return program.Close()
	}
	if err := <-ended; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
