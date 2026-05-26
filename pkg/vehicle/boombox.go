package vehicle

import (
	"context"

	"github.com/teslamotors/vehicle-command/pkg/protocol/protobuf/carserver"
)

// RemoteBoombox triggers one of the car's external speaker "fart" /
// boombox sounds via BLE. `sound` is an opaque uint32 enum identifying
// which sound to play — Tesla doesn't publish the catalogue and it
// shifts between firmware versions, so callers pass through whatever
// the operator picks.
func (v *Vehicle) RemoteBoombox(ctx context.Context, sound uint32) error {
	return v.executeCarServerAction(ctx,
		&carserver.Action_VehicleAction{
			VehicleAction: &carserver.VehicleAction{
				VehicleActionMsg: &carserver.VehicleAction_BoomboxAction{
					BoomboxAction: &carserver.BoomboxAction{
						Sound: sound,
					},
				},
			},
		})
}
