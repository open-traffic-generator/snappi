package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlrSrcMepId *****
type patternFlowCfmSlrSrcMepId struct {
	validation
	obj             *otg.PatternFlowCfmSlrSrcMepId
	marshaller      marshalPatternFlowCfmSlrSrcMepId
	unMarshaller    unMarshalPatternFlowCfmSlrSrcMepId
	incrementHolder PatternFlowCfmSlrSrcMepIdCounter
	decrementHolder PatternFlowCfmSlrSrcMepIdCounter
}

func NewPatternFlowCfmSlrSrcMepId() PatternFlowCfmSlrSrcMepId {
	obj := patternFlowCfmSlrSrcMepId{obj: &otg.PatternFlowCfmSlrSrcMepId{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlrSrcMepId) msg() *otg.PatternFlowCfmSlrSrcMepId {
	return obj.obj
}

func (obj *patternFlowCfmSlrSrcMepId) setMsg(msg *otg.PatternFlowCfmSlrSrcMepId) PatternFlowCfmSlrSrcMepId {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlrSrcMepId struct {
	obj *patternFlowCfmSlrSrcMepId
}

type marshalPatternFlowCfmSlrSrcMepId interface {
	// ToProto marshals PatternFlowCfmSlrSrcMepId to protobuf object *otg.PatternFlowCfmSlrSrcMepId
	ToProto() (*otg.PatternFlowCfmSlrSrcMepId, error)
	// ToPbText marshals PatternFlowCfmSlrSrcMepId to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlrSrcMepId to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlrSrcMepId to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlrSrcMepId struct {
	obj *patternFlowCfmSlrSrcMepId
}

type unMarshalPatternFlowCfmSlrSrcMepId interface {
	// FromProto unmarshals PatternFlowCfmSlrSrcMepId from protobuf object *otg.PatternFlowCfmSlrSrcMepId
	FromProto(msg *otg.PatternFlowCfmSlrSrcMepId) (PatternFlowCfmSlrSrcMepId, error)
	// FromPbText unmarshals PatternFlowCfmSlrSrcMepId from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlrSrcMepId from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlrSrcMepId from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlrSrcMepId) Marshal() marshalPatternFlowCfmSlrSrcMepId {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlrSrcMepId{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlrSrcMepId) Unmarshal() unMarshalPatternFlowCfmSlrSrcMepId {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlrSrcMepId{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlrSrcMepId) ToProto() (*otg.PatternFlowCfmSlrSrcMepId, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlrSrcMepId) FromProto(msg *otg.PatternFlowCfmSlrSrcMepId) (PatternFlowCfmSlrSrcMepId, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlrSrcMepId) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrSrcMepId) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlrSrcMepId) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrSrcMepId) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlrSrcMepId) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrSrcMepId) FromJson(value string) error {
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

func (obj *patternFlowCfmSlrSrcMepId) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrSrcMepId) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrSrcMepId) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlrSrcMepId) Clone() (PatternFlowCfmSlrSrcMepId, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlrSrcMepId()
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

func (obj *patternFlowCfmSlrSrcMepId) setNil() {
	obj.incrementHolder = nil
	obj.decrementHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PatternFlowCfmSlrSrcMepId is source MEP ID: a conforming SLR copies this value from the SLM it answers (ITU-T G.8013/Y.1731 clause 9.23).
type PatternFlowCfmSlrSrcMepId interface {
	Validation
	// msg marshals PatternFlowCfmSlrSrcMepId to protobuf object *otg.PatternFlowCfmSlrSrcMepId
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlrSrcMepId
	// setMsg unmarshals PatternFlowCfmSlrSrcMepId from protobuf object *otg.PatternFlowCfmSlrSrcMepId
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlrSrcMepId) PatternFlowCfmSlrSrcMepId
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlrSrcMepId
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlrSrcMepId
	// validate validates PatternFlowCfmSlrSrcMepId
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlrSrcMepId, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns PatternFlowCfmSlrSrcMepIdChoiceEnum, set in PatternFlowCfmSlrSrcMepId
	Choice() PatternFlowCfmSlrSrcMepIdChoiceEnum
	// setChoice assigns PatternFlowCfmSlrSrcMepIdChoiceEnum provided by user to PatternFlowCfmSlrSrcMepId
	setChoice(value PatternFlowCfmSlrSrcMepIdChoiceEnum) PatternFlowCfmSlrSrcMepId
	// HasChoice checks if Choice has been set in PatternFlowCfmSlrSrcMepId
	HasChoice() bool
	// Value returns uint32, set in PatternFlowCfmSlrSrcMepId.
	Value() uint32
	// SetValue assigns uint32 provided by user to PatternFlowCfmSlrSrcMepId
	SetValue(value uint32) PatternFlowCfmSlrSrcMepId
	// HasValue checks if Value has been set in PatternFlowCfmSlrSrcMepId
	HasValue() bool
	// Values returns []uint32, set in PatternFlowCfmSlrSrcMepId.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to PatternFlowCfmSlrSrcMepId
	SetValues(value []uint32) PatternFlowCfmSlrSrcMepId
	// Increment returns PatternFlowCfmSlrSrcMepIdCounter, set in PatternFlowCfmSlrSrcMepId.
	// PatternFlowCfmSlrSrcMepIdCounter is integer counter pattern
	Increment() PatternFlowCfmSlrSrcMepIdCounter
	// SetIncrement assigns PatternFlowCfmSlrSrcMepIdCounter provided by user to PatternFlowCfmSlrSrcMepId.
	// PatternFlowCfmSlrSrcMepIdCounter is integer counter pattern
	SetIncrement(value PatternFlowCfmSlrSrcMepIdCounter) PatternFlowCfmSlrSrcMepId
	// HasIncrement checks if Increment has been set in PatternFlowCfmSlrSrcMepId
	HasIncrement() bool
	// Decrement returns PatternFlowCfmSlrSrcMepIdCounter, set in PatternFlowCfmSlrSrcMepId.
	// PatternFlowCfmSlrSrcMepIdCounter is integer counter pattern
	Decrement() PatternFlowCfmSlrSrcMepIdCounter
	// SetDecrement assigns PatternFlowCfmSlrSrcMepIdCounter provided by user to PatternFlowCfmSlrSrcMepId.
	// PatternFlowCfmSlrSrcMepIdCounter is integer counter pattern
	SetDecrement(value PatternFlowCfmSlrSrcMepIdCounter) PatternFlowCfmSlrSrcMepId
	// HasDecrement checks if Decrement has been set in PatternFlowCfmSlrSrcMepId
	HasDecrement() bool
	setNil()
}

type PatternFlowCfmSlrSrcMepIdChoiceEnum string

// Enum of Choice on PatternFlowCfmSlrSrcMepId
var PatternFlowCfmSlrSrcMepIdChoice = struct {
	VALUE     PatternFlowCfmSlrSrcMepIdChoiceEnum
	VALUES    PatternFlowCfmSlrSrcMepIdChoiceEnum
	INCREMENT PatternFlowCfmSlrSrcMepIdChoiceEnum
	DECREMENT PatternFlowCfmSlrSrcMepIdChoiceEnum
}{
	VALUE:     PatternFlowCfmSlrSrcMepIdChoiceEnum("value"),
	VALUES:    PatternFlowCfmSlrSrcMepIdChoiceEnum("values"),
	INCREMENT: PatternFlowCfmSlrSrcMepIdChoiceEnum("increment"),
	DECREMENT: PatternFlowCfmSlrSrcMepIdChoiceEnum("decrement"),
}

func (obj *patternFlowCfmSlrSrcMepId) Choice() PatternFlowCfmSlrSrcMepIdChoiceEnum {
	return PatternFlowCfmSlrSrcMepIdChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *patternFlowCfmSlrSrcMepId) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *patternFlowCfmSlrSrcMepId) setChoice(value PatternFlowCfmSlrSrcMepIdChoiceEnum) PatternFlowCfmSlrSrcMepId {
	intValue, ok := otg.PatternFlowCfmSlrSrcMepId_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PatternFlowCfmSlrSrcMepIdChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PatternFlowCfmSlrSrcMepId_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Decrement = nil
	obj.decrementHolder = nil
	obj.obj.Increment = nil
	obj.incrementHolder = nil
	obj.obj.Values = nil
	obj.obj.Value = nil

	if value == PatternFlowCfmSlrSrcMepIdChoice.VALUE {
		defaultValue := uint32(1)
		obj.obj.Value = &defaultValue
	}

	if value == PatternFlowCfmSlrSrcMepIdChoice.VALUES {
		defaultValue := []uint32{1}
		obj.obj.Values = defaultValue
	}

	if value == PatternFlowCfmSlrSrcMepIdChoice.INCREMENT {
		obj.obj.Increment = NewPatternFlowCfmSlrSrcMepIdCounter().msg()
	}

	if value == PatternFlowCfmSlrSrcMepIdChoice.DECREMENT {
		obj.obj.Decrement = NewPatternFlowCfmSlrSrcMepIdCounter().msg()
	}

	return obj
}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlrSrcMepId) Value() uint32 {

	if obj.obj.Value == nil {
		obj.setChoice(PatternFlowCfmSlrSrcMepIdChoice.VALUE)
	}

	return *obj.obj.Value

}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlrSrcMepId) HasValue() bool {
	return obj.obj.Value != nil
}

// description is TBD
// SetValue sets the uint32 value in the PatternFlowCfmSlrSrcMepId object
func (obj *patternFlowCfmSlrSrcMepId) SetValue(value uint32) PatternFlowCfmSlrSrcMepId {
	obj.setChoice(PatternFlowCfmSlrSrcMepIdChoice.VALUE)
	obj.obj.Value = &value
	return obj
}

// description is TBD
// Values returns a []uint32
func (obj *patternFlowCfmSlrSrcMepId) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.SetValues([]uint32{1})
	}
	return obj.obj.Values
}

// description is TBD
// SetValues sets the []uint32 value in the PatternFlowCfmSlrSrcMepId object
func (obj *patternFlowCfmSlrSrcMepId) SetValues(value []uint32) PatternFlowCfmSlrSrcMepId {
	obj.setChoice(PatternFlowCfmSlrSrcMepIdChoice.VALUES)
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

// description is TBD
// Increment returns a PatternFlowCfmSlrSrcMepIdCounter
func (obj *patternFlowCfmSlrSrcMepId) Increment() PatternFlowCfmSlrSrcMepIdCounter {
	if obj.obj.Increment == nil {
		obj.setChoice(PatternFlowCfmSlrSrcMepIdChoice.INCREMENT)
	}
	if obj.incrementHolder == nil {
		obj.incrementHolder = &patternFlowCfmSlrSrcMepIdCounter{obj: obj.obj.Increment}
	}
	return obj.incrementHolder
}

// description is TBD
// Increment returns a PatternFlowCfmSlrSrcMepIdCounter
func (obj *patternFlowCfmSlrSrcMepId) HasIncrement() bool {
	return obj.obj.Increment != nil
}

// description is TBD
// SetIncrement sets the PatternFlowCfmSlrSrcMepIdCounter value in the PatternFlowCfmSlrSrcMepId object
func (obj *patternFlowCfmSlrSrcMepId) SetIncrement(value PatternFlowCfmSlrSrcMepIdCounter) PatternFlowCfmSlrSrcMepId {
	obj.setChoice(PatternFlowCfmSlrSrcMepIdChoice.INCREMENT)
	obj.incrementHolder = nil
	obj.obj.Increment = value.msg()

	return obj
}

// description is TBD
// Decrement returns a PatternFlowCfmSlrSrcMepIdCounter
func (obj *patternFlowCfmSlrSrcMepId) Decrement() PatternFlowCfmSlrSrcMepIdCounter {
	if obj.obj.Decrement == nil {
		obj.setChoice(PatternFlowCfmSlrSrcMepIdChoice.DECREMENT)
	}
	if obj.decrementHolder == nil {
		obj.decrementHolder = &patternFlowCfmSlrSrcMepIdCounter{obj: obj.obj.Decrement}
	}
	return obj.decrementHolder
}

// description is TBD
// Decrement returns a PatternFlowCfmSlrSrcMepIdCounter
func (obj *patternFlowCfmSlrSrcMepId) HasDecrement() bool {
	return obj.obj.Decrement != nil
}

// description is TBD
// SetDecrement sets the PatternFlowCfmSlrSrcMepIdCounter value in the PatternFlowCfmSlrSrcMepId object
func (obj *patternFlowCfmSlrSrcMepId) SetDecrement(value PatternFlowCfmSlrSrcMepIdCounter) PatternFlowCfmSlrSrcMepId {
	obj.setChoice(PatternFlowCfmSlrSrcMepIdChoice.DECREMENT)
	obj.decrementHolder = nil
	obj.obj.Decrement = value.msg()

	return obj
}

func (obj *patternFlowCfmSlrSrcMepId) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Value != nil {

		if *obj.obj.Value > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlrSrcMepId.Value <= 65535 but Got %d", *obj.obj.Value))
		}

	}

	if obj.obj.Values != nil {

		for _, item := range obj.obj.Values {
			if item > 65535 {
				vObj.validationErrors = append(
					vObj.validationErrors,
					fmt.Sprintf("min(uint32) <= PatternFlowCfmSlrSrcMepId.Values <= 65535 but Got %d", item))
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

func (obj *patternFlowCfmSlrSrcMepId) setDefault() {
	var choices_set int = 0
	var choice PatternFlowCfmSlrSrcMepIdChoiceEnum

	if obj.obj.Value != nil {
		choices_set += 1
		choice = PatternFlowCfmSlrSrcMepIdChoice.VALUE
	}

	if len(obj.obj.Values) > 0 {
		choices_set += 1
		choice = PatternFlowCfmSlrSrcMepIdChoice.VALUES
	}

	if obj.obj.Increment != nil {
		choices_set += 1
		choice = PatternFlowCfmSlrSrcMepIdChoice.INCREMENT
	}

	if obj.obj.Decrement != nil {
		choices_set += 1
		choice = PatternFlowCfmSlrSrcMepIdChoice.DECREMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(PatternFlowCfmSlrSrcMepIdChoice.VALUE)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PatternFlowCfmSlrSrcMepId")
			}
		} else {
			intVal := otg.PatternFlowCfmSlrSrcMepId_Choice_Enum_value[string(choice)]
			enumValue := otg.PatternFlowCfmSlrSrcMepId_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
