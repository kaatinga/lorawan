package lorawan

import (
	"bytes"
	"testing"
)

// FuzzPHYPayload checks that no frame makes the decoder panic and that writing a decoded frame is
// stable: reading it again gives the same bytes.
func FuzzPHYPayload(f *testing.F) {
	for _, s := range [][]byte{
		{0x40, 4, 3, 2, 1, 0x80, 1, 0, 1, 0xa6, 0x94, 0x64, 0x26, 0x15, 0xd6, 0xc3, 0xb5, 0x82},
		{0x40, 4, 3, 2, 1, 0x03, 0, 0, 2, 0x03, 0x07, 1, 2, 3, 4},
		{0x60, 4, 3, 2, 1, 0x05, 0, 0, 0x03, 0x51, 0xff, 0, 1, 1, 2, 3, 4},
		{0x00, 1, 1, 1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 3, 3, 1, 2, 3, 4},
		append([]byte{0x20}, make([]byte, 16)...),
		append([]byte{0x20}, make([]byte, 32)...),
		append([]byte{0xc0, 1}, make([]byte, 22)...),
		append([]byte{0xc0, 0}, make([]byte, 17)...),
		{0xe0, 1, 2, 3, 4, 5},
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		var phy PHYPayload
		if phy.UnmarshalBinary(raw) != nil {
			return
		}
		if mac, ok := phy.MACPayload.(*MACPayload); ok && mac.FPort != nil && *mac.FPort == 0 && len(mac.FHDR.FOpts) > 0 {
			return // it is read, but the specification forbids to send it
		}
		first, err := phy.MarshalBinary()
		if err != nil {
			t.Fatalf("% x is read but cannot be written: %v", raw, err)
		}
		var again PHYPayload
		if err := again.UnmarshalBinary(first); err != nil {
			t.Fatalf("% x written as % x: %v", raw, first, err)
		}
		if second, err := again.MarshalBinary(); err != nil || !bytes.Equal(first, second) {
			t.Fatalf("% x, then % x, %v", first, second, err)
		}
		// None of these may panic, whatever the frame.
		_ = phy.DecodeFOptsToMACCommands()
		_ = phy.DecryptFRMPayload(AES128Key{})
		_ = phy.DecryptJoinAcceptPayload(AES128Key{})
	})
}

// FuzzMACCommands decodes MAC commands and writes them back.
func FuzzMACCommands(f *testing.F) {
	f.Add(true, []byte{0x02, 0x03, 0x07, 0x06, 0xff, 0x2a})
	f.Add(false, []byte{0x03, 0x51, 0xff, 0x00, 0x01, 0x07, 0x08, 0x18, 0x4f, 0x84, 0x50})
	f.Add(false, []byte{0x0d, 1, 2, 3, 4, 5, 0x09, 0x35})
	f.Fuzz(func(t *testing.T, uplink bool, raw []byte) {
		write := func(list []Payload) (out []byte) {
			for _, p := range list {
				b, err := p.MarshalBinary()
				if c, ok := p.(*MACCommand); err != nil && ok && !uplink && c.CID == ForceRejoinReq {
					t.Skip("a reserved rejoin type is read as it is, but not written")
				}
				if err != nil {
					t.Fatalf("% x: %+v cannot be written: %v", raw, p, err)
				}
				out = append(out, b...)
			}
			return out
		}
		list, err := decodeDataPayloadToMACCommands(uplink, []Payload{&DataPayload{Bytes: raw}})
		first := write(list)
		if err == nil && len(first) != len(raw) {
			t.Fatalf("% x written as % x", raw, first)
		}
		list, err = decodeDataPayloadToMACCommands(uplink, []Payload{&DataPayload{Bytes: first}})
		if second := write(list); err != nil || !bytes.Equal(first, second) {
			t.Fatalf("% x, then % x, %v", first, second, err)
		}
	})
}
