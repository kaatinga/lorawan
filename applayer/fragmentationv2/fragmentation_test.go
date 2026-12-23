package fragmentationv2

import (
	"crypto/aes"
	"encoding/hex"
	"testing"

	"github.com/jacobsa/crypto/cmac"
	"github.com/stretchr/testify/require"

	"github.com/kaatinga/lorawan"
)

func TestCommands(t *testing.T) {
	for _, test := range []struct {
		name    string
		uplink  bool
		command Command
		bytes   string
	}{
		{"PackageVersionReq", false, Command{CID: PackageVersionReq}, "00"},
		{"PackageVersionAns", true, Command{PackageVersionAns, &PackageVersionAnsPayload{PackageIdentifier, PackageVersion}}, "000302"},
		{"FragSessionStatusReq", false, Command{FragSessionStatusReq, &FragSessionStatusReqPayload{FragSessionStatusReqPayloadFragStatusReqParam{FragIndex: 2, Participants: true}}}, "0105"},
		{"FragSessionStatusAns", true, Command{FragSessionStatusAns, &FragSessionStatusAnsPayload{
			Status:           FragSessionStatusAnsPayloadStatus{MemoryError: true, MICError: true},
			ReceivedAndIndex: FragSessionStatusAnsPayloadReceivedAndIndex{FragIndex: 1, NbFragReceived: 513},
			MissingFrag:      255,
		}}, "01030142ff"},
		{"FragSessionStatusAns without a session", true, Command{FragSessionStatusAns, &FragSessionStatusAnsPayload{
			Status: FragSessionStatusAnsPayloadStatus{SessionDoesNotExist: true},
		}}, "0104"},
		{"FragSessionSetupReq", false, Command{FragSessionSetupReq, &FragSessionSetupReqPayload{
			FragSession: FragSessionSetupReqPayloadFragSession{FragIndex: 2, McGroupBitMask: [4]bool{true, false, true}},
			NbFrag:      1024,
			FragSize:    128,
			Control:     FragSessionSetupReqPayloadControl{FragAlgo: 1, BlockAckDelay: 3, AckReception: true},
			Padding:     64,
			Descriptor:  [4]byte{1, 2, 3, 4},
			SessionCnt:  0x1234,
			MIC:         [4]byte{5, 6, 7, 8},
		}}, "022500" + "0480" + "4b40" + "01020304" + "3412" + "05060708"},
		{"FragSessionSetupAns", true, Command{FragSessionSetupAns, &FragSessionSetupAnsPayload{FragSessionSetupAnsPayloadStatusBitMask{FragIndex: 2, SessionCntReplay: true, NotEnoughMemory: true}}}, "0292"},
		{"FragSessionDeleteReq", false, Command{FragSessionDeleteReq, &FragSessionDeleteReqPayload{FragSessionDeleteReqPayloadParam{FragIndex: 3}}}, "0303"},
		{"FragSessionDeleteAns", true, Command{FragSessionDeleteAns, &FragSessionDeleteAnsPayload{FragSessionDeleteAnsPayloadStatus{FragIndex: 3, SessionDoesNotExist: true}}}, "0307"},
		{"FragDataBlockReceivedReq", true, Command{FragDataBlockReceivedReq, &FragDataBlockReceivedReqPayload{FragIndex: 2, MICError: true}}, "0406"},
		{"FragDataBlockReceivedAns", false, Command{FragDataBlockReceivedAns, &FragDataBlockReceivedAnsPayload{FragIndex: 2}}, "0402"},
		{"DataFragment", false, Command{DataFragment, &DataFragmentPayload{DataFragmentPayloadIndexAndN{FragIndex: 3, N: 513}, []byte{1, 2, 3}}}, "0801c2010203"},
	} {
		t.Run(test.name, func(t *testing.T) {
			b, err := Commands{test.command}.MarshalBinary()
			require.NoError(t, err)
			require.Equal(t, test.bytes, hex.EncodeToString(b))

			var got Commands
			require.NoError(t, got.UnmarshalBinary(test.uplink, b))
			require.Equal(t, Commands{test.command}, got)

			if len(b) > 1 && test.command.CID != DataFragment {
				require.Error(t, new(Commands).UnmarshalBinary(test.uplink, b[:len(b)-1]))
			}
		})
	}
}

// TS004-2.0.0 has no test vector. This line is what an independent implementation of its appendix
// gives for the first parity fragment of 100.
func TestMatrixLine(t *testing.T) {
	var packed [13]byte
	for i, used := range matrixLine(101, 100) {
		if used {
			packed[i/8] |= 1 << (i % 8)
		}
	}
	require.Equal(t, "f17c413fa147b30dead6aa2500", hex.EncodeToString(packed[:]))

	for _, m := range []int{1, 2, 10, 32, 100, 2048} {
		for n := m + 1; n < m+20; n++ {
			ones := 0
			for _, used := range matrixLine(n, m) {
				if used {
					ones++
				}
			}
			require.Equal(t, m/2, ones, "m=%d n=%d", m, n)
		}
	}
}

func TestEncode(t *testing.T) {
	data := make([]byte, 100)
	for i := range data {
		data[i] = byte(i)
	}
	fragments, err := Encode(data, 10, 5, ParitySpec)
	require.NoError(t, err)
	require.Len(t, fragments, 15)
	for i := range 10 {
		require.Equal(t, data[i*10:(i+1)*10], fragments[i])
	}
	for i, fragment := range fragments[10:] {
		want := make([]byte, 10)
		for j, used := range matrixLine(11+i, 10) {
			if used {
				for k := range want {
					want[k] ^= data[j*10+k]
				}
			}
		}
		require.Equal(t, want, fragment)
	}
}

// The vectors are those of the ChirpStack v4 lrwn crate, which is made for the same devices.
func TestEncodeBasicsModem(t *testing.T) {
	data := make([]byte, 100)
	for i := range data {
		data[i] = byte(i)
	}
	fragments, err := Encode(data, 10, 6, ParityBasicsModem)
	require.NoError(t, err)
	require.Equal(t, [][]byte{
		{0x68, 0x69, 0x52, 0x53, 0x5c, 0x5d, 0x76, 0x77, 0x70, 0x71},
		{0x54, 0x55, 0x56, 0x57, 0x58, 0x59, 0x6a, 0x6b, 0x7c, 0x7d},
		{0x5c, 0x5d, 0x6e, 0x6f, 0x10, 0x11, 0x2, 0x3, 0x4, 0x5},
		{0x6c, 0x6d, 0x6e, 0x6f, 0x60, 0x61, 0x42, 0x43, 0x54, 0x55},
		{0x12, 0x13, 0x24, 0x25, 0x26, 0x27, 0x28, 0x29, 0x3a, 0x3b},
		{0x48, 0x49, 0x7a, 0x7b, 0x7c, 0x7d, 0x6e, 0x6f, 0x70, 0x71},
	}, fragments[10:])
}

func TestEncodeErrors(t *testing.T) {
	for _, test := range []struct{ length, size, redundancy int }{{5, 10, 0}, {0, 10, 0}, {10, 0, 0}, {10, 10, -1}, {10, 10, maxN}} {
		_, err := Encode(make([]byte, test.length), test.size, test.redundancy, ParitySpec)
		require.Error(t, err, "%+v", test)
	}
	_, err := Fragment(make([]byte, 10), 10, 0, ParitySpec)
	require.Error(t, err)
}

func TestMIC(t *testing.T) {
	key, err := GetDataBlockIntKey(lorawan.AES128Key{1, 2, 3})
	require.NoError(t, err)
	block, err := aes.NewCipher([]byte{1, 2, 3, 15: 0})
	require.NoError(t, err)
	plain := make([]byte, 16)
	block.Decrypt(plain, key[:])
	require.Equal(t, "30000000000000000000000000000000", hex.EncodeToString(plain))

	mic, err := CalculateMIC(key, 0x0201, 3, [4]byte{4, 5, 6, 7}, []byte("data\x00\x00"), 2)
	require.NoError(t, err)
	hash, err := cmac.New(key[:])
	require.NoError(t, err)
	message, err := hex.DecodeString("49010203040506070000000004000000" + hex.EncodeToString([]byte("data\x00\x00")))
	require.NoError(t, err)
	_, err = hash.Write(message)
	require.NoError(t, err)
	require.Equal(t, hash.Sum(nil)[:4], mic[:])

	_, err = CalculateMIC(key, 0, 0, [4]byte{}, []byte{1}, 2)
	require.Error(t, err)
}
