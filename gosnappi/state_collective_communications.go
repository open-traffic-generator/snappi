package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** StateCollectiveCommunications *****
type stateCollectiveCommunications struct {
	validation
	obj             *otg.StateCollectiveCommunications
	marshaller      marshalStateCollectiveCommunications
	unMarshaller    unMarshalStateCollectiveCommunications
	executionHolder StateCollectiveCommunicationsExecution
}

func NewStateCollectiveCommunications() StateCollectiveCommunications {
	obj := stateCollectiveCommunications{obj: &otg.StateCollectiveCommunications{}}
	obj.setDefault()
	return &obj
}

func (obj *stateCollectiveCommunications) msg() *otg.StateCollectiveCommunications {
	return obj.obj
}

func (obj *stateCollectiveCommunications) setMsg(msg *otg.StateCollectiveCommunications) StateCollectiveCommunications {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalstateCollectiveCommunications struct {
	obj *stateCollectiveCommunications
}

type marshalStateCollectiveCommunications interface {
	// ToProto marshals StateCollectiveCommunications to protobuf object *otg.StateCollectiveCommunications
	ToProto() (*otg.StateCollectiveCommunications, error)
	// ToPbText marshals StateCollectiveCommunications to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals StateCollectiveCommunications to YAML text
	ToYaml() (string, error)
	// ToJson marshals StateCollectiveCommunications to JSON text
	ToJson() (string, error)
}

type unMarshalstateCollectiveCommunications struct {
	obj *stateCollectiveCommunications
}

type unMarshalStateCollectiveCommunications interface {
	// FromProto unmarshals StateCollectiveCommunications from protobuf object *otg.StateCollectiveCommunications
	FromProto(msg *otg.StateCollectiveCommunications) (StateCollectiveCommunications, error)
	// FromPbText unmarshals StateCollectiveCommunications from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals StateCollectiveCommunications from YAML text
	FromYaml(value string) error
	// FromJson unmarshals StateCollectiveCommunications from JSON text
	FromJson(value string) error
}

func (obj *stateCollectiveCommunications) Marshal() marshalStateCollectiveCommunications {
	if obj.marshaller == nil {
		obj.marshaller = &marshalstateCollectiveCommunications{obj: obj}
	}
	return obj.marshaller
}

func (obj *stateCollectiveCommunications) Unmarshal() unMarshalStateCollectiveCommunications {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalstateCollectiveCommunications{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalstateCollectiveCommunications) ToProto() (*otg.StateCollectiveCommunications, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalstateCollectiveCommunications) FromProto(msg *otg.StateCollectiveCommunications) (StateCollectiveCommunications, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalstateCollectiveCommunications) ToPbText() (string, error) {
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

func (m *unMarshalstateCollectiveCommunications) FromPbText(value string) error {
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

func (m *marshalstateCollectiveCommunications) ToYaml() (string, error) {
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

func (m *unMarshalstateCollectiveCommunications) FromYaml(value string) error {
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

func (m *marshalstateCollectiveCommunications) ToJson() (string, error) {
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

func (m *unMarshalstateCollectiveCommunications) FromJson(value string) error {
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

func (obj *stateCollectiveCommunications) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *stateCollectiveCommunications) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *stateCollectiveCommunications) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *stateCollectiveCommunications) Clone() (StateCollectiveCommunications, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewStateCollectiveCommunications()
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

func (obj *stateCollectiveCommunications) setNil() {
	obj.executionHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// StateCollectiveCommunications is execution/runtime control for the AI workload. Set the desired state to request a transition; the runtime engine automatically transitions through any intermediate states to reach it.
type StateCollectiveCommunications interface {
	Validation
	// msg marshals StateCollectiveCommunications to protobuf object *otg.StateCollectiveCommunications
	// and doesn't set defaults
	msg() *otg.StateCollectiveCommunications
	// setMsg unmarshals StateCollectiveCommunications from protobuf object *otg.StateCollectiveCommunications
	// and doesn't set defaults
	setMsg(*otg.StateCollectiveCommunications) StateCollectiveCommunications
	// provides marshal interface
	Marshal() marshalStateCollectiveCommunications
	// provides unmarshal interface
	Unmarshal() unMarshalStateCollectiveCommunications
	// validate validates StateCollectiveCommunications
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (StateCollectiveCommunications, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns StateCollectiveCommunicationsChoiceEnum, set in StateCollectiveCommunications
	Choice() StateCollectiveCommunicationsChoiceEnum
	// setChoice assigns StateCollectiveCommunicationsChoiceEnum provided by user to StateCollectiveCommunications
	setChoice(value StateCollectiveCommunicationsChoiceEnum) StateCollectiveCommunications
	// Execution returns StateCollectiveCommunicationsExecution, set in StateCollectiveCommunications.
	// StateCollectiveCommunicationsExecution is provides state control of AI Workload executions. AI workloads typically run through a number of states until they reach a terminal state, but can end prematurely if an error is encountered, or if the user requests a stop.
	Execution() StateCollectiveCommunicationsExecution
	// SetExecution assigns StateCollectiveCommunicationsExecution provided by user to StateCollectiveCommunications.
	// StateCollectiveCommunicationsExecution is provides state control of AI Workload executions. AI workloads typically run through a number of states until they reach a terminal state, but can end prematurely if an error is encountered, or if the user requests a stop.
	SetExecution(value StateCollectiveCommunicationsExecution) StateCollectiveCommunications
	// HasExecution checks if Execution has been set in StateCollectiveCommunications
	HasExecution() bool
	setNil()
}

type StateCollectiveCommunicationsChoiceEnum string

// Enum of Choice on StateCollectiveCommunications
var StateCollectiveCommunicationsChoice = struct {
	EXECUTION StateCollectiveCommunicationsChoiceEnum
}{
	EXECUTION: StateCollectiveCommunicationsChoiceEnum("execution"),
}

func (obj *stateCollectiveCommunications) Choice() StateCollectiveCommunicationsChoiceEnum {
	return StateCollectiveCommunicationsChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *stateCollectiveCommunications) setChoice(value StateCollectiveCommunicationsChoiceEnum) StateCollectiveCommunications {
	intValue, ok := otg.StateCollectiveCommunications_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on StateCollectiveCommunicationsChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.StateCollectiveCommunications_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Execution = nil
	obj.executionHolder = nil

	if value == StateCollectiveCommunicationsChoice.EXECUTION {
		obj.obj.Execution = NewStateCollectiveCommunicationsExecution().msg()
	}

	return obj
}

// Requests a collective benchmark execution state transition.
// Execution returns a StateCollectiveCommunicationsExecution
func (obj *stateCollectiveCommunications) Execution() StateCollectiveCommunicationsExecution {
	if obj.obj.Execution == nil {
		obj.setChoice(StateCollectiveCommunicationsChoice.EXECUTION)
	}
	if obj.executionHolder == nil {
		obj.executionHolder = &stateCollectiveCommunicationsExecution{obj: obj.obj.Execution}
	}
	return obj.executionHolder
}

// Requests a collective benchmark execution state transition.
// Execution returns a StateCollectiveCommunicationsExecution
func (obj *stateCollectiveCommunications) HasExecution() bool {
	return obj.obj.Execution != nil
}

// Requests a collective benchmark execution state transition.
// SetExecution sets the StateCollectiveCommunicationsExecution value in the StateCollectiveCommunications object
func (obj *stateCollectiveCommunications) SetExecution(value StateCollectiveCommunicationsExecution) StateCollectiveCommunications {
	obj.setChoice(StateCollectiveCommunicationsChoice.EXECUTION)
	obj.executionHolder = nil
	obj.obj.Execution = value.msg()

	return obj
}

func (obj *stateCollectiveCommunications) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface StateCollectiveCommunications")
	}

	if obj.obj.Execution != nil {

		obj.Execution().validateObj(vObj, set_default)
	}

}

func (obj *stateCollectiveCommunications) setDefault() {
	var choices_set int = 0
	var choice StateCollectiveCommunicationsChoiceEnum

	if obj.obj.Execution != nil {
		choices_set += 1
		choice = StateCollectiveCommunicationsChoice.EXECUTION
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in StateCollectiveCommunications")
			}
		} else {
			intVal := otg.StateCollectiveCommunications_Choice_Enum_value[string(choice)]
			enumValue := otg.StateCollectiveCommunications_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
