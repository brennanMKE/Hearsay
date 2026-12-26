package settings

import (
	"errors"
	"io"
	"os"
	"strings"
)

// Token is a secret that prints as [hidden]. Only Reveal gives its value.
type Token struct {
	// A pointer, because fmt can't call String on a Token in an unexported
	// field: it prints an address then, not the secret.
	value *string
}

// NewToken returns a token with this value. An empty one is no token.
func NewToken(value string) Token {
	if value == "" {
		return Token{}
	}
	return Token{&value}
}

// Reveal returns the secret, for the Authorization header, or "" for no token.
func (t Token) Reveal() string {
	if t.value == nil {
		return ""
	}
	return *t.value
}

func (t Token) String() string {
	if t.value == nil {
		return "[none]"
	}
	return "[hidden]"
}

// maxToken is far more than any token needs.
const maxToken = 8 << 10

// readToken reads a file that holds only a token. Its errors leave out the
// path, in case someone wrote the token itself there.
func readToken(path string) (Token, error) {
	f, err := os.Open(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return Token{}, errors.New("the file in token_file does not exist")
	case err != nil:
		return Token{}, errors.New("the file in token_file can't be opened")
	}
	defer f.Close()
	info, err := f.Stat()
	switch {
	case err != nil || !info.Mode().IsRegular():
		return Token{}, errors.New("token_file must name a file, not a folder")
	case info.Mode().Perm()&0o077 != 0:
		return Token{}, errors.New("other users on this computer can use the file in token_file: run chmod 600 on it")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxToken+1))
	if err != nil {
		return Token{}, errors.New("the file in token_file can't be read")
	}
	value := strings.TrimSpace(string(data))
	if value == "" {
		return Token{}, errors.New("the file in token_file is empty")
	}
	if !usable(value) {
		return Token{}, errors.New("the file in token_file must hold only the token, on one line")
	}
	return NewToken(value), nil
}

func envToken(name string) (Token, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return Token{}, errors.New("the environment variable in token_env is not set")
	}
	if !usable(value) {
		return Token{}, errors.New("the environment variable in token_env must hold only the token")
	}
	return NewToken(value), nil
}

// usable reports whether a token can go in an Authorization header.
func usable(token string) bool {
	return len(token) <= maxToken && !strings.ContainsFunc(token, func(r rune) bool { return r <= ' ' || r > '~' })
}
