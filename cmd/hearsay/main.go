// Hearsay serves the page, and listens, translates and speaks for it.
//
// It speaks plain HTTP, and only to this computer unless -addr says otherwise.
// A phone needs HTTPS, which a proxy in front has to provide.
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

func main() {
	address := flag.String("addr", "127.0.0.1:8790", "address and port to listen on")
	hosts := flag.String("host", "", "names that people open the page with, such as hearsay.example.com, separated by commas; localhost always works")
	requireSignIn := flag.Bool("require-sign-in", false, "don't start unless sign-in is configured; use it wherever strangers could reach the address")
	flag.Parse()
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
	config := server.Config{Interpreter: i, Files: web.Files, Hosts: hosts, Log: log, Hosted: s.Hosted()}
	var guard *signin.Guard
	if account != nil {
		guard = signin.New(account, log)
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
	log.Info("listening", "address", listener.Addr().String())
	switch {
	case account == nil:
		log.Warn("sign-in is off: anyone who can reach this address can use Hearsay")
	case account.Accounts() == 0:
		log.Warn("sign-in is on, but the list of allowed accounts is empty: nobody can use Hearsay")
	default:
		log.Info("sign-in is on", "allowed_accounts", account.Accounts())
	}
	if guard != nil {
		guard.Start(ctx)
	}
	// Otherwise the first turn waits for the speech servers to list their voices.
	go func() { _, _ = i.Languages(ctx) }()

	program := server.HTTPServer(address, handler, log)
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
