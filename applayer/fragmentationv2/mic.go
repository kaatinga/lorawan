package fragmentationv2

import (
	"crypto/aes"
	"encoding/binary"
	"fmt"
	"math"

	"github.com/jacobsa/crypto/cmac"

	"github.com/kaatinga/lorawan"
)

// GetDataBlockIntKey returns the key for the MIC of a data block. The root key is the GenAppKey
// for LoRaWAN 1.0.x devices and the AppKey for LoRaWAN 1.1.x devices.
func GetDataBlockIntKey(rootKey lorawan.AES128Key) (lorawan.AES128Key, error) {
	var out lorawan.AES128Key
	block, err := aes.NewCipher(rootKey[:])
	if err != nil {
		return out, err
	}
	in := [aes.BlockSize]byte{0x30}
	block.Encrypt(out[:], in[:])
	return out, nil
}

// CalculateMIC returns the MIC of a data block for FragSessionSetupReq. The session counter,
// fragmentation index, descriptor and padding must be those of the same request. As for [Encode],
// data includes the padding.
func CalculateMIC(dataBlockIntKey lorawan.AES128Key, sessionCnt uint16, fragIndex uint8, descriptor [4]byte, data []byte, padding uint8) ([4]byte, error) {
	var mic [4]byte
	length := len(data) - int(padding)
	if length < 0 || uint64(length) > math.MaxUint32 {
		return mic, fmt.Errorf("lorawan/applayer/fragmentationv2: invalid data block of %d bytes with %d bytes of padding", len(data), padding)
	}

	b0 := [aes.BlockSize]byte{0x49}
	binary.LittleEndian.PutUint16(b0[1:3], sessionCnt)
	b0[3] = fragIndex
	copy(b0[4:8], descriptor[:])
	binary.LittleEndian.PutUint32(b0[12:16], uint32(length)) // #nosec G115 -- checked above

	hash, err := cmac.New(dataBlockIntKey[:])
	if err != nil {
		return mic, err
	}
	if _, err := hash.Write(b0[:]); err != nil {
		return mic, err
	}
	if _, err := hash.Write(data); err != nil {
		return mic, err
	}
	copy(mic[:], hash.Sum(nil))
	return mic, nil
}
