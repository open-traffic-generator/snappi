package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlmReserved1 *****
type patternFlowCfmSlmReserved1 struct {
	validation
	obj             *otg.PatternFlowCfmSlmReserved1
	marshaller      marshalPatternFlowCfmSlmReserved1
	unMarshaller    unMarshalPatternFlowCfmSlmReserved1
	incrementHolder PatternFlowCfmSlmReserved1Counter
	decrementHolder PatternFlowCfmSlmReserved1Counter
}

func NewPatternFlowCfmSlmReserved1() PatternFlowCfmSlmReserved1 {
	obj := patternFlowCfmSlmReserved1{obj: &otg.PatternFlowCfmSlmReserved1{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlmReserved1) msg() *otg.PatternFlowCfmSlmReserved1 {
	return obj.obj
}

func (obj *patternFlowCfmSlmReserved1) setMsg(msg *otg.PatternFlowCfmSlmReserved1) PatternFlowCfmSlmReserved1 {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlmReserved1 struct {
	obj *patternFlowCfmSlmReserved1
}

type marshalPatternFlowCfmSlmReserved1 interface {
	// ToProto marshals PatternFlowCfmSlmReserved1 to protobuf object *otg.PatternFlowCfmSlmReserved1
	ToProto() (*otg.PatternFlowCfmSlmReserved1, error)
	// ToPbText marshals PatternFlowCfmSlmReserved1 to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlmReserved1 to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlmReserved1 to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlmReserved1 struct {
	obj *patternFlowCfmSlmReserved1
}

type unMarshalPatternFlowCfmSlmReserved1 interface {
	// FromProto unmarshals PatternFlowCfmSlmReserved1 from protobuf object *otg.PatternFlowCfmSlmReserved1
	FromProto(msg *otg.PatternFlowCfmSlmReserved1) (PatternFlowCfmSlmReserved1, error)
	// FromPbText unmarshals PatternFlowCfmSlmReserved1 from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlmReserved1 from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlmReserved1 from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlmReserved1) Marshal() marshalPatternFlowCfmSlmReserved1 {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlmReserved1{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlmReserved1) Unmarshal() unMarshalPatternFlowCfmSlmReserved1 {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlmReserved1{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlmReserved1) ToProto() (*otg.PatternFlowCfmSlmReserved1, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlmReserved1) FromProto(msg *otg.PatternFlowCfmSlmReserved1) (PatternFlowCfmSlmReserved1, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlmReserved1) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmReserved1) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlmReserved1) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmReserved1) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlmReserved1) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmReserved1) FromJson(value string) error {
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

func (obj *patternFlowCfmSlmReserved1) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmReserved1) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmReserved1) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlmReserved1) Clone() (PatternFlowCfmSlmReserved1, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlmReserved1()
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

func (obj *patternFlowCfmSlmReserved1) setNil() {
	obj.incrementHolder = nil
	obj.decrementHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PatternFlowCfmSlmReserved1 is reserved (ITU-T G.8013/Y.1731 clause 9.22): zero in a conforming SLM. On the wire the responder repurposes these 2 octets for the SLR Responder MEP ID. A non-zero value is sent as configured.
type PatternFlowCfmSlmReserved1 interface {
	Validation
	// msg marshals PatternFlowCfmSlmReserved1 to protobuf object *otg.PatternFlowCfmSlmReserved1
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlmReserved1
	// setMsg unmarshals PatternFlowCfmSlmReserved1 from protobuf object *otg.PatternFlowCfmSlmReserved1
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlmReserved1) PatternFlowCfmSlmReserved1
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlmReserved1
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlmReserved1
	// validate validates PatternFlowCfmSlmReserved1
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlmReserved1, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns PatternFlowCfmSlmReserved1ChoiceEnum, set in PatternFlowCfmSlmReserved1
	Choice() PatternFlowCfmSlmReserved1ChoiceEnum
	// setChoice assigns PatternFlowCfmSlmReserved1ChoiceEnum provided by user to PatternFlowCfmSlmReserved1
	setChoice(value PatternFlowCfmSlmReserved1ChoiceEnum) PatternFlowCfmSlmReserved1
	// HasChoice checks if Choice has been set in PatternFlowCfmSlmReserved1
	HasChoice() bool
	// Value returns uint32, set in PatternFlowCfmSlmReserved1.
	Value() uint32
	// SetValue assigns uint32 provided by user to PatternFlowCfmSlmReserved1
	SetValue(value uint32) PatternFlowCfmSlmReserved1
	// HasValue checks if Value has been set in PatternFlowCfmSlmReserved1
	HasValue() bool
	// Values returns []uint32, set in PatternFlowCfmSlmReserved1.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to PatternFlowCfmSlmReserved1
	SetValues(value []uint32) PatternFlowCfmSlmReserved1
	// Increment returns PatternFlowCfmSlmReserved1Counter, set in PatternFlowCfmSlmReserved1.
	// PatternFlowCfmSlmReserved1Counter is integer counter pattern
	Increment() PatternFlowCfmSlmReserved1Counter
	// SetIncrement assigns PatternFlowCfmSlmReserved1Counter provided by user to PatternFlowCfmSlmReserved1.
	// PatternFlowCfmSlmReserved1Counter is integer counter pattern
	SetIncrement(value PatternFlowCfmSlmReserved1Counter) PatternFlowCfmSlmReserved1
	// HasIncrement checks if Increment has been set in PatternFlowCfmSlmReserved1
	HasIncrement() bool
	// Decrement returns PatternFlowCfmSlmReserved1Counter, set in PatternFlowCfmSlmReserved1.
	// PatternFlowCfmSlmReserved1Counter is integer counter pattern
	Decrement() PatternFlowCfmSlmReserved1Counter
	// SetDecrement assigns PatternFlowCfmSlmReserved1Counter provided by user to PatternFlowCfmSlmReserved1.
	// PatternFlowCfmSlmReserved1Counter is integer counter pattern
	SetDecrement(value PatternFlowCfmSlmReserved1Counter) PatternFlowCfmSlmReserved1
	// HasDecrement checks if Decrement has been set in PatternFlowCfmSlmReserved1
	HasDecrement() bool
	setNil()
}

type PatternFlowCfmSlmReserved1ChoiceEnum string

// Enum of Choice on PatternFlowCfmSlmReserved1
var PatternFlowCfmSlmReserved1Choice = struct {
	VALUE     PatternFlowCfmSlmReserved1ChoiceEnum
	VALUES    PatternFlowCfmSlmReserved1ChoiceEnum
	INCREMENT PatternFlowCfmSlmReserved1ChoiceEnum
	DECREMENT PatternFlowCfmSlmReserved1ChoiceEnum
}{
	VALUE:     PatternFlowCfmSlmReserved1ChoiceEnum("value"),
	VALUES:    PatternFlowCfmSlmReserved1ChoiceEnum("values"),
	INCREMENT: PatternFlowCfmSlmReserved1ChoiceEnum("increment"),
	DECREMENT: PatternFlowCfmSlmReserved1ChoiceEnum("decrement"),
}

func (obj *patternFlowCfmSlmReserved1) Choice() PatternFlowCfmSlmReserved1ChoiceEnum {
	return PatternFlowCfmSlmReserved1ChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *patternFlowCfmSlmReserved1) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *patternFlowCfmSlmReserved1) setChoice(value PatternFlowCfmSlmReserved1ChoiceEnum) PatternFlowCfmSlmReserved1 {
	intValue, ok := otg.PatternFlowCfmSlmReserved1_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PatternFlowCfmSlmReserved1ChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PatternFlowCfmSlmReserved1_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Decrement = nil
	obj.decrementHolder = nil
	obj.obj.Increment = nil
	obj.incrementHolder = nil
	obj.obj.Values = nil
	obj.obj.Value = nil

	if value == PatternFlowCfmSlmReserved1Choice.VALUE {
		defaultValue := uint32(0)
		obj.obj.Value = &defaultValue
	}

	if value == PatternFlowCfmSlmReserved1Choice.VALUES {
		defaultValue := []uint32{0}
		obj.obj.Values = defaultValue
	}

	if value == PatternFlowCfmSlmReserved1Choice.INCREMENT {
		obj.obj.Increment = NewPatternFlowCfmSlmReserved1Counter().msg()
	}

	if value == PatternFlowCfmSlmReserved1Choice.DECREMENT {
		obj.obj.Decrement = NewPatternFlowCfmSlmReserved1Counter().msg()
	}

	return obj
}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlmReserved1) Value() uint32 {

	if obj.obj.Value == nil {
		obj.setChoice(PatternFlowCfmSlmReserved1Choice.VALUE)
	}

	return *obj.obj.Value

}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlmReserved1) HasValue() bool {
	return obj.obj.Value != nil
}

// description is TBD
// SetValue sets the uint32 value in the PatternFlowCfmSlmReserved1 object
func (obj *patternFlowCfmSlmReserved1) SetValue(value uint32) PatternFlowCfmSlmReserved1 {
	obj.setChoice(PatternFlowCfmSlmReserved1Choice.VALUE)
	obj.obj.Value = &value
	return obj
}

// description is TBD
// Values returns a []uint32
func (obj *patternFlowCfmSlmReserved1) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.SetValues([]uint32{0})
	}
	return obj.obj.Values
}

// description is TBD
// SetValues sets the []uint32 value in the PatternFlowCfmSlmReserved1 object
func (obj *patternFlowCfmSlmReserved1) SetValues(value []uint32) PatternFlowCfmSlmReserved1 {
	obj.setChoice(PatternFlowCfmSlmReserved1Choice.VALUES)
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

// description is TBD
// Increment returns a PatternFlowCfmSlmReserved1Counter
func (obj *patternFlowCfmSlmReserved1) Increment() PatternFlowCfmSlmReserved1Counter {
	if obj.obj.Increment == nil {
		obj.setChoice(PatternFlowCfmSlmReserved1Choice.INCREMENT)
	}
	if obj.incrementHolder == nil {
		obj.incrementHolder = &patternFlowCfmSlmReserved1Counter{obj: obj.obj.Increment}
	}
	return obj.incrementHolder
}

// description is TBD
// Increment returns a PatternFlowCfmSlmReserved1Counter
func (obj *patternFlowCfmSlmReserved1) HasIncrement() bool {
	return obj.obj.Increment != nil
}

// description is TBD
// SetIncrement sets the PatternFlowCfmSlmReserved1Counter value in the PatternFlowCfmSlmReserved1 object
func (obj *patternFlowCfmSlmReserved1) SetIncrement(value PatternFlowCfmSlmReserved1Counter) PatternFlowCfmSlmReserved1 {
	obj.setChoice(PatternFlowCfmSlmReserved1Choice.INCREMENT)
	obj.incrementHolder = nil
	obj.obj.Increment = value.msg()

	return obj
}

// description is TBD
// Decrement returns a PatternFlowCfmSlmReserved1Counter
func (obj *patternFlowCfmSlmReserved1) Decrement() PatternFlowCfmSlmReserved1Counter {
	if obj.obj.Decrement == nil {
		obj.setChoice(PatternFlowCfmSlmReserved1Choice.DECREMENT)
	}
	if obj.decrementHolder == nil {
		obj.decrementHolder = &patternFlowCfmSlmReserved1Counter{obj: obj.obj.Decrement}
	}
	return obj.decrementHolder
}

// description is TBD
// Decrement returns a PatternFlowCfmSlmReserved1Counter
func (obj *patternFlowCfmSlmReserved1) HasDecrement() bool {
	return obj.obj.Decrement != nil
}

// description is TBD
// SetDecrement sets the PatternFlowCfmSlmReserved1Counter value in the PatternFlowCfmSlmReserved1 object
func (obj *patternFlowCfmSlmReserved1) SetDecrement(value PatternFlowCfmSlmReserved1Counter) PatternFlowCfmSlmReserved1 {
	obj.setChoice(PatternFlowCfmSlmReserved1Choice.DECREMENT)
	obj.decrementHolder = nil
	obj.obj.Decrement = value.msg()

	return obj
}

func (obj *patternFlowCfmSlmReserved1) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Value != nil {

		if *obj.obj.Value > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlmReserved1.Value <= 65535 but Got %d", *obj.obj.Value))
		}

	}

	if obj.obj.Values != nil {

		for _, item := range obj.obj.Values {
			if item > 65535 {
				vObj.validationErrors = append(
					vObj.validationErrors,
					fmt.Sprintf("min(uint32) <= PatternFlowCfmSlmReserved1.Values <= 65535 but Got %d", item))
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

func (obj *patternFlowCfmSlmReserved1) setDefault() {
	var choices_set int = 0
	var choice PatternFlowCfmSlmReserved1ChoiceEnum

	if obj.obj.Value != nil {
		choices_set += 1
		choice = PatternFlowCfmSlmReserved1Choice.VALUE
	}

	if len(obj.obj.Values) > 0 {
		choices_set += 1
		choice = PatternFlowCfmSlmReserved1Choice.VALUES
	}

	if obj.obj.Increment != nil {
		choices_set += 1
		choice = PatternFlowCfmSlmReserved1Choice.INCREMENT
	}

	if obj.obj.Decrement != nil {
		choices_set += 1
		choice = PatternFlowCfmSlmReserved1Choice.DECREMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(PatternFlowCfmSlmReserved1Choice.VALUE)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PatternFlowCfmSlmReserved1")
			}
		} else {
			intVal := otg.PatternFlowCfmSlmReserved1_Choice_Enum_value[string(choice)]
			enumValue := otg.PatternFlowCfmSlmReserved1_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
