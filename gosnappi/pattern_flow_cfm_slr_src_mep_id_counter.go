package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlrSrcMepIdCounter *****
type patternFlowCfmSlrSrcMepIdCounter struct {
	validation
	obj          *otg.PatternFlowCfmSlrSrcMepIdCounter
	marshaller   marshalPatternFlowCfmSlrSrcMepIdCounter
	unMarshaller unMarshalPatternFlowCfmSlrSrcMepIdCounter
}

func NewPatternFlowCfmSlrSrcMepIdCounter() PatternFlowCfmSlrSrcMepIdCounter {
	obj := patternFlowCfmSlrSrcMepIdCounter{obj: &otg.PatternFlowCfmSlrSrcMepIdCounter{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlrSrcMepIdCounter) msg() *otg.PatternFlowCfmSlrSrcMepIdCounter {
	return obj.obj
}

func (obj *patternFlowCfmSlrSrcMepIdCounter) setMsg(msg *otg.PatternFlowCfmSlrSrcMepIdCounter) PatternFlowCfmSlrSrcMepIdCounter {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlrSrcMepIdCounter struct {
	obj *patternFlowCfmSlrSrcMepIdCounter
}

type marshalPatternFlowCfmSlrSrcMepIdCounter interface {
	// ToProto marshals PatternFlowCfmSlrSrcMepIdCounter to protobuf object *otg.PatternFlowCfmSlrSrcMepIdCounter
	ToProto() (*otg.PatternFlowCfmSlrSrcMepIdCounter, error)
	// ToPbText marshals PatternFlowCfmSlrSrcMepIdCounter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlrSrcMepIdCounter to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlrSrcMepIdCounter to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlrSrcMepIdCounter struct {
	obj *patternFlowCfmSlrSrcMepIdCounter
}

type unMarshalPatternFlowCfmSlrSrcMepIdCounter interface {
	// FromProto unmarshals PatternFlowCfmSlrSrcMepIdCounter from protobuf object *otg.PatternFlowCfmSlrSrcMepIdCounter
	FromProto(msg *otg.PatternFlowCfmSlrSrcMepIdCounter) (PatternFlowCfmSlrSrcMepIdCounter, error)
	// FromPbText unmarshals PatternFlowCfmSlrSrcMepIdCounter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlrSrcMepIdCounter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlrSrcMepIdCounter from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlrSrcMepIdCounter) Marshal() marshalPatternFlowCfmSlrSrcMepIdCounter {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlrSrcMepIdCounter{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlrSrcMepIdCounter) Unmarshal() unMarshalPatternFlowCfmSlrSrcMepIdCounter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlrSrcMepIdCounter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlrSrcMepIdCounter) ToProto() (*otg.PatternFlowCfmSlrSrcMepIdCounter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlrSrcMepIdCounter) FromProto(msg *otg.PatternFlowCfmSlrSrcMepIdCounter) (PatternFlowCfmSlrSrcMepIdCounter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlrSrcMepIdCounter) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrSrcMepIdCounter) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlrSrcMepIdCounter) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrSrcMepIdCounter) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlrSrcMepIdCounter) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrSrcMepIdCounter) FromJson(value string) error {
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

func (obj *patternFlowCfmSlrSrcMepIdCounter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrSrcMepIdCounter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrSrcMepIdCounter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlrSrcMepIdCounter) Clone() (PatternFlowCfmSlrSrcMepIdCounter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlrSrcMepIdCounter()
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

// PatternFlowCfmSlrSrcMepIdCounter is integer counter pattern
type PatternFlowCfmSlrSrcMepIdCounter interface {
	Validation
	// msg marshals PatternFlowCfmSlrSrcMepIdCounter to protobuf object *otg.PatternFlowCfmSlrSrcMepIdCounter
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlrSrcMepIdCounter
	// setMsg unmarshals PatternFlowCfmSlrSrcMepIdCounter from protobuf object *otg.PatternFlowCfmSlrSrcMepIdCounter
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlrSrcMepIdCounter) PatternFlowCfmSlrSrcMepIdCounter
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlrSrcMepIdCounter
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlrSrcMepIdCounter
	// validate validates PatternFlowCfmSlrSrcMepIdCounter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlrSrcMepIdCounter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in PatternFlowCfmSlrSrcMepIdCounter.
	Start() uint32
	// SetStart assigns uint32 provided by user to PatternFlowCfmSlrSrcMepIdCounter
	SetStart(value uint32) PatternFlowCfmSlrSrcMepIdCounter
	// HasStart checks if Start has been set in PatternFlowCfmSlrSrcMepIdCounter
	HasStart() bool
	// Step returns uint32, set in PatternFlowCfmSlrSrcMepIdCounter.
	Step() uint32
	// SetStep assigns uint32 provided by user to PatternFlowCfmSlrSrcMepIdCounter
	SetStep(value uint32) PatternFlowCfmSlrSrcMepIdCounter
	// HasStep checks if Step has been set in PatternFlowCfmSlrSrcMepIdCounter
	HasStep() bool
	// Count returns uint32, set in PatternFlowCfmSlrSrcMepIdCounter.
	Count() uint32
	// SetCount assigns uint32 provided by user to PatternFlowCfmSlrSrcMepIdCounter
	SetCount(value uint32) PatternFlowCfmSlrSrcMepIdCounter
	// HasCount checks if Count has been set in PatternFlowCfmSlrSrcMepIdCounter
	HasCount() bool
}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlrSrcMepIdCounter) Start() uint32 {

	return *obj.obj.Start

}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlrSrcMepIdCounter) HasStart() bool {
	return obj.obj.Start != nil
}

// description is TBD
// SetStart sets the uint32 value in the PatternFlowCfmSlrSrcMepIdCounter object
func (obj *patternFlowCfmSlrSrcMepIdCounter) SetStart(value uint32) PatternFlowCfmSlrSrcMepIdCounter {

	obj.obj.Start = &value
	return obj
}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlrSrcMepIdCounter) Step() uint32 {

	return *obj.obj.Step

}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlrSrcMepIdCounter) HasStep() bool {
	return obj.obj.Step != nil
}

// description is TBD
// SetStep sets the uint32 value in the PatternFlowCfmSlrSrcMepIdCounter object
func (obj *patternFlowCfmSlrSrcMepIdCounter) SetStep(value uint32) PatternFlowCfmSlrSrcMepIdCounter {

	obj.obj.Step = &value
	return obj
}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlrSrcMepIdCounter) Count() uint32 {

	return *obj.obj.Count

}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlrSrcMepIdCounter) HasCount() bool {
	return obj.obj.Count != nil
}

// description is TBD
// SetCount sets the uint32 value in the PatternFlowCfmSlrSrcMepIdCounter object
func (obj *patternFlowCfmSlrSrcMepIdCounter) SetCount(value uint32) PatternFlowCfmSlrSrcMepIdCounter {

	obj.obj.Count = &value
	return obj
}

func (obj *patternFlowCfmSlrSrcMepIdCounter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Start != nil {

		if *obj.obj.Start > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlrSrcMepIdCounter.Start <= 65535 but Got %d", *obj.obj.Start))
		}

	}

	if obj.obj.Step != nil {

		if *obj.obj.Step > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlrSrcMepIdCounter.Step <= 65535 but Got %d", *obj.obj.Step))
		}

	}

	if obj.obj.Count != nil {

		if *obj.obj.Count > 65536 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlrSrcMepIdCounter.Count <= 65536 but Got %d", *obj.obj.Count))
		}

	}

}

func (obj *patternFlowCfmSlrSrcMepIdCounter) setDefault() {
	if obj.obj.Start == nil {
		obj.SetStart(1)
	}
	if obj.obj.Step == nil {
		obj.SetStep(1)
	}
	if obj.obj.Count == nil {
		obj.SetCount(1)
	}

}
