package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsStateStopped *****
type collectiveCommunicationsStateStopped struct {
	validation
	obj           *otg.CollectiveCommunicationsStateStopped
	marshaller    marshalCollectiveCommunicationsStateStopped
	unMarshaller  unMarshalCollectiveCommunicationsStateStopped
	successHolder CollectiveCommunicationsStateStoppedSuccess
	failureHolder CollectiveCommunicationsStateStoppedFailure
}

func NewCollectiveCommunicationsStateStopped() CollectiveCommunicationsStateStopped {
	obj := collectiveCommunicationsStateStopped{obj: &otg.CollectiveCommunicationsStateStopped{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsStateStopped) msg() *otg.CollectiveCommunicationsStateStopped {
	return obj.obj
}

func (obj *collectiveCommunicationsStateStopped) setMsg(msg *otg.CollectiveCommunicationsStateStopped) CollectiveCommunicationsStateStopped {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsStateStopped struct {
	obj *collectiveCommunicationsStateStopped
}

type marshalCollectiveCommunicationsStateStopped interface {
	// ToProto marshals CollectiveCommunicationsStateStopped to protobuf object *otg.CollectiveCommunicationsStateStopped
	ToProto() (*otg.CollectiveCommunicationsStateStopped, error)
	// ToPbText marshals CollectiveCommunicationsStateStopped to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsStateStopped to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsStateStopped to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsStateStopped struct {
	obj *collectiveCommunicationsStateStopped
}

type unMarshalCollectiveCommunicationsStateStopped interface {
	// FromProto unmarshals CollectiveCommunicationsStateStopped from protobuf object *otg.CollectiveCommunicationsStateStopped
	FromProto(msg *otg.CollectiveCommunicationsStateStopped) (CollectiveCommunicationsStateStopped, error)
	// FromPbText unmarshals CollectiveCommunicationsStateStopped from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsStateStopped from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsStateStopped from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsStateStopped) Marshal() marshalCollectiveCommunicationsStateStopped {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsStateStopped{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsStateStopped) Unmarshal() unMarshalCollectiveCommunicationsStateStopped {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsStateStopped{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsStateStopped) ToProto() (*otg.CollectiveCommunicationsStateStopped, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsStateStopped) FromProto(msg *otg.CollectiveCommunicationsStateStopped) (CollectiveCommunicationsStateStopped, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsStateStopped) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsStateStopped) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsStateStopped) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsStateStopped) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsStateStopped) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsStateStopped) FromJson(value string) error {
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

func (obj *collectiveCommunicationsStateStopped) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsStateStopped) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsStateStopped) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsStateStopped) Clone() (CollectiveCommunicationsStateStopped, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsStateStopped()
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

func (obj *collectiveCommunicationsStateStopped) setNil() {
	obj.successHolder = nil
	obj.failureHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsStateStopped is status information about why state has stopped
type CollectiveCommunicationsStateStopped interface {
	Validation
	// msg marshals CollectiveCommunicationsStateStopped to protobuf object *otg.CollectiveCommunicationsStateStopped
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsStateStopped
	// setMsg unmarshals CollectiveCommunicationsStateStopped from protobuf object *otg.CollectiveCommunicationsStateStopped
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsStateStopped) CollectiveCommunicationsStateStopped
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsStateStopped
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsStateStopped
	// validate validates CollectiveCommunicationsStateStopped
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsStateStopped, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsStateStoppedChoiceEnum, set in CollectiveCommunicationsStateStopped
	Choice() CollectiveCommunicationsStateStoppedChoiceEnum
	// setChoice assigns CollectiveCommunicationsStateStoppedChoiceEnum provided by user to CollectiveCommunicationsStateStopped
	setChoice(value CollectiveCommunicationsStateStoppedChoiceEnum) CollectiveCommunicationsStateStopped
	// getter for Unrun to set choice.
	Unrun()
	// getter for Manual to set choice.
	Manual()
	// Success returns CollectiveCommunicationsStateStoppedSuccess, set in CollectiveCommunicationsStateStopped.
	// CollectiveCommunicationsStateStoppedSuccess is status associated with a run that was successful and complete
	Success() CollectiveCommunicationsStateStoppedSuccess
	// SetSuccess assigns CollectiveCommunicationsStateStoppedSuccess provided by user to CollectiveCommunicationsStateStopped.
	// CollectiveCommunicationsStateStoppedSuccess is status associated with a run that was successful and complete
	SetSuccess(value CollectiveCommunicationsStateStoppedSuccess) CollectiveCommunicationsStateStopped
	// HasSuccess checks if Success has been set in CollectiveCommunicationsStateStopped
	HasSuccess() bool
	// Failure returns CollectiveCommunicationsStateStoppedFailure, set in CollectiveCommunicationsStateStopped.
	// CollectiveCommunicationsStateStoppedFailure is status associated with a run that failed
	Failure() CollectiveCommunicationsStateStoppedFailure
	// SetFailure assigns CollectiveCommunicationsStateStoppedFailure provided by user to CollectiveCommunicationsStateStopped.
	// CollectiveCommunicationsStateStoppedFailure is status associated with a run that failed
	SetFailure(value CollectiveCommunicationsStateStoppedFailure) CollectiveCommunicationsStateStopped
	// HasFailure checks if Failure has been set in CollectiveCommunicationsStateStopped
	HasFailure() bool
	setNil()
}

type CollectiveCommunicationsStateStoppedChoiceEnum string

// Enum of Choice on CollectiveCommunicationsStateStopped
var CollectiveCommunicationsStateStoppedChoice = struct {
	UNRUN   CollectiveCommunicationsStateStoppedChoiceEnum
	SUCCESS CollectiveCommunicationsStateStoppedChoiceEnum
	MANUAL  CollectiveCommunicationsStateStoppedChoiceEnum
	FAILURE CollectiveCommunicationsStateStoppedChoiceEnum
}{
	UNRUN:   CollectiveCommunicationsStateStoppedChoiceEnum("unrun"),
	SUCCESS: CollectiveCommunicationsStateStoppedChoiceEnum("success"),
	MANUAL:  CollectiveCommunicationsStateStoppedChoiceEnum("manual"),
	FAILURE: CollectiveCommunicationsStateStoppedChoiceEnum("failure"),
}

func (obj *collectiveCommunicationsStateStopped) Choice() CollectiveCommunicationsStateStoppedChoiceEnum {
	return CollectiveCommunicationsStateStoppedChoiceEnum(obj.obj.Choice.Enum().String())
}

// getter for Unrun to set choice
func (obj *collectiveCommunicationsStateStopped) Unrun() {
	obj.setChoice(CollectiveCommunicationsStateStoppedChoice.UNRUN)
}

// getter for Manual to set choice
func (obj *collectiveCommunicationsStateStopped) Manual() {
	obj.setChoice(CollectiveCommunicationsStateStoppedChoice.MANUAL)
}

func (obj *collectiveCommunicationsStateStopped) setChoice(value CollectiveCommunicationsStateStoppedChoiceEnum) CollectiveCommunicationsStateStopped {
	intValue, ok := otg.CollectiveCommunicationsStateStopped_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsStateStoppedChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsStateStopped_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Failure = nil
	obj.failureHolder = nil
	obj.obj.Success = nil
	obj.successHolder = nil

	if value == CollectiveCommunicationsStateStoppedChoice.SUCCESS {
		obj.obj.Success = NewCollectiveCommunicationsStateStoppedSuccess().msg()
	}

	if value == CollectiveCommunicationsStateStoppedChoice.FAILURE {
		obj.obj.Failure = NewCollectiveCommunicationsStateStoppedFailure().msg()
	}

	return obj
}

// Status associated with a run that was successful and complete
// Success returns a CollectiveCommunicationsStateStoppedSuccess
func (obj *collectiveCommunicationsStateStopped) Success() CollectiveCommunicationsStateStoppedSuccess {
	if obj.obj.Success == nil {
		obj.setChoice(CollectiveCommunicationsStateStoppedChoice.SUCCESS)
	}
	if obj.successHolder == nil {
		obj.successHolder = &collectiveCommunicationsStateStoppedSuccess{obj: obj.obj.Success}
	}
	return obj.successHolder
}

// Status associated with a run that was successful and complete
// Success returns a CollectiveCommunicationsStateStoppedSuccess
func (obj *collectiveCommunicationsStateStopped) HasSuccess() bool {
	return obj.obj.Success != nil
}

// Status associated with a run that was successful and complete
// SetSuccess sets the CollectiveCommunicationsStateStoppedSuccess value in the CollectiveCommunicationsStateStopped object
func (obj *collectiveCommunicationsStateStopped) SetSuccess(value CollectiveCommunicationsStateStoppedSuccess) CollectiveCommunicationsStateStopped {
	obj.setChoice(CollectiveCommunicationsStateStoppedChoice.SUCCESS)
	obj.successHolder = nil
	obj.obj.Success = value.msg()

	return obj
}

// Status associated with a run that failed
// Failure returns a CollectiveCommunicationsStateStoppedFailure
func (obj *collectiveCommunicationsStateStopped) Failure() CollectiveCommunicationsStateStoppedFailure {
	if obj.obj.Failure == nil {
		obj.setChoice(CollectiveCommunicationsStateStoppedChoice.FAILURE)
	}
	if obj.failureHolder == nil {
		obj.failureHolder = &collectiveCommunicationsStateStoppedFailure{obj: obj.obj.Failure}
	}
	return obj.failureHolder
}

// Status associated with a run that failed
// Failure returns a CollectiveCommunicationsStateStoppedFailure
func (obj *collectiveCommunicationsStateStopped) HasFailure() bool {
	return obj.obj.Failure != nil
}

// Status associated with a run that failed
// SetFailure sets the CollectiveCommunicationsStateStoppedFailure value in the CollectiveCommunicationsStateStopped object
func (obj *collectiveCommunicationsStateStopped) SetFailure(value CollectiveCommunicationsStateStoppedFailure) CollectiveCommunicationsStateStopped {
	obj.setChoice(CollectiveCommunicationsStateStoppedChoice.FAILURE)
	obj.failureHolder = nil
	obj.obj.Failure = value.msg()

	return obj
}

func (obj *collectiveCommunicationsStateStopped) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsStateStopped")
	}

	if obj.obj.Success != nil {

		obj.Success().validateObj(vObj, set_default)
	}

	if obj.obj.Failure != nil {

		obj.Failure().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsStateStopped) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsStateStoppedChoiceEnum

	if obj.obj.Success != nil {
		choices_set += 1
		choice = CollectiveCommunicationsStateStoppedChoice.SUCCESS
	}

	if obj.obj.Failure != nil {
		choices_set += 1
		choice = CollectiveCommunicationsStateStoppedChoice.FAILURE
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsStateStopped")
			}
		} else {
			intVal := otg.CollectiveCommunicationsStateStopped_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsStateStopped_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
