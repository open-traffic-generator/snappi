package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlmTestIdCounter *****
type patternFlowCfmSlmTestIdCounter struct {
	validation
	obj          *otg.PatternFlowCfmSlmTestIdCounter
	marshaller   marshalPatternFlowCfmSlmTestIdCounter
	unMarshaller unMarshalPatternFlowCfmSlmTestIdCounter
}

func NewPatternFlowCfmSlmTestIdCounter() PatternFlowCfmSlmTestIdCounter {
	obj := patternFlowCfmSlmTestIdCounter{obj: &otg.PatternFlowCfmSlmTestIdCounter{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlmTestIdCounter) msg() *otg.PatternFlowCfmSlmTestIdCounter {
	return obj.obj
}

func (obj *patternFlowCfmSlmTestIdCounter) setMsg(msg *otg.PatternFlowCfmSlmTestIdCounter) PatternFlowCfmSlmTestIdCounter {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlmTestIdCounter struct {
	obj *patternFlowCfmSlmTestIdCounter
}

type marshalPatternFlowCfmSlmTestIdCounter interface {
	// ToProto marshals PatternFlowCfmSlmTestIdCounter to protobuf object *otg.PatternFlowCfmSlmTestIdCounter
	ToProto() (*otg.PatternFlowCfmSlmTestIdCounter, error)
	// ToPbText marshals PatternFlowCfmSlmTestIdCounter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlmTestIdCounter to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlmTestIdCounter to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlmTestIdCounter struct {
	obj *patternFlowCfmSlmTestIdCounter
}

type unMarshalPatternFlowCfmSlmTestIdCounter interface {
	// FromProto unmarshals PatternFlowCfmSlmTestIdCounter from protobuf object *otg.PatternFlowCfmSlmTestIdCounter
	FromProto(msg *otg.PatternFlowCfmSlmTestIdCounter) (PatternFlowCfmSlmTestIdCounter, error)
	// FromPbText unmarshals PatternFlowCfmSlmTestIdCounter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlmTestIdCounter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlmTestIdCounter from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlmTestIdCounter) Marshal() marshalPatternFlowCfmSlmTestIdCounter {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlmTestIdCounter{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlmTestIdCounter) Unmarshal() unMarshalPatternFlowCfmSlmTestIdCounter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlmTestIdCounter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlmTestIdCounter) ToProto() (*otg.PatternFlowCfmSlmTestIdCounter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlmTestIdCounter) FromProto(msg *otg.PatternFlowCfmSlmTestIdCounter) (PatternFlowCfmSlmTestIdCounter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlmTestIdCounter) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmTestIdCounter) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlmTestIdCounter) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmTestIdCounter) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlmTestIdCounter) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmTestIdCounter) FromJson(value string) error {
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

func (obj *patternFlowCfmSlmTestIdCounter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmTestIdCounter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmTestIdCounter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlmTestIdCounter) Clone() (PatternFlowCfmSlmTestIdCounter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlmTestIdCounter()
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

// PatternFlowCfmSlmTestIdCounter is integer counter pattern
type PatternFlowCfmSlmTestIdCounter interface {
	Validation
	// msg marshals PatternFlowCfmSlmTestIdCounter to protobuf object *otg.PatternFlowCfmSlmTestIdCounter
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlmTestIdCounter
	// setMsg unmarshals PatternFlowCfmSlmTestIdCounter from protobuf object *otg.PatternFlowCfmSlmTestIdCounter
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlmTestIdCounter) PatternFlowCfmSlmTestIdCounter
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlmTestIdCounter
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlmTestIdCounter
	// validate validates PatternFlowCfmSlmTestIdCounter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlmTestIdCounter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in PatternFlowCfmSlmTestIdCounter.
	Start() uint32
	// SetStart assigns uint32 provided by user to PatternFlowCfmSlmTestIdCounter
	SetStart(value uint32) PatternFlowCfmSlmTestIdCounter
	// HasStart checks if Start has been set in PatternFlowCfmSlmTestIdCounter
	HasStart() bool
	// Step returns uint32, set in PatternFlowCfmSlmTestIdCounter.
	Step() uint32
	// SetStep assigns uint32 provided by user to PatternFlowCfmSlmTestIdCounter
	SetStep(value uint32) PatternFlowCfmSlmTestIdCounter
	// HasStep checks if Step has been set in PatternFlowCfmSlmTestIdCounter
	HasStep() bool
	// Count returns uint32, set in PatternFlowCfmSlmTestIdCounter.
	Count() uint32
	// SetCount assigns uint32 provided by user to PatternFlowCfmSlmTestIdCounter
	SetCount(value uint32) PatternFlowCfmSlmTestIdCounter
	// HasCount checks if Count has been set in PatternFlowCfmSlmTestIdCounter
	HasCount() bool
}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlmTestIdCounter) Start() uint32 {

	return *obj.obj.Start

}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlmTestIdCounter) HasStart() bool {
	return obj.obj.Start != nil
}

// description is TBD
// SetStart sets the uint32 value in the PatternFlowCfmSlmTestIdCounter object
func (obj *patternFlowCfmSlmTestIdCounter) SetStart(value uint32) PatternFlowCfmSlmTestIdCounter {

	obj.obj.Start = &value
	return obj
}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlmTestIdCounter) Step() uint32 {

	return *obj.obj.Step

}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlmTestIdCounter) HasStep() bool {
	return obj.obj.Step != nil
}

// description is TBD
// SetStep sets the uint32 value in the PatternFlowCfmSlmTestIdCounter object
func (obj *patternFlowCfmSlmTestIdCounter) SetStep(value uint32) PatternFlowCfmSlmTestIdCounter {

	obj.obj.Step = &value
	return obj
}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlmTestIdCounter) Count() uint32 {

	return *obj.obj.Count

}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlmTestIdCounter) HasCount() bool {
	return obj.obj.Count != nil
}

// description is TBD
// SetCount sets the uint32 value in the PatternFlowCfmSlmTestIdCounter object
func (obj *patternFlowCfmSlmTestIdCounter) SetCount(value uint32) PatternFlowCfmSlmTestIdCounter {

	obj.obj.Count = &value
	return obj
}

func (obj *patternFlowCfmSlmTestIdCounter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *patternFlowCfmSlmTestIdCounter) setDefault() {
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
