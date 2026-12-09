package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmExmSubOpcode *****
type patternFlowCfmExmSubOpcode struct {
	validation
	obj             *otg.PatternFlowCfmExmSubOpcode
	marshaller      marshalPatternFlowCfmExmSubOpcode
	unMarshaller    unMarshalPatternFlowCfmExmSubOpcode
	incrementHolder PatternFlowCfmExmSubOpcodeCounter
	decrementHolder PatternFlowCfmExmSubOpcodeCounter
}

func NewPatternFlowCfmExmSubOpcode() PatternFlowCfmExmSubOpcode {
	obj := patternFlowCfmExmSubOpcode{obj: &otg.PatternFlowCfmExmSubOpcode{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmExmSubOpcode) msg() *otg.PatternFlowCfmExmSubOpcode {
	return obj.obj
}

func (obj *patternFlowCfmExmSubOpcode) setMsg(msg *otg.PatternFlowCfmExmSubOpcode) PatternFlowCfmExmSubOpcode {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmExmSubOpcode struct {
	obj *patternFlowCfmExmSubOpcode
}

type marshalPatternFlowCfmExmSubOpcode interface {
	// ToProto marshals PatternFlowCfmExmSubOpcode to protobuf object *otg.PatternFlowCfmExmSubOpcode
	ToProto() (*otg.PatternFlowCfmExmSubOpcode, error)
	// ToPbText marshals PatternFlowCfmExmSubOpcode to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmExmSubOpcode to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmExmSubOpcode to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmExmSubOpcode struct {
	obj *patternFlowCfmExmSubOpcode
}

type unMarshalPatternFlowCfmExmSubOpcode interface {
	// FromProto unmarshals PatternFlowCfmExmSubOpcode from protobuf object *otg.PatternFlowCfmExmSubOpcode
	FromProto(msg *otg.PatternFlowCfmExmSubOpcode) (PatternFlowCfmExmSubOpcode, error)
	// FromPbText unmarshals PatternFlowCfmExmSubOpcode from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmExmSubOpcode from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmExmSubOpcode from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmExmSubOpcode) Marshal() marshalPatternFlowCfmExmSubOpcode {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmExmSubOpcode{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmExmSubOpcode) Unmarshal() unMarshalPatternFlowCfmExmSubOpcode {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmExmSubOpcode{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmExmSubOpcode) ToProto() (*otg.PatternFlowCfmExmSubOpcode, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmExmSubOpcode) FromProto(msg *otg.PatternFlowCfmExmSubOpcode) (PatternFlowCfmExmSubOpcode, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmExmSubOpcode) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmExmSubOpcode) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmExmSubOpcode) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmExmSubOpcode) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmExmSubOpcode) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmExmSubOpcode) FromJson(value string) error {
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

func (obj *patternFlowCfmExmSubOpcode) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmExmSubOpcode) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmExmSubOpcode) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmExmSubOpcode) Clone() (PatternFlowCfmExmSubOpcode, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmExmSubOpcode()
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

func (obj *patternFlowCfmExmSubOpcode) setNil() {
	obj.incrementHolder = nil
	obj.decrementHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PatternFlowCfmExmSubOpcode is vendor-defined selector that identifies the specific experimental OAM operation. Values are defined by the organization identified by the OUI.
type PatternFlowCfmExmSubOpcode interface {
	Validation
	// msg marshals PatternFlowCfmExmSubOpcode to protobuf object *otg.PatternFlowCfmExmSubOpcode
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmExmSubOpcode
	// setMsg unmarshals PatternFlowCfmExmSubOpcode from protobuf object *otg.PatternFlowCfmExmSubOpcode
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmExmSubOpcode) PatternFlowCfmExmSubOpcode
	// provides marshal interface
	Marshal() marshalPatternFlowCfmExmSubOpcode
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmExmSubOpcode
	// validate validates PatternFlowCfmExmSubOpcode
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmExmSubOpcode, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns PatternFlowCfmExmSubOpcodeChoiceEnum, set in PatternFlowCfmExmSubOpcode
	Choice() PatternFlowCfmExmSubOpcodeChoiceEnum
	// setChoice assigns PatternFlowCfmExmSubOpcodeChoiceEnum provided by user to PatternFlowCfmExmSubOpcode
	setChoice(value PatternFlowCfmExmSubOpcodeChoiceEnum) PatternFlowCfmExmSubOpcode
	// HasChoice checks if Choice has been set in PatternFlowCfmExmSubOpcode
	HasChoice() bool
	// Value returns uint32, set in PatternFlowCfmExmSubOpcode.
	Value() uint32
	// SetValue assigns uint32 provided by user to PatternFlowCfmExmSubOpcode
	SetValue(value uint32) PatternFlowCfmExmSubOpcode
	// HasValue checks if Value has been set in PatternFlowCfmExmSubOpcode
	HasValue() bool
	// Values returns []uint32, set in PatternFlowCfmExmSubOpcode.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to PatternFlowCfmExmSubOpcode
	SetValues(value []uint32) PatternFlowCfmExmSubOpcode
	// Increment returns PatternFlowCfmExmSubOpcodeCounter, set in PatternFlowCfmExmSubOpcode.
	// PatternFlowCfmExmSubOpcodeCounter is integer counter pattern
	Increment() PatternFlowCfmExmSubOpcodeCounter
	// SetIncrement assigns PatternFlowCfmExmSubOpcodeCounter provided by user to PatternFlowCfmExmSubOpcode.
	// PatternFlowCfmExmSubOpcodeCounter is integer counter pattern
	SetIncrement(value PatternFlowCfmExmSubOpcodeCounter) PatternFlowCfmExmSubOpcode
	// HasIncrement checks if Increment has been set in PatternFlowCfmExmSubOpcode
	HasIncrement() bool
	// Decrement returns PatternFlowCfmExmSubOpcodeCounter, set in PatternFlowCfmExmSubOpcode.
	// PatternFlowCfmExmSubOpcodeCounter is integer counter pattern
	Decrement() PatternFlowCfmExmSubOpcodeCounter
	// SetDecrement assigns PatternFlowCfmExmSubOpcodeCounter provided by user to PatternFlowCfmExmSubOpcode.
	// PatternFlowCfmExmSubOpcodeCounter is integer counter pattern
	SetDecrement(value PatternFlowCfmExmSubOpcodeCounter) PatternFlowCfmExmSubOpcode
	// HasDecrement checks if Decrement has been set in PatternFlowCfmExmSubOpcode
	HasDecrement() bool
	setNil()
}

type PatternFlowCfmExmSubOpcodeChoiceEnum string

// Enum of Choice on PatternFlowCfmExmSubOpcode
var PatternFlowCfmExmSubOpcodeChoice = struct {
	VALUE     PatternFlowCfmExmSubOpcodeChoiceEnum
	VALUES    PatternFlowCfmExmSubOpcodeChoiceEnum
	INCREMENT PatternFlowCfmExmSubOpcodeChoiceEnum
	DECREMENT PatternFlowCfmExmSubOpcodeChoiceEnum
}{
	VALUE:     PatternFlowCfmExmSubOpcodeChoiceEnum("value"),
	VALUES:    PatternFlowCfmExmSubOpcodeChoiceEnum("values"),
	INCREMENT: PatternFlowCfmExmSubOpcodeChoiceEnum("increment"),
	DECREMENT: PatternFlowCfmExmSubOpcodeChoiceEnum("decrement"),
}

func (obj *patternFlowCfmExmSubOpcode) Choice() PatternFlowCfmExmSubOpcodeChoiceEnum {
	return PatternFlowCfmExmSubOpcodeChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *patternFlowCfmExmSubOpcode) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *patternFlowCfmExmSubOpcode) setChoice(value PatternFlowCfmExmSubOpcodeChoiceEnum) PatternFlowCfmExmSubOpcode {
	intValue, ok := otg.PatternFlowCfmExmSubOpcode_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PatternFlowCfmExmSubOpcodeChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PatternFlowCfmExmSubOpcode_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Decrement = nil
	obj.decrementHolder = nil
	obj.obj.Increment = nil
	obj.incrementHolder = nil
	obj.obj.Values = nil
	obj.obj.Value = nil

	if value == PatternFlowCfmExmSubOpcodeChoice.VALUE {
		defaultValue := uint32(0)
		obj.obj.Value = &defaultValue
	}

	if value == PatternFlowCfmExmSubOpcodeChoice.VALUES {
		defaultValue := []uint32{0}
		obj.obj.Values = defaultValue
	}

	if value == PatternFlowCfmExmSubOpcodeChoice.INCREMENT {
		obj.obj.Increment = NewPatternFlowCfmExmSubOpcodeCounter().msg()
	}

	if value == PatternFlowCfmExmSubOpcodeChoice.DECREMENT {
		obj.obj.Decrement = NewPatternFlowCfmExmSubOpcodeCounter().msg()
	}

	return obj
}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmExmSubOpcode) Value() uint32 {

	if obj.obj.Value == nil {
		obj.setChoice(PatternFlowCfmExmSubOpcodeChoice.VALUE)
	}

	return *obj.obj.Value

}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmExmSubOpcode) HasValue() bool {
	return obj.obj.Value != nil
}

// description is TBD
// SetValue sets the uint32 value in the PatternFlowCfmExmSubOpcode object
func (obj *patternFlowCfmExmSubOpcode) SetValue(value uint32) PatternFlowCfmExmSubOpcode {
	obj.setChoice(PatternFlowCfmExmSubOpcodeChoice.VALUE)
	obj.obj.Value = &value
	return obj
}

// description is TBD
// Values returns a []uint32
func (obj *patternFlowCfmExmSubOpcode) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.SetValues([]uint32{0})
	}
	return obj.obj.Values
}

// description is TBD
// SetValues sets the []uint32 value in the PatternFlowCfmExmSubOpcode object
func (obj *patternFlowCfmExmSubOpcode) SetValues(value []uint32) PatternFlowCfmExmSubOpcode {
	obj.setChoice(PatternFlowCfmExmSubOpcodeChoice.VALUES)
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

// description is TBD
// Increment returns a PatternFlowCfmExmSubOpcodeCounter
func (obj *patternFlowCfmExmSubOpcode) Increment() PatternFlowCfmExmSubOpcodeCounter {
	if obj.obj.Increment == nil {
		obj.setChoice(PatternFlowCfmExmSubOpcodeChoice.INCREMENT)
	}
	if obj.incrementHolder == nil {
		obj.incrementHolder = &patternFlowCfmExmSubOpcodeCounter{obj: obj.obj.Increment}
	}
	return obj.incrementHolder
}

// description is TBD
// Increment returns a PatternFlowCfmExmSubOpcodeCounter
func (obj *patternFlowCfmExmSubOpcode) HasIncrement() bool {
	return obj.obj.Increment != nil
}

// description is TBD
// SetIncrement sets the PatternFlowCfmExmSubOpcodeCounter value in the PatternFlowCfmExmSubOpcode object
func (obj *patternFlowCfmExmSubOpcode) SetIncrement(value PatternFlowCfmExmSubOpcodeCounter) PatternFlowCfmExmSubOpcode {
	obj.setChoice(PatternFlowCfmExmSubOpcodeChoice.INCREMENT)
	obj.incrementHolder = nil
	obj.obj.Increment = value.msg()

	return obj
}

// description is TBD
// Decrement returns a PatternFlowCfmExmSubOpcodeCounter
func (obj *patternFlowCfmExmSubOpcode) Decrement() PatternFlowCfmExmSubOpcodeCounter {
	if obj.obj.Decrement == nil {
		obj.setChoice(PatternFlowCfmExmSubOpcodeChoice.DECREMENT)
	}
	if obj.decrementHolder == nil {
		obj.decrementHolder = &patternFlowCfmExmSubOpcodeCounter{obj: obj.obj.Decrement}
	}
	return obj.decrementHolder
}

// description is TBD
// Decrement returns a PatternFlowCfmExmSubOpcodeCounter
func (obj *patternFlowCfmExmSubOpcode) HasDecrement() bool {
	return obj.obj.Decrement != nil
}

// description is TBD
// SetDecrement sets the PatternFlowCfmExmSubOpcodeCounter value in the PatternFlowCfmExmSubOpcode object
func (obj *patternFlowCfmExmSubOpcode) SetDecrement(value PatternFlowCfmExmSubOpcodeCounter) PatternFlowCfmExmSubOpcode {
	obj.setChoice(PatternFlowCfmExmSubOpcodeChoice.DECREMENT)
	obj.decrementHolder = nil
	obj.obj.Decrement = value.msg()

	return obj
}

func (obj *patternFlowCfmExmSubOpcode) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Value != nil {

		if *obj.obj.Value > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExmSubOpcode.Value <= 255 but Got %d", *obj.obj.Value))
		}

	}

	if obj.obj.Values != nil {

		for _, item := range obj.obj.Values {
			if item > 255 {
				vObj.validationErrors = append(
					vObj.validationErrors,
					fmt.Sprintf("min(uint32) <= PatternFlowCfmExmSubOpcode.Values <= 255 but Got %d", item))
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

func (obj *patternFlowCfmExmSubOpcode) setDefault() {
	var choices_set int = 0
	var choice PatternFlowCfmExmSubOpcodeChoiceEnum

	if obj.obj.Value != nil {
		choices_set += 1
		choice = PatternFlowCfmExmSubOpcodeChoice.VALUE
	}

	if len(obj.obj.Values) > 0 {
		choices_set += 1
		choice = PatternFlowCfmExmSubOpcodeChoice.VALUES
	}

	if obj.obj.Increment != nil {
		choices_set += 1
		choice = PatternFlowCfmExmSubOpcodeChoice.INCREMENT
	}

	if obj.obj.Decrement != nil {
		choices_set += 1
		choice = PatternFlowCfmExmSubOpcodeChoice.DECREMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(PatternFlowCfmExmSubOpcodeChoice.VALUE)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PatternFlowCfmExmSubOpcode")
			}
		} else {
			intVal := otg.PatternFlowCfmExmSubOpcode_Choice_Enum_value[string(choice)]
			enumValue := otg.PatternFlowCfmExmSubOpcode_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
