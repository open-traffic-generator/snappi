package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlmTestId *****
type patternFlowCfmSlmTestId struct {
	validation
	obj             *otg.PatternFlowCfmSlmTestId
	marshaller      marshalPatternFlowCfmSlmTestId
	unMarshaller    unMarshalPatternFlowCfmSlmTestId
	incrementHolder PatternFlowCfmSlmTestIdCounter
	decrementHolder PatternFlowCfmSlmTestIdCounter
}

func NewPatternFlowCfmSlmTestId() PatternFlowCfmSlmTestId {
	obj := patternFlowCfmSlmTestId{obj: &otg.PatternFlowCfmSlmTestId{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlmTestId) msg() *otg.PatternFlowCfmSlmTestId {
	return obj.obj
}

func (obj *patternFlowCfmSlmTestId) setMsg(msg *otg.PatternFlowCfmSlmTestId) PatternFlowCfmSlmTestId {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlmTestId struct {
	obj *patternFlowCfmSlmTestId
}

type marshalPatternFlowCfmSlmTestId interface {
	// ToProto marshals PatternFlowCfmSlmTestId to protobuf object *otg.PatternFlowCfmSlmTestId
	ToProto() (*otg.PatternFlowCfmSlmTestId, error)
	// ToPbText marshals PatternFlowCfmSlmTestId to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlmTestId to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlmTestId to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlmTestId struct {
	obj *patternFlowCfmSlmTestId
}

type unMarshalPatternFlowCfmSlmTestId interface {
	// FromProto unmarshals PatternFlowCfmSlmTestId from protobuf object *otg.PatternFlowCfmSlmTestId
	FromProto(msg *otg.PatternFlowCfmSlmTestId) (PatternFlowCfmSlmTestId, error)
	// FromPbText unmarshals PatternFlowCfmSlmTestId from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlmTestId from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlmTestId from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlmTestId) Marshal() marshalPatternFlowCfmSlmTestId {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlmTestId{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlmTestId) Unmarshal() unMarshalPatternFlowCfmSlmTestId {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlmTestId{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlmTestId) ToProto() (*otg.PatternFlowCfmSlmTestId, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlmTestId) FromProto(msg *otg.PatternFlowCfmSlmTestId) (PatternFlowCfmSlmTestId, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlmTestId) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmTestId) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlmTestId) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmTestId) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlmTestId) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmTestId) FromJson(value string) error {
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

func (obj *patternFlowCfmSlmTestId) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmTestId) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmTestId) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlmTestId) Clone() (PatternFlowCfmSlmTestId, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlmTestId()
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

func (obj *patternFlowCfmSlmTestId) setNil() {
	obj.incrementHolder = nil
	obj.decrementHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PatternFlowCfmSlmTestId is test ID identifying the synthetic loss measurement session (ITU-T G.8013/Y.1731 clause 9.22). The responder copies this value into the SLR.
type PatternFlowCfmSlmTestId interface {
	Validation
	// msg marshals PatternFlowCfmSlmTestId to protobuf object *otg.PatternFlowCfmSlmTestId
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlmTestId
	// setMsg unmarshals PatternFlowCfmSlmTestId from protobuf object *otg.PatternFlowCfmSlmTestId
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlmTestId) PatternFlowCfmSlmTestId
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlmTestId
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlmTestId
	// validate validates PatternFlowCfmSlmTestId
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlmTestId, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns PatternFlowCfmSlmTestIdChoiceEnum, set in PatternFlowCfmSlmTestId
	Choice() PatternFlowCfmSlmTestIdChoiceEnum
	// setChoice assigns PatternFlowCfmSlmTestIdChoiceEnum provided by user to PatternFlowCfmSlmTestId
	setChoice(value PatternFlowCfmSlmTestIdChoiceEnum) PatternFlowCfmSlmTestId
	// HasChoice checks if Choice has been set in PatternFlowCfmSlmTestId
	HasChoice() bool
	// Value returns uint32, set in PatternFlowCfmSlmTestId.
	Value() uint32
	// SetValue assigns uint32 provided by user to PatternFlowCfmSlmTestId
	SetValue(value uint32) PatternFlowCfmSlmTestId
	// HasValue checks if Value has been set in PatternFlowCfmSlmTestId
	HasValue() bool
	// Values returns []uint32, set in PatternFlowCfmSlmTestId.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to PatternFlowCfmSlmTestId
	SetValues(value []uint32) PatternFlowCfmSlmTestId
	// Increment returns PatternFlowCfmSlmTestIdCounter, set in PatternFlowCfmSlmTestId.
	// PatternFlowCfmSlmTestIdCounter is integer counter pattern
	Increment() PatternFlowCfmSlmTestIdCounter
	// SetIncrement assigns PatternFlowCfmSlmTestIdCounter provided by user to PatternFlowCfmSlmTestId.
	// PatternFlowCfmSlmTestIdCounter is integer counter pattern
	SetIncrement(value PatternFlowCfmSlmTestIdCounter) PatternFlowCfmSlmTestId
	// HasIncrement checks if Increment has been set in PatternFlowCfmSlmTestId
	HasIncrement() bool
	// Decrement returns PatternFlowCfmSlmTestIdCounter, set in PatternFlowCfmSlmTestId.
	// PatternFlowCfmSlmTestIdCounter is integer counter pattern
	Decrement() PatternFlowCfmSlmTestIdCounter
	// SetDecrement assigns PatternFlowCfmSlmTestIdCounter provided by user to PatternFlowCfmSlmTestId.
	// PatternFlowCfmSlmTestIdCounter is integer counter pattern
	SetDecrement(value PatternFlowCfmSlmTestIdCounter) PatternFlowCfmSlmTestId
	// HasDecrement checks if Decrement has been set in PatternFlowCfmSlmTestId
	HasDecrement() bool
	setNil()
}

type PatternFlowCfmSlmTestIdChoiceEnum string

// Enum of Choice on PatternFlowCfmSlmTestId
var PatternFlowCfmSlmTestIdChoice = struct {
	VALUE     PatternFlowCfmSlmTestIdChoiceEnum
	VALUES    PatternFlowCfmSlmTestIdChoiceEnum
	INCREMENT PatternFlowCfmSlmTestIdChoiceEnum
	DECREMENT PatternFlowCfmSlmTestIdChoiceEnum
}{
	VALUE:     PatternFlowCfmSlmTestIdChoiceEnum("value"),
	VALUES:    PatternFlowCfmSlmTestIdChoiceEnum("values"),
	INCREMENT: PatternFlowCfmSlmTestIdChoiceEnum("increment"),
	DECREMENT: PatternFlowCfmSlmTestIdChoiceEnum("decrement"),
}

func (obj *patternFlowCfmSlmTestId) Choice() PatternFlowCfmSlmTestIdChoiceEnum {
	return PatternFlowCfmSlmTestIdChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *patternFlowCfmSlmTestId) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *patternFlowCfmSlmTestId) setChoice(value PatternFlowCfmSlmTestIdChoiceEnum) PatternFlowCfmSlmTestId {
	intValue, ok := otg.PatternFlowCfmSlmTestId_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PatternFlowCfmSlmTestIdChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PatternFlowCfmSlmTestId_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Decrement = nil
	obj.decrementHolder = nil
	obj.obj.Increment = nil
	obj.incrementHolder = nil
	obj.obj.Values = nil
	obj.obj.Value = nil

	if value == PatternFlowCfmSlmTestIdChoice.VALUE {
		defaultValue := uint32(0)
		obj.obj.Value = &defaultValue
	}

	if value == PatternFlowCfmSlmTestIdChoice.VALUES {
		defaultValue := []uint32{0}
		obj.obj.Values = defaultValue
	}

	if value == PatternFlowCfmSlmTestIdChoice.INCREMENT {
		obj.obj.Increment = NewPatternFlowCfmSlmTestIdCounter().msg()
	}

	if value == PatternFlowCfmSlmTestIdChoice.DECREMENT {
		obj.obj.Decrement = NewPatternFlowCfmSlmTestIdCounter().msg()
	}

	return obj
}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlmTestId) Value() uint32 {

	if obj.obj.Value == nil {
		obj.setChoice(PatternFlowCfmSlmTestIdChoice.VALUE)
	}

	return *obj.obj.Value

}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlmTestId) HasValue() bool {
	return obj.obj.Value != nil
}

// description is TBD
// SetValue sets the uint32 value in the PatternFlowCfmSlmTestId object
func (obj *patternFlowCfmSlmTestId) SetValue(value uint32) PatternFlowCfmSlmTestId {
	obj.setChoice(PatternFlowCfmSlmTestIdChoice.VALUE)
	obj.obj.Value = &value
	return obj
}

// description is TBD
// Values returns a []uint32
func (obj *patternFlowCfmSlmTestId) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.SetValues([]uint32{0})
	}
	return obj.obj.Values
}

// description is TBD
// SetValues sets the []uint32 value in the PatternFlowCfmSlmTestId object
func (obj *patternFlowCfmSlmTestId) SetValues(value []uint32) PatternFlowCfmSlmTestId {
	obj.setChoice(PatternFlowCfmSlmTestIdChoice.VALUES)
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

// description is TBD
// Increment returns a PatternFlowCfmSlmTestIdCounter
func (obj *patternFlowCfmSlmTestId) Increment() PatternFlowCfmSlmTestIdCounter {
	if obj.obj.Increment == nil {
		obj.setChoice(PatternFlowCfmSlmTestIdChoice.INCREMENT)
	}
	if obj.incrementHolder == nil {
		obj.incrementHolder = &patternFlowCfmSlmTestIdCounter{obj: obj.obj.Increment}
	}
	return obj.incrementHolder
}

// description is TBD
// Increment returns a PatternFlowCfmSlmTestIdCounter
func (obj *patternFlowCfmSlmTestId) HasIncrement() bool {
	return obj.obj.Increment != nil
}

// description is TBD
// SetIncrement sets the PatternFlowCfmSlmTestIdCounter value in the PatternFlowCfmSlmTestId object
func (obj *patternFlowCfmSlmTestId) SetIncrement(value PatternFlowCfmSlmTestIdCounter) PatternFlowCfmSlmTestId {
	obj.setChoice(PatternFlowCfmSlmTestIdChoice.INCREMENT)
	obj.incrementHolder = nil
	obj.obj.Increment = value.msg()

	return obj
}

// description is TBD
// Decrement returns a PatternFlowCfmSlmTestIdCounter
func (obj *patternFlowCfmSlmTestId) Decrement() PatternFlowCfmSlmTestIdCounter {
	if obj.obj.Decrement == nil {
		obj.setChoice(PatternFlowCfmSlmTestIdChoice.DECREMENT)
	}
	if obj.decrementHolder == nil {
		obj.decrementHolder = &patternFlowCfmSlmTestIdCounter{obj: obj.obj.Decrement}
	}
	return obj.decrementHolder
}

// description is TBD
// Decrement returns a PatternFlowCfmSlmTestIdCounter
func (obj *patternFlowCfmSlmTestId) HasDecrement() bool {
	return obj.obj.Decrement != nil
}

// description is TBD
// SetDecrement sets the PatternFlowCfmSlmTestIdCounter value in the PatternFlowCfmSlmTestId object
func (obj *patternFlowCfmSlmTestId) SetDecrement(value PatternFlowCfmSlmTestIdCounter) PatternFlowCfmSlmTestId {
	obj.setChoice(PatternFlowCfmSlmTestIdChoice.DECREMENT)
	obj.decrementHolder = nil
	obj.obj.Decrement = value.msg()

	return obj
}

func (obj *patternFlowCfmSlmTestId) validateObj(vObj *validation, set_default bool) {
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

func (obj *patternFlowCfmSlmTestId) setDefault() {
	var choices_set int = 0
	var choice PatternFlowCfmSlmTestIdChoiceEnum

	if obj.obj.Value != nil {
		choices_set += 1
		choice = PatternFlowCfmSlmTestIdChoice.VALUE
	}

	if len(obj.obj.Values) > 0 {
		choices_set += 1
		choice = PatternFlowCfmSlmTestIdChoice.VALUES
	}

	if obj.obj.Increment != nil {
		choices_set += 1
		choice = PatternFlowCfmSlmTestIdChoice.INCREMENT
	}

	if obj.obj.Decrement != nil {
		choices_set += 1
		choice = PatternFlowCfmSlmTestIdChoice.DECREMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(PatternFlowCfmSlmTestIdChoice.VALUE)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PatternFlowCfmSlmTestId")
			}
		} else {
			intVal := otg.PatternFlowCfmSlmTestId_Choice_Enum_value[string(choice)]
			enumValue := otg.PatternFlowCfmSlmTestId_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
