package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmExmOuiCounter *****
type patternFlowCfmExmOuiCounter struct {
	validation
	obj          *otg.PatternFlowCfmExmOuiCounter
	marshaller   marshalPatternFlowCfmExmOuiCounter
	unMarshaller unMarshalPatternFlowCfmExmOuiCounter
}

func NewPatternFlowCfmExmOuiCounter() PatternFlowCfmExmOuiCounter {
	obj := patternFlowCfmExmOuiCounter{obj: &otg.PatternFlowCfmExmOuiCounter{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmExmOuiCounter) msg() *otg.PatternFlowCfmExmOuiCounter {
	return obj.obj
}

func (obj *patternFlowCfmExmOuiCounter) setMsg(msg *otg.PatternFlowCfmExmOuiCounter) PatternFlowCfmExmOuiCounter {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmExmOuiCounter struct {
	obj *patternFlowCfmExmOuiCounter
}

type marshalPatternFlowCfmExmOuiCounter interface {
	// ToProto marshals PatternFlowCfmExmOuiCounter to protobuf object *otg.PatternFlowCfmExmOuiCounter
	ToProto() (*otg.PatternFlowCfmExmOuiCounter, error)
	// ToPbText marshals PatternFlowCfmExmOuiCounter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmExmOuiCounter to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmExmOuiCounter to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmExmOuiCounter struct {
	obj *patternFlowCfmExmOuiCounter
}

type unMarshalPatternFlowCfmExmOuiCounter interface {
	// FromProto unmarshals PatternFlowCfmExmOuiCounter from protobuf object *otg.PatternFlowCfmExmOuiCounter
	FromProto(msg *otg.PatternFlowCfmExmOuiCounter) (PatternFlowCfmExmOuiCounter, error)
	// FromPbText unmarshals PatternFlowCfmExmOuiCounter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmExmOuiCounter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmExmOuiCounter from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmExmOuiCounter) Marshal() marshalPatternFlowCfmExmOuiCounter {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmExmOuiCounter{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmExmOuiCounter) Unmarshal() unMarshalPatternFlowCfmExmOuiCounter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmExmOuiCounter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmExmOuiCounter) ToProto() (*otg.PatternFlowCfmExmOuiCounter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmExmOuiCounter) FromProto(msg *otg.PatternFlowCfmExmOuiCounter) (PatternFlowCfmExmOuiCounter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmExmOuiCounter) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmExmOuiCounter) FromPbText(value string) error {
	retObj := proto.Unmarshal([]byte(value), m.obj.msg())
	if retObj != nil {
		return retObj
	}

	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return retObj
}

func (m *marshalpatternFlowCfmExmOuiCounter) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmExmOuiCounter) FromYaml(value string) error {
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

	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return nil
}

func (m *marshalpatternFlowCfmExmOuiCounter) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmExmOuiCounter) FromJson(value string) error {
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

	err := m.obj.validateToAndFrom()
	if err != nil {
		return err
	}
	return nil
}

func (obj *patternFlowCfmExmOuiCounter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmExmOuiCounter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmExmOuiCounter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmExmOuiCounter) Clone() (PatternFlowCfmExmOuiCounter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmExmOuiCounter()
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

// PatternFlowCfmExmOuiCounter is integer counter pattern
type PatternFlowCfmExmOuiCounter interface {
	Validation
	// msg marshals PatternFlowCfmExmOuiCounter to protobuf object *otg.PatternFlowCfmExmOuiCounter
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmExmOuiCounter
	// setMsg unmarshals PatternFlowCfmExmOuiCounter from protobuf object *otg.PatternFlowCfmExmOuiCounter
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmExmOuiCounter) PatternFlowCfmExmOuiCounter
	// provides marshal interface
	Marshal() marshalPatternFlowCfmExmOuiCounter
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmExmOuiCounter
	// validate validates PatternFlowCfmExmOuiCounter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmExmOuiCounter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in PatternFlowCfmExmOuiCounter.
	Start() uint32
	// SetStart assigns uint32 provided by user to PatternFlowCfmExmOuiCounter
	SetStart(value uint32) PatternFlowCfmExmOuiCounter
	// HasStart checks if Start has been set in PatternFlowCfmExmOuiCounter
	HasStart() bool
	// Step returns uint32, set in PatternFlowCfmExmOuiCounter.
	Step() uint32
	// SetStep assigns uint32 provided by user to PatternFlowCfmExmOuiCounter
	SetStep(value uint32) PatternFlowCfmExmOuiCounter
	// HasStep checks if Step has been set in PatternFlowCfmExmOuiCounter
	HasStep() bool
	// Count returns uint32, set in PatternFlowCfmExmOuiCounter.
	Count() uint32
	// SetCount assigns uint32 provided by user to PatternFlowCfmExmOuiCounter
	SetCount(value uint32) PatternFlowCfmExmOuiCounter
	// HasCount checks if Count has been set in PatternFlowCfmExmOuiCounter
	HasCount() bool
}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmExmOuiCounter) Start() uint32 {

	return *obj.obj.Start

}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmExmOuiCounter) HasStart() bool {
	return obj.obj.Start != nil
}

// description is TBD
// SetStart sets the uint32 value in the PatternFlowCfmExmOuiCounter object
func (obj *patternFlowCfmExmOuiCounter) SetStart(value uint32) PatternFlowCfmExmOuiCounter {

	obj.obj.Start = &value
	return obj
}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmExmOuiCounter) Step() uint32 {

	return *obj.obj.Step

}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmExmOuiCounter) HasStep() bool {
	return obj.obj.Step != nil
}

// description is TBD
// SetStep sets the uint32 value in the PatternFlowCfmExmOuiCounter object
func (obj *patternFlowCfmExmOuiCounter) SetStep(value uint32) PatternFlowCfmExmOuiCounter {

	obj.obj.Step = &value
	return obj
}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmExmOuiCounter) Count() uint32 {

	return *obj.obj.Count

}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmExmOuiCounter) HasCount() bool {
	return obj.obj.Count != nil
}

// description is TBD
// SetCount sets the uint32 value in the PatternFlowCfmExmOuiCounter object
func (obj *patternFlowCfmExmOuiCounter) SetCount(value uint32) PatternFlowCfmExmOuiCounter {

	obj.obj.Count = &value
	return obj
}

func (obj *patternFlowCfmExmOuiCounter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Start != nil {

		if *obj.obj.Start > 16777215 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExmOuiCounter.Start <= 16777215 but Got %d", *obj.obj.Start))
		}

	}

	if obj.obj.Step != nil {

		if *obj.obj.Step > 16777215 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExmOuiCounter.Step <= 16777215 but Got %d", *obj.obj.Step))
		}

	}

	if obj.obj.Count != nil {

		if *obj.obj.Count > 16777216 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExmOuiCounter.Count <= 16777216 but Got %d", *obj.obj.Count))
		}

	}

}

func (obj *patternFlowCfmExmOuiCounter) setDefault() {
	if obj.obj.Start == nil {
		obj.SetStart(0)
	}
	if obj.obj.Step == nil {
		obj.SetStep(1)
	}
	if obj.obj.Count == nil {
		obj.SetCount(1)
	}

}
