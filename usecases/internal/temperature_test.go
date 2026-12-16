package internal

import (
	"github.com/enbility/eebus-go/api"
	"github.com/enbility/spine-go/model"
	"github.com/enbility/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *InternalSuite) Test_TemperatureForFilter() {
	filter := model.MeasurementDescriptionDataType{
		MeasurementType: util.Ptr(model.MeasurementTypeTypeTemperature),
		CommodityType:   util.Ptr(model.CommodityTypeTypeAir),
		ScopeType:       util.Ptr(model.ScopeTypeTypeRoomAirTemperature),
	}

	data, err := TemperatureForFilter(s.localEntity, nil, filter, model.UnitOfMeasurementTypedegC)
	assert.NotNil(s.T(), err)
	assert.Equal(s.T(), 0.0, data)

	data, err = TemperatureForFilter(s.localEntity, s.monitoredEntity, filter, model.UnitOfMeasurementTypedegC)
	assert.NotNil(s.T(), err)
	assert.Equal(s.T(), 0.0, data)

	descData := &model.MeasurementDescriptionListDataType{
		MeasurementDescriptionData: []model.MeasurementDescriptionDataType{
			{
				MeasurementId:   util.Ptr(model.MeasurementIdType(0)),
				MeasurementType: util.Ptr(model.MeasurementTypeTypeTemperature),
				CommodityType:   util.Ptr(model.CommodityTypeTypeAir),
				ScopeType:       util.Ptr(model.ScopeTypeTypeRoomAirTemperature),
			},
		},
	}

	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.monitoredEntity, model.FeatureTypeTypeMeasurement, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeMeasurementDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	measData := &model.MeasurementListDataType{
		MeasurementData: []model.MeasurementDataType{
			{
				MeasurementId: util.Ptr(model.MeasurementIdType(0)),
				Value:         model.NewScaledNumberType(21.5),
			},
		},
	}
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementListData, measData, nil, nil)
	assert.Nil(s.T(), fErr)

	// description without unit
	_, err = TemperatureForFilter(s.localEntity, s.monitoredEntity, filter, model.UnitOfMeasurementTypedegC)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	descData.MeasurementDescriptionData[0].Unit = util.Ptr(model.UnitOfMeasurementTypedegC)
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err = TemperatureForFilter(s.localEntity, s.monitoredEntity, filter, model.UnitOfMeasurementTypedegC)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 21.5, data)

	// another scope does not match
	otherFilter := filter
	otherFilter.ScopeType = util.Ptr(model.ScopeTypeTypeOutsideAirTemperature)
	_, err = TemperatureForFilter(s.localEntity, s.monitoredEntity, otherFilter, model.UnitOfMeasurementTypedegC)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)

	// value state not normal means the value must be ignored
	measData.MeasurementData[0].ValueState = util.Ptr(model.MeasurementValueStateTypeOutofrange)
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementListData, measData, nil, nil)
	assert.Nil(s.T(), fErr)

	_, err = TemperatureForFilter(s.localEntity, s.monitoredEntity, filter, model.UnitOfMeasurementTypedegC)
	assert.ErrorIs(s.T(), err, api.ErrDataInvalid)
}

func (s *InternalSuite) Test_ConvertTemperature() {
	tc := []struct {
		from, to model.UnitOfMeasurementType
		in, out  float64
		err      error
	}{
		{model.UnitOfMeasurementTypedegC, model.UnitOfMeasurementTypedegC, 50, 50, nil},
		{model.UnitOfMeasurementTypedegC, model.UnitOfMeasurementTypedegF, 50, 122, nil},
		{model.UnitOfMeasurementTypedegC, model.UnitOfMeasurementTypeK, 0, 273.15, nil},
		{model.UnitOfMeasurementTypedegF, model.UnitOfMeasurementTypedegC, 122, 50, nil},
		{model.UnitOfMeasurementTypeK, model.UnitOfMeasurementTypedegC, 273.15, 0, nil},
		{model.UnitOfMeasurementTypeW, model.UnitOfMeasurementTypedegC, 1, 0, api.ErrDataInvalid},
		{model.UnitOfMeasurementTypedegC, model.UnitOfMeasurementTypeW, 1, 0, api.ErrNotSupported},
	}

	for _, tc := range tc {
		out, err := ConvertTemperature(tc.in, tc.from, tc.to)
		if tc.err != nil {
			assert.ErrorIs(s.T(), err, tc.err)
			continue
		}
		assert.Nil(s.T(), err)
		assert.InDelta(s.T(), tc.out, out, 1e-9)
	}
}
