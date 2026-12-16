package mdt

import (
	"github.com/enbility/eebus-go/api"
	internal "github.com/enbility/eebus-go/usecases/internal"
	spineapi "github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/model"
	"github.com/enbility/spine-go/util"
)

// Scenario 1

// return the domestic hot water temperature converted to the requested unit
//
// the DHW circuit may announce the temperature in degC, degF or K; the value is
// converted to the requested unit (one of degC, degF, K)
//
// possible errors:
//   - ErrDataNotAvailable if no such value is (yet) available
//   - ErrDataInvalid if the currently available data is invalid and should be ignored
//   - ErrNotSupported if the requested unit is not a supported temperature unit
//   - and others
func (e *MDT) Temperature(entity spineapi.EntityRemoteInterface, unit model.UnitOfMeasurementType) (float64, error) {
	if !e.IsCompatibleEntityType(entity) {
		return 0, api.ErrNoCompatibleEntity
	}

	filter := model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypeTemperature),
		CommodityType:   util.Ptr(model.CommodityTypeTypeDomestichotwater),
		ScopeType:       util.Ptr(model.ScopeTypeTypeDhwTemperature),
	}

	return internal.TemperatureForFilter(e.LocalEntity, entity, filter, unit)
}
