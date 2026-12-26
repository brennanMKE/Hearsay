package main

import (
	"encoding/binary"
	"time"
)

// wavLength returns how long a WAV plays, or 0 if that is not clear.
func wavLength(b []byte) time.Duration {
	if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return 0
	}
	perSecond := 0
	for b = b[12:]; len(b) >= 8; {
		name, size := string(b[:4]), int(binary.LittleEndian.Uint32(b[4:8]))
		b = b[8:]
		if name == "data" && perSecond > 0 {
			// A recorder that streams can write a size that is too large.
			return time.Duration(min(size, len(b))) * time.Second / time.Duration(perSecond)
		}
		if size > len(b) {
			return 0
		}
		if name == "fmt " && size >= 12 {
			perSecond = int(binary.LittleEndian.Uint32(b[8:12]))
		}
		b = b[min(size+size%2, len(b)):]
	}
	return 0
}
