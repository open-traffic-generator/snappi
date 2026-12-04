package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlrTxFcf *****
type patternFlowCfmSlrTxFcf struct {
	validation
	obj             *otg.PatternFlowCfmSlrTxFcf
	marshaller      marshalPatternFlowCfmSlrTxFcf
	unMarshaller    unMarshalPatternFlowCfmSlrTxFcf
	incrementHolder PatternFlowCfmSlrTxFcfCounter
	decrementHolder PatternFlowCfmSlrTxFcfCounter
}

func NewPatternFlowCfmSlrTxFcf() PatternFlowCfmSlrTxFcf {
	obj := patternFlowCfmSlrTxFcf{obj: &otg.PatternFlowCfmSlrTxFcf{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlrTxFcf) msg() *otg.PatternFlowCfmSlrTxFcf {
	return obj.obj
}

func (obj *patternFlowCfmSlrTxFcf) setMsg(msg *otg.PatternFlowCfmSlrTxFcf) PatternFlowCfmSlrTxFcf {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlrTxFcf struct {
	obj *patternFlowCfmSlrTxFcf
}

type marshalPatternFlowCfmSlrTxFcf interface {
	// ToProto marshals PatternFlowCfmSlrTxFcf to protobuf object *otg.PatternFlowCfmSlrTxFcf
	ToProto() (*otg.PatternFlowCfmSlrTxFcf, error)
	// ToPbText marshals PatternFlowCfmSlrTxFcf to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlrTxFcf to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlrTxFcf to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlrTxFcf struct {
	obj *patternFlowCfmSlrTxFcf
}

type unMarshalPatternFlowCfmSlrTxFcf interface {
	// FromProto unmarshals PatternFlowCfmSlrTxFcf from protobuf object *otg.PatternFlowCfmSlrTxFcf
	FromProto(msg *otg.PatternFlowCfmSlrTxFcf) (PatternFlowCfmSlrTxFcf, error)
	// FromPbText unmarshals PatternFlowCfmSlrTxFcf from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlrTxFcf from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlrTxFcf from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlrTxFcf) Marshal() marshalPatternFlowCfmSlrTxFcf {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlrTxFcf{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlrTxFcf) Unmarshal() unMarshalPatternFlowCfmSlrTxFcf {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlrTxFcf{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlrTxFcf) ToProto() (*otg.PatternFlowCfmSlrTxFcf, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlrTxFcf) FromProto(msg *otg.PatternFlowCfmSlrTxFcf) (PatternFlowCfmSlrTxFcf, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlrTxFcf) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTxFcf) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlrTxFcf) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTxFcf) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlrTxFcf) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTxFcf) FromJson(value string) error {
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

func (obj *patternFlowCfmSlrTxFcf) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrTxFcf) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrTxFcf) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlrTxFcf) Clone() (PatternFlowCfmSlrTxFcf, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlrTxFcf()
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

func (obj *patternFlowCfmSlrTxFcf) setNil() {
	obj.incrementHolder = nil
	obj.decrementHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PatternFlowCfmSlrTxFcf is txFCf: a conforming SLR copies the originator's SLM TxFCf value so the initiator can correlate near-end loss (ITU-T G.8013/Y.1731 clause 9.23).
type PatternFlowCfmSlrTxFcf interface {
	Validation
	// msg marshals PatternFlowCfmSlrTxFcf to protobuf object *otg.PatternFlowCfmSlrTxFcf
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlrTxFcf
	// setMsg unmarshals PatternFlowCfmSlrTxFcf from protobuf object *otg.PatternFlowCfmSlrTxFcf
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlrTxFcf) PatternFlowCfmSlrTxFcf
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlrTxFcf
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlrTxFcf
	// validate validates PatternFlowCfmSlrTxFcf
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlrTxFcf, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns PatternFlowCfmSlrTxFcfChoiceEnum, set in PatternFlowCfmSlrTxFcf
	Choice() PatternFlowCfmSlrTxFcfChoiceEnum
	// setChoice assigns PatternFlowCfmSlrTxFcfChoiceEnum provided by user to PatternFlowCfmSlrTxFcf
	setChoice(value PatternFlowCfmSlrTxFcfChoiceEnum) PatternFlowCfmSlrTxFcf
	// HasChoice checks if Choice has been set in PatternFlowCfmSlrTxFcf
	HasChoice() bool
	// Value returns uint32, set in PatternFlowCfmSlrTxFcf.
	Value() uint32
	// SetValue assigns uint32 provided by user to PatternFlowCfmSlrTxFcf
	SetValue(value uint32) PatternFlowCfmSlrTxFcf
	// HasValue checks if Value has been set in PatternFlowCfmSlrTxFcf
	HasValue() bool
	// Values returns []uint32, set in PatternFlowCfmSlrTxFcf.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to PatternFlowCfmSlrTxFcf
	SetValues(value []uint32) PatternFlowCfmSlrTxFcf
	// Increment returns PatternFlowCfmSlrTxFcfCounter, set in PatternFlowCfmSlrTxFcf.
	// PatternFlowCfmSlrTxFcfCounter is integer counter pattern
	Increment() PatternFlowCfmSlrTxFcfCounter
	// SetIncrement assigns PatternFlowCfmSlrTxFcfCounter provided by user to PatternFlowCfmSlrTxFcf.
	// PatternFlowCfmSlrTxFcfCounter is integer counter pattern
	SetIncrement(value PatternFlowCfmSlrTxFcfCounter) PatternFlowCfmSlrTxFcf
	// HasIncrement checks if Increment has been set in PatternFlowCfmSlrTxFcf
	HasIncrement() bool
	// Decrement returns PatternFlowCfmSlrTxFcfCounter, set in PatternFlowCfmSlrTxFcf.
	// PatternFlowCfmSlrTxFcfCounter is integer counter pattern
	Decrement() PatternFlowCfmSlrTxFcfCounter
	// SetDecrement assigns PatternFlowCfmSlrTxFcfCounter provided by user to PatternFlowCfmSlrTxFcf.
	// PatternFlowCfmSlrTxFcfCounter is integer counter pattern
	SetDecrement(value PatternFlowCfmSlrTxFcfCounter) PatternFlowCfmSlrTxFcf
	// HasDecrement checks if Decrement has been set in PatternFlowCfmSlrTxFcf
	HasDecrement() bool
	setNil()
}

type PatternFlowCfmSlrTxFcfChoiceEnum string

// Enum of Choice on PatternFlowCfmSlrTxFcf
var PatternFlowCfmSlrTxFcfChoice = struct {
	VALUE     PatternFlowCfmSlrTxFcfChoiceEnum
	VALUES    PatternFlowCfmSlrTxFcfChoiceEnum
	INCREMENT PatternFlowCfmSlrTxFcfChoiceEnum
	DECREMENT PatternFlowCfmSlrTxFcfChoiceEnum
}{
	VALUE:     PatternFlowCfmSlrTxFcfChoiceEnum("value"),
	VALUES:    PatternFlowCfmSlrTxFcfChoiceEnum("values"),
	INCREMENT: PatternFlowCfmSlrTxFcfChoiceEnum("increment"),
	DECREMENT: PatternFlowCfmSlrTxFcfChoiceEnum("decrement"),
}

func (obj *patternFlowCfmSlrTxFcf) Choice() PatternFlowCfmSlrTxFcfChoiceEnum {
	return PatternFlowCfmSlrTxFcfChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *patternFlowCfmSlrTxFcf) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *patternFlowCfmSlrTxFcf) setChoice(value PatternFlowCfmSlrTxFcfChoiceEnum) PatternFlowCfmSlrTxFcf {
	intValue, ok := otg.PatternFlowCfmSlrTxFcf_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PatternFlowCfmSlrTxFcfChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PatternFlowCfmSlrTxFcf_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Decrement = nil
	obj.decrementHolder = nil
	obj.obj.Increment = nil
	obj.incrementHolder = nil
	obj.obj.Values = nil
	obj.obj.Value = nil

	if value == PatternFlowCfmSlrTxFcfChoice.VALUE {
		defaultValue := uint32(0)
		obj.obj.Value = &defaultValue
	}

	if value == PatternFlowCfmSlrTxFcfChoice.VALUES {
		defaultValue := []uint32{0}
		obj.obj.Values = defaultValue
	}

	if value == PatternFlowCfmSlrTxFcfChoice.INCREMENT {
		obj.obj.Increment = NewPatternFlowCfmSlrTxFcfCounter().msg()
	}

	if value == PatternFlowCfmSlrTxFcfChoice.DECREMENT {
		obj.obj.Decrement = NewPatternFlowCfmSlrTxFcfCounter().msg()
	}

	return obj
}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlrTxFcf) Value() uint32 {

	if obj.obj.Value == nil {
		obj.setChoice(PatternFlowCfmSlrTxFcfChoice.VALUE)
	}

	return *obj.obj.Value

}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlrTxFcf) HasValue() bool {
	return obj.obj.Value != nil
}

// description is TBD
// SetValue sets the uint32 value in the PatternFlowCfmSlrTxFcf object
func (obj *patternFlowCfmSlrTxFcf) SetValue(value uint32) PatternFlowCfmSlrTxFcf {
	obj.setChoice(PatternFlowCfmSlrTxFcfChoice.VALUE)
	obj.obj.Value = &value
	return obj
}

// description is TBD
// Values returns a []uint32
func (obj *patternFlowCfmSlrTxFcf) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.SetValues([]uint32{0})
	}
	return obj.obj.Values
}

// description is TBD
// SetValues sets the []uint32 value in the PatternFlowCfmSlrTxFcf object
func (obj *patternFlowCfmSlrTxFcf) SetValues(value []uint32) PatternFlowCfmSlrTxFcf {
	obj.setChoice(PatternFlowCfmSlrTxFcfChoice.VALUES)
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

// description is TBD
// Increment returns a PatternFlowCfmSlrTxFcfCounter
func (obj *patternFlowCfmSlrTxFcf) Increment() PatternFlowCfmSlrTxFcfCounter {
	if obj.obj.Increment == nil {
		obj.setChoice(PatternFlowCfmSlrTxFcfChoice.INCREMENT)
	}
	if obj.incrementHolder == nil {
		obj.incrementHolder = &patternFlowCfmSlrTxFcfCounter{obj: obj.obj.Increment}
	}
	return obj.incrementHolder
}

// description is TBD
// Increment returns a PatternFlowCfmSlrTxFcfCounter
func (obj *patternFlowCfmSlrTxFcf) HasIncrement() bool {
	return obj.obj.Increment != nil
}

// description is TBD
// SetIncrement sets the PatternFlowCfmSlrTxFcfCounter value in the PatternFlowCfmSlrTxFcf object
func (obj *patternFlowCfmSlrTxFcf) SetIncrement(value PatternFlowCfmSlrTxFcfCounter) PatternFlowCfmSlrTxFcf {
	obj.setChoice(PatternFlowCfmSlrTxFcfChoice.INCREMENT)
	obj.incrementHolder = nil
	obj.obj.Increment = value.msg()

	return obj
}

// description is TBD
// Decrement returns a PatternFlowCfmSlrTxFcfCounter
func (obj *patternFlowCfmSlrTxFcf) Decrement() PatternFlowCfmSlrTxFcfCounter {
	if obj.obj.Decrement == nil {
		obj.setChoice(PatternFlowCfmSlrTxFcfChoice.DECREMENT)
	}
	if obj.decrementHolder == nil {
		obj.decrementHolder = &patternFlowCfmSlrTxFcfCounter{obj: obj.obj.Decrement}
	}
	return obj.decrementHolder
}

// description is TBD
// Decrement returns a PatternFlowCfmSlrTxFcfCounter
func (obj *patternFlowCfmSlrTxFcf) HasDecrement() bool {
	return obj.obj.Decrement != nil
}

// description is TBD
// SetDecrement sets the PatternFlowCfmSlrTxFcfCounter value in the PatternFlowCfmSlrTxFcf object
func (obj *patternFlowCfmSlrTxFcf) SetDecrement(value PatternFlowCfmSlrTxFcfCounter) PatternFlowCfmSlrTxFcf {
	obj.setChoice(PatternFlowCfmSlrTxFcfChoice.DECREMENT)
	obj.decrementHolder = nil
	obj.obj.Decrement = value.msg()

	return obj
}

func (obj *patternFlowCfmSlrTxFcf) validateObj(vObj *validation, set_default bool) {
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

func (obj *patternFlowCfmSlrTxFcf) setDefault() {
	var choices_set int = 0
	var choice PatternFlowCfmSlrTxFcfChoiceEnum

	if obj.obj.Value != nil {
		choices_set += 1
		choice = PatternFlowCfmSlrTxFcfChoice.VALUE
	}

	if len(obj.obj.Values) > 0 {
		choices_set += 1
		choice = PatternFlowCfmSlrTxFcfChoice.VALUES
	}

	if obj.obj.Increment != nil {
		choices_set += 1
		choice = PatternFlowCfmSlrTxFcfChoice.INCREMENT
	}

	if obj.obj.Decrement != nil {
		choices_set += 1
		choice = PatternFlowCfmSlrTxFcfChoice.DECREMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(PatternFlowCfmSlrTxFcfChoice.VALUE)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PatternFlowCfmSlrTxFcf")
			}
		} else {
			intVal := otg.PatternFlowCfmSlrTxFcf_Choice_Enum_value[string(choice)]
			enumValue := otg.PatternFlowCfmSlrTxFcf_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
