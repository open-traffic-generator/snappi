package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlrTestIdCounter *****
type patternFlowCfmSlrTestIdCounter struct {
	validation
	obj          *otg.PatternFlowCfmSlrTestIdCounter
	marshaller   marshalPatternFlowCfmSlrTestIdCounter
	unMarshaller unMarshalPatternFlowCfmSlrTestIdCounter
}

func NewPatternFlowCfmSlrTestIdCounter() PatternFlowCfmSlrTestIdCounter {
	obj := patternFlowCfmSlrTestIdCounter{obj: &otg.PatternFlowCfmSlrTestIdCounter{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlrTestIdCounter) msg() *otg.PatternFlowCfmSlrTestIdCounter {
	return obj.obj
}

func (obj *patternFlowCfmSlrTestIdCounter) setMsg(msg *otg.PatternFlowCfmSlrTestIdCounter) PatternFlowCfmSlrTestIdCounter {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlrTestIdCounter struct {
	obj *patternFlowCfmSlrTestIdCounter
}

type marshalPatternFlowCfmSlrTestIdCounter interface {
	// ToProto marshals PatternFlowCfmSlrTestIdCounter to protobuf object *otg.PatternFlowCfmSlrTestIdCounter
	ToProto() (*otg.PatternFlowCfmSlrTestIdCounter, error)
	// ToPbText marshals PatternFlowCfmSlrTestIdCounter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlrTestIdCounter to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlrTestIdCounter to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlrTestIdCounter struct {
	obj *patternFlowCfmSlrTestIdCounter
}

type unMarshalPatternFlowCfmSlrTestIdCounter interface {
	// FromProto unmarshals PatternFlowCfmSlrTestIdCounter from protobuf object *otg.PatternFlowCfmSlrTestIdCounter
	FromProto(msg *otg.PatternFlowCfmSlrTestIdCounter) (PatternFlowCfmSlrTestIdCounter, error)
	// FromPbText unmarshals PatternFlowCfmSlrTestIdCounter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlrTestIdCounter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlrTestIdCounter from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlrTestIdCounter) Marshal() marshalPatternFlowCfmSlrTestIdCounter {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlrTestIdCounter{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlrTestIdCounter) Unmarshal() unMarshalPatternFlowCfmSlrTestIdCounter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlrTestIdCounter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlrTestIdCounter) ToProto() (*otg.PatternFlowCfmSlrTestIdCounter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlrTestIdCounter) FromProto(msg *otg.PatternFlowCfmSlrTestIdCounter) (PatternFlowCfmSlrTestIdCounter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlrTestIdCounter) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTestIdCounter) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlrTestIdCounter) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTestIdCounter) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlrTestIdCounter) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTestIdCounter) FromJson(value string) error {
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

func (obj *patternFlowCfmSlrTestIdCounter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrTestIdCounter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrTestIdCounter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlrTestIdCounter) Clone() (PatternFlowCfmSlrTestIdCounter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlrTestIdCounter()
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

// PatternFlowCfmSlrTestIdCounter is integer counter pattern
type PatternFlowCfmSlrTestIdCounter interface {
	Validation
	// msg marshals PatternFlowCfmSlrTestIdCounter to protobuf object *otg.PatternFlowCfmSlrTestIdCounter
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlrTestIdCounter
	// setMsg unmarshals PatternFlowCfmSlrTestIdCounter from protobuf object *otg.PatternFlowCfmSlrTestIdCounter
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlrTestIdCounter) PatternFlowCfmSlrTestIdCounter
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlrTestIdCounter
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlrTestIdCounter
	// validate validates PatternFlowCfmSlrTestIdCounter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlrTestIdCounter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in PatternFlowCfmSlrTestIdCounter.
	Start() uint32
	// SetStart assigns uint32 provided by user to PatternFlowCfmSlrTestIdCounter
	SetStart(value uint32) PatternFlowCfmSlrTestIdCounter
	// HasStart checks if Start has been set in PatternFlowCfmSlrTestIdCounter
	HasStart() bool
	// Step returns uint32, set in PatternFlowCfmSlrTestIdCounter.
	Step() uint32
	// SetStep assigns uint32 provided by user to PatternFlowCfmSlrTestIdCounter
	SetStep(value uint32) PatternFlowCfmSlrTestIdCounter
	// HasStep checks if Step has been set in PatternFlowCfmSlrTestIdCounter
	HasStep() bool
	// Count returns uint32, set in PatternFlowCfmSlrTestIdCounter.
	Count() uint32
	// SetCount assigns uint32 provided by user to PatternFlowCfmSlrTestIdCounter
	SetCount(value uint32) PatternFlowCfmSlrTestIdCounter
	// HasCount checks if Count has been set in PatternFlowCfmSlrTestIdCounter
	HasCount() bool
}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlrTestIdCounter) Start() uint32 {

	return *obj.obj.Start

}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlrTestIdCounter) HasStart() bool {
	return obj.obj.Start != nil
}

// description is TBD
// SetStart sets the uint32 value in the PatternFlowCfmSlrTestIdCounter object
func (obj *patternFlowCfmSlrTestIdCounter) SetStart(value uint32) PatternFlowCfmSlrTestIdCounter {

	obj.obj.Start = &value
	return obj
}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlrTestIdCounter) Step() uint32 {

	return *obj.obj.Step

}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlrTestIdCounter) HasStep() bool {
	return obj.obj.Step != nil
}

// description is TBD
// SetStep sets the uint32 value in the PatternFlowCfmSlrTestIdCounter object
func (obj *patternFlowCfmSlrTestIdCounter) SetStep(value uint32) PatternFlowCfmSlrTestIdCounter {

	obj.obj.Step = &value
	return obj
}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlrTestIdCounter) Count() uint32 {

	return *obj.obj.Count

}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlrTestIdCounter) HasCount() bool {
	return obj.obj.Count != nil
}

// description is TBD
// SetCount sets the uint32 value in the PatternFlowCfmSlrTestIdCounter object
func (obj *patternFlowCfmSlrTestIdCounter) SetCount(value uint32) PatternFlowCfmSlrTestIdCounter {

	obj.obj.Count = &value
	return obj
}

func (obj *patternFlowCfmSlrTestIdCounter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *patternFlowCfmSlrTestIdCounter) setDefault() {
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
