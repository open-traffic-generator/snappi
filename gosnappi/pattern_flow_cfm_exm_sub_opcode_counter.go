package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmExmSubOpcodeCounter *****
type patternFlowCfmExmSubOpcodeCounter struct {
	validation
	obj          *otg.PatternFlowCfmExmSubOpcodeCounter
	marshaller   marshalPatternFlowCfmExmSubOpcodeCounter
	unMarshaller unMarshalPatternFlowCfmExmSubOpcodeCounter
}

func NewPatternFlowCfmExmSubOpcodeCounter() PatternFlowCfmExmSubOpcodeCounter {
	obj := patternFlowCfmExmSubOpcodeCounter{obj: &otg.PatternFlowCfmExmSubOpcodeCounter{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmExmSubOpcodeCounter) msg() *otg.PatternFlowCfmExmSubOpcodeCounter {
	return obj.obj
}

func (obj *patternFlowCfmExmSubOpcodeCounter) setMsg(msg *otg.PatternFlowCfmExmSubOpcodeCounter) PatternFlowCfmExmSubOpcodeCounter {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmExmSubOpcodeCounter struct {
	obj *patternFlowCfmExmSubOpcodeCounter
}

type marshalPatternFlowCfmExmSubOpcodeCounter interface {
	// ToProto marshals PatternFlowCfmExmSubOpcodeCounter to protobuf object *otg.PatternFlowCfmExmSubOpcodeCounter
	ToProto() (*otg.PatternFlowCfmExmSubOpcodeCounter, error)
	// ToPbText marshals PatternFlowCfmExmSubOpcodeCounter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmExmSubOpcodeCounter to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmExmSubOpcodeCounter to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmExmSubOpcodeCounter struct {
	obj *patternFlowCfmExmSubOpcodeCounter
}

type unMarshalPatternFlowCfmExmSubOpcodeCounter interface {
	// FromProto unmarshals PatternFlowCfmExmSubOpcodeCounter from protobuf object *otg.PatternFlowCfmExmSubOpcodeCounter
	FromProto(msg *otg.PatternFlowCfmExmSubOpcodeCounter) (PatternFlowCfmExmSubOpcodeCounter, error)
	// FromPbText unmarshals PatternFlowCfmExmSubOpcodeCounter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmExmSubOpcodeCounter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmExmSubOpcodeCounter from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmExmSubOpcodeCounter) Marshal() marshalPatternFlowCfmExmSubOpcodeCounter {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmExmSubOpcodeCounter{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmExmSubOpcodeCounter) Unmarshal() unMarshalPatternFlowCfmExmSubOpcodeCounter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmExmSubOpcodeCounter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmExmSubOpcodeCounter) ToProto() (*otg.PatternFlowCfmExmSubOpcodeCounter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmExmSubOpcodeCounter) FromProto(msg *otg.PatternFlowCfmExmSubOpcodeCounter) (PatternFlowCfmExmSubOpcodeCounter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmExmSubOpcodeCounter) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmExmSubOpcodeCounter) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmExmSubOpcodeCounter) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmExmSubOpcodeCounter) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmExmSubOpcodeCounter) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmExmSubOpcodeCounter) FromJson(value string) error {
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

func (obj *patternFlowCfmExmSubOpcodeCounter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmExmSubOpcodeCounter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmExmSubOpcodeCounter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmExmSubOpcodeCounter) Clone() (PatternFlowCfmExmSubOpcodeCounter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmExmSubOpcodeCounter()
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

// PatternFlowCfmExmSubOpcodeCounter is integer counter pattern
type PatternFlowCfmExmSubOpcodeCounter interface {
	Validation
	// msg marshals PatternFlowCfmExmSubOpcodeCounter to protobuf object *otg.PatternFlowCfmExmSubOpcodeCounter
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmExmSubOpcodeCounter
	// setMsg unmarshals PatternFlowCfmExmSubOpcodeCounter from protobuf object *otg.PatternFlowCfmExmSubOpcodeCounter
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmExmSubOpcodeCounter) PatternFlowCfmExmSubOpcodeCounter
	// provides marshal interface
	Marshal() marshalPatternFlowCfmExmSubOpcodeCounter
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmExmSubOpcodeCounter
	// validate validates PatternFlowCfmExmSubOpcodeCounter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmExmSubOpcodeCounter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in PatternFlowCfmExmSubOpcodeCounter.
	Start() uint32
	// SetStart assigns uint32 provided by user to PatternFlowCfmExmSubOpcodeCounter
	SetStart(value uint32) PatternFlowCfmExmSubOpcodeCounter
	// HasStart checks if Start has been set in PatternFlowCfmExmSubOpcodeCounter
	HasStart() bool
	// Step returns uint32, set in PatternFlowCfmExmSubOpcodeCounter.
	Step() uint32
	// SetStep assigns uint32 provided by user to PatternFlowCfmExmSubOpcodeCounter
	SetStep(value uint32) PatternFlowCfmExmSubOpcodeCounter
	// HasStep checks if Step has been set in PatternFlowCfmExmSubOpcodeCounter
	HasStep() bool
	// Count returns uint32, set in PatternFlowCfmExmSubOpcodeCounter.
	Count() uint32
	// SetCount assigns uint32 provided by user to PatternFlowCfmExmSubOpcodeCounter
	SetCount(value uint32) PatternFlowCfmExmSubOpcodeCounter
	// HasCount checks if Count has been set in PatternFlowCfmExmSubOpcodeCounter
	HasCount() bool
}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmExmSubOpcodeCounter) Start() uint32 {

	return *obj.obj.Start

}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmExmSubOpcodeCounter) HasStart() bool {
	return obj.obj.Start != nil
}

// description is TBD
// SetStart sets the uint32 value in the PatternFlowCfmExmSubOpcodeCounter object
func (obj *patternFlowCfmExmSubOpcodeCounter) SetStart(value uint32) PatternFlowCfmExmSubOpcodeCounter {

	obj.obj.Start = &value
	return obj
}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmExmSubOpcodeCounter) Step() uint32 {

	return *obj.obj.Step

}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmExmSubOpcodeCounter) HasStep() bool {
	return obj.obj.Step != nil
}

// description is TBD
// SetStep sets the uint32 value in the PatternFlowCfmExmSubOpcodeCounter object
func (obj *patternFlowCfmExmSubOpcodeCounter) SetStep(value uint32) PatternFlowCfmExmSubOpcodeCounter {

	obj.obj.Step = &value
	return obj
}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmExmSubOpcodeCounter) Count() uint32 {

	return *obj.obj.Count

}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmExmSubOpcodeCounter) HasCount() bool {
	return obj.obj.Count != nil
}

// description is TBD
// SetCount sets the uint32 value in the PatternFlowCfmExmSubOpcodeCounter object
func (obj *patternFlowCfmExmSubOpcodeCounter) SetCount(value uint32) PatternFlowCfmExmSubOpcodeCounter {

	obj.obj.Count = &value
	return obj
}

func (obj *patternFlowCfmExmSubOpcodeCounter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Start != nil {

		if *obj.obj.Start > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExmSubOpcodeCounter.Start <= 255 but Got %d", *obj.obj.Start))
		}

	}

	if obj.obj.Step != nil {

		if *obj.obj.Step > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExmSubOpcodeCounter.Step <= 255 but Got %d", *obj.obj.Step))
		}

	}

	if obj.obj.Count != nil {

		if *obj.obj.Count > 256 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExmSubOpcodeCounter.Count <= 256 but Got %d", *obj.obj.Count))
		}

	}

}

func (obj *patternFlowCfmExmSubOpcodeCounter) setDefault() {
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
