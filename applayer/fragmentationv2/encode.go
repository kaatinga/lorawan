package fragmentationv2

import (
	"errors"
	"fmt"
)

// maxN is the highest fragment number that DataFragment can carry.
const maxN = 1<<14 - 1

// Parity selects how the parity fragments are made. Both ends must use the same; the uncoded
// fragments are equal in all.
type Parity int

const (
	// ParitySpec follows TS004-2.0.0: the generator starts from the full fragment number.
	ParitySpec Parity = iota
	// ParityBasicsModem is for devices with Semtech's LoRa Basics Modem. As in v1.0.0, it starts
	// from the number of the parity fragment, see https://github.com/Lora-net/SWL2001/issues/106.
	// ChirpStack v4 does the same.
	ParityBasicsModem
)

// Encode splits data into fragments and appends the given number of parity fragments. Fragment
// number N of a DataFragment is the index in the result plus one. A device that lost fragments
// can rebuild the data from about as many parity fragments.
//
// The length of data must be a multiple of fragmentSize: pad it with zeros and give the number
// of added bytes in FragSessionSetupReq.
func Encode(data []byte, fragmentSize, redundancy int, parity Parity) ([][]byte, error) {
	m, err := uncodedFragments(data, fragmentSize)
	if err != nil {
		return nil, err
	}
	if redundancy < 0 {
		return nil, errors.New("lorawan/applayer/fragmentationv2: redundancy must not be negative")
	}
	fragments := make([][]byte, 0, m+redundancy)
	for n := 1; n <= m+redundancy; n++ {
		fragment, err := Fragment(data, fragmentSize, n, parity)
		if err != nil {
			return nil, err
		}
		fragments = append(fragments, fragment)
	}
	return fragments, nil
}

// Fragment returns fragment number n, counted from 1, of the fragments that [Encode] makes. With
// it a server can send further parity fragments until the device has the data.
func Fragment(data []byte, fragmentSize, n int, parity Parity) ([]byte, error) {
	m, err := uncodedFragments(data, fragmentSize)
	if err != nil {
		return nil, err
	}
	if n < 1 || n > maxN {
		return nil, fmt.Errorf("lorawan/applayer/fragmentationv2: fragment number %d is not in 1..%d", n, maxN)
	}

	fragment := make([]byte, fragmentSize)
	if n <= m {
		copy(fragment, data[(n-1)*fragmentSize:])
		return fragment, nil
	}
	seed := n
	if parity == ParityBasicsModem {
		seed -= m
	}
	for i, used := range matrixLine(seed, m) {
		if !used {
			continue
		}
		for j, b := range data[i*fragmentSize : (i+1)*fragmentSize] {
			fragment[j] ^= b
		}
	}
	return fragment, nil
}

func uncodedFragments(data []byte, fragmentSize int) (int, error) {
	if fragmentSize <= 0 {
		return 0, errors.New("lorawan/applayer/fragmentationv2: fragment size must be positive")
	}
	if len(data) == 0 || len(data)%fragmentSize != 0 {
		return 0, errors.New("lorawan/applayer/fragmentationv2: length of data must be a multiple of the fragment size")
	}
	return len(data) / fragmentSize, nil
}

// matrixLine tells which of the m uncoded fragments make up the parity fragment with this seed.
func matrixLine(seed, m int) []bool {
	line := make([]bool, m)

	mm := 0
	if m&(m-1) == 0 {
		mm = 1
	}

	x := uint32(1 + 1001*seed)
	for nbCoeff := 0; nbCoeff < m/2; {
		r := 1 << 16
		for r >= m {
			x = prbs23(x)
			r = int(x) % (m + mm)
		}
		// v1.0.0 counts a repeated number too, so its lines have fewer coefficients.
		if !line[r] {
			line[r] = true
			nbCoeff++
		}
	}

	return line
}

func prbs23(x uint32) uint32 {
	b0 := x & 1
	b1 := x >> 5 & 1
	return x>>1 | (b0^b1)<<22
}
