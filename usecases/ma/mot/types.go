package mot

import (
	"github.com/enbility/eebus-go/api"
	"github.com/enbility/spine-go/model"
	"github.com/enbility/spine-go/util"
)

const (
	// Update of the list of remote entities supporting the Use Case
	//
	// Use `RemoteEntities` to get the current data
	UseCaseSupportUpdate api.EventType = "ma-mot-UseCaseSupportUpdate"

	// Outdoor air temperature data updated
	//
	// Use `Temperature` to get the current data
	//
	// Use Case MOT, Scenario 1
	DataUpdateTemperature api.EventType = "ma-mot-DataUpdateTemperature"
)

// the measurement description of the outdoor temperature, MOT Table 7
//
// used by both the data update event and the Temperature getter, so an event is
// only sent for data the getter can return
func outdoorTemperatureFilter() model.MeasurementDescriptionDataType {
	return model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypeTemperature),
		CommodityType:   util.Ptr(model.CommodityTypeTypeAir),
		ScopeType:       util.Ptr(model.ScopeTypeTypeOutsideAirTemperature),
	}
}
