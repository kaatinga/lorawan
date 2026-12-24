package band

import (
	"testing"

	"github.com/kaatinga/lorawan"
)

func get(t *testing.T, name Name, repeater bool, dwell lorawan.DwellTime) Band {
	t.Helper()
	b, err := GetConfig(name, repeater, dwell)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRX1DataRates(t *testing.T) {
	for _, tt := range []struct {
		name             Name
		uplinkDR, offset int
		want             int // -1: refused
	}{
		{AS923, 5, 6, 6},
		{AS923, 5, 7, 7},
		{AS923, 7, 0, 7},
		{AS923, 7, 7, 7},
		{ISM2400, 5, 2, 3},
		{KR920, 5, 0, 5},
		{KR920, 0, 6, -1},
		{KR920, 6, 0, -1},
		{EU868, 6, 0, 6},
		{EU868, 7, 1, 6},
		{EU868, 0, -1, -1},
	} {
		got, err := get(t, tt.name, false, lorawan.DwellTimeNoLimit).GetRX1DataRateIndex(tt.uplinkDR, tt.offset)
		if (err != nil) != (tt.want < 0) || err == nil && got != tt.want {
			t.Errorf("%s DR%d offset %d: DR%d, %v, want %d", tt.name, tt.uplinkDR, tt.offset, got, err, tt.want)
		}
	}
}

func TestPayloadSizes(t *testing.T) {
	for _, tt := range []struct {
		name         Name
		repeater     bool
		dwell        lorawan.DwellTime
		version, rev string
		dr           int
		want         MaxPayloadSize
	}{
		{AS923, false, lorawan.DwellTimeNoLimit, "1.0.4", RegParamRevRP002_1_0_0, 2, MaxPayloadSize{M: 59, N: 51}},
		{AS923, false, lorawan.DwellTimeNoLimit, "1.0.4", RegParamRevRP002_1_0_3, 2, MaxPayloadSize{M: 123, N: 115}},
		{ISM2400, false, lorawan.DwellTimeNoLimit, "1.0.4", RegParamRevRP002_1_0_3, 2, MaxPayloadSize{M: 248, N: 240}},
		{AU915, true, lorawan.DwellTime400ms, LoRaWAN_1_0_1, RegParamRevA, 8, MaxPayloadSize{M: 41, N: 33}},
		{AU915, true, lorawan.DwellTime400ms, LoRaWAN_1_0_2, RegParamRevB, 9, MaxPayloadSize{M: 117, N: 109}},
		{EU868, false, lorawan.DwellTimeNoLimit, "1.0.4", RegParamRevRP002_1_0_3, 7, MaxPayloadSize{M: 250, N: 242}},
		{EU868, true, lorawan.DwellTimeNoLimit, "1.0.4", RegParamRevRP002_1_0_3, 6, MaxPayloadSize{M: 230, N: 222}},
	} {
		got, err := get(t, tt.name, tt.repeater, tt.dwell).GetMaxPayloadSizeForDataRateIndex(tt.version, tt.rev, tt.dr)
		if err != nil || got != tt.want {
			t.Errorf("%s %s %s DR%d: %+v, %v, want %+v", tt.name, tt.version, tt.rev, tt.dr, got, err, tt.want)
		}
	}
}

func TestUS915TXPower(t *testing.T) {
	b := get(t, US915, false, lorawan.DwellTimeNoLimit)
	if got, err := b.GetTXPowerOffset(14); err != nil || got != -28 {
		t.Errorf("TXPower 14: %d dB, %v", got, err)
	}
	if _, err := b.GetTXPowerOffset(15); err == nil {
		t.Error("TXPower 15 has no offset")
	}
}

func TestCFListWithAnUnusedFirstChannel(t *testing.T) {
	b := get(t, EU868, false, lorawan.DwellTimeNoLimit)
	for _, freq := range []uint32{0, 867100000} {
		if err := b.AddChannel(freq, 0, 5); err != nil {
			t.Fatal(err)
		}
	}
	list := b.GetCFList("1.0.4")
	if list == nil || list.Payload.(*lorawan.CFListChannelPayload).Channels != [5]uint32{0, 867100000} {
		t.Fatalf("%+v", list)
	}
}

func TestNegativeIndicesAreRefused(t *testing.T) {
	for _, name := range []Name{EU868, US915, AU915} {
		b := get(t, name, false, lorawan.DwellTimeNoLimit)
		_, e1 := b.GetTXPowerOffset(-1)
		_, e2 := b.GetUplinkChannel(-1)
		_, e3 := b.GetDownlinkChannel(-1)
		for i, err := range []error{e1, e2, e3, b.EnableUplinkChannelIndex(-1), b.DisableUplinkChannelIndex(-1)} {
			if err == nil {
				t.Errorf("%s: call %d accepts -1", name, i+1)
			}
		}
		if _, err := b.GetEnabledUplinkChannelIndicesForLinkADRReqPayloads([]int{-1}, nil); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		over := []lorawan.LinkADRReqPayload{{ChMask: lorawan.ChMask{true}, Redundancy: lorawan.Redundancy{ChMaskCntl: 16}}}
		if _, err := b.GetEnabledUplinkChannelIndicesForLinkADRReqPayloads(nil, over); err == nil {
			t.Errorf("%s: ChMaskCntl 16 wraps", name)
		}
	}
}
