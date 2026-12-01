package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMetricsResponse *****
type collectiveCommunicationsMetricsResponse struct {
	validation
	obj                    *otg.CollectiveCommunicationsMetricsResponse
	marshaller             marshalCollectiveCommunicationsMetricsResponse
	unMarshaller           unMarshalCollectiveCommunicationsMetricsResponse
	singleCollectiveHolder CollectiveCommunicationsSingleCollectiveMetricsResponse
	mixOfCollectivesHolder CollectiveCommunicationsMixOfCollectivesMetricsResponse
}

func NewCollectiveCommunicationsMetricsResponse() CollectiveCommunicationsMetricsResponse {
	obj := collectiveCommunicationsMetricsResponse{obj: &otg.CollectiveCommunicationsMetricsResponse{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMetricsResponse) msg() *otg.CollectiveCommunicationsMetricsResponse {
	return obj.obj
}

func (obj *collectiveCommunicationsMetricsResponse) setMsg(msg *otg.CollectiveCommunicationsMetricsResponse) CollectiveCommunicationsMetricsResponse {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMetricsResponse struct {
	obj *collectiveCommunicationsMetricsResponse
}

type marshalCollectiveCommunicationsMetricsResponse interface {
	// ToProto marshals CollectiveCommunicationsMetricsResponse to protobuf object *otg.CollectiveCommunicationsMetricsResponse
	ToProto() (*otg.CollectiveCommunicationsMetricsResponse, error)
	// ToPbText marshals CollectiveCommunicationsMetricsResponse to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMetricsResponse to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMetricsResponse to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMetricsResponse struct {
	obj *collectiveCommunicationsMetricsResponse
}

type unMarshalCollectiveCommunicationsMetricsResponse interface {
	// FromProto unmarshals CollectiveCommunicationsMetricsResponse from protobuf object *otg.CollectiveCommunicationsMetricsResponse
	FromProto(msg *otg.CollectiveCommunicationsMetricsResponse) (CollectiveCommunicationsMetricsResponse, error)
	// FromPbText unmarshals CollectiveCommunicationsMetricsResponse from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMetricsResponse from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMetricsResponse from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMetricsResponse) Marshal() marshalCollectiveCommunicationsMetricsResponse {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMetricsResponse{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMetricsResponse) Unmarshal() unMarshalCollectiveCommunicationsMetricsResponse {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMetricsResponse{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMetricsResponse) ToProto() (*otg.CollectiveCommunicationsMetricsResponse, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMetricsResponse) FromProto(msg *otg.CollectiveCommunicationsMetricsResponse) (CollectiveCommunicationsMetricsResponse, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMetricsResponse) ToPbText() (string, error) {
	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return "", vErr
	}
	protoMarshal, err := proto.Marshal(m.obj.msg())
	if err != nil {
		return "", err
	}
	return string(protoMarshal), nil
}

func (m *unMarshalcollectiveCommunicationsMetricsResponse) FromPbText(value string) error {
	retObj := proto.Unmarshal([]byte(value), m.obj.msg())
	if retObj != nil {
		return retObj
	}
	m.obj.setNil()
	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return retObj
}

func (m *marshalcollectiveCommunicationsMetricsResponse) ToYaml() (string, error) {
	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return "", vErr
	}
	opts := protojson.MarshalOptions{
		UseProtoNames:   true,
		AllowPartial:    true,
		EmitUnpopulated: false,
	}
	data, err := opts.Marshal(m.obj.msg())
	if err != nil {
		return "", err
	}
	data, err = yaml.JSONToYAML(data)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (m *unMarshalcollectiveCommunicationsMetricsResponse) FromYaml(value string) error {
	if value == "" {
		value = "{}"
	}
	data, err := yaml.YAMLToJSON([]byte(value))
	if err != nil {
		return err
	}
	opts := protojson.UnmarshalOptions{
		AllowPartial:   true,
		DiscardUnknown: false,
	}
	uError := opts.Unmarshal([]byte(data), m.obj.msg())
	if uError != nil {
		return fmt.Errorf("unmarshal error %s", strings.Replace(
			uError.Error(), "\u00a0", " ", -1)[7:])
	}
	m.obj.setNil()
	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return nil
}

func (m *marshalcollectiveCommunicationsMetricsResponse) ToJson() (string, error) {
	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return "", vErr
	}
	opts := protojson.MarshalOptions{
		UseProtoNames:   true,
		AllowPartial:    true,
		EmitUnpopulated: false,
		Indent:          "  ",
	}
	data, err := opts.Marshal(m.obj.msg())
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (m *unMarshalcollectiveCommunicationsMetricsResponse) FromJson(value string) error {
	opts := protojson.UnmarshalOptions{
		AllowPartial:   true,
		DiscardUnknown: false,
	}
	if value == "" {
		value = "{}"
	}
	uError := opts.Unmarshal([]byte(value), m.obj.msg())
	if uError != nil {
		return fmt.Errorf("unmarshal error %s", strings.Replace(
			uError.Error(), "\u00a0", " ", -1)[7:])
	}
	m.obj.setNil()
	err := m.obj.validateToAndFrom()
	if err != nil {
		return err
	}
	return nil
}

func (obj *collectiveCommunicationsMetricsResponse) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMetricsResponse) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMetricsResponse) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMetricsResponse) Clone() (CollectiveCommunicationsMetricsResponse, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMetricsResponse()
	data, err := proto.Marshal(obj.msg())
	if err != nil {
		return nil, err
	}
	pbErr := proto.Unmarshal(data, newObj.msg())
	if pbErr != nil {
		return nil, pbErr
	}
	return newObj, nil
}

func (obj *collectiveCommunicationsMetricsResponse) setNil() {
	obj.singleCollectiveHolder = nil
	obj.mixOfCollectivesHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsMetricsResponse is response containing Collective Communications metrics of the chosen type.
type CollectiveCommunicationsMetricsResponse interface {
	Validation
	// msg marshals CollectiveCommunicationsMetricsResponse to protobuf object *otg.CollectiveCommunicationsMetricsResponse
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMetricsResponse
	// setMsg unmarshals CollectiveCommunicationsMetricsResponse from protobuf object *otg.CollectiveCommunicationsMetricsResponse
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMetricsResponse) CollectiveCommunicationsMetricsResponse
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMetricsResponse
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMetricsResponse
	// validate validates CollectiveCommunicationsMetricsResponse
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMetricsResponse, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsMetricsResponseChoiceEnum, set in CollectiveCommunicationsMetricsResponse
	Choice() CollectiveCommunicationsMetricsResponseChoiceEnum
	// setChoice assigns CollectiveCommunicationsMetricsResponseChoiceEnum provided by user to CollectiveCommunicationsMetricsResponse
	setChoice(value CollectiveCommunicationsMetricsResponseChoiceEnum) CollectiveCommunicationsMetricsResponse
	// SingleCollective returns CollectiveCommunicationsSingleCollectiveMetricsResponse, set in CollectiveCommunicationsMetricsResponse.
	// CollectiveCommunicationsSingleCollectiveMetricsResponse is response containing Single Collective metrics of the chosen type.
	SingleCollective() CollectiveCommunicationsSingleCollectiveMetricsResponse
	// SetSingleCollective assigns CollectiveCommunicationsSingleCollectiveMetricsResponse provided by user to CollectiveCommunicationsMetricsResponse.
	// CollectiveCommunicationsSingleCollectiveMetricsResponse is response containing Single Collective metrics of the chosen type.
	SetSingleCollective(value CollectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsMetricsResponse
	// HasSingleCollective checks if SingleCollective has been set in CollectiveCommunicationsMetricsResponse
	HasSingleCollective() bool
	// MixOfCollectives returns CollectiveCommunicationsMixOfCollectivesMetricsResponse, set in CollectiveCommunicationsMetricsResponse.
	// CollectiveCommunicationsMixOfCollectivesMetricsResponse is response containing Mix of Collectives metrics of the chosen type.
	MixOfCollectives() CollectiveCommunicationsMixOfCollectivesMetricsResponse
	// SetMixOfCollectives assigns CollectiveCommunicationsMixOfCollectivesMetricsResponse provided by user to CollectiveCommunicationsMetricsResponse.
	// CollectiveCommunicationsMixOfCollectivesMetricsResponse is response containing Mix of Collectives metrics of the chosen type.
	SetMixOfCollectives(value CollectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMetricsResponse
	// HasMixOfCollectives checks if MixOfCollectives has been set in CollectiveCommunicationsMetricsResponse
	HasMixOfCollectives() bool
	setNil()
}

type CollectiveCommunicationsMetricsResponseChoiceEnum string

// Enum of Choice on CollectiveCommunicationsMetricsResponse
var CollectiveCommunicationsMetricsResponseChoice = struct {
	SINGLE_COLLECTIVE  CollectiveCommunicationsMetricsResponseChoiceEnum
	MIX_OF_COLLECTIVES CollectiveCommunicationsMetricsResponseChoiceEnum
}{
	SINGLE_COLLECTIVE:  CollectiveCommunicationsMetricsResponseChoiceEnum("single_collective"),
	MIX_OF_COLLECTIVES: CollectiveCommunicationsMetricsResponseChoiceEnum("mix_of_collectives"),
}

func (obj *collectiveCommunicationsMetricsResponse) Choice() CollectiveCommunicationsMetricsResponseChoiceEnum {
	return CollectiveCommunicationsMetricsResponseChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *collectiveCommunicationsMetricsResponse) setChoice(value CollectiveCommunicationsMetricsResponseChoiceEnum) CollectiveCommunicationsMetricsResponse {
	intValue, ok := otg.CollectiveCommunicationsMetricsResponse_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsMetricsResponseChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsMetricsResponse_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.MixOfCollectives = nil
	obj.mixOfCollectivesHolder = nil
	obj.obj.SingleCollective = nil
	obj.singleCollectiveHolder = nil

	if value == CollectiveCommunicationsMetricsResponseChoice.SINGLE_COLLECTIVE {
		obj.obj.SingleCollective = NewCollectiveCommunicationsSingleCollectiveMetricsResponse().msg()
	}

	if value == CollectiveCommunicationsMetricsResponseChoice.MIX_OF_COLLECTIVES {
		obj.obj.MixOfCollectives = NewCollectiveCommunicationsMixOfCollectivesMetricsResponse().msg()
	}

	return obj
}

// description is TBD
// SingleCollective returns a CollectiveCommunicationsSingleCollectiveMetricsResponse
func (obj *collectiveCommunicationsMetricsResponse) SingleCollective() CollectiveCommunicationsSingleCollectiveMetricsResponse {
	if obj.obj.SingleCollective == nil {
		obj.setChoice(CollectiveCommunicationsMetricsResponseChoice.SINGLE_COLLECTIVE)
	}
	if obj.singleCollectiveHolder == nil {
		obj.singleCollectiveHolder = &collectiveCommunicationsSingleCollectiveMetricsResponse{obj: obj.obj.SingleCollective}
	}
	return obj.singleCollectiveHolder
}

// description is TBD
// SingleCollective returns a CollectiveCommunicationsSingleCollectiveMetricsResponse
func (obj *collectiveCommunicationsMetricsResponse) HasSingleCollective() bool {
	return obj.obj.SingleCollective != nil
}

// description is TBD
// SetSingleCollective sets the CollectiveCommunicationsSingleCollectiveMetricsResponse value in the CollectiveCommunicationsMetricsResponse object
func (obj *collectiveCommunicationsMetricsResponse) SetSingleCollective(value CollectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsMetricsResponse {
	obj.setChoice(CollectiveCommunicationsMetricsResponseChoice.SINGLE_COLLECTIVE)
	obj.singleCollectiveHolder = nil
	obj.obj.SingleCollective = value.msg()

	return obj
}

// description is TBD
// MixOfCollectives returns a CollectiveCommunicationsMixOfCollectivesMetricsResponse
func (obj *collectiveCommunicationsMetricsResponse) MixOfCollectives() CollectiveCommunicationsMixOfCollectivesMetricsResponse {
	if obj.obj.MixOfCollectives == nil {
		obj.setChoice(CollectiveCommunicationsMetricsResponseChoice.MIX_OF_COLLECTIVES)
	}
	if obj.mixOfCollectivesHolder == nil {
		obj.mixOfCollectivesHolder = &collectiveCommunicationsMixOfCollectivesMetricsResponse{obj: obj.obj.MixOfCollectives}
	}
	return obj.mixOfCollectivesHolder
}

// description is TBD
// MixOfCollectives returns a CollectiveCommunicationsMixOfCollectivesMetricsResponse
func (obj *collectiveCommunicationsMetricsResponse) HasMixOfCollectives() bool {
	return obj.obj.MixOfCollectives != nil
}

// description is TBD
// SetMixOfCollectives sets the CollectiveCommunicationsMixOfCollectivesMetricsResponse value in the CollectiveCommunicationsMetricsResponse object
func (obj *collectiveCommunicationsMetricsResponse) SetMixOfCollectives(value CollectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMetricsResponse {
	obj.setChoice(CollectiveCommunicationsMetricsResponseChoice.MIX_OF_COLLECTIVES)
	obj.mixOfCollectivesHolder = nil
	obj.obj.MixOfCollectives = value.msg()

	return obj
}

func (obj *collectiveCommunicationsMetricsResponse) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsMetricsResponse")
	}

	if obj.obj.SingleCollective != nil {

		obj.SingleCollective().validateObj(vObj, set_default)
	}

	if obj.obj.MixOfCollectives != nil {

		obj.MixOfCollectives().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsMetricsResponse) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsMetricsResponseChoiceEnum

	if obj.obj.SingleCollective != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMetricsResponseChoice.SINGLE_COLLECTIVE
	}

	if obj.obj.MixOfCollectives != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMetricsResponseChoice.MIX_OF_COLLECTIVES
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsMetricsResponse")
			}
		} else {
			intVal := otg.CollectiveCommunicationsMetricsResponse_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsMetricsResponse_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
