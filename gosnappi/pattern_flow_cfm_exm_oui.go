package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmExmOui *****
type patternFlowCfmExmOui struct {
	validation
	obj             *otg.PatternFlowCfmExmOui
	marshaller      marshalPatternFlowCfmExmOui
	unMarshaller    unMarshalPatternFlowCfmExmOui
	incrementHolder PatternFlowCfmExmOuiCounter
	decrementHolder PatternFlowCfmExmOuiCounter
}

func NewPatternFlowCfmExmOui() PatternFlowCfmExmOui {
	obj := patternFlowCfmExmOui{obj: &otg.PatternFlowCfmExmOui{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmExmOui) msg() *otg.PatternFlowCfmExmOui {
	return obj.obj
}

func (obj *patternFlowCfmExmOui) setMsg(msg *otg.PatternFlowCfmExmOui) PatternFlowCfmExmOui {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmExmOui struct {
	obj *patternFlowCfmExmOui
}

type marshalPatternFlowCfmExmOui interface {
	// ToProto marshals PatternFlowCfmExmOui to protobuf object *otg.PatternFlowCfmExmOui
	ToProto() (*otg.PatternFlowCfmExmOui, error)
	// ToPbText marshals PatternFlowCfmExmOui to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmExmOui to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmExmOui to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmExmOui struct {
	obj *patternFlowCfmExmOui
}

type unMarshalPatternFlowCfmExmOui interface {
	// FromProto unmarshals PatternFlowCfmExmOui from protobuf object *otg.PatternFlowCfmExmOui
	FromProto(msg *otg.PatternFlowCfmExmOui) (PatternFlowCfmExmOui, error)
	// FromPbText unmarshals PatternFlowCfmExmOui from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmExmOui from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmExmOui from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmExmOui) Marshal() marshalPatternFlowCfmExmOui {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmExmOui{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmExmOui) Unmarshal() unMarshalPatternFlowCfmExmOui {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmExmOui{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmExmOui) ToProto() (*otg.PatternFlowCfmExmOui, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmExmOui) FromProto(msg *otg.PatternFlowCfmExmOui) (PatternFlowCfmExmOui, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmExmOui) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmExmOui) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmExmOui) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmExmOui) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmExmOui) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmExmOui) FromJson(value string) error {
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

func (obj *patternFlowCfmExmOui) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmExmOui) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmExmOui) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmExmOui) Clone() (PatternFlowCfmExmOui, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmExmOui()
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

func (obj *patternFlowCfmExmOui) setNil() {
	obj.incrementHolder = nil
	obj.decrementHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PatternFlowCfmExmOui is organizationally Unique Identifier: a 3-octet value assigned by the IEEE Registration Authority that identifies the organization defining the Sub-OpCode namespace. Transmitted in network byte order with the first assigned octet in the most significant byte.
type PatternFlowCfmExmOui interface {
	Validation
	// msg marshals PatternFlowCfmExmOui to protobuf object *otg.PatternFlowCfmExmOui
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmExmOui
	// setMsg unmarshals PatternFlowCfmExmOui from protobuf object *otg.PatternFlowCfmExmOui
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmExmOui) PatternFlowCfmExmOui
	// provides marshal interface
	Marshal() marshalPatternFlowCfmExmOui
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmExmOui
	// validate validates PatternFlowCfmExmOui
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmExmOui, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns PatternFlowCfmExmOuiChoiceEnum, set in PatternFlowCfmExmOui
	Choice() PatternFlowCfmExmOuiChoiceEnum
	// setChoice assigns PatternFlowCfmExmOuiChoiceEnum provided by user to PatternFlowCfmExmOui
	setChoice(value PatternFlowCfmExmOuiChoiceEnum) PatternFlowCfmExmOui
	// HasChoice checks if Choice has been set in PatternFlowCfmExmOui
	HasChoice() bool
	// Value returns uint32, set in PatternFlowCfmExmOui.
	Value() uint32
	// SetValue assigns uint32 provided by user to PatternFlowCfmExmOui
	SetValue(value uint32) PatternFlowCfmExmOui
	// HasValue checks if Value has been set in PatternFlowCfmExmOui
	HasValue() bool
	// Values returns []uint32, set in PatternFlowCfmExmOui.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to PatternFlowCfmExmOui
	SetValues(value []uint32) PatternFlowCfmExmOui
	// Increment returns PatternFlowCfmExmOuiCounter, set in PatternFlowCfmExmOui.
	// PatternFlowCfmExmOuiCounter is integer counter pattern
	Increment() PatternFlowCfmExmOuiCounter
	// SetIncrement assigns PatternFlowCfmExmOuiCounter provided by user to PatternFlowCfmExmOui.
	// PatternFlowCfmExmOuiCounter is integer counter pattern
	SetIncrement(value PatternFlowCfmExmOuiCounter) PatternFlowCfmExmOui
	// HasIncrement checks if Increment has been set in PatternFlowCfmExmOui
	HasIncrement() bool
	// Decrement returns PatternFlowCfmExmOuiCounter, set in PatternFlowCfmExmOui.
	// PatternFlowCfmExmOuiCounter is integer counter pattern
	Decrement() PatternFlowCfmExmOuiCounter
	// SetDecrement assigns PatternFlowCfmExmOuiCounter provided by user to PatternFlowCfmExmOui.
	// PatternFlowCfmExmOuiCounter is integer counter pattern
	SetDecrement(value PatternFlowCfmExmOuiCounter) PatternFlowCfmExmOui
	// HasDecrement checks if Decrement has been set in PatternFlowCfmExmOui
	HasDecrement() bool
	setNil()
}

type PatternFlowCfmExmOuiChoiceEnum string

// Enum of Choice on PatternFlowCfmExmOui
var PatternFlowCfmExmOuiChoice = struct {
	VALUE     PatternFlowCfmExmOuiChoiceEnum
	VALUES    PatternFlowCfmExmOuiChoiceEnum
	INCREMENT PatternFlowCfmExmOuiChoiceEnum
	DECREMENT PatternFlowCfmExmOuiChoiceEnum
}{
	VALUE:     PatternFlowCfmExmOuiChoiceEnum("value"),
	VALUES:    PatternFlowCfmExmOuiChoiceEnum("values"),
	INCREMENT: PatternFlowCfmExmOuiChoiceEnum("increment"),
	DECREMENT: PatternFlowCfmExmOuiChoiceEnum("decrement"),
}

func (obj *patternFlowCfmExmOui) Choice() PatternFlowCfmExmOuiChoiceEnum {
	return PatternFlowCfmExmOuiChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *patternFlowCfmExmOui) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *patternFlowCfmExmOui) setChoice(value PatternFlowCfmExmOuiChoiceEnum) PatternFlowCfmExmOui {
	intValue, ok := otg.PatternFlowCfmExmOui_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PatternFlowCfmExmOuiChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PatternFlowCfmExmOui_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Decrement = nil
	obj.decrementHolder = nil
	obj.obj.Increment = nil
	obj.incrementHolder = nil
	obj.obj.Values = nil
	obj.obj.Value = nil

	if value == PatternFlowCfmExmOuiChoice.VALUE {
		defaultValue := uint32(0)
		obj.obj.Value = &defaultValue
	}

	if value == PatternFlowCfmExmOuiChoice.VALUES {
		defaultValue := []uint32{0}
		obj.obj.Values = defaultValue
	}

	if value == PatternFlowCfmExmOuiChoice.INCREMENT {
		obj.obj.Increment = NewPatternFlowCfmExmOuiCounter().msg()
	}

	if value == PatternFlowCfmExmOuiChoice.DECREMENT {
		obj.obj.Decrement = NewPatternFlowCfmExmOuiCounter().msg()
	}

	return obj
}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmExmOui) Value() uint32 {

	if obj.obj.Value == nil {
		obj.setChoice(PatternFlowCfmExmOuiChoice.VALUE)
	}

	return *obj.obj.Value

}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmExmOui) HasValue() bool {
	return obj.obj.Value != nil
}

// description is TBD
// SetValue sets the uint32 value in the PatternFlowCfmExmOui object
func (obj *patternFlowCfmExmOui) SetValue(value uint32) PatternFlowCfmExmOui {
	obj.setChoice(PatternFlowCfmExmOuiChoice.VALUE)
	obj.obj.Value = &value
	return obj
}

// description is TBD
// Values returns a []uint32
func (obj *patternFlowCfmExmOui) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.SetValues([]uint32{0})
	}
	return obj.obj.Values
}

// description is TBD
// SetValues sets the []uint32 value in the PatternFlowCfmExmOui object
func (obj *patternFlowCfmExmOui) SetValues(value []uint32) PatternFlowCfmExmOui {
	obj.setChoice(PatternFlowCfmExmOuiChoice.VALUES)
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

// description is TBD
// Increment returns a PatternFlowCfmExmOuiCounter
func (obj *patternFlowCfmExmOui) Increment() PatternFlowCfmExmOuiCounter {
	if obj.obj.Increment == nil {
		obj.setChoice(PatternFlowCfmExmOuiChoice.INCREMENT)
	}
	if obj.incrementHolder == nil {
		obj.incrementHolder = &patternFlowCfmExmOuiCounter{obj: obj.obj.Increment}
	}
	return obj.incrementHolder
}

// description is TBD
// Increment returns a PatternFlowCfmExmOuiCounter
func (obj *patternFlowCfmExmOui) HasIncrement() bool {
	return obj.obj.Increment != nil
}

// description is TBD
// SetIncrement sets the PatternFlowCfmExmOuiCounter value in the PatternFlowCfmExmOui object
func (obj *patternFlowCfmExmOui) SetIncrement(value PatternFlowCfmExmOuiCounter) PatternFlowCfmExmOui {
	obj.setChoice(PatternFlowCfmExmOuiChoice.INCREMENT)
	obj.incrementHolder = nil
	obj.obj.Increment = value.msg()

	return obj
}

// description is TBD
// Decrement returns a PatternFlowCfmExmOuiCounter
func (obj *patternFlowCfmExmOui) Decrement() PatternFlowCfmExmOuiCounter {
	if obj.obj.Decrement == nil {
		obj.setChoice(PatternFlowCfmExmOuiChoice.DECREMENT)
	}
	if obj.decrementHolder == nil {
		obj.decrementHolder = &patternFlowCfmExmOuiCounter{obj: obj.obj.Decrement}
	}
	return obj.decrementHolder
}

// description is TBD
// Decrement returns a PatternFlowCfmExmOuiCounter
func (obj *patternFlowCfmExmOui) HasDecrement() bool {
	return obj.obj.Decrement != nil
}

// description is TBD
// SetDecrement sets the PatternFlowCfmExmOuiCounter value in the PatternFlowCfmExmOui object
func (obj *patternFlowCfmExmOui) SetDecrement(value PatternFlowCfmExmOuiCounter) PatternFlowCfmExmOui {
	obj.setChoice(PatternFlowCfmExmOuiChoice.DECREMENT)
	obj.decrementHolder = nil
	obj.obj.Decrement = value.msg()

	return obj
}

func (obj *patternFlowCfmExmOui) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Value != nil {

		if *obj.obj.Value > 16777215 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExmOui.Value <= 16777215 but Got %d", *obj.obj.Value))
		}

	}

	if obj.obj.Values != nil {

		for _, item := range obj.obj.Values {
			if item > 16777215 {
				vObj.validationErrors = append(
					vObj.validationErrors,
					fmt.Sprintf("min(uint32) <= PatternFlowCfmExmOui.Values <= 16777215 but Got %d", item))
			}

		}

	}

	if obj.obj.Increment != nil {

		obj.Increment().validateObj(vObj, set_default)
	}

	if obj.obj.Decrement != nil {

		obj.Decrement().validateObj(vObj, set_default)
	}

}

func (obj *patternFlowCfmExmOui) setDefault() {
	var choices_set int = 0
	var choice PatternFlowCfmExmOuiChoiceEnum

	if obj.obj.Value != nil {
		choices_set += 1
		choice = PatternFlowCfmExmOuiChoice.VALUE
	}

	if len(obj.obj.Values) > 0 {
		choices_set += 1
		choice = PatternFlowCfmExmOuiChoice.VALUES
	}

	if obj.obj.Increment != nil {
		choices_set += 1
		choice = PatternFlowCfmExmOuiChoice.INCREMENT
	}

	if obj.obj.Decrement != nil {
		choices_set += 1
		choice = PatternFlowCfmExmOuiChoice.DECREMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(PatternFlowCfmExmOuiChoice.VALUE)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PatternFlowCfmExmOui")
			}
		} else {
			intVal := otg.PatternFlowCfmExmOui_Choice_Enum_value[string(choice)]
			enumValue := otg.PatternFlowCfmExmOui_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
