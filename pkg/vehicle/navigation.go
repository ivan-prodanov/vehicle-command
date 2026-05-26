package vehicle

import (
	"context"

	"github.com/teslamotors/vehicle-command/pkg/protocol/protobuf/carserver"
)

// Navigation commands. These wrap actions Tesla's BLE / CarServer protocol
// has supported on production cars for years but that this SDK didn't
// previously expose. Field numbers and message shapes were verified
// against the python-tesla-fleet-api descriptor; PR #443 in this repo
// already adds NavigationWaypointsRequest at the same slot we use here.

// NavigationRequest sets the on-screen nav destination by free-text
// search string — the car geocodes locally / via Tesla's cloud. Less
// precise than the GPS variants; mostly useful when the operator has a
// place name rather than coordinates. `order` follows the same
// REPLACE/PREPEND/APPEND semantics as the other nav routes.
func (v *Vehicle) NavigationRequest(ctx context.Context, destination string, order int32) error {
	return v.executeCarServerAction(ctx,
		&carserver.Action_VehicleAction{
			VehicleAction: &carserver.VehicleAction{
				VehicleActionMsg: &carserver.VehicleAction_NavigationRequest{
					NavigationRequest: &carserver.NavigationRequest{
						Destination: destination,
						Order:       order,
					},
				},
			},
		})
}

// NavigationGpsRequest sets the on-screen nav destination by raw GPS
// coordinates. `order` controls how the new destination interacts with
// any existing trip — REPLACE clears + sets fresh, PREPEND adds before
// the current first stop, APPEND adds at the end. Default order=REPLACE
// is what an operator clicking "Send to car" typically wants.
func (v *Vehicle) NavigationGpsRequest(ctx context.Context, lat, lon float64, order carserver.NavigationGpsRequest_RemoteNavTripOrder) error {
	return v.executeCarServerAction(ctx,
		&carserver.Action_VehicleAction{
			VehicleAction: &carserver.VehicleAction{
				VehicleActionMsg: &carserver.VehicleAction_NavigationGpsRequest{
					NavigationGpsRequest: &carserver.NavigationGpsRequest{
						Lat:   lat,
						Lon:   lon,
						Order: order,
					},
				},
			},
		})
}

// NavigationGpsDestinationRequest is NavigationGpsRequest with an added
// destination LABEL — the string shown on the car's nav UI ("Home",
// "Office", whatever). Coordinates still drive the actual routing.
func (v *Vehicle) NavigationGpsDestinationRequest(ctx context.Context, lat, lon float64, destination string, order carserver.NavigationGpsDestinationRequest_RemoteNavTripOrder) error {
	return v.executeCarServerAction(ctx,
		&carserver.Action_VehicleAction{
			VehicleAction: &carserver.VehicleAction{
				VehicleActionMsg: &carserver.VehicleAction_NavigationGpsDestinationRequest{
					NavigationGpsDestinationRequest: &carserver.NavigationGpsDestinationRequest{
						Lat:         lat,
						Lon:         lon,
						Destination: destination,
						Order:       order,
					},
				},
			},
		})
}

// NavigationWaypointsRequest sends a multi-stop trip plan. `waypoints`
// is a comma-separated string of Google Place IDs (per Tesla's wire
// format). tripPlanOptions is optional metadata — pass nil to use car-
// side defaults.
func (v *Vehicle) NavigationWaypointsRequest(ctx context.Context, waypoints string, tripPlanOptions *carserver.NavigationWaypointsRequest_TripPlanOptions) error {
	return v.executeCarServerAction(ctx,
		&carserver.Action_VehicleAction{
			VehicleAction: &carserver.VehicleAction{
				VehicleActionMsg: &carserver.VehicleAction_NavigationWaypointsRequest{
					NavigationWaypointsRequest: &carserver.NavigationWaypointsRequest{
						Waypoints:       waypoints,
						TripPlanOptions: tripPlanOptions,
					},
				},
			},
		})
}
