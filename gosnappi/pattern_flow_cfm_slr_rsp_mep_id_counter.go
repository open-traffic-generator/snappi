package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlrRspMepIdCounter *****
type patternFlowCfmSlrRspMepIdCounter struct {
	validation
	obj          *otg.PatternFlowCfmSlrRspMepIdCounter
	marshaller   marshalPatternFlowCfmSlrRspMepIdCounter
	unMarshaller unMarshalPatternFlowCfmSlrRspMepIdCounter
}

func NewPatternFlowCfmSlrRspMepIdCounter() PatternFlowCfmSlrRspMepIdCounter {
	obj := patternFlowCfmSlrRspMepIdCounter{obj: &otg.PatternFlowCfmSlrRspMepIdCounter{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlrRspMepIdCounter) msg() *otg.PatternFlowCfmSlrRspMepIdCounter {
	return obj.obj
}

func (obj *patternFlowCfmSlrRspMepIdCounter) setMsg(msg *otg.PatternFlowCfmSlrRspMepIdCounter) PatternFlowCfmSlrRspMepIdCounter {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlrRspMepIdCounter struct {
	obj *patternFlowCfmSlrRspMepIdCounter
}

type marshalPatternFlowCfmSlrRspMepIdCounter interface {
	// ToProto marshals PatternFlowCfmSlrRspMepIdCounter to protobuf object *otg.PatternFlowCfmSlrRspMepIdCounter
	ToProto() (*otg.PatternFlowCfmSlrRspMepIdCounter, error)
	// ToPbText marshals PatternFlowCfmSlrRspMepIdCounter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlrRspMepIdCounter to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlrRspMepIdCounter to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlrRspMepIdCounter struct {
	obj *patternFlowCfmSlrRspMepIdCounter
}

type unMarshalPatternFlowCfmSlrRspMepIdCounter interface {
	// FromProto unmarshals PatternFlowCfmSlrRspMepIdCounter from protobuf object *otg.PatternFlowCfmSlrRspMepIdCounter
	FromProto(msg *otg.PatternFlowCfmSlrRspMepIdCounter) (PatternFlowCfmSlrRspMepIdCounter, error)
	// FromPbText unmarshals PatternFlowCfmSlrRspMepIdCounter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlrRspMepIdCounter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlrRspMepIdCounter from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlrRspMepIdCounter) Marshal() marshalPatternFlowCfmSlrRspMepIdCounter {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlrRspMepIdCounter{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlrRspMepIdCounter) Unmarshal() unMarshalPatternFlowCfmSlrRspMepIdCounter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlrRspMepIdCounter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlrRspMepIdCounter) ToProto() (*otg.PatternFlowCfmSlrRspMepIdCounter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlrRspMepIdCounter) FromProto(msg *otg.PatternFlowCfmSlrRspMepIdCounter) (PatternFlowCfmSlrRspMepIdCounter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlrRspMepIdCounter) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrRspMepIdCounter) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlrRspMepIdCounter) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrRspMepIdCounter) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlrRspMepIdCounter) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlrRspMepIdCounter) FromJson(value string) error {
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

func (obj *patternFlowCfmSlrRspMepIdCounter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrRspMepIdCounter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlrRspMepIdCounter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlrRspMepIdCounter) Clone() (PatternFlowCfmSlrRspMepIdCounter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlrRspMepIdCounter()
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

// PatternFlowCfmSlrRspMepIdCounter is integer counter pattern
type PatternFlowCfmSlrRspMepIdCounter interface {
	Validation
	// msg marshals PatternFlowCfmSlrRspMepIdCounter to protobuf object *otg.PatternFlowCfmSlrRspMepIdCounter
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlrRspMepIdCounter
	// setMsg unmarshals PatternFlowCfmSlrRspMepIdCounter from protobuf object *otg.PatternFlowCfmSlrRspMepIdCounter
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlrRspMepIdCounter) PatternFlowCfmSlrRspMepIdCounter
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlrRspMepIdCounter
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlrRspMepIdCounter
	// validate validates PatternFlowCfmSlrRspMepIdCounter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlrRspMepIdCounter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in PatternFlowCfmSlrRspMepIdCounter.
	Start() uint32
	// SetStart assigns uint32 provided by user to PatternFlowCfmSlrRspMepIdCounter
	SetStart(value uint32) PatternFlowCfmSlrRspMepIdCounter
	// HasStart checks if Start has been set in PatternFlowCfmSlrRspMepIdCounter
	HasStart() bool
	// Step returns uint32, set in PatternFlowCfmSlrRspMepIdCounter.
	Step() uint32
	// SetStep assigns uint32 provided by user to PatternFlowCfmSlrRspMepIdCounter
	SetStep(value uint32) PatternFlowCfmSlrRspMepIdCounter
	// HasStep checks if Step has been set in PatternFlowCfmSlrRspMepIdCounter
	HasStep() bool
	// Count returns uint32, set in PatternFlowCfmSlrRspMepIdCounter.
	Count() uint32
	// SetCount assigns uint32 provided by user to PatternFlowCfmSlrRspMepIdCounter
	SetCount(value uint32) PatternFlowCfmSlrRspMepIdCounter
	// HasCount checks if Count has been set in PatternFlowCfmSlrRspMepIdCounter
	HasCount() bool
}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlrRspMepIdCounter) Start() uint32 {

	return *obj.obj.Start

}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlrRspMepIdCounter) HasStart() bool {
	return obj.obj.Start != nil
}

// description is TBD
// SetStart sets the uint32 value in the PatternFlowCfmSlrRspMepIdCounter object
func (obj *patternFlowCfmSlrRspMepIdCounter) SetStart(value uint32) PatternFlowCfmSlrRspMepIdCounter {

	obj.obj.Start = &value
	return obj
}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlrRspMepIdCounter) Step() uint32 {

	return *obj.obj.Step

}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlrRspMepIdCounter) HasStep() bool {
	return obj.obj.Step != nil
}

// description is TBD
// SetStep sets the uint32 value in the PatternFlowCfmSlrRspMepIdCounter object
func (obj *patternFlowCfmSlrRspMepIdCounter) SetStep(value uint32) PatternFlowCfmSlrRspMepIdCounter {

	obj.obj.Step = &value
	return obj
}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlrRspMepIdCounter) Count() uint32 {

	return *obj.obj.Count

}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlrRspMepIdCounter) HasCount() bool {
	return obj.obj.Count != nil
}

// description is TBD
// SetCount sets the uint32 value in the PatternFlowCfmSlrRspMepIdCounter object
func (obj *patternFlowCfmSlrRspMepIdCounter) SetCount(value uint32) PatternFlowCfmSlrRspMepIdCounter {

	obj.obj.Count = &value
	return obj
}

func (obj *patternFlowCfmSlrRspMepIdCounter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Start != nil {

		if *obj.obj.Start > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlrRspMepIdCounter.Start <= 65535 but Got %d", *obj.obj.Start))
		}

	}

	if obj.obj.Step != nil {

		if *obj.obj.Step > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlrRspMepIdCounter.Step <= 65535 but Got %d", *obj.obj.Step))
		}

	}

	if obj.obj.Count != nil {

		if *obj.obj.Count > 65536 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlrRspMepIdCounter.Count <= 65536 but Got %d", *obj.obj.Count))
		}

	}

}

func (obj *patternFlowCfmSlrRspMepIdCounter) setDefault() {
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
