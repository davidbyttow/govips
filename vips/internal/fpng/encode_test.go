//go:build fpng

package fpng

import "testing"

func TestValidSize(t *testing.T) {
	if !ValidSize(65535, 1, 3) || !ValidSize(1, 65535, 4) {
		t.Fatal("expected maximum width and height to be supported independently")
	}
	for _, s := range [][3]int{
		{0, 1, 3}, {1, -1, 4}, {65536, 1, 3}, {1, 65536, 4}, {10, 10, 2},
		{65535, 65535, 4}, {32767, 16384, 4}, // Last case only overflows with framing.
	} {
		if ValidSize(s[0], s[1], s[2]) {
			t.Errorf("accepted invalid dimensions %v", s)
		}
	}
	if _, err := Encode(make([]byte, 3), 1, 1, 4); err == nil {
		t.Error("accepted truncated RGBA buffer")
	}
}
