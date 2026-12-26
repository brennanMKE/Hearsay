package accounts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// maxFile is far more than any list of people needs.
const maxFile = 1 << 20

// patience is how long to wait for another change, which takes milliseconds.
const patience = 5 * time.Second

// ErrDamaged means that the file is not one that Hearsay wrote.
var ErrDamaged = errors.New("the accounts file is damaged, or from a newer Hearsay: nobody can use Hearsay until it is repaired, restored from a backup, or moved away to start again")

// File is where the accounts are. The file itself exists from the first change.
type File struct{ path string }

// Open checks that the file can be read, if there is one, and that it could be
// replaced.
func Open(path string) (*File, error) {
	f := &File{path}
	unlock, err := f.lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	if _, err := f.read(); err != nil {
		return nil, err
	}
	trial, err := os.CreateTemp(filepath.Dir(path), ".accounts-*")
	if err != nil {
		return nil, err
	}
	trial.Close()
	return f, os.Remove(trial.Name())
}

func (f *File) read() (*data, error) {
	file, err := os.Open(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return &data{Version: version}, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, maxFile+1))
	if err != nil {
		return nil, err
	}
	var d data
	decoder := json.NewDecoder(bytes.NewReader(content))
	// Otherwise an older Hearsay would drop what a newer one wrote.
	decoder.DisallowUnknownFields()
	if len(content) > maxFile || decoder.Decode(&d) != nil || decoder.Decode(&struct{}{}) != io.EOF || !d.sound() {
		return nil, ErrDamaged // the decoder's errors can repeat what is there
	}
	return &d, nil
}

// change lets edit change what is in the file, and nobody else meanwhile. If
// edit returns an error, nothing changes.
func (f *File) change(edit func(*data) error) error {
	unlock, err := f.lock()
	if err != nil {
		return err
	}
	defer unlock()
	d, err := f.read()
	if err != nil {
		return err
	}
	d.drop(func(l Link) bool { return !d.works(l) })
	if err := edit(d); err != nil {
		return err
	}
	return f.replace(d)
}

// replace writes a new file and then gives it the old one's name, so that there
// is always a whole one.
func (f *File) replace(d *data) (err error) {
	content, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	if len(content) >= maxFile {
		return errors.New("the accounts file would be too long")
	}
	folder := filepath.Dir(f.path)
	next, err := os.CreateTemp(folder, ".accounts-*") // only for this user
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			next.Close()
			os.Remove(next.Name())
		}
	}()
	if _, err := next.Write(append(content, '\n')); err != nil {
		return err
	}
	if err := next.Sync(); err != nil {
		return err
	}
	if err := next.Close(); err != nil {
		return err
	}
	if err := os.Rename(next.Name(), f.path); err != nil {
		return err
	}
	// The change counts now. This makes it also survive a power failure.
	if d, err := os.Open(folder); err == nil {
		_ = d.Sync()
		d.Close()
	}
	return nil
}

// lock waits for other changes, in this program and in others. It locks a file
// of its own, because the accounts file is replaced by each change. The lock
// ends with the program that holds it, however that ends.
func (f *File) lock() (unlock func(), err error) {
	file, err := os.OpenFile(f.path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	for start := time.Now(); ; time.Sleep(5 * time.Millisecond) {
		err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return func() { file.Close() }, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) || time.Since(start) > patience {
			file.Close()
			return nil, fmt.Errorf("locking the accounts file: %w", err)
		}
	}
}
