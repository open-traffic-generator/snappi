package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** StateCollectiveCommunicationsExecution *****
type stateCollectiveCommunicationsExecution struct {
	validation
	obj          *otg.StateCollectiveCommunicationsExecution
	marshaller   marshalStateCollectiveCommunicationsExecution
	unMarshaller unMarshalStateCollectiveCommunicationsExecution
}

func NewStateCollectiveCommunicationsExecution() StateCollectiveCommunicationsExecution {
	obj := stateCollectiveCommunicationsExecution{obj: &otg.StateCollectiveCommunicationsExecution{}}
	obj.setDefault()
	return &obj
}

func (obj *stateCollectiveCommunicationsExecution) msg() *otg.StateCollectiveCommunicationsExecution {
	return obj.obj
}

func (obj *stateCollectiveCommunicationsExecution) setMsg(msg *otg.StateCollectiveCommunicationsExecution) StateCollectiveCommunicationsExecution {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalstateCollectiveCommunicationsExecution struct {
	obj *stateCollectiveCommunicationsExecution
}

type marshalStateCollectiveCommunicationsExecution interface {
	// ToProto marshals StateCollectiveCommunicationsExecution to protobuf object *otg.StateCollectiveCommunicationsExecution
	ToProto() (*otg.StateCollectiveCommunicationsExecution, error)
	// ToPbText marshals StateCollectiveCommunicationsExecution to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals StateCollectiveCommunicationsExecution to YAML text
	ToYaml() (string, error)
	// ToJson marshals StateCollectiveCommunicationsExecution to JSON text
	ToJson() (string, error)
}

type unMarshalstateCollectiveCommunicationsExecution struct {
	obj *stateCollectiveCommunicationsExecution
}

type unMarshalStateCollectiveCommunicationsExecution interface {
	// FromProto unmarshals StateCollectiveCommunicationsExecution from protobuf object *otg.StateCollectiveCommunicationsExecution
	FromProto(msg *otg.StateCollectiveCommunicationsExecution) (StateCollectiveCommunicationsExecution, error)
	// FromPbText unmarshals StateCollectiveCommunicationsExecution from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals StateCollectiveCommunicationsExecution from YAML text
	FromYaml(value string) error
	// FromJson unmarshals StateCollectiveCommunicationsExecution from JSON text
	FromJson(value string) error
}

func (obj *stateCollectiveCommunicationsExecution) Marshal() marshalStateCollectiveCommunicationsExecution {
	if obj.marshaller == nil {
		obj.marshaller = &marshalstateCollectiveCommunicationsExecution{obj: obj}
	}
	return obj.marshaller
}

func (obj *stateCollectiveCommunicationsExecution) Unmarshal() unMarshalStateCollectiveCommunicationsExecution {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalstateCollectiveCommunicationsExecution{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalstateCollectiveCommunicationsExecution) ToProto() (*otg.StateCollectiveCommunicationsExecution, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalstateCollectiveCommunicationsExecution) FromProto(msg *otg.StateCollectiveCommunicationsExecution) (StateCollectiveCommunicationsExecution, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalstateCollectiveCommunicationsExecution) ToPbText() (string, error) {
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

func (m *unMarshalstateCollectiveCommunicationsExecution) FromPbText(value string) error {
	retObj := proto.Unmarshal([]byte(value), m.obj.msg())
	if retObj != nil {
		return retObj
	}

	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return retObj
}

func (m *marshalstateCollectiveCommunicationsExecution) ToYaml() (string, error) {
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

func (m *unMarshalstateCollectiveCommunicationsExecution) FromYaml(value string) error {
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

	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return nil
}

func (m *marshalstateCollectiveCommunicationsExecution) ToJson() (string, error) {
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

func (m *unMarshalstateCollectiveCommunicationsExecution) FromJson(value string) error {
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

	err := m.obj.validateToAndFrom()
	if err != nil {
		return err
	}
	return nil
}

func (obj *stateCollectiveCommunicationsExecution) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *stateCollectiveCommunicationsExecution) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *stateCollectiveCommunicationsExecution) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *stateCollectiveCommunicationsExecution) Clone() (StateCollectiveCommunicationsExecution, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewStateCollectiveCommunicationsExecution()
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

// StateCollectiveCommunicationsExecution is provides state control of AI Workload executions. AI workloads typically run through a number of states until they reach a terminal state, but can end prematurely if an error is encountered, or if the user requests a stop.
type StateCollectiveCommunicationsExecution interface {
	Validation
	// msg marshals StateCollectiveCommunicationsExecution to protobuf object *otg.StateCollectiveCommunicationsExecution
	// and doesn't set defaults
	msg() *otg.StateCollectiveCommunicationsExecution
	// setMsg unmarshals StateCollectiveCommunicationsExecution from protobuf object *otg.StateCollectiveCommunicationsExecution
	// and doesn't set defaults
	setMsg(*otg.StateCollectiveCommunicationsExecution) StateCollectiveCommunicationsExecution
	// provides marshal interface
	Marshal() marshalStateCollectiveCommunicationsExecution
	// provides unmarshal interface
	Unmarshal() unMarshalStateCollectiveCommunicationsExecution
	// validate validates StateCollectiveCommunicationsExecution
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (StateCollectiveCommunicationsExecution, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// State returns StateCollectiveCommunicationsExecutionStateEnum, set in StateCollectiveCommunicationsExecution
	State() StateCollectiveCommunicationsExecutionStateEnum
	// SetState assigns StateCollectiveCommunicationsExecutionStateEnum provided by user to StateCollectiveCommunicationsExecution
	SetState(value StateCollectiveCommunicationsExecutionStateEnum) StateCollectiveCommunicationsExecution
}

type StateCollectiveCommunicationsExecutionStateEnum string

// Enum of State on StateCollectiveCommunicationsExecution
var StateCollectiveCommunicationsExecutionState = struct {
	START StateCollectiveCommunicationsExecutionStateEnum
	STOP  StateCollectiveCommunicationsExecutionStateEnum
}{
	START: StateCollectiveCommunicationsExecutionStateEnum("start"),
	STOP:  StateCollectiveCommunicationsExecutionStateEnum("stop"),
}

func (obj *stateCollectiveCommunicationsExecution) State() StateCollectiveCommunicationsExecutionStateEnum {
	return StateCollectiveCommunicationsExecutionStateEnum(obj.obj.State.Enum().String())
}

func (obj *stateCollectiveCommunicationsExecution) SetState(value StateCollectiveCommunicationsExecutionStateEnum) StateCollectiveCommunicationsExecution {
	intValue, ok := otg.StateCollectiveCommunicationsExecution_State_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on StateCollectiveCommunicationsExecutionStateEnum", string(value)))
		return obj
	}
	enumValue := otg.StateCollectiveCommunicationsExecution_State_Enum(intValue)
	obj.obj.State = &enumValue

	return obj
}

func (obj *stateCollectiveCommunicationsExecution) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// State is required
	if obj.obj.State == nil {
		vObj.validationErrors = append(vObj.validationErrors, "State is required field on interface StateCollectiveCommunicationsExecution")
	}
}

func (obj *stateCollectiveCommunicationsExecution) setDefault() {

}
