package clocksync

import "testing"

func TestForceDeviceResyncHasThreeBits(t *testing.T) {
	for n := range uint8(8) {
		p := ForceDeviceResyncReqPayload{ForceConf: ForceDeviceResyncReqPayloadForceConf{NbTransmissions: n}}
		b, err := p.MarshalBinary()
		if err != nil || b[0] != n {
			t.Errorf("%d is written as % x, %v", n, b, err)
		}
		var got ForceDeviceResyncReqPayload
		if err := got.UnmarshalBinary([]byte{0xf8 | n}); err != nil || got != p {
			t.Errorf("%d is read as %+v, %v", n, got, err)
		}
	}
}
