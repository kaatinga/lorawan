package lorawan

import "errors"

const (
	// From here on MAC commands and the CFList count in 200 Hz steps, because in steps of 100 Hz a
	// 2.4 GHz frequency does not fit in the field.
	minFrequency24GHz = 2400000000
	// maxFrequencyField is the highest value of the 24 bit field.
	maxFrequencyField = 1<<24 - 1
)

// encodeFrequency returns the 24 bit field for a frequency in Hz.
func encodeFrequency(freq uint32) ([3]byte, error) {
	n := freq / 100
	if freq%100 != 0 {
		return [3]byte{}, errors.New("lorawan: frequency must be a multiple of 100")
	}
	if freq >= minFrequency24GHz {
		if freq%200 != 0 {
			return [3]byte{}, errors.New("lorawan: frequency must be a multiple of 200 from 2.4 GHz")
		}
		n = freq / 200
	}
	if n > maxFrequencyField {
		return [3]byte{}, errors.New("lorawan: frequency does not fit in 24 bits")
	}
	return [3]byte{byte(n), byte(n >> 8), byte(n >> 16)}, nil
}

// decodeFrequency reads the first three bytes of b.
func decodeFrequency(b []byte) uint32 {
	n := uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16
	if n >= minFrequency24GHz/200 {
		return n * 200
	}
	return n * 100
}
