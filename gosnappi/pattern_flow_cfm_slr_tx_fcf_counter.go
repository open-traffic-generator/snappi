package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlrTxFcfCounter *****
type patternFlowCfmSlrTxFcfCounter struct {
	validation
	obj          *otg.PatternFlowCfmSlrTxFcfCounter
	marshaller   marshalPatternFlowCfmSlrTxFcfCounter
	unMarshaller unMarshalPatternFlowCfmSlrTxFcfCounter
}

func NewPatternFlowCfmSlrTxFcfCounter() PatternFlowCfmSlrTxFcfCounter {
	obj := patternFlowCfmSlrTxFcfCounter{obj: &otg.PatternFlowCfmSlrTxFcfCounter{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlrTxFcfCounter) msg() *otg.PatternFlowCfmSlrTxFcfCounter {
	return obj.obj
}

func (obj *patternFlowCfmSlrTxFcfCounter) setMsg(msg *otg.PatternFlowCfmSlrTxFcfCounter) PatternFlowCfmSlrTxFcfCounter {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlrTxFcfCounter struct {
	obj *patternFlowCfmSlrTxFcfCounter
}

type marshalPatternFlowCfmSlrTxFcfCounter interface {
	// ToProto marshals PatternFlowCfmSlrTxFcfCounter to protobuf object *otg.PatternFlowCfmSlrTxFcfCounter
	ToProto() (*otg.PatternFlowCfmSlrTxFcfCounter, error)
	// ToPbText marshals PatternFlowCfmSlrTxFcfCounter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlrTxFcfCounter to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlrTxFcfCounter to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlrTxFcfCounter struct {
	obj *patternFlowCfmSlrTxFcfCounter
}

type unMarshalPatternFlowCfmSlrTxFcfCounter interface {
	// FromProto unmarshals PatternFlowCfmSlrTxFcfCounter from protobuf object *otg.PatternFlowCfmSlrTxFcfCounter
	FromProto(msg *otg.PatternFlowCfmSlrTxFcfCounter) (PatternFlowCfmSlrTxFcfCounter, error)
	// FromPbText unmarshals PatternFlowCfmSlrTxFcfCounter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlrTxFcfCounter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlrTxFcfCounter from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlrTxFcfCounter) Marshal() marshalPatternFlowCfmSlrTxFcfCounter {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlrTxFcfCounter{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlrTxFcfCounter) Unmarshal() unMarshalPatternFlowCfmSlrTxFcfCounter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlrTxFcfCounter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlrTxFcfCounter) ToProto() (*otg.PatternFlowCfmSlrTxFcfCounter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlrTxFcfCounter) FromProto(msg *otg.PatternFlowCfmSlrTxFcfCounter) (PatternFlowCfmSlrTxFcfCounter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlrTxFcfCounter) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTxFcfCounter) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlrTxFcfCounter) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTxFcfCounter) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlrTxFcfCounter) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTxFcfCounter) FromJson(value string) error {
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

func (obj *patternFlowCfmSlrTxFcfCounter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrTxFcfCounter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrTxFcfCounter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlrTxFcfCounter) Clone() (PatternFlowCfmSlrTxFcfCounter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlrTxFcfCounter()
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

// PatternFlowCfmSlrTxFcfCounter is integer counter pattern
type PatternFlowCfmSlrTxFcfCounter interface {
	Validation
	// msg marshals PatternFlowCfmSlrTxFcfCounter to protobuf object *otg.PatternFlowCfmSlrTxFcfCounter
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlrTxFcfCounter
	// setMsg unmarshals PatternFlowCfmSlrTxFcfCounter from protobuf object *otg.PatternFlowCfmSlrTxFcfCounter
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlrTxFcfCounter) PatternFlowCfmSlrTxFcfCounter
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlrTxFcfCounter
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlrTxFcfCounter
	// validate validates PatternFlowCfmSlrTxFcfCounter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlrTxFcfCounter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in PatternFlowCfmSlrTxFcfCounter.
	Start() uint32
	// SetStart assigns uint32 provided by user to PatternFlowCfmSlrTxFcfCounter
	SetStart(value uint32) PatternFlowCfmSlrTxFcfCounter
	// HasStart checks if Start has been set in PatternFlowCfmSlrTxFcfCounter
	HasStart() bool
	// Step returns uint32, set in PatternFlowCfmSlrTxFcfCounter.
	Step() uint32
	// SetStep assigns uint32 provided by user to PatternFlowCfmSlrTxFcfCounter
	SetStep(value uint32) PatternFlowCfmSlrTxFcfCounter
	// HasStep checks if Step has been set in PatternFlowCfmSlrTxFcfCounter
	HasStep() bool
	// Count returns uint32, set in PatternFlowCfmSlrTxFcfCounter.
	Count() uint32
	// SetCount assigns uint32 provided by user to PatternFlowCfmSlrTxFcfCounter
	SetCount(value uint32) PatternFlowCfmSlrTxFcfCounter
	// HasCount checks if Count has been set in PatternFlowCfmSlrTxFcfCounter
	HasCount() bool
}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlrTxFcfCounter) Start() uint32 {

	return *obj.obj.Start

}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlrTxFcfCounter) HasStart() bool {
	return obj.obj.Start != nil
}

// description is TBD
// SetStart sets the uint32 value in the PatternFlowCfmSlrTxFcfCounter object
func (obj *patternFlowCfmSlrTxFcfCounter) SetStart(value uint32) PatternFlowCfmSlrTxFcfCounter {

	obj.obj.Start = &value
	return obj
}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlrTxFcfCounter) Step() uint32 {

	return *obj.obj.Step

}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlrTxFcfCounter) HasStep() bool {
	return obj.obj.Step != nil
}

// description is TBD
// SetStep sets the uint32 value in the PatternFlowCfmSlrTxFcfCounter object
func (obj *patternFlowCfmSlrTxFcfCounter) SetStep(value uint32) PatternFlowCfmSlrTxFcfCounter {

	obj.obj.Step = &value
	return obj
}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlrTxFcfCounter) Count() uint32 {

	return *obj.obj.Count

}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlrTxFcfCounter) HasCount() bool {
	return obj.obj.Count != nil
}

// description is TBD
// SetCount sets the uint32 value in the PatternFlowCfmSlrTxFcfCounter object
func (obj *patternFlowCfmSlrTxFcfCounter) SetCount(value uint32) PatternFlowCfmSlrTxFcfCounter {

	obj.obj.Count = &value
	return obj
}

func (obj *patternFlowCfmSlrTxFcfCounter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *patternFlowCfmSlrTxFcfCounter) setDefault() {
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
