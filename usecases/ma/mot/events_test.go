package mot

import (
	"github.com/enbility/eebus-go/api"
	spineapi "github.com/enbility/spine-go/api"
	"github.com/enbility/spine-go/model"
	"github.com/enbility/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *MaMOTSuite) Test_Events() {
	payload := spineapi.EventPayload{
		Entity: s.mockRemoteEntity,
	}
	s.sut.HandleEvent(payload)

	payload.Entity = s.monitoredEntity
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeEntityChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.ChangeType = spineapi.ElementChangeRemove
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeDataChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeDataChange
	payload.ChangeType = spineapi.ElementChangeUpdate
	payload.Data = util.Ptr(model.MeasurementDescriptionListDataType{})
	s.sut.HandleEvent(payload)

	payload.Data = util.Ptr(model.MeasurementListDataType{})
	s.sut.HandleEvent(payload)

	payload.Data = util.Ptr(model.NodeManagementUseCaseDataType{})
	s.sut.HandleEvent(payload)
}

func (s *MaMOTSuite) Test_Failures() {
	s.sut.deviceConnected(s.mockRemoteEntity)

	s.sut.deviceMeasurementDescriptionDataUpdate(s.mockRemoteEntity)
}

func (s *MaMOTSuite) Test_deviceMeasurementDataUpdate() {
	payload := spineapi.EventPayload{
		Ski:    remoteSki,
		Device: s.remoteDevice,
		Entity: s.monitoredEntity,
	}
	s.sut.deviceMeasurementDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	s.setOutdoorTemperatureDescription(util.Ptr(model.CommodityTypeTypeAir))

	s.sut.deviceMeasurementDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	payload.Data = outdoorTemperatureData(50)

	s.sut.deviceMeasurementDataUpdate(payload)
	assert.True(s.T(), s.eventCalled)
}

// the event and the Temperature getter use the same filter: a description without
// commodityType (mandatory per MOT Table 7) triggers no event and no value
func (s *MaMOTSuite) Test_deviceMeasurementDataUpdate_MissingCommodityType() {
	s.setOutdoorTemperatureDescription(nil)

	payload := spineapi.EventPayload{
		Ski:    remoteSki,
		Device: s.remoteDevice,
		Entity: s.monitoredEntity,
		Data:   outdoorTemperatureData(50),
	}
	s.sut.deviceMeasurementDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	_, err := s.sut.Temperature(s.monitoredEntity, model.UnitOfMeasurementTypedegC)
	assert.ErrorIs(s.T(), err, api.ErrDataNotAvailable)
}

// data updates are only processed for entities that announced scenario 1
func (s *MaMOTSuite) Test_HandleEvent_ScenarioGate() {
	s.setOutdoorTemperatureDescription(util.Ptr(model.CommodityTypeTypeAir))

	payload := spineapi.EventPayload{
		Ski:        remoteSki,
		Device:     s.remoteDevice,
		Entity:     s.monitoredEntity,
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data:       outdoorTemperatureData(50),
	}
	s.sut.HandleEvent(payload)
	assert.False(s.T(), s.eventCalled)

	s.setUpUseCaseScenarios()
	// announcing the scenario sends a UseCaseSupportUpdate event, only count the data event
	s.eventCalled = false

	s.sut.HandleEvent(payload)
	assert.True(s.T(), s.eventCalled)
}

// helper

func (s *MaMOTSuite) setOutdoorTemperatureDescription(commodity *model.CommodityTypeType) {
	descData := &model.MeasurementDescriptionListDataType{
		MeasurementDescriptionData: []model.MeasurementDescriptionDataType{
			{
				MeasurementId:   util.Ptr(model.MeasurementIdType(0)),
				MeasurementType: util.Ptr(model.MeasurementTypeTypeTemperature),
				CommodityType:   commodity,
				ScopeType:       util.Ptr(model.ScopeTypeTypeOutsideAirTemperature),
				Unit:            util.Ptr(model.UnitOfMeasurementTypedegC),
			},
		},
	}

	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.monitoredEntity, model.FeatureTypeTypeMeasurement, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeMeasurementDescriptionListData, descData, nil, nil)
	assert.Nil(s.T(), fErr)
}

func outdoorTemperatureData(value float64) *model.MeasurementListDataType {
	return &model.MeasurementListDataType{
		MeasurementData: []model.MeasurementDataType{
			{
				MeasurementId: util.Ptr(model.MeasurementIdType(0)),
				Value:         model.NewScaledNumberType(value),
			},
		},
	}
}

// announce MOT scenario 1 for the monitored entity, as the remote device does
// in its NodeManagementUseCaseData
func (s *MaMOTSuite) setUpUseCaseScenarios() {
	address := &model.FeatureAddressType{
		Device:  s.monitoredEntity.Device().Address(),
		Entity:  []model.AddressEntityType{0},
		Feature: util.Ptr(model.AddressFeatureType(0)),
	}
	nodeFeature := s.remoteDevice.FeatureByAddress(address)
	assert.NotNil(s.T(), nodeFeature)

	data := &model.NodeManagementUseCaseDataType{}
	data.AddUseCaseSupport(
		model.FeatureAddressType{},
		model.UseCaseActorTypeOutdoorTemperatureSensor,
		model.UseCaseNameTypeMonitoringOfOutdoorTemperature,
		"1.0.0",
		"release",
		true,
		[]model.UseCaseScenarioSupportType{1})
	_, fErr := nodeFeature.UpdateData(true, model.FunctionTypeNodeManagementUseCaseData, data, nil, nil)
	assert.Nil(s.T(), fErr)

	s.sut.UseCaseBase.HandleEvent(spineapi.EventPayload{
		Device:     s.remoteDevice,
		Entity:     s.monitoredEntity,
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data:       &model.NodeManagementUseCaseDataType{},
	})
	assert.True(s.T(), s.sut.IsScenarioAvailableAtEntity(s.monitoredEntity, 1))
}
