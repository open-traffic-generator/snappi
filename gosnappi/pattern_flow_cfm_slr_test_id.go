package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlrTestId *****
type patternFlowCfmSlrTestId struct {
	validation
	obj             *otg.PatternFlowCfmSlrTestId
	marshaller      marshalPatternFlowCfmSlrTestId
	unMarshaller    unMarshalPatternFlowCfmSlrTestId
	incrementHolder PatternFlowCfmSlrTestIdCounter
	decrementHolder PatternFlowCfmSlrTestIdCounter
}

func NewPatternFlowCfmSlrTestId() PatternFlowCfmSlrTestId {
	obj := patternFlowCfmSlrTestId{obj: &otg.PatternFlowCfmSlrTestId{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlrTestId) msg() *otg.PatternFlowCfmSlrTestId {
	return obj.obj
}

func (obj *patternFlowCfmSlrTestId) setMsg(msg *otg.PatternFlowCfmSlrTestId) PatternFlowCfmSlrTestId {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlrTestId struct {
	obj *patternFlowCfmSlrTestId
}

type marshalPatternFlowCfmSlrTestId interface {
	// ToProto marshals PatternFlowCfmSlrTestId to protobuf object *otg.PatternFlowCfmSlrTestId
	ToProto() (*otg.PatternFlowCfmSlrTestId, error)
	// ToPbText marshals PatternFlowCfmSlrTestId to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlrTestId to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlrTestId to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlrTestId struct {
	obj *patternFlowCfmSlrTestId
}

type unMarshalPatternFlowCfmSlrTestId interface {
	// FromProto unmarshals PatternFlowCfmSlrTestId from protobuf object *otg.PatternFlowCfmSlrTestId
	FromProto(msg *otg.PatternFlowCfmSlrTestId) (PatternFlowCfmSlrTestId, error)
	// FromPbText unmarshals PatternFlowCfmSlrTestId from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlrTestId from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlrTestId from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlrTestId) Marshal() marshalPatternFlowCfmSlrTestId {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlrTestId{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlrTestId) Unmarshal() unMarshalPatternFlowCfmSlrTestId {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlrTestId{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlrTestId) ToProto() (*otg.PatternFlowCfmSlrTestId, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlrTestId) FromProto(msg *otg.PatternFlowCfmSlrTestId) (PatternFlowCfmSlrTestId, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlrTestId) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTestId) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlrTestId) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTestId) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlrTestId) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTestId) FromJson(value string) error {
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

func (obj *patternFlowCfmSlrTestId) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrTestId) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrTestId) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlrTestId) Clone() (PatternFlowCfmSlrTestId, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlrTestId()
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

func (obj *patternFlowCfmSlrTestId) setNil() {
	obj.incrementHolder = nil
	obj.decrementHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PatternFlowCfmSlrTestId is test ID: a conforming SLR copies this value from the SLM it answers (ITU-T G.8013/Y.1731 clause 9.23).
type PatternFlowCfmSlrTestId interface {
	Validation
	// msg marshals PatternFlowCfmSlrTestId to protobuf object *otg.PatternFlowCfmSlrTestId
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlrTestId
	// setMsg unmarshals PatternFlowCfmSlrTestId from protobuf object *otg.PatternFlowCfmSlrTestId
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlrTestId) PatternFlowCfmSlrTestId
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlrTestId
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlrTestId
	// validate validates PatternFlowCfmSlrTestId
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlrTestId, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns PatternFlowCfmSlrTestIdChoiceEnum, set in PatternFlowCfmSlrTestId
	Choice() PatternFlowCfmSlrTestIdChoiceEnum
	// setChoice assigns PatternFlowCfmSlrTestIdChoiceEnum provided by user to PatternFlowCfmSlrTestId
	setChoice(value PatternFlowCfmSlrTestIdChoiceEnum) PatternFlowCfmSlrTestId
	// HasChoice checks if Choice has been set in PatternFlowCfmSlrTestId
	HasChoice() bool
	// Value returns uint32, set in PatternFlowCfmSlrTestId.
	Value() uint32
	// SetValue assigns uint32 provided by user to PatternFlowCfmSlrTestId
	SetValue(value uint32) PatternFlowCfmSlrTestId
	// HasValue checks if Value has been set in PatternFlowCfmSlrTestId
	HasValue() bool
	// Values returns []uint32, set in PatternFlowCfmSlrTestId.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to PatternFlowCfmSlrTestId
	SetValues(value []uint32) PatternFlowCfmSlrTestId
	// Increment returns PatternFlowCfmSlrTestIdCounter, set in PatternFlowCfmSlrTestId.
	// PatternFlowCfmSlrTestIdCounter is integer counter pattern
	Increment() PatternFlowCfmSlrTestIdCounter
	// SetIncrement assigns PatternFlowCfmSlrTestIdCounter provided by user to PatternFlowCfmSlrTestId.
	// PatternFlowCfmSlrTestIdCounter is integer counter pattern
	SetIncrement(value PatternFlowCfmSlrTestIdCounter) PatternFlowCfmSlrTestId
	// HasIncrement checks if Increment has been set in PatternFlowCfmSlrTestId
	HasIncrement() bool
	// Decrement returns PatternFlowCfmSlrTestIdCounter, set in PatternFlowCfmSlrTestId.
	// PatternFlowCfmSlrTestIdCounter is integer counter pattern
	Decrement() PatternFlowCfmSlrTestIdCounter
	// SetDecrement assigns PatternFlowCfmSlrTestIdCounter provided by user to PatternFlowCfmSlrTestId.
	// PatternFlowCfmSlrTestIdCounter is integer counter pattern
	SetDecrement(value PatternFlowCfmSlrTestIdCounter) PatternFlowCfmSlrTestId
	// HasDecrement checks if Decrement has been set in PatternFlowCfmSlrTestId
	HasDecrement() bool
	setNil()
}

type PatternFlowCfmSlrTestIdChoiceEnum string

// Enum of Choice on PatternFlowCfmSlrTestId
var PatternFlowCfmSlrTestIdChoice = struct {
	VALUE     PatternFlowCfmSlrTestIdChoiceEnum
	VALUES    PatternFlowCfmSlrTestIdChoiceEnum
	INCREMENT PatternFlowCfmSlrTestIdChoiceEnum
	DECREMENT PatternFlowCfmSlrTestIdChoiceEnum
}{
	VALUE:     PatternFlowCfmSlrTestIdChoiceEnum("value"),
	VALUES:    PatternFlowCfmSlrTestIdChoiceEnum("values"),
	INCREMENT: PatternFlowCfmSlrTestIdChoiceEnum("increment"),
	DECREMENT: PatternFlowCfmSlrTestIdChoiceEnum("decrement"),
}

func (obj *patternFlowCfmSlrTestId) Choice() PatternFlowCfmSlrTestIdChoiceEnum {
	return PatternFlowCfmSlrTestIdChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *patternFlowCfmSlrTestId) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *patternFlowCfmSlrTestId) setChoice(value PatternFlowCfmSlrTestIdChoiceEnum) PatternFlowCfmSlrTestId {
	intValue, ok := otg.PatternFlowCfmSlrTestId_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PatternFlowCfmSlrTestIdChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PatternFlowCfmSlrTestId_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Decrement = nil
	obj.decrementHolder = nil
	obj.obj.Increment = nil
	obj.incrementHolder = nil
	obj.obj.Values = nil
	obj.obj.Value = nil

	if value == PatternFlowCfmSlrTestIdChoice.VALUE {
		defaultValue := uint32(0)
		obj.obj.Value = &defaultValue
	}

	if value == PatternFlowCfmSlrTestIdChoice.VALUES {
		defaultValue := []uint32{0}
		obj.obj.Values = defaultValue
	}

	if value == PatternFlowCfmSlrTestIdChoice.INCREMENT {
		obj.obj.Increment = NewPatternFlowCfmSlrTestIdCounter().msg()
	}

	if value == PatternFlowCfmSlrTestIdChoice.DECREMENT {
		obj.obj.Decrement = NewPatternFlowCfmSlrTestIdCounter().msg()
	}

	return obj
}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlrTestId) Value() uint32 {

	if obj.obj.Value == nil {
		obj.setChoice(PatternFlowCfmSlrTestIdChoice.VALUE)
	}

	return *obj.obj.Value

}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlrTestId) HasValue() bool {
	return obj.obj.Value != nil
}

// description is TBD
// SetValue sets the uint32 value in the PatternFlowCfmSlrTestId object
func (obj *patternFlowCfmSlrTestId) SetValue(value uint32) PatternFlowCfmSlrTestId {
	obj.setChoice(PatternFlowCfmSlrTestIdChoice.VALUE)
	obj.obj.Value = &value
	return obj
}

// description is TBD
// Values returns a []uint32
func (obj *patternFlowCfmSlrTestId) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.SetValues([]uint32{0})
	}
	return obj.obj.Values
}

// description is TBD
// SetValues sets the []uint32 value in the PatternFlowCfmSlrTestId object
func (obj *patternFlowCfmSlrTestId) SetValues(value []uint32) PatternFlowCfmSlrTestId {
	obj.setChoice(PatternFlowCfmSlrTestIdChoice.VALUES)
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

// description is TBD
// Increment returns a PatternFlowCfmSlrTestIdCounter
func (obj *patternFlowCfmSlrTestId) Increment() PatternFlowCfmSlrTestIdCounter {
	if obj.obj.Increment == nil {
		obj.setChoice(PatternFlowCfmSlrTestIdChoice.INCREMENT)
	}
	if obj.incrementHolder == nil {
		obj.incrementHolder = &patternFlowCfmSlrTestIdCounter{obj: obj.obj.Increment}
	}
	return obj.incrementHolder
}

// description is TBD
// Increment returns a PatternFlowCfmSlrTestIdCounter
func (obj *patternFlowCfmSlrTestId) HasIncrement() bool {
	return obj.obj.Increment != nil
}

// description is TBD
// SetIncrement sets the PatternFlowCfmSlrTestIdCounter value in the PatternFlowCfmSlrTestId object
func (obj *patternFlowCfmSlrTestId) SetIncrement(value PatternFlowCfmSlrTestIdCounter) PatternFlowCfmSlrTestId {
	obj.setChoice(PatternFlowCfmSlrTestIdChoice.INCREMENT)
	obj.incrementHolder = nil
	obj.obj.Increment = value.msg()

	return obj
}

// description is TBD
// Decrement returns a PatternFlowCfmSlrTestIdCounter
func (obj *patternFlowCfmSlrTestId) Decrement() PatternFlowCfmSlrTestIdCounter {
	if obj.obj.Decrement == nil {
		obj.setChoice(PatternFlowCfmSlrTestIdChoice.DECREMENT)
	}
	if obj.decrementHolder == nil {
		obj.decrementHolder = &patternFlowCfmSlrTestIdCounter{obj: obj.obj.Decrement}
	}
	return obj.decrementHolder
}

// description is TBD
// Decrement returns a PatternFlowCfmSlrTestIdCounter
func (obj *patternFlowCfmSlrTestId) HasDecrement() bool {
	return obj.obj.Decrement != nil
}

// description is TBD
// SetDecrement sets the PatternFlowCfmSlrTestIdCounter value in the PatternFlowCfmSlrTestId object
func (obj *patternFlowCfmSlrTestId) SetDecrement(value PatternFlowCfmSlrTestIdCounter) PatternFlowCfmSlrTestId {
	obj.setChoice(PatternFlowCfmSlrTestIdChoice.DECREMENT)
	obj.decrementHolder = nil
	obj.obj.Decrement = value.msg()

	return obj
}

func (obj *patternFlowCfmSlrTestId) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Increment != nil {

		obj.Increment().validateObj(vObj, set_default)
	}

	if obj.obj.Decrement != nil {

		obj.Decrement().validateObj(vObj, set_default)
	}

}

func (obj *patternFlowCfmSlrTestId) setDefault() {
	var choices_set int = 0
	var choice PatternFlowCfmSlrTestIdChoiceEnum

	if obj.obj.Value != nil {
		choices_set += 1
		choice = PatternFlowCfmSlrTestIdChoice.VALUE
	}

	if len(obj.obj.Values) > 0 {
		choices_set += 1
		choice = PatternFlowCfmSlrTestIdChoice.VALUES
	}

	if obj.obj.Increment != nil {
		choices_set += 1
		choice = PatternFlowCfmSlrTestIdChoice.INCREMENT
	}

	if obj.obj.Decrement != nil {
		choices_set += 1
		choice = PatternFlowCfmSlrTestIdChoice.DECREMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(PatternFlowCfmSlrTestIdChoice.VALUE)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PatternFlowCfmSlrTestId")
			}
		} else {
			intVal := otg.PatternFlowCfmSlrTestId_Choice_Enum_value[string(choice)]
			enumValue := otg.PatternFlowCfmSlrTestId_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
