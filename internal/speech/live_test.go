package speech

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brennanMKE/Hearsay/internal/settings"
)

// TestLiveEarshot asks the servers in the settings, one request at a time. It
// runs only with HEARSAY_LIVE=1, on a Mac, whose built-in voices make the clips.
func TestLiveEarshot(t *testing.T) {
	s := liveSettings(t)
	if _, err := exec.LookPath("say"); err != nil {
		t.Skip("there is no say command to make clips with")
	}

	spanish := synthetic(t, "Eddy (Spanish (Spain))", "Buenos días. ¿Dónde está la estación de tren?")
	korean := synthetic(t, "Eddy (Korean (South Korea))", "안녕하세요. 기차역이 어디에 있어요?")
	french := synthetic(t, "Eddy (French (France))", "Bonjour. Où se trouve la gare, s'il vous plaît ?")

	type liveCase struct {
		name            string
		servers         []settings.Server
		clip            []byte
		language, heard string
		word            string // in the text; "" when there is nothing to hear
	}
	cases := []liveCase{
		{"Spanish", s.Earshot, spanish, "es", "es", "estación"},
		// Not 기차역이, "the station": Earshot has heard the same sounds as 기차 여기.
		{"Korean", s.Earshot, korean, "ko", "ko", "안녕하세요"},
		{"French, language not given", s.Earshot, french, "", "fr", "gare"},
		{"two seconds of silence", s.Earshot, silence(2), "", "", ""},
	}
	for i := range s.Earshot {
		cases = append(cases, liveCase{fmt.Sprintf("server %d alone", i+1), s.Earshot[i : i+1], spanish, "es", "es", "estación"})
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			began := time.Now()
			got, err := NewEarshot(c.servers).Listen(t.Context(), c.clip, c.language)
			t.Logf("%.1f s for %.1f s of sound", time.Since(began).Seconds(), float64(len(c.clip)-44)/32000)
			if err != nil {
				t.Fatal(err)
			}
			if got.Nothing != (c.word == "") || got.Language != c.heard || !strings.Contains(strings.ToLower(got.Text), c.word) {
				t.Errorf("got %+v", got) // only ever a made-up sentence
			}
		})
	}
}

// TestLiveMouthpiece speaks made-up sentences, one request at a time, and has
// Earshot listen to them. It plays no sound, and runs only with HEARSAY_LIVE=1.
func TestLiveMouthpiece(t *testing.T) {
	s := liveSettings(t)
	m := NewMouthpiece(s.Mouthpiece)
	began := time.Now()
	languages, err := m.Languages(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%.2f s to learn of %d languages", time.Since(began).Seconds(), len(languages))

	const spanish = "Buenos días. ¿Dónde está la estación de tren?"
	type liveCase struct {
		name           string
		m              *Mouthpiece
		language, text string
		word           string // that Earshot must hear
	}
	cases := []liveCase{
		{"Spanish", m, "es", spanish, "estación"},
		{"Korean", m, "ko", "안녕하세요. 기차역이 어디에 있어요?", "안녕하세요"},
		{"Arabic", m, "ar", "صباح الخير. أين تقع محطة القطار؟", "محطة"},
		{"Chinese", m, "zh", "你好。请问火车站在哪里？", "火车站"},
	}
	if last := len(s.Mouthpiece) - 1; last > 0 {
		alone := NewMouthpiece(s.Mouthpiece[last:])
		long := strings.Repeat("Buenos días, busco la estación de tren, ", 7) + "gracias."
		cases = append(cases,
			liveCase{"last server alone", alone, "es", spanish, "estación"},
			liveCase{"last server alone, long", alone, "es", long, "estación"})
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			pieces := Sentences(c.text, c.language)
			if len(pieces) != 1 {
				t.Fatalf("got %d pieces", len(pieces))
			}
			began := time.Now()
			spoken, err := c.m.Speak(t.Context(), pieces[0], c.language, "")
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%.2f s to speak %d characters: %d bytes of %s", time.Since(began).Seconds(), len([]rune(pieces[0])), len(spoken.Sound), spoken.Type)
			began = time.Now()
			heard, err := NewEarshot(s.Earshot).Listen(t.Context(), spoken.Sound, c.language)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%.2f s to hear it", time.Since(began).Seconds())
			if !strings.Contains(strings.ToLower(heard.Text), c.word) {
				t.Errorf("heard %+v", heard) // only ever a made-up sentence
			}
		})
	}

	if got, err := m.Speak(t.Context(), "Hello.", "xx", ""); err != nil || !got.NoVoice {
		t.Errorf("a language that does not exist: got %+v, %v", got, err)
	}
}

func liveSettings(t *testing.T) settings.Settings {
	t.Helper()
	if os.Getenv("HEARSAY_LIVE") == "" {
		t.Skip("set HEARSAY_LIVE=1 to ask the real servers")
	}
	path, err := settings.Path()
	if err != nil {
		t.Skip("there is no place for settings")
	}
	s, err := settings.Load(path)
	if err != nil {
		t.Skip("the settings can't be loaded")
	}
	return s
}

// synthetic returns a WAV clip of a voice that comes with macOS. It plays no
// sound.
func synthetic(t *testing.T, voice, text string) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "clip.wav")
	if err := exec.Command("say", "-v", voice, "-o", path, "--file-format=WAVE", "--data-format=LEI16@16000", text).Run(); err != nil {
		t.Skipf("say can't make a clip with the voice %s: %v", voice, err)
	}
	clip, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return clip
}

// silence returns a 16 kHz, 16-bit mono WAV clip.
func silence(seconds int) []byte {
	size := uint32(seconds * 32000)
	b := []byte("RIFF")
	b = binary.LittleEndian.AppendUint32(b, 36+size)
	b = append(b, "WAVEfmt "...)
	b = binary.LittleEndian.AppendUint32(b, 16)
	b = binary.LittleEndian.AppendUint16(b, 1) // PCM
	b = binary.LittleEndian.AppendUint16(b, 1) // channels
	b = binary.LittleEndian.AppendUint32(b, 16000)
	b = binary.LittleEndian.AppendUint32(b, 32000)
	b = binary.LittleEndian.AppendUint16(b, 2)
	b = binary.LittleEndian.AppendUint16(b, 16)
	b = append(b, "data"...)
	b = binary.LittleEndian.AppendUint32(b, size)
	return append(b, make([]byte, size)...)
}
