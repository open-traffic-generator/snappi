package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmExrSubOpcode *****
type patternFlowCfmExrSubOpcode struct {
	validation
	obj             *otg.PatternFlowCfmExrSubOpcode
	marshaller      marshalPatternFlowCfmExrSubOpcode
	unMarshaller    unMarshalPatternFlowCfmExrSubOpcode
	incrementHolder PatternFlowCfmExrSubOpcodeCounter
	decrementHolder PatternFlowCfmExrSubOpcodeCounter
}

func NewPatternFlowCfmExrSubOpcode() PatternFlowCfmExrSubOpcode {
	obj := patternFlowCfmExrSubOpcode{obj: &otg.PatternFlowCfmExrSubOpcode{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmExrSubOpcode) msg() *otg.PatternFlowCfmExrSubOpcode {
	return obj.obj
}

func (obj *patternFlowCfmExrSubOpcode) setMsg(msg *otg.PatternFlowCfmExrSubOpcode) PatternFlowCfmExrSubOpcode {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmExrSubOpcode struct {
	obj *patternFlowCfmExrSubOpcode
}

type marshalPatternFlowCfmExrSubOpcode interface {
	// ToProto marshals PatternFlowCfmExrSubOpcode to protobuf object *otg.PatternFlowCfmExrSubOpcode
	ToProto() (*otg.PatternFlowCfmExrSubOpcode, error)
	// ToPbText marshals PatternFlowCfmExrSubOpcode to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmExrSubOpcode to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmExrSubOpcode to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmExrSubOpcode struct {
	obj *patternFlowCfmExrSubOpcode
}

type unMarshalPatternFlowCfmExrSubOpcode interface {
	// FromProto unmarshals PatternFlowCfmExrSubOpcode from protobuf object *otg.PatternFlowCfmExrSubOpcode
	FromProto(msg *otg.PatternFlowCfmExrSubOpcode) (PatternFlowCfmExrSubOpcode, error)
	// FromPbText unmarshals PatternFlowCfmExrSubOpcode from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmExrSubOpcode from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmExrSubOpcode from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmExrSubOpcode) Marshal() marshalPatternFlowCfmExrSubOpcode {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmExrSubOpcode{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmExrSubOpcode) Unmarshal() unMarshalPatternFlowCfmExrSubOpcode {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmExrSubOpcode{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmExrSubOpcode) ToProto() (*otg.PatternFlowCfmExrSubOpcode, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmExrSubOpcode) FromProto(msg *otg.PatternFlowCfmExrSubOpcode) (PatternFlowCfmExrSubOpcode, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmExrSubOpcode) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmExrSubOpcode) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmExrSubOpcode) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmExrSubOpcode) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmExrSubOpcode) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmExrSubOpcode) FromJson(value string) error {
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

func (obj *patternFlowCfmExrSubOpcode) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmExrSubOpcode) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmExrSubOpcode) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmExrSubOpcode) Clone() (PatternFlowCfmExrSubOpcode, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmExrSubOpcode()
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

func (obj *patternFlowCfmExrSubOpcode) setNil() {
	obj.incrementHolder = nil
	obj.decrementHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PatternFlowCfmExrSubOpcode is vendor-defined selector that identifies the specific experimental OAM operation. Values are defined by the organization identified by the OUI.
type PatternFlowCfmExrSubOpcode interface {
	Validation
	// msg marshals PatternFlowCfmExrSubOpcode to protobuf object *otg.PatternFlowCfmExrSubOpcode
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmExrSubOpcode
	// setMsg unmarshals PatternFlowCfmExrSubOpcode from protobuf object *otg.PatternFlowCfmExrSubOpcode
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmExrSubOpcode) PatternFlowCfmExrSubOpcode
	// provides marshal interface
	Marshal() marshalPatternFlowCfmExrSubOpcode
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmExrSubOpcode
	// validate validates PatternFlowCfmExrSubOpcode
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmExrSubOpcode, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns PatternFlowCfmExrSubOpcodeChoiceEnum, set in PatternFlowCfmExrSubOpcode
	Choice() PatternFlowCfmExrSubOpcodeChoiceEnum
	// setChoice assigns PatternFlowCfmExrSubOpcodeChoiceEnum provided by user to PatternFlowCfmExrSubOpcode
	setChoice(value PatternFlowCfmExrSubOpcodeChoiceEnum) PatternFlowCfmExrSubOpcode
	// HasChoice checks if Choice has been set in PatternFlowCfmExrSubOpcode
	HasChoice() bool
	// Value returns uint32, set in PatternFlowCfmExrSubOpcode.
	Value() uint32
	// SetValue assigns uint32 provided by user to PatternFlowCfmExrSubOpcode
	SetValue(value uint32) PatternFlowCfmExrSubOpcode
	// HasValue checks if Value has been set in PatternFlowCfmExrSubOpcode
	HasValue() bool
	// Values returns []uint32, set in PatternFlowCfmExrSubOpcode.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to PatternFlowCfmExrSubOpcode
	SetValues(value []uint32) PatternFlowCfmExrSubOpcode
	// Increment returns PatternFlowCfmExrSubOpcodeCounter, set in PatternFlowCfmExrSubOpcode.
	// PatternFlowCfmExrSubOpcodeCounter is integer counter pattern
	Increment() PatternFlowCfmExrSubOpcodeCounter
	// SetIncrement assigns PatternFlowCfmExrSubOpcodeCounter provided by user to PatternFlowCfmExrSubOpcode.
	// PatternFlowCfmExrSubOpcodeCounter is integer counter pattern
	SetIncrement(value PatternFlowCfmExrSubOpcodeCounter) PatternFlowCfmExrSubOpcode
	// HasIncrement checks if Increment has been set in PatternFlowCfmExrSubOpcode
	HasIncrement() bool
	// Decrement returns PatternFlowCfmExrSubOpcodeCounter, set in PatternFlowCfmExrSubOpcode.
	// PatternFlowCfmExrSubOpcodeCounter is integer counter pattern
	Decrement() PatternFlowCfmExrSubOpcodeCounter
	// SetDecrement assigns PatternFlowCfmExrSubOpcodeCounter provided by user to PatternFlowCfmExrSubOpcode.
	// PatternFlowCfmExrSubOpcodeCounter is integer counter pattern
	SetDecrement(value PatternFlowCfmExrSubOpcodeCounter) PatternFlowCfmExrSubOpcode
	// HasDecrement checks if Decrement has been set in PatternFlowCfmExrSubOpcode
	HasDecrement() bool
	setNil()
}

type PatternFlowCfmExrSubOpcodeChoiceEnum string

// Enum of Choice on PatternFlowCfmExrSubOpcode
var PatternFlowCfmExrSubOpcodeChoice = struct {
	VALUE     PatternFlowCfmExrSubOpcodeChoiceEnum
	VALUES    PatternFlowCfmExrSubOpcodeChoiceEnum
	INCREMENT PatternFlowCfmExrSubOpcodeChoiceEnum
	DECREMENT PatternFlowCfmExrSubOpcodeChoiceEnum
}{
	VALUE:     PatternFlowCfmExrSubOpcodeChoiceEnum("value"),
	VALUES:    PatternFlowCfmExrSubOpcodeChoiceEnum("values"),
	INCREMENT: PatternFlowCfmExrSubOpcodeChoiceEnum("increment"),
	DECREMENT: PatternFlowCfmExrSubOpcodeChoiceEnum("decrement"),
}

func (obj *patternFlowCfmExrSubOpcode) Choice() PatternFlowCfmExrSubOpcodeChoiceEnum {
	return PatternFlowCfmExrSubOpcodeChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *patternFlowCfmExrSubOpcode) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *patternFlowCfmExrSubOpcode) setChoice(value PatternFlowCfmExrSubOpcodeChoiceEnum) PatternFlowCfmExrSubOpcode {
	intValue, ok := otg.PatternFlowCfmExrSubOpcode_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PatternFlowCfmExrSubOpcodeChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PatternFlowCfmExrSubOpcode_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Decrement = nil
	obj.decrementHolder = nil
	obj.obj.Increment = nil
	obj.incrementHolder = nil
	obj.obj.Values = nil
	obj.obj.Value = nil

	if value == PatternFlowCfmExrSubOpcodeChoice.VALUE {
		defaultValue := uint32(0)
		obj.obj.Value = &defaultValue
	}

	if value == PatternFlowCfmExrSubOpcodeChoice.VALUES {
		defaultValue := []uint32{0}
		obj.obj.Values = defaultValue
	}

	if value == PatternFlowCfmExrSubOpcodeChoice.INCREMENT {
		obj.obj.Increment = NewPatternFlowCfmExrSubOpcodeCounter().msg()
	}

	if value == PatternFlowCfmExrSubOpcodeChoice.DECREMENT {
		obj.obj.Decrement = NewPatternFlowCfmExrSubOpcodeCounter().msg()
	}

	return obj
}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmExrSubOpcode) Value() uint32 {

	if obj.obj.Value == nil {
		obj.setChoice(PatternFlowCfmExrSubOpcodeChoice.VALUE)
	}

	return *obj.obj.Value

}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmExrSubOpcode) HasValue() bool {
	return obj.obj.Value != nil
}

// description is TBD
// SetValue sets the uint32 value in the PatternFlowCfmExrSubOpcode object
func (obj *patternFlowCfmExrSubOpcode) SetValue(value uint32) PatternFlowCfmExrSubOpcode {
	obj.setChoice(PatternFlowCfmExrSubOpcodeChoice.VALUE)
	obj.obj.Value = &value
	return obj
}

// description is TBD
// Values returns a []uint32
func (obj *patternFlowCfmExrSubOpcode) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.SetValues([]uint32{0})
	}
	return obj.obj.Values
}

// description is TBD
// SetValues sets the []uint32 value in the PatternFlowCfmExrSubOpcode object
func (obj *patternFlowCfmExrSubOpcode) SetValues(value []uint32) PatternFlowCfmExrSubOpcode {
	obj.setChoice(PatternFlowCfmExrSubOpcodeChoice.VALUES)
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

// description is TBD
// Increment returns a PatternFlowCfmExrSubOpcodeCounter
func (obj *patternFlowCfmExrSubOpcode) Increment() PatternFlowCfmExrSubOpcodeCounter {
	if obj.obj.Increment == nil {
		obj.setChoice(PatternFlowCfmExrSubOpcodeChoice.INCREMENT)
	}
	if obj.incrementHolder == nil {
		obj.incrementHolder = &patternFlowCfmExrSubOpcodeCounter{obj: obj.obj.Increment}
	}
	return obj.incrementHolder
}

// description is TBD
// Increment returns a PatternFlowCfmExrSubOpcodeCounter
func (obj *patternFlowCfmExrSubOpcode) HasIncrement() bool {
	return obj.obj.Increment != nil
}

// description is TBD
// SetIncrement sets the PatternFlowCfmExrSubOpcodeCounter value in the PatternFlowCfmExrSubOpcode object
func (obj *patternFlowCfmExrSubOpcode) SetIncrement(value PatternFlowCfmExrSubOpcodeCounter) PatternFlowCfmExrSubOpcode {
	obj.setChoice(PatternFlowCfmExrSubOpcodeChoice.INCREMENT)
	obj.incrementHolder = nil
	obj.obj.Increment = value.msg()

	return obj
}

// description is TBD
// Decrement returns a PatternFlowCfmExrSubOpcodeCounter
func (obj *patternFlowCfmExrSubOpcode) Decrement() PatternFlowCfmExrSubOpcodeCounter {
	if obj.obj.Decrement == nil {
		obj.setChoice(PatternFlowCfmExrSubOpcodeChoice.DECREMENT)
	}
	if obj.decrementHolder == nil {
		obj.decrementHolder = &patternFlowCfmExrSubOpcodeCounter{obj: obj.obj.Decrement}
	}
	return obj.decrementHolder
}

// description is TBD
// Decrement returns a PatternFlowCfmExrSubOpcodeCounter
func (obj *patternFlowCfmExrSubOpcode) HasDecrement() bool {
	return obj.obj.Decrement != nil
}

// description is TBD
// SetDecrement sets the PatternFlowCfmExrSubOpcodeCounter value in the PatternFlowCfmExrSubOpcode object
func (obj *patternFlowCfmExrSubOpcode) SetDecrement(value PatternFlowCfmExrSubOpcodeCounter) PatternFlowCfmExrSubOpcode {
	obj.setChoice(PatternFlowCfmExrSubOpcodeChoice.DECREMENT)
	obj.decrementHolder = nil
	obj.obj.Decrement = value.msg()

	return obj
}

func (obj *patternFlowCfmExrSubOpcode) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Value != nil {

		if *obj.obj.Value > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExrSubOpcode.Value <= 255 but Got %d", *obj.obj.Value))
		}

	}

	if obj.obj.Values != nil {

		for _, item := range obj.obj.Values {
			if item > 255 {
				vObj.validationErrors = append(
					vObj.validationErrors,
					fmt.Sprintf("min(uint32) <= PatternFlowCfmExrSubOpcode.Values <= 255 but Got %d", item))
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

func (obj *patternFlowCfmExrSubOpcode) setDefault() {
	var choices_set int = 0
	var choice PatternFlowCfmExrSubOpcodeChoiceEnum

	if obj.obj.Value != nil {
		choices_set += 1
		choice = PatternFlowCfmExrSubOpcodeChoice.VALUE
	}

	if len(obj.obj.Values) > 0 {
		choices_set += 1
		choice = PatternFlowCfmExrSubOpcodeChoice.VALUES
	}

	if obj.obj.Increment != nil {
		choices_set += 1
		choice = PatternFlowCfmExrSubOpcodeChoice.INCREMENT
	}

	if obj.obj.Decrement != nil {
		choices_set += 1
		choice = PatternFlowCfmExrSubOpcodeChoice.DECREMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(PatternFlowCfmExrSubOpcodeChoice.VALUE)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PatternFlowCfmExrSubOpcode")
			}
		} else {
			intVal := otg.PatternFlowCfmExrSubOpcode_Choice_Enum_value[string(choice)]
			enumValue := otg.PatternFlowCfmExrSubOpcode_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
