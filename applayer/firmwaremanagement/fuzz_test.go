package firmwaremanagement

import (
	"bytes"
	"testing"
)

// FuzzCommands checks that no payload makes the decoder panic and that decoded commands can be
// written and read again.
func FuzzCommands(f *testing.F) {
	for cid := range byte(9) {
		f.Add(true, append([]byte{cid}, 0xff, 1, 2, 3, 4, 5, 6, 7, 8, 9))
		f.Add(false, append([]byte{cid}, 0xff, 1, 2, 3, 4, 5, 6, 7, 8, 9))
	}
	f.Fuzz(func(t *testing.T, uplink bool, raw []byte) {
		var list, again Commands
		if list.UnmarshalBinary(uplink, raw) != nil {
			return
		}
		first, err := list.MarshalBinary()
		if err != nil {
			t.Fatalf("% x is read but cannot be written: %v", raw, err)
		}
		if err := again.UnmarshalBinary(uplink, first); err != nil {
			t.Fatalf("% x written as % x: %v", raw, first, err)
		}
		if second, err := again.MarshalBinary(); err != nil || !bytes.Equal(first, second) {
			t.Fatalf("% x, then % x, %v", first, second, err)
		}
	})
}
