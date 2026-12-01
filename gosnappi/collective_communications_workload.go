package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsWorkload *****
type collectiveCommunicationsWorkload struct {
	validation
	obj                    *otg.CollectiveCommunicationsWorkload
	marshaller             marshalCollectiveCommunicationsWorkload
	unMarshaller           unMarshalCollectiveCommunicationsWorkload
	singleCollectiveHolder CollectiveCommunicationsSingleCollective
	mixOfCollectivesHolder CollectiveCommunicationsMixOfCollectives
}

func NewCollectiveCommunicationsWorkload() CollectiveCommunicationsWorkload {
	obj := collectiveCommunicationsWorkload{obj: &otg.CollectiveCommunicationsWorkload{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsWorkload) msg() *otg.CollectiveCommunicationsWorkload {
	return obj.obj
}

func (obj *collectiveCommunicationsWorkload) setMsg(msg *otg.CollectiveCommunicationsWorkload) CollectiveCommunicationsWorkload {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsWorkload struct {
	obj *collectiveCommunicationsWorkload
}

type marshalCollectiveCommunicationsWorkload interface {
	// ToProto marshals CollectiveCommunicationsWorkload to protobuf object *otg.CollectiveCommunicationsWorkload
	ToProto() (*otg.CollectiveCommunicationsWorkload, error)
	// ToPbText marshals CollectiveCommunicationsWorkload to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsWorkload to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsWorkload to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsWorkload struct {
	obj *collectiveCommunicationsWorkload
}

type unMarshalCollectiveCommunicationsWorkload interface {
	// FromProto unmarshals CollectiveCommunicationsWorkload from protobuf object *otg.CollectiveCommunicationsWorkload
	FromProto(msg *otg.CollectiveCommunicationsWorkload) (CollectiveCommunicationsWorkload, error)
	// FromPbText unmarshals CollectiveCommunicationsWorkload from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsWorkload from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsWorkload from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsWorkload) Marshal() marshalCollectiveCommunicationsWorkload {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsWorkload{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsWorkload) Unmarshal() unMarshalCollectiveCommunicationsWorkload {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsWorkload{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsWorkload) ToProto() (*otg.CollectiveCommunicationsWorkload, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsWorkload) FromProto(msg *otg.CollectiveCommunicationsWorkload) (CollectiveCommunicationsWorkload, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsWorkload) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsWorkload) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsWorkload) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsWorkload) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsWorkload) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsWorkload) FromJson(value string) error {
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

func (obj *collectiveCommunicationsWorkload) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsWorkload) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsWorkload) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsWorkload) Clone() (CollectiveCommunicationsWorkload, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsWorkload()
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

func (obj *collectiveCommunicationsWorkload) setNil() {
	obj.singleCollectiveHolder = nil
	obj.mixOfCollectivesHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsWorkload is definition of the collective communications traffic to run. Selects the workload type (e.g. single collective, mix of collectives etc) and carries its configuration. The definition of what infrastructure it runs on is described by CollectiveCommunications.Infrastructure.
type CollectiveCommunicationsWorkload interface {
	Validation
	// msg marshals CollectiveCommunicationsWorkload to protobuf object *otg.CollectiveCommunicationsWorkload
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsWorkload
	// setMsg unmarshals CollectiveCommunicationsWorkload from protobuf object *otg.CollectiveCommunicationsWorkload
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsWorkload) CollectiveCommunicationsWorkload
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsWorkload
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsWorkload
	// validate validates CollectiveCommunicationsWorkload
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsWorkload, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsWorkloadChoiceEnum, set in CollectiveCommunicationsWorkload
	Choice() CollectiveCommunicationsWorkloadChoiceEnum
	// setChoice assigns CollectiveCommunicationsWorkloadChoiceEnum provided by user to CollectiveCommunicationsWorkload
	setChoice(value CollectiveCommunicationsWorkloadChoiceEnum) CollectiveCommunicationsWorkload
	// SingleCollective returns CollectiveCommunicationsSingleCollective, set in CollectiveCommunicationsWorkload.
	// CollectiveCommunicationsSingleCollective is single collective communication configuration.
	SingleCollective() CollectiveCommunicationsSingleCollective
	// SetSingleCollective assigns CollectiveCommunicationsSingleCollective provided by user to CollectiveCommunicationsWorkload.
	// CollectiveCommunicationsSingleCollective is single collective communication configuration.
	SetSingleCollective(value CollectiveCommunicationsSingleCollective) CollectiveCommunicationsWorkload
	// HasSingleCollective checks if SingleCollective has been set in CollectiveCommunicationsWorkload
	HasSingleCollective() bool
	// MixOfCollectives returns CollectiveCommunicationsMixOfCollectives, set in CollectiveCommunicationsWorkload.
	// CollectiveCommunicationsMixOfCollectives is multiple collective communication configuration.
	MixOfCollectives() CollectiveCommunicationsMixOfCollectives
	// SetMixOfCollectives assigns CollectiveCommunicationsMixOfCollectives provided by user to CollectiveCommunicationsWorkload.
	// CollectiveCommunicationsMixOfCollectives is multiple collective communication configuration.
	SetMixOfCollectives(value CollectiveCommunicationsMixOfCollectives) CollectiveCommunicationsWorkload
	// HasMixOfCollectives checks if MixOfCollectives has been set in CollectiveCommunicationsWorkload
	HasMixOfCollectives() bool
	setNil()
}

type CollectiveCommunicationsWorkloadChoiceEnum string

// Enum of Choice on CollectiveCommunicationsWorkload
var CollectiveCommunicationsWorkloadChoice = struct {
	SINGLE_COLLECTIVE  CollectiveCommunicationsWorkloadChoiceEnum
	MIX_OF_COLLECTIVES CollectiveCommunicationsWorkloadChoiceEnum
}{
	SINGLE_COLLECTIVE:  CollectiveCommunicationsWorkloadChoiceEnum("single_collective"),
	MIX_OF_COLLECTIVES: CollectiveCommunicationsWorkloadChoiceEnum("mix_of_collectives"),
}

func (obj *collectiveCommunicationsWorkload) Choice() CollectiveCommunicationsWorkloadChoiceEnum {
	return CollectiveCommunicationsWorkloadChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *collectiveCommunicationsWorkload) setChoice(value CollectiveCommunicationsWorkloadChoiceEnum) CollectiveCommunicationsWorkload {
	intValue, ok := otg.CollectiveCommunicationsWorkload_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsWorkloadChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsWorkload_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.MixOfCollectives = nil
	obj.mixOfCollectivesHolder = nil
	obj.obj.SingleCollective = nil
	obj.singleCollectiveHolder = nil

	if value == CollectiveCommunicationsWorkloadChoice.SINGLE_COLLECTIVE {
		obj.obj.SingleCollective = NewCollectiveCommunicationsSingleCollective().msg()
	}

	if value == CollectiveCommunicationsWorkloadChoice.MIX_OF_COLLECTIVES {
		obj.obj.MixOfCollectives = NewCollectiveCommunicationsMixOfCollectives().msg()
	}

	return obj
}

// Single collective benchmark configuration.
// SingleCollective returns a CollectiveCommunicationsSingleCollective
func (obj *collectiveCommunicationsWorkload) SingleCollective() CollectiveCommunicationsSingleCollective {
	if obj.obj.SingleCollective == nil {
		obj.setChoice(CollectiveCommunicationsWorkloadChoice.SINGLE_COLLECTIVE)
	}
	if obj.singleCollectiveHolder == nil {
		obj.singleCollectiveHolder = &collectiveCommunicationsSingleCollective{obj: obj.obj.SingleCollective}
	}
	return obj.singleCollectiveHolder
}

// Single collective benchmark configuration.
// SingleCollective returns a CollectiveCommunicationsSingleCollective
func (obj *collectiveCommunicationsWorkload) HasSingleCollective() bool {
	return obj.obj.SingleCollective != nil
}

// Single collective benchmark configuration.
// SetSingleCollective sets the CollectiveCommunicationsSingleCollective value in the CollectiveCommunicationsWorkload object
func (obj *collectiveCommunicationsWorkload) SetSingleCollective(value CollectiveCommunicationsSingleCollective) CollectiveCommunicationsWorkload {
	obj.setChoice(CollectiveCommunicationsWorkloadChoice.SINGLE_COLLECTIVE)
	obj.singleCollectiveHolder = nil
	obj.obj.SingleCollective = value.msg()

	return obj
}

// Mix of collectives benchmark configuration.
// MixOfCollectives returns a CollectiveCommunicationsMixOfCollectives
func (obj *collectiveCommunicationsWorkload) MixOfCollectives() CollectiveCommunicationsMixOfCollectives {
	if obj.obj.MixOfCollectives == nil {
		obj.setChoice(CollectiveCommunicationsWorkloadChoice.MIX_OF_COLLECTIVES)
	}
	if obj.mixOfCollectivesHolder == nil {
		obj.mixOfCollectivesHolder = &collectiveCommunicationsMixOfCollectives{obj: obj.obj.MixOfCollectives}
	}
	return obj.mixOfCollectivesHolder
}

// Mix of collectives benchmark configuration.
// MixOfCollectives returns a CollectiveCommunicationsMixOfCollectives
func (obj *collectiveCommunicationsWorkload) HasMixOfCollectives() bool {
	return obj.obj.MixOfCollectives != nil
}

// Mix of collectives benchmark configuration.
// SetMixOfCollectives sets the CollectiveCommunicationsMixOfCollectives value in the CollectiveCommunicationsWorkload object
func (obj *collectiveCommunicationsWorkload) SetMixOfCollectives(value CollectiveCommunicationsMixOfCollectives) CollectiveCommunicationsWorkload {
	obj.setChoice(CollectiveCommunicationsWorkloadChoice.MIX_OF_COLLECTIVES)
	obj.mixOfCollectivesHolder = nil
	obj.obj.MixOfCollectives = value.msg()

	return obj
}

func (obj *collectiveCommunicationsWorkload) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsWorkload")
	}

	if obj.obj.SingleCollective != nil {

		obj.SingleCollective().validateObj(vObj, set_default)
	}

	if obj.obj.MixOfCollectives != nil {

		obj.MixOfCollectives().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsWorkload) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsWorkloadChoiceEnum

	if obj.obj.SingleCollective != nil {
		choices_set += 1
		choice = CollectiveCommunicationsWorkloadChoice.SINGLE_COLLECTIVE
	}

	if obj.obj.MixOfCollectives != nil {
		choices_set += 1
		choice = CollectiveCommunicationsWorkloadChoice.MIX_OF_COLLECTIVES
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsWorkload")
			}
		} else {
			intVal := otg.CollectiveCommunicationsWorkload_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsWorkload_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
