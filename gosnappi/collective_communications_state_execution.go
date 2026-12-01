package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsStateExecution *****
type collectiveCommunicationsStateExecution struct {
	validation
	obj           *otg.CollectiveCommunicationsStateExecution
	marshaller    marshalCollectiveCommunicationsStateExecution
	unMarshaller  unMarshalCollectiveCommunicationsStateExecution
	stoppedHolder CollectiveCommunicationsStateStopped
}

func NewCollectiveCommunicationsStateExecution() CollectiveCommunicationsStateExecution {
	obj := collectiveCommunicationsStateExecution{obj: &otg.CollectiveCommunicationsStateExecution{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsStateExecution) msg() *otg.CollectiveCommunicationsStateExecution {
	return obj.obj
}

func (obj *collectiveCommunicationsStateExecution) setMsg(msg *otg.CollectiveCommunicationsStateExecution) CollectiveCommunicationsStateExecution {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsStateExecution struct {
	obj *collectiveCommunicationsStateExecution
}

type marshalCollectiveCommunicationsStateExecution interface {
	// ToProto marshals CollectiveCommunicationsStateExecution to protobuf object *otg.CollectiveCommunicationsStateExecution
	ToProto() (*otg.CollectiveCommunicationsStateExecution, error)
	// ToPbText marshals CollectiveCommunicationsStateExecution to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsStateExecution to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsStateExecution to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsStateExecution struct {
	obj *collectiveCommunicationsStateExecution
}

type unMarshalCollectiveCommunicationsStateExecution interface {
	// FromProto unmarshals CollectiveCommunicationsStateExecution from protobuf object *otg.CollectiveCommunicationsStateExecution
	FromProto(msg *otg.CollectiveCommunicationsStateExecution) (CollectiveCommunicationsStateExecution, error)
	// FromPbText unmarshals CollectiveCommunicationsStateExecution from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsStateExecution from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsStateExecution from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsStateExecution) Marshal() marshalCollectiveCommunicationsStateExecution {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsStateExecution{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsStateExecution) Unmarshal() unMarshalCollectiveCommunicationsStateExecution {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsStateExecution{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsStateExecution) ToProto() (*otg.CollectiveCommunicationsStateExecution, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsStateExecution) FromProto(msg *otg.CollectiveCommunicationsStateExecution) (CollectiveCommunicationsStateExecution, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsStateExecution) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsStateExecution) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsStateExecution) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsStateExecution) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsStateExecution) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsStateExecution) FromJson(value string) error {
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

func (obj *collectiveCommunicationsStateExecution) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsStateExecution) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsStateExecution) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsStateExecution) Clone() (CollectiveCommunicationsStateExecution, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsStateExecution()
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

func (obj *collectiveCommunicationsStateExecution) setNil() {
	obj.stoppedHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsStateExecution is the execution/run states of the collective benchmark.
type CollectiveCommunicationsStateExecution interface {
	Validation
	// msg marshals CollectiveCommunicationsStateExecution to protobuf object *otg.CollectiveCommunicationsStateExecution
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsStateExecution
	// setMsg unmarshals CollectiveCommunicationsStateExecution from protobuf object *otg.CollectiveCommunicationsStateExecution
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsStateExecution) CollectiveCommunicationsStateExecution
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsStateExecution
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsStateExecution
	// validate validates CollectiveCommunicationsStateExecution
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsStateExecution, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsStateExecutionChoiceEnum, set in CollectiveCommunicationsStateExecution
	Choice() CollectiveCommunicationsStateExecutionChoiceEnum
	// setChoice assigns CollectiveCommunicationsStateExecutionChoiceEnum provided by user to CollectiveCommunicationsStateExecution
	setChoice(value CollectiveCommunicationsStateExecutionChoiceEnum) CollectiveCommunicationsStateExecution
	// getter for Started to set choice.
	Started()
	// getter for Stopping to set choice.
	Stopping()
	// Stopped returns CollectiveCommunicationsStateStopped, set in CollectiveCommunicationsStateExecution.
	// CollectiveCommunicationsStateStopped is status information about why state has stopped
	Stopped() CollectiveCommunicationsStateStopped
	// SetStopped assigns CollectiveCommunicationsStateStopped provided by user to CollectiveCommunicationsStateExecution.
	// CollectiveCommunicationsStateStopped is status information about why state has stopped
	SetStopped(value CollectiveCommunicationsStateStopped) CollectiveCommunicationsStateExecution
	// HasStopped checks if Stopped has been set in CollectiveCommunicationsStateExecution
	HasStopped() bool
	setNil()
}

type CollectiveCommunicationsStateExecutionChoiceEnum string

// Enum of Choice on CollectiveCommunicationsStateExecution
var CollectiveCommunicationsStateExecutionChoice = struct {
	STOPPED  CollectiveCommunicationsStateExecutionChoiceEnum
	STARTED  CollectiveCommunicationsStateExecutionChoiceEnum
	STOPPING CollectiveCommunicationsStateExecutionChoiceEnum
}{
	STOPPED:  CollectiveCommunicationsStateExecutionChoiceEnum("stopped"),
	STARTED:  CollectiveCommunicationsStateExecutionChoiceEnum("started"),
	STOPPING: CollectiveCommunicationsStateExecutionChoiceEnum("stopping"),
}

func (obj *collectiveCommunicationsStateExecution) Choice() CollectiveCommunicationsStateExecutionChoiceEnum {
	return CollectiveCommunicationsStateExecutionChoiceEnum(obj.obj.Choice.Enum().String())
}

// getter for Started to set choice
func (obj *collectiveCommunicationsStateExecution) Started() {
	obj.setChoice(CollectiveCommunicationsStateExecutionChoice.STARTED)
}

// getter for Stopping to set choice
func (obj *collectiveCommunicationsStateExecution) Stopping() {
	obj.setChoice(CollectiveCommunicationsStateExecutionChoice.STOPPING)
}

func (obj *collectiveCommunicationsStateExecution) setChoice(value CollectiveCommunicationsStateExecutionChoiceEnum) CollectiveCommunicationsStateExecution {
	intValue, ok := otg.CollectiveCommunicationsStateExecution_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsStateExecutionChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsStateExecution_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Stopped = nil
	obj.stoppedHolder = nil

	if value == CollectiveCommunicationsStateExecutionChoice.STOPPED {
		obj.obj.Stopped = NewCollectiveCommunicationsStateStopped().msg()
	}

	return obj
}

// The reason the collective benchmark has been stopped and possibly results of a successful run.
// Stopped returns a CollectiveCommunicationsStateStopped
func (obj *collectiveCommunicationsStateExecution) Stopped() CollectiveCommunicationsStateStopped {
	if obj.obj.Stopped == nil {
		obj.setChoice(CollectiveCommunicationsStateExecutionChoice.STOPPED)
	}
	if obj.stoppedHolder == nil {
		obj.stoppedHolder = &collectiveCommunicationsStateStopped{obj: obj.obj.Stopped}
	}
	return obj.stoppedHolder
}

// The reason the collective benchmark has been stopped and possibly results of a successful run.
// Stopped returns a CollectiveCommunicationsStateStopped
func (obj *collectiveCommunicationsStateExecution) HasStopped() bool {
	return obj.obj.Stopped != nil
}

// The reason the collective benchmark has been stopped and possibly results of a successful run.
// SetStopped sets the CollectiveCommunicationsStateStopped value in the CollectiveCommunicationsStateExecution object
func (obj *collectiveCommunicationsStateExecution) SetStopped(value CollectiveCommunicationsStateStopped) CollectiveCommunicationsStateExecution {
	obj.setChoice(CollectiveCommunicationsStateExecutionChoice.STOPPED)
	obj.stoppedHolder = nil
	obj.obj.Stopped = value.msg()

	return obj
}

func (obj *collectiveCommunicationsStateExecution) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsStateExecution")
	}

	if obj.obj.Stopped != nil {

		obj.Stopped().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsStateExecution) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsStateExecutionChoiceEnum

	if obj.obj.Stopped != nil {
		choices_set += 1
		choice = CollectiveCommunicationsStateExecutionChoice.STOPPED
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsStateExecution")
			}
		} else {
			intVal := otg.CollectiveCommunicationsStateExecution_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsStateExecution_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
