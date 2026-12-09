package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlmTxFcfCounter *****
type patternFlowCfmSlmTxFcfCounter struct {
	validation
	obj          *otg.PatternFlowCfmSlmTxFcfCounter
	marshaller   marshalPatternFlowCfmSlmTxFcfCounter
	unMarshaller unMarshalPatternFlowCfmSlmTxFcfCounter
}

func NewPatternFlowCfmSlmTxFcfCounter() PatternFlowCfmSlmTxFcfCounter {
	obj := patternFlowCfmSlmTxFcfCounter{obj: &otg.PatternFlowCfmSlmTxFcfCounter{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlmTxFcfCounter) msg() *otg.PatternFlowCfmSlmTxFcfCounter {
	return obj.obj
}

func (obj *patternFlowCfmSlmTxFcfCounter) setMsg(msg *otg.PatternFlowCfmSlmTxFcfCounter) PatternFlowCfmSlmTxFcfCounter {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlmTxFcfCounter struct {
	obj *patternFlowCfmSlmTxFcfCounter
}

type marshalPatternFlowCfmSlmTxFcfCounter interface {
	// ToProto marshals PatternFlowCfmSlmTxFcfCounter to protobuf object *otg.PatternFlowCfmSlmTxFcfCounter
	ToProto() (*otg.PatternFlowCfmSlmTxFcfCounter, error)
	// ToPbText marshals PatternFlowCfmSlmTxFcfCounter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlmTxFcfCounter to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlmTxFcfCounter to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlmTxFcfCounter struct {
	obj *patternFlowCfmSlmTxFcfCounter
}

type unMarshalPatternFlowCfmSlmTxFcfCounter interface {
	// FromProto unmarshals PatternFlowCfmSlmTxFcfCounter from protobuf object *otg.PatternFlowCfmSlmTxFcfCounter
	FromProto(msg *otg.PatternFlowCfmSlmTxFcfCounter) (PatternFlowCfmSlmTxFcfCounter, error)
	// FromPbText unmarshals PatternFlowCfmSlmTxFcfCounter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlmTxFcfCounter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlmTxFcfCounter from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlmTxFcfCounter) Marshal() marshalPatternFlowCfmSlmTxFcfCounter {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlmTxFcfCounter{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlmTxFcfCounter) Unmarshal() unMarshalPatternFlowCfmSlmTxFcfCounter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlmTxFcfCounter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlmTxFcfCounter) ToProto() (*otg.PatternFlowCfmSlmTxFcfCounter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlmTxFcfCounter) FromProto(msg *otg.PatternFlowCfmSlmTxFcfCounter) (PatternFlowCfmSlmTxFcfCounter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlmTxFcfCounter) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmTxFcfCounter) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlmTxFcfCounter) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmTxFcfCounter) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlmTxFcfCounter) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmTxFcfCounter) FromJson(value string) error {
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

func (obj *patternFlowCfmSlmTxFcfCounter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmTxFcfCounter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmTxFcfCounter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlmTxFcfCounter) Clone() (PatternFlowCfmSlmTxFcfCounter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlmTxFcfCounter()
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

// PatternFlowCfmSlmTxFcfCounter is integer counter pattern
type PatternFlowCfmSlmTxFcfCounter interface {
	Validation
	// msg marshals PatternFlowCfmSlmTxFcfCounter to protobuf object *otg.PatternFlowCfmSlmTxFcfCounter
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlmTxFcfCounter
	// setMsg unmarshals PatternFlowCfmSlmTxFcfCounter from protobuf object *otg.PatternFlowCfmSlmTxFcfCounter
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlmTxFcfCounter) PatternFlowCfmSlmTxFcfCounter
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlmTxFcfCounter
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlmTxFcfCounter
	// validate validates PatternFlowCfmSlmTxFcfCounter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlmTxFcfCounter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in PatternFlowCfmSlmTxFcfCounter.
	Start() uint32
	// SetStart assigns uint32 provided by user to PatternFlowCfmSlmTxFcfCounter
	SetStart(value uint32) PatternFlowCfmSlmTxFcfCounter
	// HasStart checks if Start has been set in PatternFlowCfmSlmTxFcfCounter
	HasStart() bool
	// Step returns uint32, set in PatternFlowCfmSlmTxFcfCounter.
	Step() uint32
	// SetStep assigns uint32 provided by user to PatternFlowCfmSlmTxFcfCounter
	SetStep(value uint32) PatternFlowCfmSlmTxFcfCounter
	// HasStep checks if Step has been set in PatternFlowCfmSlmTxFcfCounter
	HasStep() bool
	// Count returns uint32, set in PatternFlowCfmSlmTxFcfCounter.
	Count() uint32
	// SetCount assigns uint32 provided by user to PatternFlowCfmSlmTxFcfCounter
	SetCount(value uint32) PatternFlowCfmSlmTxFcfCounter
	// HasCount checks if Count has been set in PatternFlowCfmSlmTxFcfCounter
	HasCount() bool
}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlmTxFcfCounter) Start() uint32 {

	return *obj.obj.Start

}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlmTxFcfCounter) HasStart() bool {
	return obj.obj.Start != nil
}

// description is TBD
// SetStart sets the uint32 value in the PatternFlowCfmSlmTxFcfCounter object
func (obj *patternFlowCfmSlmTxFcfCounter) SetStart(value uint32) PatternFlowCfmSlmTxFcfCounter {

	obj.obj.Start = &value
	return obj
}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlmTxFcfCounter) Step() uint32 {

	return *obj.obj.Step

}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlmTxFcfCounter) HasStep() bool {
	return obj.obj.Step != nil
}

// description is TBD
// SetStep sets the uint32 value in the PatternFlowCfmSlmTxFcfCounter object
func (obj *patternFlowCfmSlmTxFcfCounter) SetStep(value uint32) PatternFlowCfmSlmTxFcfCounter {

	obj.obj.Step = &value
	return obj
}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlmTxFcfCounter) Count() uint32 {

	return *obj.obj.Count

}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlmTxFcfCounter) HasCount() bool {
	return obj.obj.Count != nil
}

// description is TBD
// SetCount sets the uint32 value in the PatternFlowCfmSlmTxFcfCounter object
func (obj *patternFlowCfmSlmTxFcfCounter) SetCount(value uint32) PatternFlowCfmSlmTxFcfCounter {

	obj.obj.Count = &value
	return obj
}

func (obj *patternFlowCfmSlmTxFcfCounter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *patternFlowCfmSlmTxFcfCounter) setDefault() {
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
