package web

import (
	"bytes"
	"image/png"
	"io/fs"
	"testing"
)

// Phones and browsers ask for these by name, also where no page names them.
func TestIcons(t *testing.T) {
	data, err := fs.ReadFile(Files, "apple-touch-icon.png")
	if err != nil {
		t.Fatal(err)
	}
	icon, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if size := icon.Bounds().Size(); size.X != 180 || size.Y != 180 {
		t.Errorf("the icon is %v", size)
	}
	// iOS rounds the corners itself, and makes what is clear black.
	if _, _, _, alpha := icon.At(0, 0).RGBA(); alpha != 0xffff {
		t.Error("the corner of the icon is clear")
	}
	if data, err = fs.ReadFile(Files, "favicon.ico"); err != nil || !bytes.HasPrefix(data, []byte{0, 0, 1, 0}) {
		t.Errorf("favicon.ico is no icon: %v", err)
	}
}
