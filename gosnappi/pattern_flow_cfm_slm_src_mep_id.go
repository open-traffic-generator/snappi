package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlmSrcMepId *****
type patternFlowCfmSlmSrcMepId struct {
	validation
	obj             *otg.PatternFlowCfmSlmSrcMepId
	marshaller      marshalPatternFlowCfmSlmSrcMepId
	unMarshaller    unMarshalPatternFlowCfmSlmSrcMepId
	incrementHolder PatternFlowCfmSlmSrcMepIdCounter
	decrementHolder PatternFlowCfmSlmSrcMepIdCounter
}

func NewPatternFlowCfmSlmSrcMepId() PatternFlowCfmSlmSrcMepId {
	obj := patternFlowCfmSlmSrcMepId{obj: &otg.PatternFlowCfmSlmSrcMepId{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlmSrcMepId) msg() *otg.PatternFlowCfmSlmSrcMepId {
	return obj.obj
}

func (obj *patternFlowCfmSlmSrcMepId) setMsg(msg *otg.PatternFlowCfmSlmSrcMepId) PatternFlowCfmSlmSrcMepId {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlmSrcMepId struct {
	obj *patternFlowCfmSlmSrcMepId
}

type marshalPatternFlowCfmSlmSrcMepId interface {
	// ToProto marshals PatternFlowCfmSlmSrcMepId to protobuf object *otg.PatternFlowCfmSlmSrcMepId
	ToProto() (*otg.PatternFlowCfmSlmSrcMepId, error)
	// ToPbText marshals PatternFlowCfmSlmSrcMepId to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlmSrcMepId to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlmSrcMepId to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlmSrcMepId struct {
	obj *patternFlowCfmSlmSrcMepId
}

type unMarshalPatternFlowCfmSlmSrcMepId interface {
	// FromProto unmarshals PatternFlowCfmSlmSrcMepId from protobuf object *otg.PatternFlowCfmSlmSrcMepId
	FromProto(msg *otg.PatternFlowCfmSlmSrcMepId) (PatternFlowCfmSlmSrcMepId, error)
	// FromPbText unmarshals PatternFlowCfmSlmSrcMepId from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlmSrcMepId from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlmSrcMepId from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlmSrcMepId) Marshal() marshalPatternFlowCfmSlmSrcMepId {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlmSrcMepId{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlmSrcMepId) Unmarshal() unMarshalPatternFlowCfmSlmSrcMepId {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlmSrcMepId{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlmSrcMepId) ToProto() (*otg.PatternFlowCfmSlmSrcMepId, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlmSrcMepId) FromProto(msg *otg.PatternFlowCfmSlmSrcMepId) (PatternFlowCfmSlmSrcMepId, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlmSrcMepId) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmSrcMepId) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlmSrcMepId) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmSrcMepId) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlmSrcMepId) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmSrcMepId) FromJson(value string) error {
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

func (obj *patternFlowCfmSlmSrcMepId) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmSrcMepId) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmSrcMepId) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlmSrcMepId) Clone() (PatternFlowCfmSlmSrcMepId, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlmSrcMepId()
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

func (obj *patternFlowCfmSlmSrcMepId) setNil() {
	obj.incrementHolder = nil
	obj.decrementHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PatternFlowCfmSlmSrcMepId is source MEP ID: identifier (1-8191, IEEE 802.1Q-2018 Clause 19.2) of the MEP that originates the SLM.
type PatternFlowCfmSlmSrcMepId interface {
	Validation
	// msg marshals PatternFlowCfmSlmSrcMepId to protobuf object *otg.PatternFlowCfmSlmSrcMepId
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlmSrcMepId
	// setMsg unmarshals PatternFlowCfmSlmSrcMepId from protobuf object *otg.PatternFlowCfmSlmSrcMepId
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlmSrcMepId) PatternFlowCfmSlmSrcMepId
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlmSrcMepId
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlmSrcMepId
	// validate validates PatternFlowCfmSlmSrcMepId
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlmSrcMepId, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns PatternFlowCfmSlmSrcMepIdChoiceEnum, set in PatternFlowCfmSlmSrcMepId
	Choice() PatternFlowCfmSlmSrcMepIdChoiceEnum
	// setChoice assigns PatternFlowCfmSlmSrcMepIdChoiceEnum provided by user to PatternFlowCfmSlmSrcMepId
	setChoice(value PatternFlowCfmSlmSrcMepIdChoiceEnum) PatternFlowCfmSlmSrcMepId
	// HasChoice checks if Choice has been set in PatternFlowCfmSlmSrcMepId
	HasChoice() bool
	// Value returns uint32, set in PatternFlowCfmSlmSrcMepId.
	Value() uint32
	// SetValue assigns uint32 provided by user to PatternFlowCfmSlmSrcMepId
	SetValue(value uint32) PatternFlowCfmSlmSrcMepId
	// HasValue checks if Value has been set in PatternFlowCfmSlmSrcMepId
	HasValue() bool
	// Values returns []uint32, set in PatternFlowCfmSlmSrcMepId.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to PatternFlowCfmSlmSrcMepId
	SetValues(value []uint32) PatternFlowCfmSlmSrcMepId
	// Increment returns PatternFlowCfmSlmSrcMepIdCounter, set in PatternFlowCfmSlmSrcMepId.
	// PatternFlowCfmSlmSrcMepIdCounter is integer counter pattern
	Increment() PatternFlowCfmSlmSrcMepIdCounter
	// SetIncrement assigns PatternFlowCfmSlmSrcMepIdCounter provided by user to PatternFlowCfmSlmSrcMepId.
	// PatternFlowCfmSlmSrcMepIdCounter is integer counter pattern
	SetIncrement(value PatternFlowCfmSlmSrcMepIdCounter) PatternFlowCfmSlmSrcMepId
	// HasIncrement checks if Increment has been set in PatternFlowCfmSlmSrcMepId
	HasIncrement() bool
	// Decrement returns PatternFlowCfmSlmSrcMepIdCounter, set in PatternFlowCfmSlmSrcMepId.
	// PatternFlowCfmSlmSrcMepIdCounter is integer counter pattern
	Decrement() PatternFlowCfmSlmSrcMepIdCounter
	// SetDecrement assigns PatternFlowCfmSlmSrcMepIdCounter provided by user to PatternFlowCfmSlmSrcMepId.
	// PatternFlowCfmSlmSrcMepIdCounter is integer counter pattern
	SetDecrement(value PatternFlowCfmSlmSrcMepIdCounter) PatternFlowCfmSlmSrcMepId
	// HasDecrement checks if Decrement has been set in PatternFlowCfmSlmSrcMepId
	HasDecrement() bool
	setNil()
}

type PatternFlowCfmSlmSrcMepIdChoiceEnum string

// Enum of Choice on PatternFlowCfmSlmSrcMepId
var PatternFlowCfmSlmSrcMepIdChoice = struct {
	VALUE     PatternFlowCfmSlmSrcMepIdChoiceEnum
	VALUES    PatternFlowCfmSlmSrcMepIdChoiceEnum
	INCREMENT PatternFlowCfmSlmSrcMepIdChoiceEnum
	DECREMENT PatternFlowCfmSlmSrcMepIdChoiceEnum
}{
	VALUE:     PatternFlowCfmSlmSrcMepIdChoiceEnum("value"),
	VALUES:    PatternFlowCfmSlmSrcMepIdChoiceEnum("values"),
	INCREMENT: PatternFlowCfmSlmSrcMepIdChoiceEnum("increment"),
	DECREMENT: PatternFlowCfmSlmSrcMepIdChoiceEnum("decrement"),
}

func (obj *patternFlowCfmSlmSrcMepId) Choice() PatternFlowCfmSlmSrcMepIdChoiceEnum {
	return PatternFlowCfmSlmSrcMepIdChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *patternFlowCfmSlmSrcMepId) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *patternFlowCfmSlmSrcMepId) setChoice(value PatternFlowCfmSlmSrcMepIdChoiceEnum) PatternFlowCfmSlmSrcMepId {
	intValue, ok := otg.PatternFlowCfmSlmSrcMepId_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PatternFlowCfmSlmSrcMepIdChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PatternFlowCfmSlmSrcMepId_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Decrement = nil
	obj.decrementHolder = nil
	obj.obj.Increment = nil
	obj.incrementHolder = nil
	obj.obj.Values = nil
	obj.obj.Value = nil

	if value == PatternFlowCfmSlmSrcMepIdChoice.VALUE {
		defaultValue := uint32(1)
		obj.obj.Value = &defaultValue
	}

	if value == PatternFlowCfmSlmSrcMepIdChoice.VALUES {
		defaultValue := []uint32{1}
		obj.obj.Values = defaultValue
	}

	if value == PatternFlowCfmSlmSrcMepIdChoice.INCREMENT {
		obj.obj.Increment = NewPatternFlowCfmSlmSrcMepIdCounter().msg()
	}

	if value == PatternFlowCfmSlmSrcMepIdChoice.DECREMENT {
		obj.obj.Decrement = NewPatternFlowCfmSlmSrcMepIdCounter().msg()
	}

	return obj
}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlmSrcMepId) Value() uint32 {

	if obj.obj.Value == nil {
		obj.setChoice(PatternFlowCfmSlmSrcMepIdChoice.VALUE)
	}

	return *obj.obj.Value

}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlmSrcMepId) HasValue() bool {
	return obj.obj.Value != nil
}

// description is TBD
// SetValue sets the uint32 value in the PatternFlowCfmSlmSrcMepId object
func (obj *patternFlowCfmSlmSrcMepId) SetValue(value uint32) PatternFlowCfmSlmSrcMepId {
	obj.setChoice(PatternFlowCfmSlmSrcMepIdChoice.VALUE)
	obj.obj.Value = &value
	return obj
}

// description is TBD
// Values returns a []uint32
func (obj *patternFlowCfmSlmSrcMepId) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.SetValues([]uint32{1})
	}
	return obj.obj.Values
}

// description is TBD
// SetValues sets the []uint32 value in the PatternFlowCfmSlmSrcMepId object
func (obj *patternFlowCfmSlmSrcMepId) SetValues(value []uint32) PatternFlowCfmSlmSrcMepId {
	obj.setChoice(PatternFlowCfmSlmSrcMepIdChoice.VALUES)
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

// description is TBD
// Increment returns a PatternFlowCfmSlmSrcMepIdCounter
func (obj *patternFlowCfmSlmSrcMepId) Increment() PatternFlowCfmSlmSrcMepIdCounter {
	if obj.obj.Increment == nil {
		obj.setChoice(PatternFlowCfmSlmSrcMepIdChoice.INCREMENT)
	}
	if obj.incrementHolder == nil {
		obj.incrementHolder = &patternFlowCfmSlmSrcMepIdCounter{obj: obj.obj.Increment}
	}
	return obj.incrementHolder
}

// description is TBD
// Increment returns a PatternFlowCfmSlmSrcMepIdCounter
func (obj *patternFlowCfmSlmSrcMepId) HasIncrement() bool {
	return obj.obj.Increment != nil
}

// description is TBD
// SetIncrement sets the PatternFlowCfmSlmSrcMepIdCounter value in the PatternFlowCfmSlmSrcMepId object
func (obj *patternFlowCfmSlmSrcMepId) SetIncrement(value PatternFlowCfmSlmSrcMepIdCounter) PatternFlowCfmSlmSrcMepId {
	obj.setChoice(PatternFlowCfmSlmSrcMepIdChoice.INCREMENT)
	obj.incrementHolder = nil
	obj.obj.Increment = value.msg()

	return obj
}

// description is TBD
// Decrement returns a PatternFlowCfmSlmSrcMepIdCounter
func (obj *patternFlowCfmSlmSrcMepId) Decrement() PatternFlowCfmSlmSrcMepIdCounter {
	if obj.obj.Decrement == nil {
		obj.setChoice(PatternFlowCfmSlmSrcMepIdChoice.DECREMENT)
	}
	if obj.decrementHolder == nil {
		obj.decrementHolder = &patternFlowCfmSlmSrcMepIdCounter{obj: obj.obj.Decrement}
	}
	return obj.decrementHolder
}

// description is TBD
// Decrement returns a PatternFlowCfmSlmSrcMepIdCounter
func (obj *patternFlowCfmSlmSrcMepId) HasDecrement() bool {
	return obj.obj.Decrement != nil
}

// description is TBD
// SetDecrement sets the PatternFlowCfmSlmSrcMepIdCounter value in the PatternFlowCfmSlmSrcMepId object
func (obj *patternFlowCfmSlmSrcMepId) SetDecrement(value PatternFlowCfmSlmSrcMepIdCounter) PatternFlowCfmSlmSrcMepId {
	obj.setChoice(PatternFlowCfmSlmSrcMepIdChoice.DECREMENT)
	obj.decrementHolder = nil
	obj.obj.Decrement = value.msg()

	return obj
}

func (obj *patternFlowCfmSlmSrcMepId) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Value != nil {

		if *obj.obj.Value > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlmSrcMepId.Value <= 65535 but Got %d", *obj.obj.Value))
		}

	}

	if obj.obj.Values != nil {

		for _, item := range obj.obj.Values {
			if item > 65535 {
				vObj.validationErrors = append(
					vObj.validationErrors,
					fmt.Sprintf("min(uint32) <= PatternFlowCfmSlmSrcMepId.Values <= 65535 but Got %d", item))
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

func (obj *patternFlowCfmSlmSrcMepId) setDefault() {
	var choices_set int = 0
	var choice PatternFlowCfmSlmSrcMepIdChoiceEnum

	if obj.obj.Value != nil {
		choices_set += 1
		choice = PatternFlowCfmSlmSrcMepIdChoice.VALUE
	}

	if len(obj.obj.Values) > 0 {
		choices_set += 1
		choice = PatternFlowCfmSlmSrcMepIdChoice.VALUES
	}

	if obj.obj.Increment != nil {
		choices_set += 1
		choice = PatternFlowCfmSlmSrcMepIdChoice.INCREMENT
	}

	if obj.obj.Decrement != nil {
		choices_set += 1
		choice = PatternFlowCfmSlmSrcMepIdChoice.DECREMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(PatternFlowCfmSlmSrcMepIdChoice.VALUE)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PatternFlowCfmSlmSrcMepId")
			}
		} else {
			intVal := otg.PatternFlowCfmSlmSrcMepId_Choice_Enum_value[string(choice)]
			enumValue := otg.PatternFlowCfmSlmSrcMepId_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
