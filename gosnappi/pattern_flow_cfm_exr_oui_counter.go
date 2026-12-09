package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmExrOuiCounter *****
type patternFlowCfmExrOuiCounter struct {
	validation
	obj          *otg.PatternFlowCfmExrOuiCounter
	marshaller   marshalPatternFlowCfmExrOuiCounter
	unMarshaller unMarshalPatternFlowCfmExrOuiCounter
}

func NewPatternFlowCfmExrOuiCounter() PatternFlowCfmExrOuiCounter {
	obj := patternFlowCfmExrOuiCounter{obj: &otg.PatternFlowCfmExrOuiCounter{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmExrOuiCounter) msg() *otg.PatternFlowCfmExrOuiCounter {
	return obj.obj
}

func (obj *patternFlowCfmExrOuiCounter) setMsg(msg *otg.PatternFlowCfmExrOuiCounter) PatternFlowCfmExrOuiCounter {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmExrOuiCounter struct {
	obj *patternFlowCfmExrOuiCounter
}

type marshalPatternFlowCfmExrOuiCounter interface {
	// ToProto marshals PatternFlowCfmExrOuiCounter to protobuf object *otg.PatternFlowCfmExrOuiCounter
	ToProto() (*otg.PatternFlowCfmExrOuiCounter, error)
	// ToPbText marshals PatternFlowCfmExrOuiCounter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmExrOuiCounter to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmExrOuiCounter to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmExrOuiCounter struct {
	obj *patternFlowCfmExrOuiCounter
}

type unMarshalPatternFlowCfmExrOuiCounter interface {
	// FromProto unmarshals PatternFlowCfmExrOuiCounter from protobuf object *otg.PatternFlowCfmExrOuiCounter
	FromProto(msg *otg.PatternFlowCfmExrOuiCounter) (PatternFlowCfmExrOuiCounter, error)
	// FromPbText unmarshals PatternFlowCfmExrOuiCounter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmExrOuiCounter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmExrOuiCounter from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmExrOuiCounter) Marshal() marshalPatternFlowCfmExrOuiCounter {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmExrOuiCounter{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmExrOuiCounter) Unmarshal() unMarshalPatternFlowCfmExrOuiCounter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmExrOuiCounter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmExrOuiCounter) ToProto() (*otg.PatternFlowCfmExrOuiCounter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmExrOuiCounter) FromProto(msg *otg.PatternFlowCfmExrOuiCounter) (PatternFlowCfmExrOuiCounter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmExrOuiCounter) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmExrOuiCounter) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmExrOuiCounter) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmExrOuiCounter) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmExrOuiCounter) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmExrOuiCounter) FromJson(value string) error {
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

func (obj *patternFlowCfmExrOuiCounter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmExrOuiCounter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmExrOuiCounter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmExrOuiCounter) Clone() (PatternFlowCfmExrOuiCounter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmExrOuiCounter()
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

// PatternFlowCfmExrOuiCounter is integer counter pattern
type PatternFlowCfmExrOuiCounter interface {
	Validation
	// msg marshals PatternFlowCfmExrOuiCounter to protobuf object *otg.PatternFlowCfmExrOuiCounter
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmExrOuiCounter
	// setMsg unmarshals PatternFlowCfmExrOuiCounter from protobuf object *otg.PatternFlowCfmExrOuiCounter
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmExrOuiCounter) PatternFlowCfmExrOuiCounter
	// provides marshal interface
	Marshal() marshalPatternFlowCfmExrOuiCounter
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmExrOuiCounter
	// validate validates PatternFlowCfmExrOuiCounter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmExrOuiCounter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in PatternFlowCfmExrOuiCounter.
	Start() uint32
	// SetStart assigns uint32 provided by user to PatternFlowCfmExrOuiCounter
	SetStart(value uint32) PatternFlowCfmExrOuiCounter
	// HasStart checks if Start has been set in PatternFlowCfmExrOuiCounter
	HasStart() bool
	// Step returns uint32, set in PatternFlowCfmExrOuiCounter.
	Step() uint32
	// SetStep assigns uint32 provided by user to PatternFlowCfmExrOuiCounter
	SetStep(value uint32) PatternFlowCfmExrOuiCounter
	// HasStep checks if Step has been set in PatternFlowCfmExrOuiCounter
	HasStep() bool
	// Count returns uint32, set in PatternFlowCfmExrOuiCounter.
	Count() uint32
	// SetCount assigns uint32 provided by user to PatternFlowCfmExrOuiCounter
	SetCount(value uint32) PatternFlowCfmExrOuiCounter
	// HasCount checks if Count has been set in PatternFlowCfmExrOuiCounter
	HasCount() bool
}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmExrOuiCounter) Start() uint32 {

	return *obj.obj.Start

}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmExrOuiCounter) HasStart() bool {
	return obj.obj.Start != nil
}

// description is TBD
// SetStart sets the uint32 value in the PatternFlowCfmExrOuiCounter object
func (obj *patternFlowCfmExrOuiCounter) SetStart(value uint32) PatternFlowCfmExrOuiCounter {

	obj.obj.Start = &value
	return obj
}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmExrOuiCounter) Step() uint32 {

	return *obj.obj.Step

}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmExrOuiCounter) HasStep() bool {
	return obj.obj.Step != nil
}

// description is TBD
// SetStep sets the uint32 value in the PatternFlowCfmExrOuiCounter object
func (obj *patternFlowCfmExrOuiCounter) SetStep(value uint32) PatternFlowCfmExrOuiCounter {

	obj.obj.Step = &value
	return obj
}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmExrOuiCounter) Count() uint32 {

	return *obj.obj.Count

}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmExrOuiCounter) HasCount() bool {
	return obj.obj.Count != nil
}

// description is TBD
// SetCount sets the uint32 value in the PatternFlowCfmExrOuiCounter object
func (obj *patternFlowCfmExrOuiCounter) SetCount(value uint32) PatternFlowCfmExrOuiCounter {

	obj.obj.Count = &value
	return obj
}

func (obj *patternFlowCfmExrOuiCounter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Start != nil {

		if *obj.obj.Start > 16777215 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExrOuiCounter.Start <= 16777215 but Got %d", *obj.obj.Start))
		}

	}

	if obj.obj.Step != nil {

		if *obj.obj.Step > 16777215 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExrOuiCounter.Step <= 16777215 but Got %d", *obj.obj.Step))
		}

	}

	if obj.obj.Count != nil {

		if *obj.obj.Count > 16777216 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExrOuiCounter.Count <= 16777216 but Got %d", *obj.obj.Count))
		}

	}

}

func (obj *patternFlowCfmExrOuiCounter) setDefault() {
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
