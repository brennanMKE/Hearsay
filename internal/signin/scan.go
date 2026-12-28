package signin

import (
	"fmt"
	"strings"

	"rsc.io/qr"
)

// scanView is a QR code as an SVG: Path has its dark squares, in a square with
// sides of Size.
type scanView struct {
	Size int
	Path string
}

// quiet is the empty border that the standard asks for.
const quiet = 4

// scan draws a link that somebody else's camera can open. It is drawn here, so
// that no other service sees the link.
func scan(link string) (*scanView, error) {
	code, err := qr.Encode(link, qr.M)
	if err != nil {
		return nil, err
	}
	var path strings.Builder
	for y := range code.Size {
		for x := 0; x < code.Size; x++ {
			from := x
			for x < code.Size && code.Black(x, y) {
				x++
			}
			if n := x - from; n > 0 {
				fmt.Fprintf(&path, "M%d %dh%dv1h-%dz", from+quiet, y+quiet, n, n)
			}
		}
	}
	return &scanView{code.Size + 2*quiet, path.String()}, nil
}
