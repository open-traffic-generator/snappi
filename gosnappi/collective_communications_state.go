package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsState *****
type collectiveCommunicationsState struct {
	validation
	obj             *otg.CollectiveCommunicationsState
	marshaller      marshalCollectiveCommunicationsState
	unMarshaller    unMarshalCollectiveCommunicationsState
	executionHolder CollectiveCommunicationsStateExecution
}

func NewCollectiveCommunicationsState() CollectiveCommunicationsState {
	obj := collectiveCommunicationsState{obj: &otg.CollectiveCommunicationsState{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsState) msg() *otg.CollectiveCommunicationsState {
	return obj.obj
}

func (obj *collectiveCommunicationsState) setMsg(msg *otg.CollectiveCommunicationsState) CollectiveCommunicationsState {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsState struct {
	obj *collectiveCommunicationsState
}

type marshalCollectiveCommunicationsState interface {
	// ToProto marshals CollectiveCommunicationsState to protobuf object *otg.CollectiveCommunicationsState
	ToProto() (*otg.CollectiveCommunicationsState, error)
	// ToPbText marshals CollectiveCommunicationsState to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsState to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsState to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsState struct {
	obj *collectiveCommunicationsState
}

type unMarshalCollectiveCommunicationsState interface {
	// FromProto unmarshals CollectiveCommunicationsState from protobuf object *otg.CollectiveCommunicationsState
	FromProto(msg *otg.CollectiveCommunicationsState) (CollectiveCommunicationsState, error)
	// FromPbText unmarshals CollectiveCommunicationsState from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsState from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsState from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsState) Marshal() marshalCollectiveCommunicationsState {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsState{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsState) Unmarshal() unMarshalCollectiveCommunicationsState {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsState{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsState) ToProto() (*otg.CollectiveCommunicationsState, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsState) FromProto(msg *otg.CollectiveCommunicationsState) (CollectiveCommunicationsState, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsState) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsState) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsState) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsState) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsState) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsState) FromJson(value string) error {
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

func (obj *collectiveCommunicationsState) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsState) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsState) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsState) Clone() (CollectiveCommunicationsState, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsState()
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

func (obj *collectiveCommunicationsState) setNil() {
	obj.executionHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsState is the execution/run states of the configured collective benchmark.
type CollectiveCommunicationsState interface {
	Validation
	// msg marshals CollectiveCommunicationsState to protobuf object *otg.CollectiveCommunicationsState
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsState
	// setMsg unmarshals CollectiveCommunicationsState from protobuf object *otg.CollectiveCommunicationsState
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsState) CollectiveCommunicationsState
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsState
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsState
	// validate validates CollectiveCommunicationsState
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsState, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsStateChoiceEnum, set in CollectiveCommunicationsState
	Choice() CollectiveCommunicationsStateChoiceEnum
	// setChoice assigns CollectiveCommunicationsStateChoiceEnum provided by user to CollectiveCommunicationsState
	setChoice(value CollectiveCommunicationsStateChoiceEnum) CollectiveCommunicationsState
	// Execution returns CollectiveCommunicationsStateExecution, set in CollectiveCommunicationsState.
	// CollectiveCommunicationsStateExecution is the execution/run states of the collective benchmark.
	Execution() CollectiveCommunicationsStateExecution
	// SetExecution assigns CollectiveCommunicationsStateExecution provided by user to CollectiveCommunicationsState.
	// CollectiveCommunicationsStateExecution is the execution/run states of the collective benchmark.
	SetExecution(value CollectiveCommunicationsStateExecution) CollectiveCommunicationsState
	// HasExecution checks if Execution has been set in CollectiveCommunicationsState
	HasExecution() bool
	setNil()
}

type CollectiveCommunicationsStateChoiceEnum string

// Enum of Choice on CollectiveCommunicationsState
var CollectiveCommunicationsStateChoice = struct {
	EXECUTION CollectiveCommunicationsStateChoiceEnum
}{
	EXECUTION: CollectiveCommunicationsStateChoiceEnum("execution"),
}

func (obj *collectiveCommunicationsState) Choice() CollectiveCommunicationsStateChoiceEnum {
	return CollectiveCommunicationsStateChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *collectiveCommunicationsState) setChoice(value CollectiveCommunicationsStateChoiceEnum) CollectiveCommunicationsState {
	intValue, ok := otg.CollectiveCommunicationsState_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsStateChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsState_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Execution = nil
	obj.executionHolder = nil

	if value == CollectiveCommunicationsStateChoice.EXECUTION {
		obj.obj.Execution = NewCollectiveCommunicationsStateExecution().msg()
	}

	return obj
}

// The execution/run states of the collective benchmark.
// Execution returns a CollectiveCommunicationsStateExecution
func (obj *collectiveCommunicationsState) Execution() CollectiveCommunicationsStateExecution {
	if obj.obj.Execution == nil {
		obj.setChoice(CollectiveCommunicationsStateChoice.EXECUTION)
	}
	if obj.executionHolder == nil {
		obj.executionHolder = &collectiveCommunicationsStateExecution{obj: obj.obj.Execution}
	}
	return obj.executionHolder
}

// The execution/run states of the collective benchmark.
// Execution returns a CollectiveCommunicationsStateExecution
func (obj *collectiveCommunicationsState) HasExecution() bool {
	return obj.obj.Execution != nil
}

// The execution/run states of the collective benchmark.
// SetExecution sets the CollectiveCommunicationsStateExecution value in the CollectiveCommunicationsState object
func (obj *collectiveCommunicationsState) SetExecution(value CollectiveCommunicationsStateExecution) CollectiveCommunicationsState {
	obj.setChoice(CollectiveCommunicationsStateChoice.EXECUTION)
	obj.executionHolder = nil
	obj.obj.Execution = value.msg()

	return obj
}

func (obj *collectiveCommunicationsState) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsState")
	}

	if obj.obj.Execution != nil {

		obj.Execution().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsState) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsStateChoiceEnum

	if obj.obj.Execution != nil {
		choices_set += 1
		choice = CollectiveCommunicationsStateChoice.EXECUTION
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsState")
			}
		} else {
			intVal := otg.CollectiveCommunicationsState_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsState_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
