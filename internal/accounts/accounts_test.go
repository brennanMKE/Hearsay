package accounts

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func newFile(t *testing.T) *File {
	t.Helper()
	f, err := Open(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// must returns the code of a link that has to be made.
func must(t *testing.T) func(code string, err error) string {
	return func(code string, err error) string {
		t.Helper()
		if err != nil || !IsCode(code) {
			t.Fatalf("got the code %q, %v", code, err)
		}
		return code
	}
}

func (f *File) want(t *testing.T, id string, want Role) {
	t.Helper()
	if got, err := f.Role(id); got != want || err != nil {
		t.Errorf("%s is %q, %v; want %q", id, got, err, want)
	}
}

func wantErr(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// rewrite changes the file as somebody with an editor would.
func (f *File) rewrite(t *testing.T, change func(string) string) {
	t.Helper()
	b, err := os.ReadFile(f.path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.path, []byte(change(string(b))), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (f *File) expire(t *testing.T) {
	t.Helper()
	if err := f.change(func(d *data) error {
		for i := range d.Links {
			d.Links[i].Expires = time.Now().Add(-time.Second)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestFirstAccount(t *testing.T) {
	f := newFile(t)
	f.want(t, "usr_a", None)
	f.want(t, "", None)
	old := must(t)(f.SetupLink(false))
	code := must(t)(f.SetupLink(true)) // without an account it is the same
	if l, err := f.Find(code); err != nil || l.Kind != Setup || time.Until(l.Expires) > time.Hour || time.Until(l.Expires) < 59*time.Minute {
		t.Errorf("got %+v, %v", l, err)
	}
	wantErr(t, f.Use(old, "usr_a"), ErrNoLink)
	if f.Use(code, "") == nil {
		t.Error("nobody used a link")
	}
	if err := f.Use(code, "usr_a"); err != nil {
		t.Fatal(err)
	}
	f.want(t, "usr_a", Owner)
	wantErr(t, f.Use(code, "usr_b"), ErrNoLink)
	_, err := f.SetupLink(false)
	wantErr(t, err, ErrHasAccounts)

	// An owner who lost access. The label stays, and a member can become one.
	invite := must(t)(f.Invite("usr_a", " Mum’s phone "))
	if err := f.Use(invite, "usr_b"); err != nil {
		t.Fatal(err)
	}
	if err := f.Use(must(t)(f.SetupLink(true)), "usr_b"); err != nil {
		t.Fatal(err)
	}
	f.want(t, "usr_b", Owner)
	if l, _ := f.List(); l.Accounts[1].Label != "Mum’s phone" || l.Owners() != 2 {
		t.Errorf("got %+v", l)
	}

	f = newFile(t)
	code = must(t)(f.SetupLink(false))
	f.expire(t)
	wantErr(t, f.Use(code, "usr_a"), ErrNoLink)
	f.want(t, "usr_a", None)
}

func TestSetupLinkEndsWithTheFirstAccount(t *testing.T) {
	f := newFile(t)
	code := must(t)(f.SetupLink(false))
	f.rewrite(t, func(s string) string {
		return strings.Replace(s, `"accounts": null`, `"accounts": [{"id":"usr_x","role":"owner","added":"2026-01-02T03:04:05Z"}]`, 1)
	})
	f.want(t, "usr_x", Owner)
	_, err := f.Find(code)
	wantErr(t, err, ErrNoLink)
	wantErr(t, f.Use(code, "usr_a"), ErrNoLink)
}

func TestInvites(t *testing.T) {
	f := newFile(t)
	if err := f.Use(must(t)(f.SetupLink(false)), "usr_a"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"", "  ", "two\nlines", "\x00", "\xff", strings.Repeat("é", MaxLabel+1)} {
		_, err := f.Invite("usr_a", label)
		wantErr(t, err, ErrLabel)
	}
	code := must(t)(f.Invite("usr_a", strings.Repeat("é", MaxLabel)))
	// An owner who tries it doesn't use it up.
	if err := f.Use(code, "usr_a"); err != nil {
		t.Error(err)
	}
	f.want(t, "usr_a", Owner)
	if err := f.Use(code, "usr_b"); err != nil {
		t.Fatal(err)
	}
	f.want(t, "usr_b", Member)
	wantErr(t, f.Use(code, "usr_c"), ErrNoLink)

	// Only owners remove people, and strangers can't do anything.
	_, err := f.Invite("usr_c", "x")
	wantErr(t, err, ErrNoAccess)
	wantErr(t, f.Cancel("usr_c", "x"), ErrNoAccess)
	wantErr(t, f.Remove("usr_b", "usr_a"), ErrNotOwner)
	wantErr(t, f.Remove("", "usr_a"), ErrNotOwner)

	code = must(t)(f.Invite("usr_a", "cancelled"))
	l, err := f.List()
	if err != nil || len(l.Invites) != 1 {
		t.Fatalf("got %+v, %v", l, err)
	}
	if err := f.Cancel("usr_b", l.Invites[0].ID); err != nil {
		t.Error(err)
	}
	if _, err := f.Find(code); err != nil {
		t.Errorf("a member ended an owner's invite: %v", err)
	}
	if err := f.Cancel("usr_a", l.Invites[0].ID); err != nil {
		t.Error(err)
	}
	wantErr(t, f.Use(code, "usr_c"), ErrNoLink)

	code = must(t)(f.Invite("usr_a", "expired"))
	f.expire(t)
	wantErr(t, f.Use(code, "usr_c"), ErrNoLink)
	for range maxInvites {
		must(t)(f.Invite("usr_a", "many"))
	}
	_, err = f.Invite("usr_a", "one more")
	wantErr(t, err, ErrTooMany)

	// A member's invite, although the owner has too many.
	code = must(t)(f.Invite("usr_b", "theirs"))
	if err := f.Use(code, "usr_d"); err != nil {
		t.Error(err)
	}
	f.want(t, "usr_d", Member)
	must(t)(f.Invite("usr_b", "ended by an owner"))
	l, _ = f.List()
	if err := f.Cancel("usr_a", l.Invites[len(l.Invites)-1].ID); err != nil {
		t.Error(err)
	}
	if after, _ := f.List(); len(after.Invites) != len(l.Invites)-1 {
		t.Error("an owner can't end a member's invite")
	}
	code = must(t)(f.Invite("usr_b", "ends with them"))
	if err := f.Remove("usr_a", "usr_b"); err != nil {
		t.Error(err)
	}
	wantErr(t, f.Use(code, "usr_e"), ErrNoLink)
}

func TestRemoving(t *testing.T) {
	f := newFile(t)
	for _, id := range []string{"usr_a", "usr_b"} {
		if err := f.Use(must(t)(f.SetupLink(true)), id); err != nil {
			t.Fatal(err)
		}
	}
	theirs, mine := must(t)(f.Invite("usr_b", "theirs")), must(t)(f.Invite("usr_a", "mine"))
	if err := f.Remove("usr_a", "usr_b"); err != nil {
		t.Fatal(err)
	}
	f.want(t, "usr_b", None)
	wantErr(t, f.Use(theirs, "usr_b"), ErrNoLink) // no way back in
	wantErr(t, f.Remove("usr_a", "usr_a"), ErrLastOwner)
	if err := f.Remove("usr_a", "usr_gone"); err != nil {
		t.Error(err)
	}
	if err := f.Use(mine, "usr_c"); err != nil {
		t.Error(err)
	}
	wantErr(t, f.Remove("usr_a", "usr_a"), ErrLastOwner) // a member doesn't count
	f.want(t, "usr_a", Owner)
}

func TestOwnersWhoRemoveEachOther(t *testing.T) {
	for range 20 {
		f := newFile(t)
		for _, id := range []string{"usr_a", "usr_b"} {
			if err := f.Use(must(t)(f.SetupLink(true)), id); err != nil {
				t.Fatal(err)
			}
		}
		var group sync.WaitGroup
		group.Go(func() { _ = f.Remove("usr_a", "usr_b") })
		group.Go(func() { _ = f.Remove("usr_b", "usr_a") })
		group.Wait()
		if l, err := f.List(); err != nil || l.Owners() != 1 {
			t.Fatalf("%d owners are left, %v", l.Owners(), err)
		}
	}
}

func TestManyAtOnce(t *testing.T) {
	f := newFile(t)
	if err := f.Use(must(t)(f.SetupLink(false)), "usr_a"); err != nil {
		t.Fatal(err)
	}
	code := must(t)(f.Invite("usr_a", "one"))
	var group sync.WaitGroup
	results := make(chan error, 10)
	for i := range 10 {
		group.Go(func() {
			other, err := Open(f.path) // as another program would
			if err == nil {
				err = other.Use(code, fmt.Sprintf("usr_%d", i))
			}
			results <- err
		})
		// Nobody's change gets lost meanwhile.
		group.Go(func() {
			if _, err := f.Invite("usr_a", "more"); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	close(results)
	used := 0
	for err := range results {
		if err == nil {
			used++
		} else if !errors.Is(err, ErrNoLink) {
			t.Error(err)
		}
	}
	l, err := f.List()
	if err != nil || used != 1 || len(l.Accounts) != 2 || len(l.Invites) != 10 {
		t.Errorf("%d used it; %d accounts, %d invites, %v", used, len(l.Accounts), len(l.Invites), err)
	}
}

func TestWhatIsStored(t *testing.T) {
	f := newFile(t)
	code := must(t)(f.SetupLink(false))
	b, err := os.ReadFile(f.path)
	if err != nil || strings.Contains(string(b), code) {
		t.Errorf("the code is in the file, or %v", err)
	}
	files, err := os.ReadDir(filepath.Dir(f.path))
	if err != nil || len(files) != 2 {
		t.Errorf("%d files, want the accounts and the lock; %v", len(files), err)
	}
	for _, file := range files {
		if info, err := file.Info(); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("%s has the mode %v, %v", file.Name(), info.Mode(), err)
		}
	}
}

func TestDamagedFile(t *testing.T) {
	const good = `{"version":1,"accounts":[{"id":"usr_a","role":"owner","added":"2026-01-02T03:04:05Z"}],"links":[]}`
	for name, content := range map[string]string{
		"empty": "", "half": good[:60], "null": "null", "text after it": good + "x", "two": good + good, "other version": strings.Replace(good, "1", "2", 1),
		"unknown field": strings.Replace(good, `"links"`, `"MARKER":1,"links"`, 1), "unknown role": strings.Replace(good, "owner", "MARKER", 1),
		"no ID": strings.Replace(good, "usr_a", "", 1), "bad date": strings.Replace(good, "2026-01", "MARKER", 1),
		"bad link": strings.Replace(good, `"links":[]`, `"links":[{"id":"x","hash":"","kind":"setup","expires":"2099-01-02T03:04:05Z"}]`, 1),
	} {
		f := newFile(t)
		if err := os.WriteFile(f.path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		_, open := Open(f.path)
		role, err := f.Role("usr_a")
		_, setup := f.SetupLink(true)
		_, invite := f.Invite("usr_a", "x")
		for _, err := range []error{open, err, setup, invite, f.Remove("usr_a", "usr_b"), f.Use(strings.Repeat("A", 26), "usr_b")} {
			if !errors.Is(err, ErrDamaged) || strings.Contains(err.Error(), "MARKER") {
				t.Errorf("%s: got %v", name, err)
			}
		}
		if now, _ := os.ReadFile(f.path); role != None || string(now) != content {
			t.Errorf("%s: the role is %q, and the file is now %q", name, role, now)
		}
	}
	f := newFile(t)
	if err := os.WriteFile(f.path, []byte(good), 0o600); err != nil {
		t.Fatal(err)
	}
	f.want(t, "usr_a", Owner)
	if err := os.Chmod(f.path, 0); err != nil {
		t.Fatal(err)
	}
	if role, err := f.Role("usr_a"); role != None || err == nil {
		t.Errorf("an unreadable file gave %q, %v", role, err)
	}
	if _, err := f.SetupLink(true); err == nil {
		t.Error("an unreadable file was replaced")
	}
}

func TestFolder(t *testing.T) {
	folder := t.TempDir()
	if _, err := Open(filepath.Join(folder, "none", "accounts.json")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("without a folder: got %v", err)
	}
	path := filepath.Join(folder, "accounts.json")
	if _, err := Open(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(folder, 0o500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(folder, 0o700)
	if _, err := Open(path); !errors.Is(err, os.ErrPermission) {
		t.Errorf("in a folder that can't be written: got %v", err)
	}
}
