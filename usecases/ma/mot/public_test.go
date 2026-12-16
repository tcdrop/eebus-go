package mot

import (
	"github.com/enbility/eebus-go/api"
	"github.com/enbility/spine-go/model"
	"github.com/enbility/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *MaMOTSuite) Test_Temperature() {
	data, err := s.sut.Temperature(s.mockRemoteEntity, model.UnitOfMeasurementTypedegC)
	assert.NotNil(s.T(), err)
	assert.Equal(s.T(), 0.0, data)

	data, err = s.sut.Temperature(s.monitoredEntity, model.UnitOfMeasurementTypedegC)
	assert.NotNil(s.T(), err)
	assert.Equal(s.T(), 0.0, data)

	descData := &model.MeasurementDescriptionListDataType{
		MeasurementDescriptionData: []model.MeasurementDescriptionDataType{
			{
				MeasurementId:   util.Ptr(model.MeasurementIdType(0)),
				MeasurementType: util.Ptr(model.MeasurementTypeTypeTemperature),
				CommodityType:   util.Ptr(model.CommodityTypeTypeAir),
				ScopeType:       util.Ptr(model.ScopeTypeTypeOutsideAirTemperature),
				Unit:            util.Ptr(model.UnitOfMeasurementTypedegC),
			},
		},
	}

	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.monitoredEntity, model.FeatureTypeTypeMeasurement, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeMeasurementDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err = s.sut.Temperature(s.monitoredEntity, model.UnitOfMeasurementTypedegC)
	assert.NotNil(s.T(), err)
	assert.Equal(s.T(), 0.0, data)

	measData := &model.MeasurementListDataType{
		MeasurementData: []model.MeasurementDataType{
			{
				MeasurementId: util.Ptr(model.MeasurementIdType(0)),
				Value:         model.NewScaledNumberType(50),
			},
		},
	}

	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementListData, measData, nil, nil)
	assert.Nil(s.T(), fErr)

	// announced in degC, requested in degC (conversion math covered by internal.Test_ConvertTemperature)
	data, err = s.sut.Temperature(s.monitoredEntity, model.UnitOfMeasurementTypedegC)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 50.0, data)

	// requested in an unsupported unit
	_, err = s.sut.Temperature(s.monitoredEntity, model.UnitOfMeasurementTypeW)
	assert.ErrorIs(s.T(), err, api.ErrNotSupported)

	// announced in degF, requested in degC
	descData.MeasurementDescriptionData[0].Unit = util.Ptr(model.UnitOfMeasurementTypedegF)
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)

	fahrenheitData := &model.MeasurementListDataType{
		MeasurementData: []model.MeasurementDataType{
			{
				MeasurementId: util.Ptr(model.MeasurementIdType(0)),
				Value:         model.NewScaledNumberType(122),
			},
		},
	}

	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementListData, fahrenheitData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err = s.sut.Temperature(s.monitoredEntity, model.UnitOfMeasurementTypedegC)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), 50.0, data)

	// value state not normal means the value must be ignored
	invalidData := &model.MeasurementListDataType{
		MeasurementData: []model.MeasurementDataType{
			{
				MeasurementId: util.Ptr(model.MeasurementIdType(0)),
				Value:         model.NewScaledNumberType(50),
				ValueState:    util.Ptr(model.MeasurementValueStateTypeError),
			},
		},
	}

	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementListData, invalidData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err = s.sut.Temperature(s.monitoredEntity, model.UnitOfMeasurementTypedegC)
	assert.NotNil(s.T(), err)
	assert.Equal(s.T(), 0.0, data)
}

// a sensor announcing Kelvin is converted to the requested unit
func (s *MaMOTSuite) Test_Temperature_Kelvin() {
	descData := &model.MeasurementDescriptionListDataType{
		MeasurementDescriptionData: []model.MeasurementDescriptionDataType{
			{
				MeasurementId:   util.Ptr(model.MeasurementIdType(0)),
				MeasurementType: util.Ptr(model.MeasurementTypeTypeTemperature),
				CommodityType:   util.Ptr(model.CommodityTypeTypeAir),
				ScopeType:       util.Ptr(model.ScopeTypeTypeOutsideAirTemperature),
				Unit:            util.Ptr(model.UnitOfMeasurementTypeK),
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
				// 283.15 K as sent on the wire (number 28315, scale -2)
				Value: &model.ScaledNumberType{
					Number: util.Ptr(model.NumberType(28315)),
					Scale:  util.Ptr(model.ScaleType(-2)),
				},
			},
		},
	}
	_, fErr = rFeature.UpdateData(true, model.FunctionTypeMeasurementListData, measData, nil, nil)
	assert.Nil(s.T(), fErr)

	data, err := s.sut.Temperature(s.monitoredEntity, model.UnitOfMeasurementTypedegC)
	assert.Nil(s.T(), err)
	assert.InDelta(s.T(), 10.0, data, 1e-9)

	data, err = s.sut.Temperature(s.monitoredEntity, model.UnitOfMeasurementTypeK)
	assert.Nil(s.T(), err)
	assert.InDelta(s.T(), 283.15, data, 1e-9)
}
