# lorawan

[![Go CI](https://github.com/kaatinga/lorawan/actions/workflows/golang_ci.yml/badge.svg)](https://github.com/kaatinga/lorawan/actions/workflows/golang_ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/kaatinga/lorawan.svg)](https://pkg.go.dev/github.com/kaatinga/lorawan)
[![GitHub release](https://img.shields.io/github/release/kaatinga/lorawan.svg)](https://github.com/kaatinga/lorawan/releases)
[![MIT license](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A Go package that reads and writes LoRaWAN 1.0 and 1.1 frames: decoding, encryption, MIC
calculation and MAC commands, with the regional parameters and the application layer protocols in
sub-packages. It is the codec only. Sessions, frame counters and scheduling belong to the network
server that uses it.

This is the actively maintained continuation of
[brocaar/lorawan](https://github.com/brocaar/lorawan), the Go package behind ChirpStack v3. The
original was archived when ChirpStack v4 moved to Rust. Development in Go goes on here, and
fixes made in the Rust successor,
[lrwn](https://github.com/chirpstack/chirpstack/tree/master/lrwn), are reviewed and ported when they
apply. The last review covered ChirpStack 4.20.2. The project is not affiliated with ChirpStack.

## Installation

```bash
go get github.com/kaatinga/lorawan
```

The Go version it needs is in [go.mod](go.mod).

## Usage

Check and decrypt an uplink of a LoRaWAN 1.0 device:

```go
func decode(raw []byte, nwkSKey, appSKey lorawan.AES128Key) ([]byte, error) {
	var phy lorawan.PHYPayload
	if err := phy.UnmarshalBinary(raw); err != nil {
		return nil, err
	}
	// The frame carries the 16 low bits of the counter. Set the full 32-bit value of the
	// session in FHDR.FCnt before this check once the counter has passed 65535.
	ok, err := phy.ValidateUplinkDataMIC(lorawan.LoRaWAN1_0, 0, 0, 0, nwkSKey, nwkSKey)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("invalid MIC")
	}
	if err := phy.DecryptFRMPayload(appSKey); err != nil {
		return nil, err
	}
	mac, ok := phy.MACPayload.(*lorawan.MACPayload)
	if !ok || len(mac.FRMPayload) == 0 {
		return nil, nil
	}
	data, ok := mac.FRMPayload[0].(*lorawan.DataPayload)
	if !ok {
		return nil, errors.New("the frame carries MAC commands")
	}
	return data.Bytes, nil
}
```

More examples, including join-request, join-accept and LoRaWAN 1.1 frames, are in the
[documentation](https://pkg.go.dev/github.com/kaatinga/lorawan#pkg-examples).

## What it covers

- **Frames:** join-request, rejoin-request, join-accept, confirmed and unconfirmed data in both
  directions, proprietary.
- **MAC commands:** all of LoRaWAN 1.0 and 1.1 for classes A, B and C. Register proprietary ones
  (0x80 to 0xFF) with `RegisterProprietaryMACCommand`.

| Package | Content |
| --- | --- |
| `airtime` | Time on air of a LoRa or FSK frame |
| `applayer/clocksync` | Application Layer Clock Synchronization |
| `applayer/firmwaremanagement` | Firmware Management Protocol |
| `applayer/fragmentation` | Fragmented Data Block Transport v1.0.0 |
| `applayer/fragmentationv2` | Fragmented Data Block Transport v2.0.0 |
| `applayer/multicastsetup` | Remote Multicast Setup |
| `band` | Regional parameters: channels, data rates, payload sizes |
| `gps` | Conversion between time and GPS epoch time |
| `keys` | Session keys after a join, LoRaWAN 1.0 and 1.1 |
| `sensitivity` | Receiver sensitivity |

LoRaWAN Relay (TS011), version 2 of clock synchronization and multicast setup, and the regional
parameters after RP002-1.0.3 are not implemented.

## Differences from brocaar/lorawan

- The module is `github.com/kaatinga/lorawan`. To move over, change the import path.
- The `backend` package (LoRaWAN Backend Interfaces and join server) is removed.
- An unknown MAC command ends the decoding: the commands before it are returned, and the bytes
  after it stay in its payload. They used to be read as further commands.
- `DevStatusAns` ignores the two reserved bits of the margin, which some devices do not clear
  (ported from the Rust version).
- Packages `keys` and `applayer/fragmentationv2` are new, ported from the Rust version. Its parity
  fragments suit devices with Semtech's LoRa Basics Modem, not TS004-2.0.0; ours follow the
  specification by default and offer both.
- A MAC command cut off at the end of the frame no longer hides the ones before it: they are
  returned together with the error.
- Encryption returns a new slice and never writes into the caller's.
- 2.4 GHz frequencies work in every MAC command and in the CFList, not only in `NewChannelReq`.
- `band`: errors in the tables of AS923, AU915, ISM2400, KR920 and US915 are corrected, and a
  negative index gives an error, not a panic.
- Reserved bits are ignored when a frame is read, and wrong bit masks in clock synchronization,
  multicast setup and firmware management are corrected.
- Dependencies are up to date.

## License

MIT, see [LICENSE](LICENSE). The original code is by Orne Brocaar and contributors.

LoRaWAN is a trademark of the LoRa Alliance.
