package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlmTxFcf *****
type patternFlowCfmSlmTxFcf struct {
	validation
	obj             *otg.PatternFlowCfmSlmTxFcf
	marshaller      marshalPatternFlowCfmSlmTxFcf
	unMarshaller    unMarshalPatternFlowCfmSlmTxFcf
	incrementHolder PatternFlowCfmSlmTxFcfCounter
	decrementHolder PatternFlowCfmSlmTxFcfCounter
}

func NewPatternFlowCfmSlmTxFcf() PatternFlowCfmSlmTxFcf {
	obj := patternFlowCfmSlmTxFcf{obj: &otg.PatternFlowCfmSlmTxFcf{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlmTxFcf) msg() *otg.PatternFlowCfmSlmTxFcf {
	return obj.obj
}

func (obj *patternFlowCfmSlmTxFcf) setMsg(msg *otg.PatternFlowCfmSlmTxFcf) PatternFlowCfmSlmTxFcf {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlmTxFcf struct {
	obj *patternFlowCfmSlmTxFcf
}

type marshalPatternFlowCfmSlmTxFcf interface {
	// ToProto marshals PatternFlowCfmSlmTxFcf to protobuf object *otg.PatternFlowCfmSlmTxFcf
	ToProto() (*otg.PatternFlowCfmSlmTxFcf, error)
	// ToPbText marshals PatternFlowCfmSlmTxFcf to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlmTxFcf to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlmTxFcf to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlmTxFcf struct {
	obj *patternFlowCfmSlmTxFcf
}

type unMarshalPatternFlowCfmSlmTxFcf interface {
	// FromProto unmarshals PatternFlowCfmSlmTxFcf from protobuf object *otg.PatternFlowCfmSlmTxFcf
	FromProto(msg *otg.PatternFlowCfmSlmTxFcf) (PatternFlowCfmSlmTxFcf, error)
	// FromPbText unmarshals PatternFlowCfmSlmTxFcf from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlmTxFcf from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlmTxFcf from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlmTxFcf) Marshal() marshalPatternFlowCfmSlmTxFcf {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlmTxFcf{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlmTxFcf) Unmarshal() unMarshalPatternFlowCfmSlmTxFcf {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlmTxFcf{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlmTxFcf) ToProto() (*otg.PatternFlowCfmSlmTxFcf, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlmTxFcf) FromProto(msg *otg.PatternFlowCfmSlmTxFcf) (PatternFlowCfmSlmTxFcf, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlmTxFcf) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmTxFcf) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlmTxFcf) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmTxFcf) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlmTxFcf) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmTxFcf) FromJson(value string) error {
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

func (obj *patternFlowCfmSlmTxFcf) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmTxFcf) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmTxFcf) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlmTxFcf) Clone() (PatternFlowCfmSlmTxFcf, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlmTxFcf()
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

func (obj *patternFlowCfmSlmTxFcf) setNil() {
	obj.incrementHolder = nil
	obj.decrementHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PatternFlowCfmSlmTxFcf is txFCf: the originator's cumulative count of SLM frames transmitted up to and including this one, in the direction of the responder (ITU-T G.8013/Y.1731 clause 9.22).
type PatternFlowCfmSlmTxFcf interface {
	Validation
	// msg marshals PatternFlowCfmSlmTxFcf to protobuf object *otg.PatternFlowCfmSlmTxFcf
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlmTxFcf
	// setMsg unmarshals PatternFlowCfmSlmTxFcf from protobuf object *otg.PatternFlowCfmSlmTxFcf
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlmTxFcf) PatternFlowCfmSlmTxFcf
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlmTxFcf
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlmTxFcf
	// validate validates PatternFlowCfmSlmTxFcf
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlmTxFcf, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns PatternFlowCfmSlmTxFcfChoiceEnum, set in PatternFlowCfmSlmTxFcf
	Choice() PatternFlowCfmSlmTxFcfChoiceEnum
	// setChoice assigns PatternFlowCfmSlmTxFcfChoiceEnum provided by user to PatternFlowCfmSlmTxFcf
	setChoice(value PatternFlowCfmSlmTxFcfChoiceEnum) PatternFlowCfmSlmTxFcf
	// HasChoice checks if Choice has been set in PatternFlowCfmSlmTxFcf
	HasChoice() bool
	// Value returns uint32, set in PatternFlowCfmSlmTxFcf.
	Value() uint32
	// SetValue assigns uint32 provided by user to PatternFlowCfmSlmTxFcf
	SetValue(value uint32) PatternFlowCfmSlmTxFcf
	// HasValue checks if Value has been set in PatternFlowCfmSlmTxFcf
	HasValue() bool
	// Values returns []uint32, set in PatternFlowCfmSlmTxFcf.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to PatternFlowCfmSlmTxFcf
	SetValues(value []uint32) PatternFlowCfmSlmTxFcf
	// Increment returns PatternFlowCfmSlmTxFcfCounter, set in PatternFlowCfmSlmTxFcf.
	// PatternFlowCfmSlmTxFcfCounter is integer counter pattern
	Increment() PatternFlowCfmSlmTxFcfCounter
	// SetIncrement assigns PatternFlowCfmSlmTxFcfCounter provided by user to PatternFlowCfmSlmTxFcf.
	// PatternFlowCfmSlmTxFcfCounter is integer counter pattern
	SetIncrement(value PatternFlowCfmSlmTxFcfCounter) PatternFlowCfmSlmTxFcf
	// HasIncrement checks if Increment has been set in PatternFlowCfmSlmTxFcf
	HasIncrement() bool
	// Decrement returns PatternFlowCfmSlmTxFcfCounter, set in PatternFlowCfmSlmTxFcf.
	// PatternFlowCfmSlmTxFcfCounter is integer counter pattern
	Decrement() PatternFlowCfmSlmTxFcfCounter
	// SetDecrement assigns PatternFlowCfmSlmTxFcfCounter provided by user to PatternFlowCfmSlmTxFcf.
	// PatternFlowCfmSlmTxFcfCounter is integer counter pattern
	SetDecrement(value PatternFlowCfmSlmTxFcfCounter) PatternFlowCfmSlmTxFcf
	// HasDecrement checks if Decrement has been set in PatternFlowCfmSlmTxFcf
	HasDecrement() bool
	setNil()
}

type PatternFlowCfmSlmTxFcfChoiceEnum string

// Enum of Choice on PatternFlowCfmSlmTxFcf
var PatternFlowCfmSlmTxFcfChoice = struct {
	VALUE     PatternFlowCfmSlmTxFcfChoiceEnum
	VALUES    PatternFlowCfmSlmTxFcfChoiceEnum
	INCREMENT PatternFlowCfmSlmTxFcfChoiceEnum
	DECREMENT PatternFlowCfmSlmTxFcfChoiceEnum
}{
	VALUE:     PatternFlowCfmSlmTxFcfChoiceEnum("value"),
	VALUES:    PatternFlowCfmSlmTxFcfChoiceEnum("values"),
	INCREMENT: PatternFlowCfmSlmTxFcfChoiceEnum("increment"),
	DECREMENT: PatternFlowCfmSlmTxFcfChoiceEnum("decrement"),
}

func (obj *patternFlowCfmSlmTxFcf) Choice() PatternFlowCfmSlmTxFcfChoiceEnum {
	return PatternFlowCfmSlmTxFcfChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *patternFlowCfmSlmTxFcf) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *patternFlowCfmSlmTxFcf) setChoice(value PatternFlowCfmSlmTxFcfChoiceEnum) PatternFlowCfmSlmTxFcf {
	intValue, ok := otg.PatternFlowCfmSlmTxFcf_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PatternFlowCfmSlmTxFcfChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PatternFlowCfmSlmTxFcf_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Decrement = nil
	obj.decrementHolder = nil
	obj.obj.Increment = nil
	obj.incrementHolder = nil
	obj.obj.Values = nil
	obj.obj.Value = nil

	if value == PatternFlowCfmSlmTxFcfChoice.VALUE {
		defaultValue := uint32(0)
		obj.obj.Value = &defaultValue
	}

	if value == PatternFlowCfmSlmTxFcfChoice.VALUES {
		defaultValue := []uint32{0}
		obj.obj.Values = defaultValue
	}

	if value == PatternFlowCfmSlmTxFcfChoice.INCREMENT {
		obj.obj.Increment = NewPatternFlowCfmSlmTxFcfCounter().msg()
	}

	if value == PatternFlowCfmSlmTxFcfChoice.DECREMENT {
		obj.obj.Decrement = NewPatternFlowCfmSlmTxFcfCounter().msg()
	}

	return obj
}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlmTxFcf) Value() uint32 {

	if obj.obj.Value == nil {
		obj.setChoice(PatternFlowCfmSlmTxFcfChoice.VALUE)
	}

	return *obj.obj.Value

}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlmTxFcf) HasValue() bool {
	return obj.obj.Value != nil
}

// description is TBD
// SetValue sets the uint32 value in the PatternFlowCfmSlmTxFcf object
func (obj *patternFlowCfmSlmTxFcf) SetValue(value uint32) PatternFlowCfmSlmTxFcf {
	obj.setChoice(PatternFlowCfmSlmTxFcfChoice.VALUE)
	obj.obj.Value = &value
	return obj
}

// description is TBD
// Values returns a []uint32
func (obj *patternFlowCfmSlmTxFcf) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.SetValues([]uint32{0})
	}
	return obj.obj.Values
}

// description is TBD
// SetValues sets the []uint32 value in the PatternFlowCfmSlmTxFcf object
func (obj *patternFlowCfmSlmTxFcf) SetValues(value []uint32) PatternFlowCfmSlmTxFcf {
	obj.setChoice(PatternFlowCfmSlmTxFcfChoice.VALUES)
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

// description is TBD
// Increment returns a PatternFlowCfmSlmTxFcfCounter
func (obj *patternFlowCfmSlmTxFcf) Increment() PatternFlowCfmSlmTxFcfCounter {
	if obj.obj.Increment == nil {
		obj.setChoice(PatternFlowCfmSlmTxFcfChoice.INCREMENT)
	}
	if obj.incrementHolder == nil {
		obj.incrementHolder = &patternFlowCfmSlmTxFcfCounter{obj: obj.obj.Increment}
	}
	return obj.incrementHolder
}

// description is TBD
// Increment returns a PatternFlowCfmSlmTxFcfCounter
func (obj *patternFlowCfmSlmTxFcf) HasIncrement() bool {
	return obj.obj.Increment != nil
}

// description is TBD
// SetIncrement sets the PatternFlowCfmSlmTxFcfCounter value in the PatternFlowCfmSlmTxFcf object
func (obj *patternFlowCfmSlmTxFcf) SetIncrement(value PatternFlowCfmSlmTxFcfCounter) PatternFlowCfmSlmTxFcf {
	obj.setChoice(PatternFlowCfmSlmTxFcfChoice.INCREMENT)
	obj.incrementHolder = nil
	obj.obj.Increment = value.msg()

	return obj
}

// description is TBD
// Decrement returns a PatternFlowCfmSlmTxFcfCounter
func (obj *patternFlowCfmSlmTxFcf) Decrement() PatternFlowCfmSlmTxFcfCounter {
	if obj.obj.Decrement == nil {
		obj.setChoice(PatternFlowCfmSlmTxFcfChoice.DECREMENT)
	}
	if obj.decrementHolder == nil {
		obj.decrementHolder = &patternFlowCfmSlmTxFcfCounter{obj: obj.obj.Decrement}
	}
	return obj.decrementHolder
}

// description is TBD
// Decrement returns a PatternFlowCfmSlmTxFcfCounter
func (obj *patternFlowCfmSlmTxFcf) HasDecrement() bool {
	return obj.obj.Decrement != nil
}

// description is TBD
// SetDecrement sets the PatternFlowCfmSlmTxFcfCounter value in the PatternFlowCfmSlmTxFcf object
func (obj *patternFlowCfmSlmTxFcf) SetDecrement(value PatternFlowCfmSlmTxFcfCounter) PatternFlowCfmSlmTxFcf {
	obj.setChoice(PatternFlowCfmSlmTxFcfChoice.DECREMENT)
	obj.decrementHolder = nil
	obj.obj.Decrement = value.msg()

	return obj
}

func (obj *patternFlowCfmSlmTxFcf) validateObj(vObj *validation, set_default bool) {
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

func (obj *patternFlowCfmSlmTxFcf) setDefault() {
	var choices_set int = 0
	var choice PatternFlowCfmSlmTxFcfChoiceEnum

	if obj.obj.Value != nil {
		choices_set += 1
		choice = PatternFlowCfmSlmTxFcfChoice.VALUE
	}

	if len(obj.obj.Values) > 0 {
		choices_set += 1
		choice = PatternFlowCfmSlmTxFcfChoice.VALUES
	}

	if obj.obj.Increment != nil {
		choices_set += 1
		choice = PatternFlowCfmSlmTxFcfChoice.INCREMENT
	}

	if obj.obj.Decrement != nil {
		choices_set += 1
		choice = PatternFlowCfmSlmTxFcfChoice.DECREMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(PatternFlowCfmSlmTxFcfChoice.VALUE)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PatternFlowCfmSlmTxFcf")
			}
		} else {
			intVal := otg.PatternFlowCfmSlmTxFcf_Choice_Enum_value[string(choice)]
			enumValue := otg.PatternFlowCfmSlmTxFcf_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
