package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlrTxFcb *****
type patternFlowCfmSlrTxFcb struct {
	validation
	obj             *otg.PatternFlowCfmSlrTxFcb
	marshaller      marshalPatternFlowCfmSlrTxFcb
	unMarshaller    unMarshalPatternFlowCfmSlrTxFcb
	incrementHolder PatternFlowCfmSlrTxFcbCounter
	decrementHolder PatternFlowCfmSlrTxFcbCounter
}

func NewPatternFlowCfmSlrTxFcb() PatternFlowCfmSlrTxFcb {
	obj := patternFlowCfmSlrTxFcb{obj: &otg.PatternFlowCfmSlrTxFcb{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlrTxFcb) msg() *otg.PatternFlowCfmSlrTxFcb {
	return obj.obj
}

func (obj *patternFlowCfmSlrTxFcb) setMsg(msg *otg.PatternFlowCfmSlrTxFcb) PatternFlowCfmSlrTxFcb {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlrTxFcb struct {
	obj *patternFlowCfmSlrTxFcb
}

type marshalPatternFlowCfmSlrTxFcb interface {
	// ToProto marshals PatternFlowCfmSlrTxFcb to protobuf object *otg.PatternFlowCfmSlrTxFcb
	ToProto() (*otg.PatternFlowCfmSlrTxFcb, error)
	// ToPbText marshals PatternFlowCfmSlrTxFcb to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlrTxFcb to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlrTxFcb to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlrTxFcb struct {
	obj *patternFlowCfmSlrTxFcb
}

type unMarshalPatternFlowCfmSlrTxFcb interface {
	// FromProto unmarshals PatternFlowCfmSlrTxFcb from protobuf object *otg.PatternFlowCfmSlrTxFcb
	FromProto(msg *otg.PatternFlowCfmSlrTxFcb) (PatternFlowCfmSlrTxFcb, error)
	// FromPbText unmarshals PatternFlowCfmSlrTxFcb from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlrTxFcb from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlrTxFcb from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlrTxFcb) Marshal() marshalPatternFlowCfmSlrTxFcb {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlrTxFcb{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlrTxFcb) Unmarshal() unMarshalPatternFlowCfmSlrTxFcb {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlrTxFcb{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlrTxFcb) ToProto() (*otg.PatternFlowCfmSlrTxFcb, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlrTxFcb) FromProto(msg *otg.PatternFlowCfmSlrTxFcb) (PatternFlowCfmSlrTxFcb, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlrTxFcb) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTxFcb) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlrTxFcb) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTxFcb) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlrTxFcb) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTxFcb) FromJson(value string) error {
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

func (obj *patternFlowCfmSlrTxFcb) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrTxFcb) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrTxFcb) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlrTxFcb) Clone() (PatternFlowCfmSlrTxFcb, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlrTxFcb()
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

func (obj *patternFlowCfmSlrTxFcb) setNil() {
	obj.incrementHolder = nil
	obj.decrementHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PatternFlowCfmSlrTxFcb is txFCb: the responder's cumulative count of SLR frames transmitted up to and including this one, used by the initiator to compute far-end loss (ITU-T G.8013/Y.1731 clause 9.23).
type PatternFlowCfmSlrTxFcb interface {
	Validation
	// msg marshals PatternFlowCfmSlrTxFcb to protobuf object *otg.PatternFlowCfmSlrTxFcb
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlrTxFcb
	// setMsg unmarshals PatternFlowCfmSlrTxFcb from protobuf object *otg.PatternFlowCfmSlrTxFcb
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlrTxFcb) PatternFlowCfmSlrTxFcb
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlrTxFcb
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlrTxFcb
	// validate validates PatternFlowCfmSlrTxFcb
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlrTxFcb, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns PatternFlowCfmSlrTxFcbChoiceEnum, set in PatternFlowCfmSlrTxFcb
	Choice() PatternFlowCfmSlrTxFcbChoiceEnum
	// setChoice assigns PatternFlowCfmSlrTxFcbChoiceEnum provided by user to PatternFlowCfmSlrTxFcb
	setChoice(value PatternFlowCfmSlrTxFcbChoiceEnum) PatternFlowCfmSlrTxFcb
	// HasChoice checks if Choice has been set in PatternFlowCfmSlrTxFcb
	HasChoice() bool
	// Value returns uint32, set in PatternFlowCfmSlrTxFcb.
	Value() uint32
	// SetValue assigns uint32 provided by user to PatternFlowCfmSlrTxFcb
	SetValue(value uint32) PatternFlowCfmSlrTxFcb
	// HasValue checks if Value has been set in PatternFlowCfmSlrTxFcb
	HasValue() bool
	// Values returns []uint32, set in PatternFlowCfmSlrTxFcb.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to PatternFlowCfmSlrTxFcb
	SetValues(value []uint32) PatternFlowCfmSlrTxFcb
	// Increment returns PatternFlowCfmSlrTxFcbCounter, set in PatternFlowCfmSlrTxFcb.
	// PatternFlowCfmSlrTxFcbCounter is integer counter pattern
	Increment() PatternFlowCfmSlrTxFcbCounter
	// SetIncrement assigns PatternFlowCfmSlrTxFcbCounter provided by user to PatternFlowCfmSlrTxFcb.
	// PatternFlowCfmSlrTxFcbCounter is integer counter pattern
	SetIncrement(value PatternFlowCfmSlrTxFcbCounter) PatternFlowCfmSlrTxFcb
	// HasIncrement checks if Increment has been set in PatternFlowCfmSlrTxFcb
	HasIncrement() bool
	// Decrement returns PatternFlowCfmSlrTxFcbCounter, set in PatternFlowCfmSlrTxFcb.
	// PatternFlowCfmSlrTxFcbCounter is integer counter pattern
	Decrement() PatternFlowCfmSlrTxFcbCounter
	// SetDecrement assigns PatternFlowCfmSlrTxFcbCounter provided by user to PatternFlowCfmSlrTxFcb.
	// PatternFlowCfmSlrTxFcbCounter is integer counter pattern
	SetDecrement(value PatternFlowCfmSlrTxFcbCounter) PatternFlowCfmSlrTxFcb
	// HasDecrement checks if Decrement has been set in PatternFlowCfmSlrTxFcb
	HasDecrement() bool
	setNil()
}

type PatternFlowCfmSlrTxFcbChoiceEnum string

// Enum of Choice on PatternFlowCfmSlrTxFcb
var PatternFlowCfmSlrTxFcbChoice = struct {
	VALUE     PatternFlowCfmSlrTxFcbChoiceEnum
	VALUES    PatternFlowCfmSlrTxFcbChoiceEnum
	INCREMENT PatternFlowCfmSlrTxFcbChoiceEnum
	DECREMENT PatternFlowCfmSlrTxFcbChoiceEnum
}{
	VALUE:     PatternFlowCfmSlrTxFcbChoiceEnum("value"),
	VALUES:    PatternFlowCfmSlrTxFcbChoiceEnum("values"),
	INCREMENT: PatternFlowCfmSlrTxFcbChoiceEnum("increment"),
	DECREMENT: PatternFlowCfmSlrTxFcbChoiceEnum("decrement"),
}

func (obj *patternFlowCfmSlrTxFcb) Choice() PatternFlowCfmSlrTxFcbChoiceEnum {
	return PatternFlowCfmSlrTxFcbChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *patternFlowCfmSlrTxFcb) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *patternFlowCfmSlrTxFcb) setChoice(value PatternFlowCfmSlrTxFcbChoiceEnum) PatternFlowCfmSlrTxFcb {
	intValue, ok := otg.PatternFlowCfmSlrTxFcb_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PatternFlowCfmSlrTxFcbChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PatternFlowCfmSlrTxFcb_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Decrement = nil
	obj.decrementHolder = nil
	obj.obj.Increment = nil
	obj.incrementHolder = nil
	obj.obj.Values = nil
	obj.obj.Value = nil

	if value == PatternFlowCfmSlrTxFcbChoice.VALUE {
		defaultValue := uint32(0)
		obj.obj.Value = &defaultValue
	}

	if value == PatternFlowCfmSlrTxFcbChoice.VALUES {
		defaultValue := []uint32{0}
		obj.obj.Values = defaultValue
	}

	if value == PatternFlowCfmSlrTxFcbChoice.INCREMENT {
		obj.obj.Increment = NewPatternFlowCfmSlrTxFcbCounter().msg()
	}

	if value == PatternFlowCfmSlrTxFcbChoice.DECREMENT {
		obj.obj.Decrement = NewPatternFlowCfmSlrTxFcbCounter().msg()
	}

	return obj
}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlrTxFcb) Value() uint32 {

	if obj.obj.Value == nil {
		obj.setChoice(PatternFlowCfmSlrTxFcbChoice.VALUE)
	}

	return *obj.obj.Value

}

// description is TBD
// Value returns a uint32
func (obj *patternFlowCfmSlrTxFcb) HasValue() bool {
	return obj.obj.Value != nil
}

// description is TBD
// SetValue sets the uint32 value in the PatternFlowCfmSlrTxFcb object
func (obj *patternFlowCfmSlrTxFcb) SetValue(value uint32) PatternFlowCfmSlrTxFcb {
	obj.setChoice(PatternFlowCfmSlrTxFcbChoice.VALUE)
	obj.obj.Value = &value
	return obj
}

// description is TBD
// Values returns a []uint32
func (obj *patternFlowCfmSlrTxFcb) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.SetValues([]uint32{0})
	}
	return obj.obj.Values
}

// description is TBD
// SetValues sets the []uint32 value in the PatternFlowCfmSlrTxFcb object
func (obj *patternFlowCfmSlrTxFcb) SetValues(value []uint32) PatternFlowCfmSlrTxFcb {
	obj.setChoice(PatternFlowCfmSlrTxFcbChoice.VALUES)
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

// description is TBD
// Increment returns a PatternFlowCfmSlrTxFcbCounter
func (obj *patternFlowCfmSlrTxFcb) Increment() PatternFlowCfmSlrTxFcbCounter {
	if obj.obj.Increment == nil {
		obj.setChoice(PatternFlowCfmSlrTxFcbChoice.INCREMENT)
	}
	if obj.incrementHolder == nil {
		obj.incrementHolder = &patternFlowCfmSlrTxFcbCounter{obj: obj.obj.Increment}
	}
	return obj.incrementHolder
}

// description is TBD
// Increment returns a PatternFlowCfmSlrTxFcbCounter
func (obj *patternFlowCfmSlrTxFcb) HasIncrement() bool {
	return obj.obj.Increment != nil
}

// description is TBD
// SetIncrement sets the PatternFlowCfmSlrTxFcbCounter value in the PatternFlowCfmSlrTxFcb object
func (obj *patternFlowCfmSlrTxFcb) SetIncrement(value PatternFlowCfmSlrTxFcbCounter) PatternFlowCfmSlrTxFcb {
	obj.setChoice(PatternFlowCfmSlrTxFcbChoice.INCREMENT)
	obj.incrementHolder = nil
	obj.obj.Increment = value.msg()

	return obj
}

// description is TBD
// Decrement returns a PatternFlowCfmSlrTxFcbCounter
func (obj *patternFlowCfmSlrTxFcb) Decrement() PatternFlowCfmSlrTxFcbCounter {
	if obj.obj.Decrement == nil {
		obj.setChoice(PatternFlowCfmSlrTxFcbChoice.DECREMENT)
	}
	if obj.decrementHolder == nil {
		obj.decrementHolder = &patternFlowCfmSlrTxFcbCounter{obj: obj.obj.Decrement}
	}
	return obj.decrementHolder
}

// description is TBD
// Decrement returns a PatternFlowCfmSlrTxFcbCounter
func (obj *patternFlowCfmSlrTxFcb) HasDecrement() bool {
	return obj.obj.Decrement != nil
}

// description is TBD
// SetDecrement sets the PatternFlowCfmSlrTxFcbCounter value in the PatternFlowCfmSlrTxFcb object
func (obj *patternFlowCfmSlrTxFcb) SetDecrement(value PatternFlowCfmSlrTxFcbCounter) PatternFlowCfmSlrTxFcb {
	obj.setChoice(PatternFlowCfmSlrTxFcbChoice.DECREMENT)
	obj.decrementHolder = nil
	obj.obj.Decrement = value.msg()

	return obj
}

func (obj *patternFlowCfmSlrTxFcb) validateObj(vObj *validation, set_default bool) {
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

func (obj *patternFlowCfmSlrTxFcb) setDefault() {
	var choices_set int = 0
	var choice PatternFlowCfmSlrTxFcbChoiceEnum

	if obj.obj.Value != nil {
		choices_set += 1
		choice = PatternFlowCfmSlrTxFcbChoice.VALUE
	}

	if len(obj.obj.Values) > 0 {
		choices_set += 1
		choice = PatternFlowCfmSlrTxFcbChoice.VALUES
	}

	if obj.obj.Increment != nil {
		choices_set += 1
		choice = PatternFlowCfmSlrTxFcbChoice.INCREMENT
	}

	if obj.obj.Decrement != nil {
		choices_set += 1
		choice = PatternFlowCfmSlrTxFcbChoice.DECREMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(PatternFlowCfmSlrTxFcbChoice.VALUE)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PatternFlowCfmSlrTxFcb")
			}
		} else {
			intVal := otg.PatternFlowCfmSlrTxFcb_Choice_Enum_value[string(choice)]
			enumValue := otg.PatternFlowCfmSlrTxFcb_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
