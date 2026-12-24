package airtime

import (
	"testing"
	"time"
)

func TestCalculateFSKAirtime(t *testing.T) {
	// 235 bytes is a full EU868 frame: 222 bytes of payload and 13 of LoRaWAN overhead.
	for size, want := range map[int]time.Duration{13: 3840 * time.Microsecond, 235: 39360 * time.Microsecond} {
		if got, err := CalculateFSKAirtime(size, 5, 50000); err != nil || got != want {
			t.Errorf("%d bytes: %v, %v, want %v", size, got, err, want)
		}
	}
	if _, err := CalculateFSKAirtime(13, 5, 0); err == nil {
		t.Error("a bit rate of 0 must be refused")
	}
}

// The expected values follow the SX1261/2 data sheet, section 6.1.4.
func TestSF5AndSF6(t *testing.T) {
	for _, tt := range []struct {
		sf      int
		symbols int
	}{
		{5, 8 + 6*5}, // ceil((8*13+16-20+20)/20) = 6
		{6, 8 + 5*5}, // ceil((8*13+16-24+20)/24) = 5
	} {
		n, err := CalculateLoRaPayloadSymbolNumber(13, tt.sf, CodingRate45, true, false)
		if err != nil || n != tt.symbols {
			t.Errorf("SF%d: %d symbols, %v, want %d", tt.sf, n, err, tt.symbols)
		}
		got, err := CalculateLoRaAirtime(13, tt.sf, 125, 8, CodingRate45, true, false)
		// 8 symbols of preamble and 6.25 up to the header.
		want := CalculateLoRaSymbolDuration(tt.sf, 125) * time.Duration(4*tt.symbols+57) / 4
		if err != nil || got != want {
			t.Errorf("SF%d: %v, %v, want %v", tt.sf, got, err, want)
		}
	}
}
