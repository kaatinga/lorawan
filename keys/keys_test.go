package keys

import (
	"crypto/aes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kaatinga/lorawan"
)

// The vectors are those of the ChirpStack v4 lrwn crate (keys.rs).
var (
	nwkKey = lorawan.AES128Key{1, 2, 3, 4, 5, 6, 7, 8, 1, 2, 3, 4, 5, 6, 7, 8}
	join   = Join{
		NetID:     lorawan.NetID{1, 2, 3},
		JoinEUI:   lorawan.EUI64{8, 7, 6, 5, 4, 3, 2, 1},
		JoinNonce: 65536,
		DevNonce:  258,
	}
)

func TestLoRaWAN10(t *testing.T) {
	nwkSKey, err := join.NwkSKey(nwkKey)
	require.NoError(t, err)
	require.Equal(t, lorawan.AES128Key{223, 83, 195, 95, 48, 52, 204, 206, 208, 255, 53, 76, 112, 222, 4, 223}, nwkSKey)

	appSKey, err := join.AppSKey(nwkKey)
	require.NoError(t, err)
	require.Equal(t, lorawan.AES128Key{146, 123, 156, 145, 17, 131, 207, 254, 76, 178, 255, 75, 117, 84, 95, 109}, appSKey)
}

func TestLoRaWAN11(t *testing.T) {
	j := join
	j.OptNeg = true
	for _, test := range []struct {
		name   string
		derive func(lorawan.AES128Key) (lorawan.AES128Key, error)
		root   lorawan.AES128Key
		want   lorawan.AES128Key
	}{
		{"AppSKey", j.AppSKey, lorawan.AES128Key{}, lorawan.AES128Key{1, 98, 18, 21, 209, 202, 8, 254, 191, 12, 96, 44, 194, 173, 144, 250}},
		{"FNwkSIntKey", j.FNwkSIntKey, nwkKey, lorawan.AES128Key{83, 127, 138, 174, 137, 108, 121, 224, 21, 209, 2, 208, 98, 134, 53, 78}},
		{"SNwkSIntKey", j.SNwkSIntKey, nwkKey, lorawan.AES128Key{88, 148, 152, 153, 48, 146, 207, 219, 95, 210, 224, 42, 199, 81, 11, 241}},
		{"NwkSEncKey", j.NwkSEncKey, nwkKey, lorawan.AES128Key{152, 152, 40, 60, 79, 102, 235, 108, 111, 213, 22, 88, 130, 4, 108, 64}},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.derive(test.root)
			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}

func TestJoinNonceOutOfRange(t *testing.T) {
	_, err := Join{JoinNonce: 1 << 24}.NwkSKey(nwkKey)
	require.Error(t, err)
}

func TestJoinServerKeys(t *testing.T) {
	block, err := aes.NewCipher(nwkKey[:])
	require.NoError(t, err)
	for typ, derive := range map[byte]func(lorawan.AES128Key, lorawan.EUI64) (lorawan.AES128Key, error){0x05: JSEncKey, 0x06: JSIntKey} {
		key, err := derive(nwkKey, lorawan.EUI64{1, 2, 3, 4, 5, 6, 7, 8})
		require.NoError(t, err)
		plain := make([]byte, aes.BlockSize)
		block.Decrypt(plain, key[:])
		require.Equal(t, []byte{typ, 8, 7, 6, 5, 4, 3, 2, 1, 0, 0, 0, 0, 0, 0, 0}, plain)
	}
}
