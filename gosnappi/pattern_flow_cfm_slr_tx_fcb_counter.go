package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlrTxFcbCounter *****
type patternFlowCfmSlrTxFcbCounter struct {
	validation
	obj          *otg.PatternFlowCfmSlrTxFcbCounter
	marshaller   marshalPatternFlowCfmSlrTxFcbCounter
	unMarshaller unMarshalPatternFlowCfmSlrTxFcbCounter
}

func NewPatternFlowCfmSlrTxFcbCounter() PatternFlowCfmSlrTxFcbCounter {
	obj := patternFlowCfmSlrTxFcbCounter{obj: &otg.PatternFlowCfmSlrTxFcbCounter{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlrTxFcbCounter) msg() *otg.PatternFlowCfmSlrTxFcbCounter {
	return obj.obj
}

func (obj *patternFlowCfmSlrTxFcbCounter) setMsg(msg *otg.PatternFlowCfmSlrTxFcbCounter) PatternFlowCfmSlrTxFcbCounter {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlrTxFcbCounter struct {
	obj *patternFlowCfmSlrTxFcbCounter
}

type marshalPatternFlowCfmSlrTxFcbCounter interface {
	// ToProto marshals PatternFlowCfmSlrTxFcbCounter to protobuf object *otg.PatternFlowCfmSlrTxFcbCounter
	ToProto() (*otg.PatternFlowCfmSlrTxFcbCounter, error)
	// ToPbText marshals PatternFlowCfmSlrTxFcbCounter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlrTxFcbCounter to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlrTxFcbCounter to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlrTxFcbCounter struct {
	obj *patternFlowCfmSlrTxFcbCounter
}

type unMarshalPatternFlowCfmSlrTxFcbCounter interface {
	// FromProto unmarshals PatternFlowCfmSlrTxFcbCounter from protobuf object *otg.PatternFlowCfmSlrTxFcbCounter
	FromProto(msg *otg.PatternFlowCfmSlrTxFcbCounter) (PatternFlowCfmSlrTxFcbCounter, error)
	// FromPbText unmarshals PatternFlowCfmSlrTxFcbCounter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlrTxFcbCounter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlrTxFcbCounter from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlrTxFcbCounter) Marshal() marshalPatternFlowCfmSlrTxFcbCounter {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlrTxFcbCounter{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlrTxFcbCounter) Unmarshal() unMarshalPatternFlowCfmSlrTxFcbCounter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlrTxFcbCounter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlrTxFcbCounter) ToProto() (*otg.PatternFlowCfmSlrTxFcbCounter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlrTxFcbCounter) FromProto(msg *otg.PatternFlowCfmSlrTxFcbCounter) (PatternFlowCfmSlrTxFcbCounter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlrTxFcbCounter) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTxFcbCounter) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlrTxFcbCounter) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTxFcbCounter) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlrTxFcbCounter) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrTxFcbCounter) FromJson(value string) error {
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

func (obj *patternFlowCfmSlrTxFcbCounter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrTxFcbCounter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrTxFcbCounter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlrTxFcbCounter) Clone() (PatternFlowCfmSlrTxFcbCounter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlrTxFcbCounter()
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

// PatternFlowCfmSlrTxFcbCounter is integer counter pattern
type PatternFlowCfmSlrTxFcbCounter interface {
	Validation
	// msg marshals PatternFlowCfmSlrTxFcbCounter to protobuf object *otg.PatternFlowCfmSlrTxFcbCounter
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlrTxFcbCounter
	// setMsg unmarshals PatternFlowCfmSlrTxFcbCounter from protobuf object *otg.PatternFlowCfmSlrTxFcbCounter
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlrTxFcbCounter) PatternFlowCfmSlrTxFcbCounter
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlrTxFcbCounter
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlrTxFcbCounter
	// validate validates PatternFlowCfmSlrTxFcbCounter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlrTxFcbCounter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in PatternFlowCfmSlrTxFcbCounter.
	Start() uint32
	// SetStart assigns uint32 provided by user to PatternFlowCfmSlrTxFcbCounter
	SetStart(value uint32) PatternFlowCfmSlrTxFcbCounter
	// HasStart checks if Start has been set in PatternFlowCfmSlrTxFcbCounter
	HasStart() bool
	// Step returns uint32, set in PatternFlowCfmSlrTxFcbCounter.
	Step() uint32
	// SetStep assigns uint32 provided by user to PatternFlowCfmSlrTxFcbCounter
	SetStep(value uint32) PatternFlowCfmSlrTxFcbCounter
	// HasStep checks if Step has been set in PatternFlowCfmSlrTxFcbCounter
	HasStep() bool
	// Count returns uint32, set in PatternFlowCfmSlrTxFcbCounter.
	Count() uint32
	// SetCount assigns uint32 provided by user to PatternFlowCfmSlrTxFcbCounter
	SetCount(value uint32) PatternFlowCfmSlrTxFcbCounter
	// HasCount checks if Count has been set in PatternFlowCfmSlrTxFcbCounter
	HasCount() bool
}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlrTxFcbCounter) Start() uint32 {

	return *obj.obj.Start

}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlrTxFcbCounter) HasStart() bool {
	return obj.obj.Start != nil
}

// description is TBD
// SetStart sets the uint32 value in the PatternFlowCfmSlrTxFcbCounter object
func (obj *patternFlowCfmSlrTxFcbCounter) SetStart(value uint32) PatternFlowCfmSlrTxFcbCounter {

	obj.obj.Start = &value
	return obj
}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlrTxFcbCounter) Step() uint32 {

	return *obj.obj.Step

}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlrTxFcbCounter) HasStep() bool {
	return obj.obj.Step != nil
}

// description is TBD
// SetStep sets the uint32 value in the PatternFlowCfmSlrTxFcbCounter object
func (obj *patternFlowCfmSlrTxFcbCounter) SetStep(value uint32) PatternFlowCfmSlrTxFcbCounter {

	obj.obj.Step = &value
	return obj
}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlrTxFcbCounter) Count() uint32 {

	return *obj.obj.Count

}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlrTxFcbCounter) HasCount() bool {
	return obj.obj.Count != nil
}

// description is TBD
// SetCount sets the uint32 value in the PatternFlowCfmSlrTxFcbCounter object
func (obj *patternFlowCfmSlrTxFcbCounter) SetCount(value uint32) PatternFlowCfmSlrTxFcbCounter {

	obj.obj.Count = &value
	return obj
}

func (obj *patternFlowCfmSlrTxFcbCounter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *patternFlowCfmSlrTxFcbCounter) setDefault() {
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
