package internal

import (
	"github.com/enbility/eebus-go/api"
	"github.com/enbility/eebus-go/features/client"
	spineapi "github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/model"
)

// return the temperature measurement matching the filter, converted to the requested unit
//
// possible errors:
//   - ErrDataNotAvailable if no such value is (yet) available
//   - ErrDataInvalid if the currently available data is invalid and should be ignored
//   - ErrNotSupported if the requested unit is not a temperature unit
//   - and others
func TemperatureForFilter(
	localEntity spineapi.EntityLocalInterface,
	remoteEntity spineapi.EntityRemoteInterface,
	filter model.MeasurementDescriptionDataType,
	unit model.UnitOfMeasurementType,
) (float64, error) {
	measurement, err := client.NewMeasurement(localEntity, remoteEntity)
	if err != nil {
		return 0, err
	}

	// the temperature use cases (scenario 1) expect a single matching measurement
	// per entity; if a device reports more than one, the first one is used
	data, err := measurement.GetDataForFilter(filter)
	if err != nil || len(data) == 0 || data[0].Value == nil || data[0].MeasurementId == nil {
		return 0, api.ErrDataNotAvailable
	}

	if data[0].ValueState != nil && *data[0].ValueState != model.MeasurementValueStateTypeNormal {
		return 0, api.ErrDataInvalid
	}

	description, err := measurement.GetDescriptionForId(*data[0].MeasurementId)
	if err != nil || description.Unit == nil {
		return 0, api.ErrDataNotAvailable
	}

	return ConvertTemperature(data[0].Value.GetValue(), *description.Unit, unit)
}

// convert a temperature between degC, degF and K
//
// possible errors:
//   - ErrDataInvalid if the source unit is not a temperature unit
//   - ErrNotSupported if the requested unit is not a temperature unit
func ConvertTemperature(value float64, from, to model.UnitOfMeasurementType) (float64, error) {
	var celsius float64
	switch from {
	case model.UnitOfMeasurementTypedegC:
		celsius = value
	case model.UnitOfMeasurementTypedegF:
		celsius = (value - 32) * 5 / 9
	case model.UnitOfMeasurementTypeK:
		celsius = value - 273.15
	default:
		return 0, api.ErrDataInvalid
	}

	switch to {
	case model.UnitOfMeasurementTypedegC:
		return celsius, nil
	case model.UnitOfMeasurementTypedegF:
		return celsius*9/5 + 32, nil
	case model.UnitOfMeasurementTypeK:
		return celsius + 273.15, nil
	default:
		return 0, api.ErrNotSupported
	}
}
