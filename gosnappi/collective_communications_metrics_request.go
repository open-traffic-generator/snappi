package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMetricsRequest *****
type collectiveCommunicationsMetricsRequest struct {
	validation
	obj                    *otg.CollectiveCommunicationsMetricsRequest
	marshaller             marshalCollectiveCommunicationsMetricsRequest
	unMarshaller           unMarshalCollectiveCommunicationsMetricsRequest
	singleCollectiveHolder CollectiveCommunicationsSingleCollectiveMetricsRequest
	mixOfCollectivesHolder CollectiveCommunicationsMixOfCollectivesMetricsRequest
}

func NewCollectiveCommunicationsMetricsRequest() CollectiveCommunicationsMetricsRequest {
	obj := collectiveCommunicationsMetricsRequest{obj: &otg.CollectiveCommunicationsMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMetricsRequest) msg() *otg.CollectiveCommunicationsMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsMetricsRequest) CollectiveCommunicationsMetricsRequest {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMetricsRequest struct {
	obj *collectiveCommunicationsMetricsRequest
}

type marshalCollectiveCommunicationsMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsMetricsRequest to protobuf object *otg.CollectiveCommunicationsMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMetricsRequest struct {
	obj *collectiveCommunicationsMetricsRequest
}

type unMarshalCollectiveCommunicationsMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsMetricsRequest from protobuf object *otg.CollectiveCommunicationsMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsMetricsRequest) (CollectiveCommunicationsMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMetricsRequest) Marshal() marshalCollectiveCommunicationsMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMetricsRequest) ToProto() (*otg.CollectiveCommunicationsMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsMetricsRequest) (CollectiveCommunicationsMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMetricsRequest) Clone() (CollectiveCommunicationsMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMetricsRequest()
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

func (obj *collectiveCommunicationsMetricsRequest) setNil() {
	obj.singleCollectiveHolder = nil
	obj.mixOfCollectivesHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsMetricsRequest is request to the traffic generator for Collective Communications metrics of a chosen type.
type CollectiveCommunicationsMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsMetricsRequest to protobuf object *otg.CollectiveCommunicationsMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsMetricsRequest from protobuf object *otg.CollectiveCommunicationsMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMetricsRequest) CollectiveCommunicationsMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMetricsRequest
	// validate validates CollectiveCommunicationsMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsMetricsRequestChoiceEnum, set in CollectiveCommunicationsMetricsRequest
	Choice() CollectiveCommunicationsMetricsRequestChoiceEnum
	// setChoice assigns CollectiveCommunicationsMetricsRequestChoiceEnum provided by user to CollectiveCommunicationsMetricsRequest
	setChoice(value CollectiveCommunicationsMetricsRequestChoiceEnum) CollectiveCommunicationsMetricsRequest
	// SingleCollective returns CollectiveCommunicationsSingleCollectiveMetricsRequest, set in CollectiveCommunicationsMetricsRequest.
	// CollectiveCommunicationsSingleCollectiveMetricsRequest is request for metrics from a Collective Communication Benchmark run with a single collective.
	SingleCollective() CollectiveCommunicationsSingleCollectiveMetricsRequest
	// SetSingleCollective assigns CollectiveCommunicationsSingleCollectiveMetricsRequest provided by user to CollectiveCommunicationsMetricsRequest.
	// CollectiveCommunicationsSingleCollectiveMetricsRequest is request for metrics from a Collective Communication Benchmark run with a single collective.
	SetSingleCollective(value CollectiveCommunicationsSingleCollectiveMetricsRequest) CollectiveCommunicationsMetricsRequest
	// HasSingleCollective checks if SingleCollective has been set in CollectiveCommunicationsMetricsRequest
	HasSingleCollective() bool
	// MixOfCollectives returns CollectiveCommunicationsMixOfCollectivesMetricsRequest, set in CollectiveCommunicationsMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesMetricsRequest is request for metrics from a Collective Communication Benchmark run with a mix of collectives.
	MixOfCollectives() CollectiveCommunicationsMixOfCollectivesMetricsRequest
	// SetMixOfCollectives assigns CollectiveCommunicationsMixOfCollectivesMetricsRequest provided by user to CollectiveCommunicationsMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesMetricsRequest is request for metrics from a Collective Communication Benchmark run with a mix of collectives.
	SetMixOfCollectives(value CollectiveCommunicationsMixOfCollectivesMetricsRequest) CollectiveCommunicationsMetricsRequest
	// HasMixOfCollectives checks if MixOfCollectives has been set in CollectiveCommunicationsMetricsRequest
	HasMixOfCollectives() bool
	setNil()
}

type CollectiveCommunicationsMetricsRequestChoiceEnum string

// Enum of Choice on CollectiveCommunicationsMetricsRequest
var CollectiveCommunicationsMetricsRequestChoice = struct {
	SINGLE_COLLECTIVE  CollectiveCommunicationsMetricsRequestChoiceEnum
	MIX_OF_COLLECTIVES CollectiveCommunicationsMetricsRequestChoiceEnum
}{
	SINGLE_COLLECTIVE:  CollectiveCommunicationsMetricsRequestChoiceEnum("single_collective"),
	MIX_OF_COLLECTIVES: CollectiveCommunicationsMetricsRequestChoiceEnum("mix_of_collectives"),
}

func (obj *collectiveCommunicationsMetricsRequest) Choice() CollectiveCommunicationsMetricsRequestChoiceEnum {
	return CollectiveCommunicationsMetricsRequestChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *collectiveCommunicationsMetricsRequest) setChoice(value CollectiveCommunicationsMetricsRequestChoiceEnum) CollectiveCommunicationsMetricsRequest {
	intValue, ok := otg.CollectiveCommunicationsMetricsRequest_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsMetricsRequestChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsMetricsRequest_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.MixOfCollectives = nil
	obj.mixOfCollectivesHolder = nil
	obj.obj.SingleCollective = nil
	obj.singleCollectiveHolder = nil

	if value == CollectiveCommunicationsMetricsRequestChoice.SINGLE_COLLECTIVE {
		obj.obj.SingleCollective = NewCollectiveCommunicationsSingleCollectiveMetricsRequest().msg()
	}

	if value == CollectiveCommunicationsMetricsRequestChoice.MIX_OF_COLLECTIVES {
		obj.obj.MixOfCollectives = NewCollectiveCommunicationsMixOfCollectivesMetricsRequest().msg()
	}

	return obj
}

// description is TBD
// SingleCollective returns a CollectiveCommunicationsSingleCollectiveMetricsRequest
func (obj *collectiveCommunicationsMetricsRequest) SingleCollective() CollectiveCommunicationsSingleCollectiveMetricsRequest {
	if obj.obj.SingleCollective == nil {
		obj.setChoice(CollectiveCommunicationsMetricsRequestChoice.SINGLE_COLLECTIVE)
	}
	if obj.singleCollectiveHolder == nil {
		obj.singleCollectiveHolder = &collectiveCommunicationsSingleCollectiveMetricsRequest{obj: obj.obj.SingleCollective}
	}
	return obj.singleCollectiveHolder
}

// description is TBD
// SingleCollective returns a CollectiveCommunicationsSingleCollectiveMetricsRequest
func (obj *collectiveCommunicationsMetricsRequest) HasSingleCollective() bool {
	return obj.obj.SingleCollective != nil
}

// description is TBD
// SetSingleCollective sets the CollectiveCommunicationsSingleCollectiveMetricsRequest value in the CollectiveCommunicationsMetricsRequest object
func (obj *collectiveCommunicationsMetricsRequest) SetSingleCollective(value CollectiveCommunicationsSingleCollectiveMetricsRequest) CollectiveCommunicationsMetricsRequest {
	obj.setChoice(CollectiveCommunicationsMetricsRequestChoice.SINGLE_COLLECTIVE)
	obj.singleCollectiveHolder = nil
	obj.obj.SingleCollective = value.msg()

	return obj
}

// description is TBD
// MixOfCollectives returns a CollectiveCommunicationsMixOfCollectivesMetricsRequest
func (obj *collectiveCommunicationsMetricsRequest) MixOfCollectives() CollectiveCommunicationsMixOfCollectivesMetricsRequest {
	if obj.obj.MixOfCollectives == nil {
		obj.setChoice(CollectiveCommunicationsMetricsRequestChoice.MIX_OF_COLLECTIVES)
	}
	if obj.mixOfCollectivesHolder == nil {
		obj.mixOfCollectivesHolder = &collectiveCommunicationsMixOfCollectivesMetricsRequest{obj: obj.obj.MixOfCollectives}
	}
	return obj.mixOfCollectivesHolder
}

// description is TBD
// MixOfCollectives returns a CollectiveCommunicationsMixOfCollectivesMetricsRequest
func (obj *collectiveCommunicationsMetricsRequest) HasMixOfCollectives() bool {
	return obj.obj.MixOfCollectives != nil
}

// description is TBD
// SetMixOfCollectives sets the CollectiveCommunicationsMixOfCollectivesMetricsRequest value in the CollectiveCommunicationsMetricsRequest object
func (obj *collectiveCommunicationsMetricsRequest) SetMixOfCollectives(value CollectiveCommunicationsMixOfCollectivesMetricsRequest) CollectiveCommunicationsMetricsRequest {
	obj.setChoice(CollectiveCommunicationsMetricsRequestChoice.MIX_OF_COLLECTIVES)
	obj.mixOfCollectivesHolder = nil
	obj.obj.MixOfCollectives = value.msg()

	return obj
}

func (obj *collectiveCommunicationsMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsMetricsRequest")
	}

	if obj.obj.SingleCollective != nil {

		obj.SingleCollective().validateObj(vObj, set_default)
	}

	if obj.obj.MixOfCollectives != nil {

		obj.MixOfCollectives().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsMetricsRequest) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsMetricsRequestChoiceEnum

	if obj.obj.SingleCollective != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMetricsRequestChoice.SINGLE_COLLECTIVE
	}

	if obj.obj.MixOfCollectives != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMetricsRequestChoice.MIX_OF_COLLECTIVES
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsMetricsRequest")
			}
		} else {
			intVal := otg.CollectiveCommunicationsMetricsRequest_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsMetricsRequest_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
