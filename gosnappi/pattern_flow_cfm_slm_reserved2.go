package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlmReserved2 *****
type patternFlowCfmSlmReserved2 struct {
	validation
	obj             *otg.PatternFlowCfmSlmReserved2
	marshaller      marshalPatternFlowCfmSlmReserved2
	unMarshaller    unMarshalPatternFlowCfmSlmReserved2
	incrementHolder PatternFlowCfmSlmReserved2Counter
	decrementHolder PatternFlowCfmSlmReserved2Counter
}

func NewPatternFlowCfmSlmReserved2() PatternFlowCfmSlmReserved2 {
	obj := patternFlowCfmSlmReserved2{obj: &otg.PatternFlowCfmSlmReserved2{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlmReserved2) msg() *otg.PatternFlowCfmSlmReserved2 {
	return obj.obj
}

func (obj *patternFlowCfmSlmReserved2) setMsg(msg *otg.PatternFlowCfmSlmReserved2) PatternFlowCfmSlmReserved2 {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlmReserved2 struct {
	obj *patternFlowCfmSlmReserved2
}

type marshalPatternFlowCfmSlmReserved2 interface {
	// ToProto marshals PatternFlowCfmSlmReserved2 to protobuf object *otg.PatternFlowCfmSlmReserved2
	ToProto() (*otg.PatternFlowCfmSlmReserved2, error)
	// ToPbText marshals PatternFlowCfmSlmReserved2 to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlmReserved2 to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlmReserved2 to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlmReserved2 struct {
	obj *patternFlowCfmSlmReserved2
}

type unMarshalPatternFlowCfmSlmReserved2 interface {
	// FromProto unmarshals PatternFlowCfmSlmReserved2 from protobuf object *otg.PatternFlowCfmSlmReserved2
	FromProto(msg *otg.PatternFlowCfmSlmReserved2) (PatternFlowCfmSlmReserved2, error)
	// FromPbText unmarshals PatternFlowCfmSlmReserved2 from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlmReserved2 from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlmReserved2 from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlmReserved2) Marshal() marshalPatternFlowCfmSlmReserved2 {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlmReserved2{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlmReserved2) Unmarshal() unMarshalPatternFlowCfmSlmReserved2 {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlmReserved2{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlmReserved2) ToProto() (*otg.PatternFlowCfmSlmReserved2, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlmReserved2) FromProto(msg *otg.PatternFlowCfmSlmReserved2) (PatternFlowCfmSlmReserved2, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlmReserved2) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmReserved2) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlmReserved2) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmReserved2) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlmReserved2) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmReserved2) FromJson(value string) error {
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

func (obj *patternFlowCfmSlmReserved2) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmReserved2) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmReserved2) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlmReserved2) Clone() (PatternFlowCfmSlmReserved2, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlmReserved2()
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

func (obj *patternFlowCfmSlmReserved2) setNil() {
	obj.incrementHolder = nil
	obj.decrementHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PatternFlowCfmSlmReserved2 is reserved for TxFCb (ITU-T G.8013/Y.1731 clause 9.22): zero in a conforming SLM. The responder records its cumulative SLR transmit count here when forming the SLR. A non-zero value is sent as configured.
type PatternFlowCfmSlmReserved2 interface {
	Validation
	// msg marshals PatternFlowCfmSlmReserved2 to protobuf object *otg.PatternFlowCfmSlmReserved2
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlmReserved2
	// setMsg unmarshals PatternFlowCfmSlmReserved2 from protobuf object *otg.PatternFlowCfmSlmReserved2
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlmReserved2) PatternFlowCfmSlmReserved2
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlmReserved2
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlmReserved2
	// validate validates PatternFlowCfmSlmReserved2
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlmReserved2, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns PatternFlowCfmSlmReserved2ChoiceEnum, set in PatternFlowCfmSlmReserved2
	Choice() PatternFlowCfmSlmReserved2ChoiceEnum
	// setChoice assigns PatternFlowCfmSlmReserved2ChoiceEnum provided by user to PatternFlowCfmSlmReserved2
	setChoice(value PatternFlowCfmSlmReserved2ChoiceEnum) PatternFlowCfmSlmReserved2
	// HasChoice checks if Choice has been set in PatternFlowCfmSlmReserved2
	HasChoice() bool
	// Value returns uint32, set in PatternFlowCfmSlmReserved2.
	Value() uint32
	// SetValue assigns uint32 provided by user to PatternFlowCfmSlmReserved2
	SetValue(value uint32) PatternFlowCfmSlmReserved2
	// HasValue checks if Value has been set in PatternFlowCfmSlmReserved2
	HasValue() bool
	// Values returns []uint32, set in PatternFlowCfmSlmReserved2.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to PatternFlowCfmSlmReserved2
	SetValues(value []uint32) PatternFlowCfmSlmReserved2
	// Increment returns PatternFlowCfmSlmReserved2Counter, set in PatternFlowCfmSlmReserved2.
	// PatternFlowCfmSlmReserved2Counter is integer counter pattern
	Increment() PatternFlowCfmSlmReserved2Counter
	// SetIncrement assigns PatternFlowCfmSlmReserved2Counter provided by user to PatternFlowCfmSlmReserved2.
	// PatternFlowCfmSlmReserved2Counter is integer counter pattern
	SetIncrement(value PatternFlowCfmSlmReserved2Counter) PatternFlowCfmSlmReserved2
	// HasIncrement checks if Increment has been set in PatternFlowCfmSlmReserved2
	HasIncrement() bool
	// Decrement returns PatternFlowCfmSlmReserved2Counter, set in PatternFlowCfmSlmReserved2.
	// PatternFlowCfmSlmReserved2Counter is integer counter pattern
	Decrement() PatternFlowCfmSlmReserved2Counter
	// SetDecrement assigns PatternFlowCfmSlmReserved2Counter provided by user to PatternFlowCfmSlmReserved2.
	// PatternFlowCfmSlmReserved2Counter is integer counter pattern
	SetDecrement(value PatternFlowCfmSlmReserved2Counter) PatternFlowCfmSlmReserved2
	// HasDecrement checks if Decrement has been set in PatternFlowCfmSlmReserved2
	HasDecrement() bool
	setNil()
}

type PatternFlowCfmSlmReserved2ChoiceEnum string

// Enum of Choice on PatternFlowCfmSlmReserved2
var PatternFlowCfmSlmReserved2Choice = struct {
	VALUE     PatternFlowCfmSlmReserved2ChoiceEnum
	VALUES    PatternFlowCfmSlmReserved2ChoiceEnum
	INCREMENT PatternFlowCfmSlmReserved2ChoiceEnum
	DECREMENT PatternFlowCfmSlmReserved2ChoiceEnum
}{
	VALUE:     PatternFlowCfmSlmReserved2ChoiceEnum("value"),
	VALUES:    PatternFlowCfmSlmReserved2ChoiceEnum("values"),
	INCREMENT: PatternFlowCfmSlmReserved2ChoiceEnum("increment"),
	DECREMENT: PatternFlowCfmSlmReserved2ChoiceEnum("decrement"),
}

func (obj *patternFlowCfmSlmReserved2) Choice() PatternFlowCfmSlmReserved2ChoiceEnum {
	return PatternFlowCfmSlmReserved2ChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *patternFlowCfmSlmReserved2) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *patternFlowCfmSlmReserved2) setChoice(value PatternFlowCfmSlmReserved2ChoiceEnum) PatternFlowCfmSlmReserved2 {
	intValue, ok := otg.PatternFlowCfmSlmReserved2_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PatternFlowCfmSlmReserved2ChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PatternFlowCfmSlmReserved2_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Decrement = nil
	obj.decrementHolder = nil
	obj.obj.Increment = nil
	obj.incrementHolder = nil
	obj.obj.Values = nil
	obj.obj.Value = nil

	if value == PatternFlowCfmSlmReserved2Choice.VALUE {
		defaultValue := uint32(0)
		obj.obj.Value = &defaultValue
	}

	if value == PatternFlowCfmSlmReserved2Choice.VALUES {
		defaultValue := []uint32{0}
		obj.obj.Values = defaultValue
	}

	if value == PatternFlowCfmSlmReserved2Choice.INCREMENT {
		obj.obj.Increment = NewPatternFlowCfmSlmReserved2Counter().msg()
	}

	if value == PatternFlowCfmSlmReserved2Choice.DECREMENT {
		obj.obj.Decrement = NewPatternFlowCfmSlmReserved2Counter().msg()
	}

	return obj
}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlmReserved2) Value() uint32 {

	if obj.obj.Value == nil {
		obj.setChoice(PatternFlowCfmSlmReserved2Choice.VALUE)
	}

	return *obj.obj.Value

}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlmReserved2) HasValue() bool {
	return obj.obj.Value != nil
}

// description is TBD
// SetValue sets the uint32 value in the PatternFlowCfmSlmReserved2 object
func (obj *patternFlowCfmSlmReserved2) SetValue(value uint32) PatternFlowCfmSlmReserved2 {
	obj.setChoice(PatternFlowCfmSlmReserved2Choice.VALUE)
	obj.obj.Value = &value
	return obj
}

// description is TBD
// Values returns a []uint32
func (obj *patternFlowCfmSlmReserved2) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.SetValues([]uint32{0})
	}
	return obj.obj.Values
}

// description is TBD
// SetValues sets the []uint32 value in the PatternFlowCfmSlmReserved2 object
func (obj *patternFlowCfmSlmReserved2) SetValues(value []uint32) PatternFlowCfmSlmReserved2 {
	obj.setChoice(PatternFlowCfmSlmReserved2Choice.VALUES)
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

// description is TBD
// Increment returns a PatternFlowCfmSlmReserved2Counter
func (obj *patternFlowCfmSlmReserved2) Increment() PatternFlowCfmSlmReserved2Counter {
	if obj.obj.Increment == nil {
		obj.setChoice(PatternFlowCfmSlmReserved2Choice.INCREMENT)
	}
	if obj.incrementHolder == nil {
		obj.incrementHolder = &patternFlowCfmSlmReserved2Counter{obj: obj.obj.Increment}
	}
	return obj.incrementHolder
}

// description is TBD
// Increment returns a PatternFlowCfmSlmReserved2Counter
func (obj *patternFlowCfmSlmReserved2) HasIncrement() bool {
	return obj.obj.Increment != nil
}

// description is TBD
// SetIncrement sets the PatternFlowCfmSlmReserved2Counter value in the PatternFlowCfmSlmReserved2 object
func (obj *patternFlowCfmSlmReserved2) SetIncrement(value PatternFlowCfmSlmReserved2Counter) PatternFlowCfmSlmReserved2 {
	obj.setChoice(PatternFlowCfmSlmReserved2Choice.INCREMENT)
	obj.incrementHolder = nil
	obj.obj.Increment = value.msg()

	return obj
}

// description is TBD
// Decrement returns a PatternFlowCfmSlmReserved2Counter
func (obj *patternFlowCfmSlmReserved2) Decrement() PatternFlowCfmSlmReserved2Counter {
	if obj.obj.Decrement == nil {
		obj.setChoice(PatternFlowCfmSlmReserved2Choice.DECREMENT)
	}
	if obj.decrementHolder == nil {
		obj.decrementHolder = &patternFlowCfmSlmReserved2Counter{obj: obj.obj.Decrement}
	}
	return obj.decrementHolder
}

// description is TBD
// Decrement returns a PatternFlowCfmSlmReserved2Counter
func (obj *patternFlowCfmSlmReserved2) HasDecrement() bool {
	return obj.obj.Decrement != nil
}

// description is TBD
// SetDecrement sets the PatternFlowCfmSlmReserved2Counter value in the PatternFlowCfmSlmReserved2 object
func (obj *patternFlowCfmSlmReserved2) SetDecrement(value PatternFlowCfmSlmReserved2Counter) PatternFlowCfmSlmReserved2 {
	obj.setChoice(PatternFlowCfmSlmReserved2Choice.DECREMENT)
	obj.decrementHolder = nil
	obj.obj.Decrement = value.msg()

	return obj
}

func (obj *patternFlowCfmSlmReserved2) validateObj(vObj *validation, set_default bool) {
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

func (obj *patternFlowCfmSlmReserved2) setDefault() {
	var choices_set int = 0
	var choice PatternFlowCfmSlmReserved2ChoiceEnum

	if obj.obj.Value != nil {
		choices_set += 1
		choice = PatternFlowCfmSlmReserved2Choice.VALUE
	}

	if len(obj.obj.Values) > 0 {
		choices_set += 1
		choice = PatternFlowCfmSlmReserved2Choice.VALUES
	}

	if obj.obj.Increment != nil {
		choices_set += 1
		choice = PatternFlowCfmSlmReserved2Choice.INCREMENT
	}

	if obj.obj.Decrement != nil {
		choices_set += 1
		choice = PatternFlowCfmSlmReserved2Choice.DECREMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(PatternFlowCfmSlmReserved2Choice.VALUE)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PatternFlowCfmSlmReserved2")
			}
		} else {
			intVal := otg.PatternFlowCfmSlmReserved2_Choice_Enum_value[string(choice)]
			enumValue := otg.PatternFlowCfmSlmReserved2_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
