package ble

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-ble/ble"
	"github.com/go-ble/ble/linux"
	"github.com/go-ble/ble/linux/hci/cmd"
)

func IsAdapterError(err error) bool {
	return strings.Contains(err.Error(), "operation not permitted")
}

func AdapterErrorHelpMessage(err error) string {
	// The underlying BLE package calls HCIDEVDOWN on the BLE device, presumably as a
	// heavy-handed way of dealing with devices that are in a bad state.
	return "Failed to initialize BLE adapter: \n\t" + err.Error() + "\n" +
		"Try again after granting this application CAP_NET_ADMIN or running with root:\n\n" +
		"\tsudo setcap 'cap_net_admin=eip' \"$(which " + os.Args[0] + ")\""
}

const bleTimeout = 20 * time.Second

// TODO: Depending on the model and state, BLE advertisements come every 20ms or every 150ms.

var scanParams = cmd.LESetScanParameters{
	LEScanType:           1,    // Active scanning
	LEScanInterval:       0x10, // 10ms
	LEScanWindow:         0x10, // 10ms
	OwnAddressType:       0,    // Static
	ScanningFilterPolicy: 2,    // Basic filtered
}

// connParams overrides go-ble's default LECreateConnection parameters
// (linux/hci/params.go): a 7.5ms connection interval and — critically — a
// 720ms Supervision Timeout. That 720ms is far too aggressive for the Tesla
// VCSEC link: a sub-second RF / radio-nap gap in packets tears the connection
// down, which surfaced as the phone↔car (via the Pi forwarder) session dropping
// every ~30-45s (a write failing with "closed pipe" → exchange 502 → reconnect).
// A ~5s Supervision Timeout plus a relaxed 30-50ms interval let the link ride
// out those gaps. go-ble's Dial() fills in PeerAddress/PeerAddressType from the
// scan target at connect time (linux/hci/gap.go), so leaving them zero is fine;
// the initiator scan interval/window stay at the go-ble default.
var connParams = cmd.LECreateConnection{
	LEScanInterval:        0x0004, // go-ble default (initiator scan)
	LEScanWindow:          0x0004, // go-ble default
	InitiatorFilterPolicy: 0x00,   // do not use white list
	OwnAddressType:        0x00,   // public
	ConnIntervalMin:       0x0018, // 30ms  (24 * 1.25ms) — was 0x0006 = 7.5ms
	ConnIntervalMax:       0x0028, // 50ms  (40 * 1.25ms)
	ConnLatency:           0x0000, // no slave latency
	SupervisionTimeout:    0x01F4, // 5000ms (500 * 10ms) — was 0x0048 = 720ms
	MinimumCELength:       0x0000,
	MaximumCELength:       0x0000,
}

func newAdapter(id *string) (ble.Device, error) {
	opts := []ble.Option{
		ble.OptDialerTimeout(bleTimeout),
		ble.OptListenerTimeout(bleTimeout),
		ble.OptScanParams(scanParams),
		ble.OptConnParams(connParams),
	}
	if id != nil && *id != "" {
		if !strings.HasPrefix(*id, "hci") {
			return nil, ErrAdapterInvalidID
		}
		hciStr := strings.TrimPrefix(*id, "hci")
		hciID, err := strconv.Atoi(hciStr)
		if err != nil || hciID < 0 || hciID > 15 {
			return nil, ErrAdapterInvalidID
		}
		opts = append(opts, ble.OptDeviceID(hciID))
	}

	device, err := linux.NewDeviceWithName("vehicle-command", opts...)
	if err != nil {
		return nil, err
	}
	return device, nil
}
