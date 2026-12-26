package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// serviceLabel names the LaunchAgent that keeps the runner going.
const serviceLabel = "co.sstools.hearsay.runner"

type servicePaths struct{ bin, plist, log string }

func paths() (servicePaths, error) {
	home, err := os.UserHomeDir()
	return servicePaths{
		bin:   filepath.Join(home, ".local/bin/hearsay"),
		plist: filepath.Join(home, "Library/LaunchAgents", serviceLabel+".plist"),
		log:   filepath.Join(home, "Library/Logs/hearsay-runner.log"),
	}, err
}

func plist(p servicePaths, server string) string {
	esc := func(s string) string {
		var b bytes.Buffer
		_ = xml.EscapeText(&b, []byte(s))
		return b.String()
	}
	// ExitTimeOut leaves time to finish the translation in hand.
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>` + serviceLabel + `</string>
<key>ProgramArguments</key><array><string>` + esc(p.bin) + `</string><string>runner</string><string>run</string><string>-server</string><string>` + esc(server) + `</string></array>
<key>RunAtLoad</key><true/>
<key>KeepAlive</key><true/>
<key>ThrottleInterval</key><integer>30</integer>
<key>ExitTimeOut</key><integer>40</integer>
<key>StandardOutPath</key><string>` + esc(p.log) + `</string>
<key>StandardErrorPath</key><string>` + esc(p.log) + `</string>
</dict></plist>
`
}

func launchctl(args ...string) (string, error) {
	out, err := exec.Command("/bin/launchctl", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("launchctl %s: %w: %s", args[0], err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

func domain() string { return fmt.Sprintf("gui/%d", os.Getuid()) }

func service(what string, out io.Writer) error {
	if runtime.GOOS != "darwin" {
		return errors.New("only macOS can do this; elsewhere, have the system keep hearsay runner run going")
	}
	p, err := paths()
	if err != nil {
		return err
	}
	state, loaded := launchctl("print", domain()+"/"+serviceLabel)
	if what == "status" {
		if loaded != nil {
			return errors.New("the runner isn't installed")
		}
		for line := range strings.Lines(state) {
			// Deeper lines are about its parts.
			if strings.HasPrefix(line, "\tstate = ") || strings.HasPrefix(line, "\tpid = ") || strings.HasPrefix(line, "\tlast exit code = ") {
				fmt.Fprintln(out, strings.TrimSpace(line))
			}
		}
		fmt.Fprintln(out, "log:", p.log)
		return nil
	}
	if loaded == nil {
		if err := unload(); err != nil {
			return err
		}
	}
	if err := os.Remove(p.plist); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	fmt.Fprintln(out, "The runner no longer starts. The program, its settings and its key are still there.")
	return nil
}

// install starts the runner, or updates it. Everything it needs was checked.
func install(server string, out io.Writer) error {
	if runtime.GOOS != "darwin" {
		return errors.New("only macOS can do this; elsewhere, have the system keep hearsay runner run going")
	}
	if os.Getenv("HEARSAY_SETTINGS") != "" {
		return errors.New("unset HEARSAY_SETTINGS first: the service uses the usual settings file")
	}
	p, err := paths()
	if err != nil {
		return err
	}
	if _, err := launchctl("print", domain()+"/"+serviceLabel); err == nil {
		if err := unload(); err != nil {
			return err
		}
	}
	if err := copySelf(p.bin); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p.plist), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p.plist, []byte(plist(p, server)), 0o644); err != nil {
		return err
	}
	if _, err := launchctl("bootstrap", domain(), p.plist); err != nil {
		return err
	}
	fmt.Fprintf(out, "The runner translates for %s whenever you are logged in.\nLog: %s\n", server, p.log)
	return nil
}

// unload also waits until it is gone: loading it again before that fails.
func unload() error {
	target := domain() + "/" + serviceLabel
	if _, err := launchctl("bootout", target); err != nil && !strings.Contains(err.Error(), "in progress") {
		return err
	}
	for range 50 {
		if _, err := launchctl("print", target); err != nil {
			return nil
		}
		time.Sleep(time.Second)
	}
	return errors.New("the runner didn't stop")
}

// copySelf puts this program where the service runs it. A finished copy is
// renamed into place, so one that is running isn't disturbed.
func copySelf(to string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if self, err = filepath.EvalSymlinks(self); err != nil || self == to {
		return err
	}
	data, err := os.ReadFile(self)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(to+".new", data, 0o755); err != nil {
		return err
	}
	return os.Rename(to+".new", to)
}
