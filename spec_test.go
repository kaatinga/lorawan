package lorawan

import (
	"bytes"
	"reflect"
	"testing"
)

func TestFrequencyField(t *testing.T) {
	for freq, want := range map[uint32][3]byte{
		0:          {},
		868100000:  {0x28, 0x76, 0x84},
		1677721500: {0xff, 0xff, 0xff}, // does not survive decoding: no band is there
		2403000000: {0x98, 0x55, 0xb7},
	} {
		got, err := encodeFrequency(freq)
		if err != nil || got != want {
			t.Errorf("%d: % x, %v, want % x", freq, got, err, want)
		}
		if freq != 1677721500 && decodeFrequency(got[:]) != freq {
			t.Errorf("%d reads as %d", freq, decodeFrequency(got[:]))
		}
	}
	for _, freq := range []uint32{868100050, 2403000100, 1677721600} {
		if _, err := encodeFrequency(freq); err == nil {
			t.Errorf("%d must be refused", freq)
		}
	}
}

func TestFrequencies24GHz(t *testing.T) {
	const freq = 2423000000
	for _, p := range []MACCommandPayload{
		&RXParamSetupReqPayload{Frequency: freq},
		&NewChannelReqPayload{Freq: freq},
		&DLChannelReqPayload{Freq: freq},
		&PingSlotChannelReqPayload{Frequency: freq},
		&BeaconFreqReqPayload{Frequency: freq},
	} {
		b, err := p.MarshalBinary()
		if err != nil {
			t.Errorf("%T: %v", p, err)
			continue
		}
		got := reflect.New(reflect.TypeOf(p).Elem()).Interface().(MACCommandPayload)
		if err := got.UnmarshalBinary(b); err != nil || !reflect.DeepEqual(got, p) {
			t.Errorf("%T: %+v, %v", p, got, err)
		}
	}
	channels := CFListChannelPayload{Channels: [5]uint32{freq}}
	b, err := channels.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	var got CFListChannelPayload
	if err := got.UnmarshalBinary(false, b); err != nil || got != channels {
		t.Errorf("CFList: %+v, %v", got, err)
	}
}

func TestReservedBitsAreIgnored(t *testing.T) {
	var timing RXTimingSetupReqPayload
	if err := timing.UnmarshalBinary([]byte{0xf5}); err != nil || timing.Delay != 5 {
		t.Errorf("RXTimingSetupReq: %d, %v", timing.Delay, err)
	}
	var version Version
	if err := version.UnmarshalBinary([]byte{0xf1}); err != nil || version.Minor != 1 {
		t.Errorf("version: %d, %v", version.Minor, err)
	}
	var join JoinAcceptPayload
	if err := join.UnmarshalBinary(false, []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xf1}); err != nil || join.RXDelay != 1 {
		t.Errorf("join-accept: %d, %v", join.RXDelay, err)
	}
}

// A payload value may be used for more than one frame.
func TestUnmarshalOverwritesOldState(t *testing.T) {
	ans := LinkADRAnsPayload{ChannelMaskACK: true, DataRateACK: true, PowerACK: true}
	if err := ans.UnmarshalBinary([]byte{0}); err != nil || ans != (LinkADRAnsPayload{}) {
		t.Errorf("LinkADRAns: %+v, %v", ans, err)
	}
	mask := ChMask{true, true}
	if err := mask.UnmarshalBinary([]byte{0, 0}); err != nil || mask != (ChMask{}) {
		t.Errorf("ChMask: %v, %v", mask, err)
	}
	dwell := TXParamSetupReqPayload{DownlinkDwelltime: DwellTime400ms, UplinkDwellTime: DwellTime400ms}
	if err := dwell.UnmarshalBinary([]byte{0}); err != nil || dwell.DownlinkDwelltime != DwellTimeNoLimit || dwell.UplinkDwellTime != DwellTimeNoLimit {
		t.Errorf("TXParamSetupReq: %+v, %v", dwell, err)
	}
}

func TestEncryptionLeavesTheCallersBytes(t *testing.T) {
	buf := []byte{1, 2, 3, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	want := bytes.Clone(buf)
	enc, err := EncryptFRMPayload(AES128Key{1}, true, DevAddr{1}, 7, buf[:3])
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf, want) {
		t.Fatalf("the caller's buffer changed: % x", buf)
	}
	dec, err := EncryptFRMPayload(AES128Key{1}, true, DevAddr{1}, 7, enc)
	if err != nil || !bytes.Equal(dec, want[:3]) {
		t.Fatalf("% x, %v", dec, err)
	}
	if _, err := EncryptFOpts(AES128Key{1}, false, true, DevAddr{1}, 7, buf[:3]); err != nil || !bytes.Equal(buf, want) {
		t.Fatalf("FOpts: the caller's buffer is % x, %v", buf, err)
	}
}

func TestDecryptFOptsReportsAnError(t *testing.T) {
	phy := PHYPayload{
		MHDR:       MHDR{MType: UnconfirmedDataDown},
		MACPayload: &MACPayload{FHDR: FHDR{FOpts: []Payload{&DataPayload{Bytes: make([]byte, 16)}}}},
	}
	if err := phy.DecryptFOpts(AES128Key{}); err == nil {
		t.Fatal("16 bytes of FOpts must be refused")
	}
}

func TestFOptsLengthDoesNotWrap(t *testing.T) {
	h := FHDR{FOpts: []Payload{&DataPayload{Bytes: make([]byte, 256)}}}
	if _, err := h.MarshalBinary(); err == nil {
		t.Fatal("256 bytes of FOpts must be refused")
	}
}

func TestTruncatedMACCommandKeepsTheOnesBefore(t *testing.T) {
	// DutyCycleAns, then LinkADRAns without its byte.
	got, err := decodeDataPayloadToMACCommands(true, []Payload{&DataPayload{Bytes: []byte{0x04, 0x03}}})
	if err == nil || len(got) != 1 || got[0].(*MACCommand).CID != DutyCycleAns {
		t.Fatalf("%v, %v", got, err)
	}
}

func TestProprietaryMACCommandWithoutPayload(t *testing.T) {
	const cid = CID(0xf0)
	if err := RegisterProprietaryMACCommand(true, cid, 0); err != nil {
		t.Fatal(err)
	}
	got, err := decodeDataPayloadToMACCommands(true, []Payload{&DataPayload{Bytes: []byte{byte(cid), byte(DutyCycleAns)}}})
	if err != nil || len(got) != 2 {
		t.Fatalf("%v, %v", got, err)
	}
	if err := RegisterProprietaryMACCommand(true, cid, -1); err == nil {
		t.Fatal("a negative size must be refused")
	}
}
