package server

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/brennanMKE/Hearsay/internal/signin"
	"github.com/brennanMKE/Hearsay/internal/translate"
)

// Two seconds between requests stays within the other limit.
func TestTranslationsInADay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := behind(t, door{signin.Allowed}, &buffer{})
		send := func(path, body string) (int, string) {
			r := request("POST", path, "application/json", body)
			r.Header.Set("Account", "usr_one")
			w := do(h, r)
			return w.Code, w.Header().Get("Retry-After")
		}
		sent := 0
		for ; sent < 5000; sent++ {
			status, wait := send("/api/translate", `{"text":"Hola","from":"es","to":"en"}`)
			if status == 429 {
				if seconds, _ := strconv.Atoi(wait); seconds < 1 || seconds > 58 {
					t.Errorf("Retry-After is %q", wait)
				}
				break
			}
			time.Sleep(2 * time.Second)
		}
		// 1500, and what came back in the meantime.
		if sent < 1500 || sent > 1600 {
			t.Errorf("an account could send %d", sent)
		}
		if status, _ := send("/api/speak", `{"text":"Hello","language":"en"}`); status == 429 {
			t.Error("speaking counts as translating")
		}
	})
}

func TestNewestContext(t *testing.T) {
	turn := func(letter string, n int) translate.Turn {
		return translate.Turn{Text: strings.Repeat(letter, n), Translation: strings.Repeat("é", n)}
	}
	a, b, c := turn("a", 30), turn("b", 30), turn("c", 20)
	for limit, want := range map[int][]translate.Turn{0: {}, 39: {}, 40: {c}, 99: {c}, 100: {b, c}, 160: {a, b, c}} {
		if got := newest([]translate.Turn{a, b, c}, limit); !slices.Equal(got, want) {
			t.Errorf("%d characters: got %d turns, want %d", limit, len(got), len(want))
		}
	}
}
