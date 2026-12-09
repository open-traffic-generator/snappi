package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmExrOui *****
type patternFlowCfmExrOui struct {
	validation
	obj             *otg.PatternFlowCfmExrOui
	marshaller      marshalPatternFlowCfmExrOui
	unMarshaller    unMarshalPatternFlowCfmExrOui
	incrementHolder PatternFlowCfmExrOuiCounter
	decrementHolder PatternFlowCfmExrOuiCounter
}

func NewPatternFlowCfmExrOui() PatternFlowCfmExrOui {
	obj := patternFlowCfmExrOui{obj: &otg.PatternFlowCfmExrOui{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmExrOui) msg() *otg.PatternFlowCfmExrOui {
	return obj.obj
}

func (obj *patternFlowCfmExrOui) setMsg(msg *otg.PatternFlowCfmExrOui) PatternFlowCfmExrOui {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmExrOui struct {
	obj *patternFlowCfmExrOui
}

type marshalPatternFlowCfmExrOui interface {
	// ToProto marshals PatternFlowCfmExrOui to protobuf object *otg.PatternFlowCfmExrOui
	ToProto() (*otg.PatternFlowCfmExrOui, error)
	// ToPbText marshals PatternFlowCfmExrOui to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmExrOui to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmExrOui to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmExrOui struct {
	obj *patternFlowCfmExrOui
}

type unMarshalPatternFlowCfmExrOui interface {
	// FromProto unmarshals PatternFlowCfmExrOui from protobuf object *otg.PatternFlowCfmExrOui
	FromProto(msg *otg.PatternFlowCfmExrOui) (PatternFlowCfmExrOui, error)
	// FromPbText unmarshals PatternFlowCfmExrOui from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmExrOui from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmExrOui from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmExrOui) Marshal() marshalPatternFlowCfmExrOui {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmExrOui{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmExrOui) Unmarshal() unMarshalPatternFlowCfmExrOui {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmExrOui{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmExrOui) ToProto() (*otg.PatternFlowCfmExrOui, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmExrOui) FromProto(msg *otg.PatternFlowCfmExrOui) (PatternFlowCfmExrOui, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmExrOui) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmExrOui) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmExrOui) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmExrOui) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmExrOui) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmExrOui) FromJson(value string) error {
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

func (obj *patternFlowCfmExrOui) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmExrOui) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmExrOui) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmExrOui) Clone() (PatternFlowCfmExrOui, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmExrOui()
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

func (obj *patternFlowCfmExrOui) setNil() {
	obj.incrementHolder = nil
	obj.decrementHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PatternFlowCfmExrOui is organizationally Unique Identifier: a 3-octet value assigned by the IEEE Registration Authority that identifies the organization defining the Sub-OpCode namespace. Transmitted in network byte order with the first assigned octet in the most significant byte.
type PatternFlowCfmExrOui interface {
	Validation
	// msg marshals PatternFlowCfmExrOui to protobuf object *otg.PatternFlowCfmExrOui
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmExrOui
	// setMsg unmarshals PatternFlowCfmExrOui from protobuf object *otg.PatternFlowCfmExrOui
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmExrOui) PatternFlowCfmExrOui
	// provides marshal interface
	Marshal() marshalPatternFlowCfmExrOui
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmExrOui
	// validate validates PatternFlowCfmExrOui
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmExrOui, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns PatternFlowCfmExrOuiChoiceEnum, set in PatternFlowCfmExrOui
	Choice() PatternFlowCfmExrOuiChoiceEnum
	// setChoice assigns PatternFlowCfmExrOuiChoiceEnum provided by user to PatternFlowCfmExrOui
	setChoice(value PatternFlowCfmExrOuiChoiceEnum) PatternFlowCfmExrOui
	// HasChoice checks if Choice has been set in PatternFlowCfmExrOui
	HasChoice() bool
	// Value returns uint32, set in PatternFlowCfmExrOui.
	Value() uint32
	// SetValue assigns uint32 provided by user to PatternFlowCfmExrOui
	SetValue(value uint32) PatternFlowCfmExrOui
	// HasValue checks if Value has been set in PatternFlowCfmExrOui
	HasValue() bool
	// Values returns []uint32, set in PatternFlowCfmExrOui.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to PatternFlowCfmExrOui
	SetValues(value []uint32) PatternFlowCfmExrOui
	// Increment returns PatternFlowCfmExrOuiCounter, set in PatternFlowCfmExrOui.
	// PatternFlowCfmExrOuiCounter is integer counter pattern
	Increment() PatternFlowCfmExrOuiCounter
	// SetIncrement assigns PatternFlowCfmExrOuiCounter provided by user to PatternFlowCfmExrOui.
	// PatternFlowCfmExrOuiCounter is integer counter pattern
	SetIncrement(value PatternFlowCfmExrOuiCounter) PatternFlowCfmExrOui
	// HasIncrement checks if Increment has been set in PatternFlowCfmExrOui
	HasIncrement() bool
	// Decrement returns PatternFlowCfmExrOuiCounter, set in PatternFlowCfmExrOui.
	// PatternFlowCfmExrOuiCounter is integer counter pattern
	Decrement() PatternFlowCfmExrOuiCounter
	// SetDecrement assigns PatternFlowCfmExrOuiCounter provided by user to PatternFlowCfmExrOui.
	// PatternFlowCfmExrOuiCounter is integer counter pattern
	SetDecrement(value PatternFlowCfmExrOuiCounter) PatternFlowCfmExrOui
	// HasDecrement checks if Decrement has been set in PatternFlowCfmExrOui
	HasDecrement() bool
	setNil()
}

type PatternFlowCfmExrOuiChoiceEnum string

// Enum of Choice on PatternFlowCfmExrOui
var PatternFlowCfmExrOuiChoice = struct {
	VALUE     PatternFlowCfmExrOuiChoiceEnum
	VALUES    PatternFlowCfmExrOuiChoiceEnum
	INCREMENT PatternFlowCfmExrOuiChoiceEnum
	DECREMENT PatternFlowCfmExrOuiChoiceEnum
}{
	VALUE:     PatternFlowCfmExrOuiChoiceEnum("value"),
	VALUES:    PatternFlowCfmExrOuiChoiceEnum("values"),
	INCREMENT: PatternFlowCfmExrOuiChoiceEnum("increment"),
	DECREMENT: PatternFlowCfmExrOuiChoiceEnum("decrement"),
}

func (obj *patternFlowCfmExrOui) Choice() PatternFlowCfmExrOuiChoiceEnum {
	return PatternFlowCfmExrOuiChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *patternFlowCfmExrOui) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *patternFlowCfmExrOui) setChoice(value PatternFlowCfmExrOuiChoiceEnum) PatternFlowCfmExrOui {
	intValue, ok := otg.PatternFlowCfmExrOui_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PatternFlowCfmExrOuiChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PatternFlowCfmExrOui_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Decrement = nil
	obj.decrementHolder = nil
	obj.obj.Increment = nil
	obj.incrementHolder = nil
	obj.obj.Values = nil
	obj.obj.Value = nil

	if value == PatternFlowCfmExrOuiChoice.VALUE {
		defaultValue := uint32(0)
		obj.obj.Value = &defaultValue
	}

	if value == PatternFlowCfmExrOuiChoice.VALUES {
		defaultValue := []uint32{0}
		obj.obj.Values = defaultValue
	}

	if value == PatternFlowCfmExrOuiChoice.INCREMENT {
		obj.obj.Increment = NewPatternFlowCfmExrOuiCounter().msg()
	}

	if value == PatternFlowCfmExrOuiChoice.DECREMENT {
		obj.obj.Decrement = NewPatternFlowCfmExrOuiCounter().msg()
	}

	return obj
}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmExrOui) Value() uint32 {

	if obj.obj.Value == nil {
		obj.setChoice(PatternFlowCfmExrOuiChoice.VALUE)
	}

	return *obj.obj.Value

}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmExrOui) HasValue() bool {
	return obj.obj.Value != nil
}

// description is TBD
// SetValue sets the uint32 value in the PatternFlowCfmExrOui object
func (obj *patternFlowCfmExrOui) SetValue(value uint32) PatternFlowCfmExrOui {
	obj.setChoice(PatternFlowCfmExrOuiChoice.VALUE)
	obj.obj.Value = &value
	return obj
}

// description is TBD
// Values returns a []uint32
func (obj *patternFlowCfmExrOui) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.SetValues([]uint32{0})
	}
	return obj.obj.Values
}

// description is TBD
// SetValues sets the []uint32 value in the PatternFlowCfmExrOui object
func (obj *patternFlowCfmExrOui) SetValues(value []uint32) PatternFlowCfmExrOui {
	obj.setChoice(PatternFlowCfmExrOuiChoice.VALUES)
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

// description is TBD
// Increment returns a PatternFlowCfmExrOuiCounter
func (obj *patternFlowCfmExrOui) Increment() PatternFlowCfmExrOuiCounter {
	if obj.obj.Increment == nil {
		obj.setChoice(PatternFlowCfmExrOuiChoice.INCREMENT)
	}
	if obj.incrementHolder == nil {
		obj.incrementHolder = &patternFlowCfmExrOuiCounter{obj: obj.obj.Increment}
	}
	return obj.incrementHolder
}

// description is TBD
// Increment returns a PatternFlowCfmExrOuiCounter
func (obj *patternFlowCfmExrOui) HasIncrement() bool {
	return obj.obj.Increment != nil
}

// description is TBD
// SetIncrement sets the PatternFlowCfmExrOuiCounter value in the PatternFlowCfmExrOui object
func (obj *patternFlowCfmExrOui) SetIncrement(value PatternFlowCfmExrOuiCounter) PatternFlowCfmExrOui {
	obj.setChoice(PatternFlowCfmExrOuiChoice.INCREMENT)
	obj.incrementHolder = nil
	obj.obj.Increment = value.msg()

	return obj
}

// description is TBD
// Decrement returns a PatternFlowCfmExrOuiCounter
func (obj *patternFlowCfmExrOui) Decrement() PatternFlowCfmExrOuiCounter {
	if obj.obj.Decrement == nil {
		obj.setChoice(PatternFlowCfmExrOuiChoice.DECREMENT)
	}
	if obj.decrementHolder == nil {
		obj.decrementHolder = &patternFlowCfmExrOuiCounter{obj: obj.obj.Decrement}
	}
	return obj.decrementHolder
}

// description is TBD
// Decrement returns a PatternFlowCfmExrOuiCounter
func (obj *patternFlowCfmExrOui) HasDecrement() bool {
	return obj.obj.Decrement != nil
}

// description is TBD
// SetDecrement sets the PatternFlowCfmExrOuiCounter value in the PatternFlowCfmExrOui object
func (obj *patternFlowCfmExrOui) SetDecrement(value PatternFlowCfmExrOuiCounter) PatternFlowCfmExrOui {
	obj.setChoice(PatternFlowCfmExrOuiChoice.DECREMENT)
	obj.decrementHolder = nil
	obj.obj.Decrement = value.msg()

	return obj
}

func (obj *patternFlowCfmExrOui) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Value != nil {

		if *obj.obj.Value > 16777215 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExrOui.Value <= 16777215 but Got %d", *obj.obj.Value))
		}

	}

	if obj.obj.Values != nil {

		for _, item := range obj.obj.Values {
			if item > 16777215 {
				vObj.validationErrors = append(
					vObj.validationErrors,
					fmt.Sprintf("min(uint32) <= PatternFlowCfmExrOui.Values <= 16777215 but Got %d", item))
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

func (obj *patternFlowCfmExrOui) setDefault() {
	var choices_set int = 0
	var choice PatternFlowCfmExrOuiChoiceEnum

	if obj.obj.Value != nil {
		choices_set += 1
		choice = PatternFlowCfmExrOuiChoice.VALUE
	}

	if len(obj.obj.Values) > 0 {
		choices_set += 1
		choice = PatternFlowCfmExrOuiChoice.VALUES
	}

	if obj.obj.Increment != nil {
		choices_set += 1
		choice = PatternFlowCfmExrOuiChoice.INCREMENT
	}

	if obj.obj.Decrement != nil {
		choices_set += 1
		choice = PatternFlowCfmExrOuiChoice.DECREMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(PatternFlowCfmExrOuiChoice.VALUE)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PatternFlowCfmExrOui")
			}
		} else {
			intVal := otg.PatternFlowCfmExrOui_Choice_Enum_value[string(choice)]
			enumValue := otg.PatternFlowCfmExrOui_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
