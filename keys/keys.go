// Package keys derives the session keys of a LoRaWAN device from its root keys, as a network
// server or join server does after a join-request.
package keys

import (
	"crypto/aes"

	"github.com/kaatinga/lorawan"
)

// Join holds the values of one join that the session keys depend on.
type Join struct {
	// OptNeg is the OptNeg bit of the join-accept: true for LoRaWAN 1.1. It selects the
	// derivation, and with it whether NetID (1.0) or JoinEUI (1.1) is used.
	OptNeg    bool
	NetID     lorawan.NetID
	JoinEUI   lorawan.EUI64
	JoinNonce lorawan.JoinNonce
	DevNonce  lorawan.DevNonce
}

// NwkSKey returns the network session key of a LoRaWAN 1.0 device. It is the same key as
// [Join.FNwkSIntKey].
func (j Join) NwkSKey(appKey lorawan.AES128Key) (lorawan.AES128Key, error) {
	return j.FNwkSIntKey(appKey)
}

// AppSKey returns the application session key. The root key is the AppKey in both versions.
func (j Join) AppSKey(appKey lorawan.AES128Key) (lorawan.AES128Key, error) {
	return j.derive(0x02, appKey)
}

// FNwkSIntKey returns the forwarding network session integrity key. The root key is the
// NwkKey, for LoRaWAN 1.0 the AppKey.
func (j Join) FNwkSIntKey(nwkKey lorawan.AES128Key) (lorawan.AES128Key, error) {
	return j.derive(0x01, nwkKey)
}

// SNwkSIntKey returns the serving network session integrity key (LoRaWAN 1.1 only).
func (j Join) SNwkSIntKey(nwkKey lorawan.AES128Key) (lorawan.AES128Key, error) {
	return j.derive(0x03, nwkKey)
}

// NwkSEncKey returns the network session encryption key (LoRaWAN 1.1 only).
func (j Join) NwkSEncKey(nwkKey lorawan.AES128Key) (lorawan.AES128Key, error) {
	return j.derive(0x04, nwkKey)
}

// JSEncKey returns the key that encrypts the join-accept sent in answer to a rejoin-request
// (LoRaWAN 1.1 only).
func JSEncKey(nwkKey lorawan.AES128Key, devEUI lorawan.EUI64) (lorawan.AES128Key, error) {
	return deriveJS(0x05, nwkKey, devEUI)
}

// JSIntKey returns the key for the MIC of a rejoin-request type 1 and of the join-accept that
// answers a rejoin-request (LoRaWAN 1.1 only).
func JSIntKey(nwkKey lorawan.AES128Key, devEUI lorawan.EUI64) (lorawan.AES128Key, error) {
	return deriveJS(0x06, nwkKey, devEUI)
}

func (j Join) derive(typ byte, root lorawan.AES128Key) (lorawan.AES128Key, error) {
	joinNonce, err := j.JoinNonce.MarshalBinary()
	if err != nil {
		return lorawan.AES128Key{}, err
	}
	devNonce, err := j.DevNonce.MarshalBinary()
	if err != nil {
		return lorawan.AES128Key{}, err
	}
	var id []byte
	if j.OptNeg {
		id, err = j.JoinEUI.MarshalBinary()
	} else {
		id, err = j.NetID.MarshalBinary()
	}
	if err != nil {
		return lorawan.AES128Key{}, err
	}

	b := append(make([]byte, 0, aes.BlockSize), typ)
	b = append(b, joinNonce...)
	b = append(b, id...)
	b = append(b, devNonce...)
	return encrypt(root, b)
}

func deriveJS(typ byte, root lorawan.AES128Key, devEUI lorawan.EUI64) (lorawan.AES128Key, error) {
	id, err := devEUI.MarshalBinary()
	if err != nil {
		return lorawan.AES128Key{}, err
	}
	return encrypt(root, append([]byte{typ}, id...))
}

// encrypt pads b with zeros to one block.
func encrypt(key lorawan.AES128Key, b []byte) (lorawan.AES128Key, error) {
	var in [aes.BlockSize]byte
	copy(in[:], b)
	var out lorawan.AES128Key
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return out, err
	}
	block.Encrypt(out[:], in[:])
	return out, nil
}
