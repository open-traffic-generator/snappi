package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlrRspMepId *****
type patternFlowCfmSlrRspMepId struct {
	validation
	obj             *otg.PatternFlowCfmSlrRspMepId
	marshaller      marshalPatternFlowCfmSlrRspMepId
	unMarshaller    unMarshalPatternFlowCfmSlrRspMepId
	incrementHolder PatternFlowCfmSlrRspMepIdCounter
	decrementHolder PatternFlowCfmSlrRspMepIdCounter
}

func NewPatternFlowCfmSlrRspMepId() PatternFlowCfmSlrRspMepId {
	obj := patternFlowCfmSlrRspMepId{obj: &otg.PatternFlowCfmSlrRspMepId{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlrRspMepId) msg() *otg.PatternFlowCfmSlrRspMepId {
	return obj.obj
}

func (obj *patternFlowCfmSlrRspMepId) setMsg(msg *otg.PatternFlowCfmSlrRspMepId) PatternFlowCfmSlrRspMepId {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlrRspMepId struct {
	obj *patternFlowCfmSlrRspMepId
}

type marshalPatternFlowCfmSlrRspMepId interface {
	// ToProto marshals PatternFlowCfmSlrRspMepId to protobuf object *otg.PatternFlowCfmSlrRspMepId
	ToProto() (*otg.PatternFlowCfmSlrRspMepId, error)
	// ToPbText marshals PatternFlowCfmSlrRspMepId to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlrRspMepId to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlrRspMepId to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlrRspMepId struct {
	obj *patternFlowCfmSlrRspMepId
}

type unMarshalPatternFlowCfmSlrRspMepId interface {
	// FromProto unmarshals PatternFlowCfmSlrRspMepId from protobuf object *otg.PatternFlowCfmSlrRspMepId
	FromProto(msg *otg.PatternFlowCfmSlrRspMepId) (PatternFlowCfmSlrRspMepId, error)
	// FromPbText unmarshals PatternFlowCfmSlrRspMepId from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlrRspMepId from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlrRspMepId from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlrRspMepId) Marshal() marshalPatternFlowCfmSlrRspMepId {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlrRspMepId{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlrRspMepId) Unmarshal() unMarshalPatternFlowCfmSlrRspMepId {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlrRspMepId{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlrRspMepId) ToProto() (*otg.PatternFlowCfmSlrRspMepId, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlrRspMepId) FromProto(msg *otg.PatternFlowCfmSlrRspMepId) (PatternFlowCfmSlrRspMepId, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlrRspMepId) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrRspMepId) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlrRspMepId) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrRspMepId) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlrRspMepId) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrRspMepId) FromJson(value string) error {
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

func (obj *patternFlowCfmSlrRspMepId) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrRspMepId) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrRspMepId) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlrRspMepId) Clone() (PatternFlowCfmSlrRspMepId, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlrRspMepId()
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

func (obj *patternFlowCfmSlrRspMepId) setNil() {
	obj.incrementHolder = nil
	obj.decrementHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PatternFlowCfmSlrRspMepId is responder MEP ID: identifier (1-8191, IEEE 802.1Q-2018 Clause 19.2) of the MEP that transmits the SLR. Carried in the 2 octets that are Reserved in the SLM (ITU-T G.8013/Y.1731 clause 9.23).
type PatternFlowCfmSlrRspMepId interface {
	Validation
	// msg marshals PatternFlowCfmSlrRspMepId to protobuf object *otg.PatternFlowCfmSlrRspMepId
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlrRspMepId
	// setMsg unmarshals PatternFlowCfmSlrRspMepId from protobuf object *otg.PatternFlowCfmSlrRspMepId
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlrRspMepId) PatternFlowCfmSlrRspMepId
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlrRspMepId
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlrRspMepId
	// validate validates PatternFlowCfmSlrRspMepId
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlrRspMepId, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns PatternFlowCfmSlrRspMepIdChoiceEnum, set in PatternFlowCfmSlrRspMepId
	Choice() PatternFlowCfmSlrRspMepIdChoiceEnum
	// setChoice assigns PatternFlowCfmSlrRspMepIdChoiceEnum provided by user to PatternFlowCfmSlrRspMepId
	setChoice(value PatternFlowCfmSlrRspMepIdChoiceEnum) PatternFlowCfmSlrRspMepId
	// HasChoice checks if Choice has been set in PatternFlowCfmSlrRspMepId
	HasChoice() bool
	// Value returns uint32, set in PatternFlowCfmSlrRspMepId.
	Value() uint32
	// SetValue assigns uint32 provided by user to PatternFlowCfmSlrRspMepId
	SetValue(value uint32) PatternFlowCfmSlrRspMepId
	// HasValue checks if Value has been set in PatternFlowCfmSlrRspMepId
	HasValue() bool
	// Values returns []uint32, set in PatternFlowCfmSlrRspMepId.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to PatternFlowCfmSlrRspMepId
	SetValues(value []uint32) PatternFlowCfmSlrRspMepId
	// Increment returns PatternFlowCfmSlrRspMepIdCounter, set in PatternFlowCfmSlrRspMepId.
	// PatternFlowCfmSlrRspMepIdCounter is integer counter pattern
	Increment() PatternFlowCfmSlrRspMepIdCounter
	// SetIncrement assigns PatternFlowCfmSlrRspMepIdCounter provided by user to PatternFlowCfmSlrRspMepId.
	// PatternFlowCfmSlrRspMepIdCounter is integer counter pattern
	SetIncrement(value PatternFlowCfmSlrRspMepIdCounter) PatternFlowCfmSlrRspMepId
	// HasIncrement checks if Increment has been set in PatternFlowCfmSlrRspMepId
	HasIncrement() bool
	// Decrement returns PatternFlowCfmSlrRspMepIdCounter, set in PatternFlowCfmSlrRspMepId.
	// PatternFlowCfmSlrRspMepIdCounter is integer counter pattern
	Decrement() PatternFlowCfmSlrRspMepIdCounter
	// SetDecrement assigns PatternFlowCfmSlrRspMepIdCounter provided by user to PatternFlowCfmSlrRspMepId.
	// PatternFlowCfmSlrRspMepIdCounter is integer counter pattern
	SetDecrement(value PatternFlowCfmSlrRspMepIdCounter) PatternFlowCfmSlrRspMepId
	// HasDecrement checks if Decrement has been set in PatternFlowCfmSlrRspMepId
	HasDecrement() bool
	setNil()
}

type PatternFlowCfmSlrRspMepIdChoiceEnum string

// Enum of Choice on PatternFlowCfmSlrRspMepId
var PatternFlowCfmSlrRspMepIdChoice = struct {
	VALUE     PatternFlowCfmSlrRspMepIdChoiceEnum
	VALUES    PatternFlowCfmSlrRspMepIdChoiceEnum
	INCREMENT PatternFlowCfmSlrRspMepIdChoiceEnum
	DECREMENT PatternFlowCfmSlrRspMepIdChoiceEnum
}{
	VALUE:     PatternFlowCfmSlrRspMepIdChoiceEnum("value"),
	VALUES:    PatternFlowCfmSlrRspMepIdChoiceEnum("values"),
	INCREMENT: PatternFlowCfmSlrRspMepIdChoiceEnum("increment"),
	DECREMENT: PatternFlowCfmSlrRspMepIdChoiceEnum("decrement"),
}

func (obj *patternFlowCfmSlrRspMepId) Choice() PatternFlowCfmSlrRspMepIdChoiceEnum {
	return PatternFlowCfmSlrRspMepIdChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *patternFlowCfmSlrRspMepId) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *patternFlowCfmSlrRspMepId) setChoice(value PatternFlowCfmSlrRspMepIdChoiceEnum) PatternFlowCfmSlrRspMepId {
	intValue, ok := otg.PatternFlowCfmSlrRspMepId_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PatternFlowCfmSlrRspMepIdChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PatternFlowCfmSlrRspMepId_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Decrement = nil
	obj.decrementHolder = nil
	obj.obj.Increment = nil
	obj.incrementHolder = nil
	obj.obj.Values = nil
	obj.obj.Value = nil

	if value == PatternFlowCfmSlrRspMepIdChoice.VALUE {
		defaultValue := uint32(1)
		obj.obj.Value = &defaultValue
	}

	if value == PatternFlowCfmSlrRspMepIdChoice.VALUES {
		defaultValue := []uint32{1}
		obj.obj.Values = defaultValue
	}

	if value == PatternFlowCfmSlrRspMepIdChoice.INCREMENT {
		obj.obj.Increment = NewPatternFlowCfmSlrRspMepIdCounter().msg()
	}

	if value == PatternFlowCfmSlrRspMepIdChoice.DECREMENT {
		obj.obj.Decrement = NewPatternFlowCfmSlrRspMepIdCounter().msg()
	}

	return obj
}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlrRspMepId) Value() uint32 {

	if obj.obj.Value == nil {
		obj.setChoice(PatternFlowCfmSlrRspMepIdChoice.VALUE)
	}

	return *obj.obj.Value

}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlrRspMepId) HasValue() bool {
	return obj.obj.Value != nil
}

// description is TBD
// SetValue sets the uint32 value in the PatternFlowCfmSlrRspMepId object
func (obj *patternFlowCfmSlrRspMepId) SetValue(value uint32) PatternFlowCfmSlrRspMepId {
	obj.setChoice(PatternFlowCfmSlrRspMepIdChoice.VALUE)
	obj.obj.Value = &value
	return obj
}

// description is TBD
// Values returns a []uint32
func (obj *patternFlowCfmSlrRspMepId) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.SetValues([]uint32{1})
	}
	return obj.obj.Values
}

// description is TBD
// SetValues sets the []uint32 value in the PatternFlowCfmSlrRspMepId object
func (obj *patternFlowCfmSlrRspMepId) SetValues(value []uint32) PatternFlowCfmSlrRspMepId {
	obj.setChoice(PatternFlowCfmSlrRspMepIdChoice.VALUES)
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

// description is TBD
// Increment returns a PatternFlowCfmSlrRspMepIdCounter
func (obj *patternFlowCfmSlrRspMepId) Increment() PatternFlowCfmSlrRspMepIdCounter {
	if obj.obj.Increment == nil {
		obj.setChoice(PatternFlowCfmSlrRspMepIdChoice.INCREMENT)
	}
	if obj.incrementHolder == nil {
		obj.incrementHolder = &patternFlowCfmSlrRspMepIdCounter{obj: obj.obj.Increment}
	}
	return obj.incrementHolder
}

// description is TBD
// Increment returns a PatternFlowCfmSlrRspMepIdCounter
func (obj *patternFlowCfmSlrRspMepId) HasIncrement() bool {
	return obj.obj.Increment != nil
}

// description is TBD
// SetIncrement sets the PatternFlowCfmSlrRspMepIdCounter value in the PatternFlowCfmSlrRspMepId object
func (obj *patternFlowCfmSlrRspMepId) SetIncrement(value PatternFlowCfmSlrRspMepIdCounter) PatternFlowCfmSlrRspMepId {
	obj.setChoice(PatternFlowCfmSlrRspMepIdChoice.INCREMENT)
	obj.incrementHolder = nil
	obj.obj.Increment = value.msg()

	return obj
}

// description is TBD
// Decrement returns a PatternFlowCfmSlrRspMepIdCounter
func (obj *patternFlowCfmSlrRspMepId) Decrement() PatternFlowCfmSlrRspMepIdCounter {
	if obj.obj.Decrement == nil {
		obj.setChoice(PatternFlowCfmSlrRspMepIdChoice.DECREMENT)
	}
	if obj.decrementHolder == nil {
		obj.decrementHolder = &patternFlowCfmSlrRspMepIdCounter{obj: obj.obj.Decrement}
	}
	return obj.decrementHolder
}

// description is TBD
// Decrement returns a PatternFlowCfmSlrRspMepIdCounter
func (obj *patternFlowCfmSlrRspMepId) HasDecrement() bool {
	return obj.obj.Decrement != nil
}

// description is TBD
// SetDecrement sets the PatternFlowCfmSlrRspMepIdCounter value in the PatternFlowCfmSlrRspMepId object
func (obj *patternFlowCfmSlrRspMepId) SetDecrement(value PatternFlowCfmSlrRspMepIdCounter) PatternFlowCfmSlrRspMepId {
	obj.setChoice(PatternFlowCfmSlrRspMepIdChoice.DECREMENT)
	obj.decrementHolder = nil
	obj.obj.Decrement = value.msg()

	return obj
}

func (obj *patternFlowCfmSlrRspMepId) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Value != nil {

		if *obj.obj.Value > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlrRspMepId.Value <= 65535 but Got %d", *obj.obj.Value))
		}

	}

	if obj.obj.Values != nil {

		for _, item := range obj.obj.Values {
			if item > 65535 {
				vObj.validationErrors = append(
					vObj.validationErrors,
					fmt.Sprintf("min(uint32) <= PatternFlowCfmSlrRspMepId.Values <= 65535 but Got %d", item))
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

func (obj *patternFlowCfmSlrRspMepId) setDefault() {
	var choices_set int = 0
	var choice PatternFlowCfmSlrRspMepIdChoiceEnum

	if obj.obj.Value != nil {
		choices_set += 1
		choice = PatternFlowCfmSlrRspMepIdChoice.VALUE
	}

	if len(obj.obj.Values) > 0 {
		choices_set += 1
		choice = PatternFlowCfmSlrRspMepIdChoice.VALUES
	}

	if obj.obj.Increment != nil {
		choices_set += 1
		choice = PatternFlowCfmSlrRspMepIdChoice.INCREMENT
	}

	if obj.obj.Decrement != nil {
		choices_set += 1
		choice = PatternFlowCfmSlrRspMepIdChoice.DECREMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(PatternFlowCfmSlrRspMepIdChoice.VALUE)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PatternFlowCfmSlrRspMepId")
			}
		} else {
			intVal := otg.PatternFlowCfmSlrRspMepId_Choice_Enum_value[string(choice)]
			enumValue := otg.PatternFlowCfmSlrRspMepId_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
