package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmExrSubOpcodeCounter *****
type patternFlowCfmExrSubOpcodeCounter struct {
	validation
	obj          *otg.PatternFlowCfmExrSubOpcodeCounter
	marshaller   marshalPatternFlowCfmExrSubOpcodeCounter
	unMarshaller unMarshalPatternFlowCfmExrSubOpcodeCounter
}

func NewPatternFlowCfmExrSubOpcodeCounter() PatternFlowCfmExrSubOpcodeCounter {
	obj := patternFlowCfmExrSubOpcodeCounter{obj: &otg.PatternFlowCfmExrSubOpcodeCounter{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmExrSubOpcodeCounter) msg() *otg.PatternFlowCfmExrSubOpcodeCounter {
	return obj.obj
}

func (obj *patternFlowCfmExrSubOpcodeCounter) setMsg(msg *otg.PatternFlowCfmExrSubOpcodeCounter) PatternFlowCfmExrSubOpcodeCounter {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmExrSubOpcodeCounter struct {
	obj *patternFlowCfmExrSubOpcodeCounter
}

type marshalPatternFlowCfmExrSubOpcodeCounter interface {
	// ToProto marshals PatternFlowCfmExrSubOpcodeCounter to protobuf object *otg.PatternFlowCfmExrSubOpcodeCounter
	ToProto() (*otg.PatternFlowCfmExrSubOpcodeCounter, error)
	// ToPbText marshals PatternFlowCfmExrSubOpcodeCounter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmExrSubOpcodeCounter to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmExrSubOpcodeCounter to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmExrSubOpcodeCounter struct {
	obj *patternFlowCfmExrSubOpcodeCounter
}

type unMarshalPatternFlowCfmExrSubOpcodeCounter interface {
	// FromProto unmarshals PatternFlowCfmExrSubOpcodeCounter from protobuf object *otg.PatternFlowCfmExrSubOpcodeCounter
	FromProto(msg *otg.PatternFlowCfmExrSubOpcodeCounter) (PatternFlowCfmExrSubOpcodeCounter, error)
	// FromPbText unmarshals PatternFlowCfmExrSubOpcodeCounter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmExrSubOpcodeCounter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmExrSubOpcodeCounter from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmExrSubOpcodeCounter) Marshal() marshalPatternFlowCfmExrSubOpcodeCounter {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmExrSubOpcodeCounter{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmExrSubOpcodeCounter) Unmarshal() unMarshalPatternFlowCfmExrSubOpcodeCounter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmExrSubOpcodeCounter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmExrSubOpcodeCounter) ToProto() (*otg.PatternFlowCfmExrSubOpcodeCounter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmExrSubOpcodeCounter) FromProto(msg *otg.PatternFlowCfmExrSubOpcodeCounter) (PatternFlowCfmExrSubOpcodeCounter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmExrSubOpcodeCounter) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmExrSubOpcodeCounter) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmExrSubOpcodeCounter) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmExrSubOpcodeCounter) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmExrSubOpcodeCounter) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmExrSubOpcodeCounter) FromJson(value string) error {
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

func (obj *patternFlowCfmExrSubOpcodeCounter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmExrSubOpcodeCounter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmExrSubOpcodeCounter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmExrSubOpcodeCounter) Clone() (PatternFlowCfmExrSubOpcodeCounter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmExrSubOpcodeCounter()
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

// PatternFlowCfmExrSubOpcodeCounter is integer counter pattern
type PatternFlowCfmExrSubOpcodeCounter interface {
	Validation
	// msg marshals PatternFlowCfmExrSubOpcodeCounter to protobuf object *otg.PatternFlowCfmExrSubOpcodeCounter
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmExrSubOpcodeCounter
	// setMsg unmarshals PatternFlowCfmExrSubOpcodeCounter from protobuf object *otg.PatternFlowCfmExrSubOpcodeCounter
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmExrSubOpcodeCounter) PatternFlowCfmExrSubOpcodeCounter
	// provides marshal interface
	Marshal() marshalPatternFlowCfmExrSubOpcodeCounter
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmExrSubOpcodeCounter
	// validate validates PatternFlowCfmExrSubOpcodeCounter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmExrSubOpcodeCounter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in PatternFlowCfmExrSubOpcodeCounter.
	Start() uint32
	// SetStart assigns uint32 provided by user to PatternFlowCfmExrSubOpcodeCounter
	SetStart(value uint32) PatternFlowCfmExrSubOpcodeCounter
	// HasStart checks if Start has been set in PatternFlowCfmExrSubOpcodeCounter
	HasStart() bool
	// Step returns uint32, set in PatternFlowCfmExrSubOpcodeCounter.
	Step() uint32
	// SetStep assigns uint32 provided by user to PatternFlowCfmExrSubOpcodeCounter
	SetStep(value uint32) PatternFlowCfmExrSubOpcodeCounter
	// HasStep checks if Step has been set in PatternFlowCfmExrSubOpcodeCounter
	HasStep() bool
	// Count returns uint32, set in PatternFlowCfmExrSubOpcodeCounter.
	Count() uint32
	// SetCount assigns uint32 provided by user to PatternFlowCfmExrSubOpcodeCounter
	SetCount(value uint32) PatternFlowCfmExrSubOpcodeCounter
	// HasCount checks if Count has been set in PatternFlowCfmExrSubOpcodeCounter
	HasCount() bool
}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmExrSubOpcodeCounter) Start() uint32 {

	return *obj.obj.Start

}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmExrSubOpcodeCounter) HasStart() bool {
	return obj.obj.Start != nil
}

// description is TBD
// SetStart sets the uint32 value in the PatternFlowCfmExrSubOpcodeCounter object
func (obj *patternFlowCfmExrSubOpcodeCounter) SetStart(value uint32) PatternFlowCfmExrSubOpcodeCounter {

	obj.obj.Start = &value
	return obj
}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmExrSubOpcodeCounter) Step() uint32 {

	return *obj.obj.Step

}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmExrSubOpcodeCounter) HasStep() bool {
	return obj.obj.Step != nil
}

// description is TBD
// SetStep sets the uint32 value in the PatternFlowCfmExrSubOpcodeCounter object
func (obj *patternFlowCfmExrSubOpcodeCounter) SetStep(value uint32) PatternFlowCfmExrSubOpcodeCounter {

	obj.obj.Step = &value
	return obj
}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmExrSubOpcodeCounter) Count() uint32 {

	return *obj.obj.Count

}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmExrSubOpcodeCounter) HasCount() bool {
	return obj.obj.Count != nil
}

// description is TBD
// SetCount sets the uint32 value in the PatternFlowCfmExrSubOpcodeCounter object
func (obj *patternFlowCfmExrSubOpcodeCounter) SetCount(value uint32) PatternFlowCfmExrSubOpcodeCounter {

	obj.obj.Count = &value
	return obj
}

func (obj *patternFlowCfmExrSubOpcodeCounter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Start != nil {

		if *obj.obj.Start > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExrSubOpcodeCounter.Start <= 255 but Got %d", *obj.obj.Start))
		}

	}

	if obj.obj.Step != nil {

		if *obj.obj.Step > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExrSubOpcodeCounter.Step <= 255 but Got %d", *obj.obj.Step))
		}

	}

	if obj.obj.Count != nil {

		if *obj.obj.Count > 256 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmExrSubOpcodeCounter.Count <= 256 but Got %d", *obj.obj.Count))
		}

	}

}

func (obj *patternFlowCfmExrSubOpcodeCounter) setDefault() {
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
