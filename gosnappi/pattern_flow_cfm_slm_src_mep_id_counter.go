package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlmSrcMepIdCounter *****
type patternFlowCfmSlmSrcMepIdCounter struct {
	validation
	obj          *otg.PatternFlowCfmSlmSrcMepIdCounter
	marshaller   marshalPatternFlowCfmSlmSrcMepIdCounter
	unMarshaller unMarshalPatternFlowCfmSlmSrcMepIdCounter
}

func NewPatternFlowCfmSlmSrcMepIdCounter() PatternFlowCfmSlmSrcMepIdCounter {
	obj := patternFlowCfmSlmSrcMepIdCounter{obj: &otg.PatternFlowCfmSlmSrcMepIdCounter{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlmSrcMepIdCounter) msg() *otg.PatternFlowCfmSlmSrcMepIdCounter {
	return obj.obj
}

func (obj *patternFlowCfmSlmSrcMepIdCounter) setMsg(msg *otg.PatternFlowCfmSlmSrcMepIdCounter) PatternFlowCfmSlmSrcMepIdCounter {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlmSrcMepIdCounter struct {
	obj *patternFlowCfmSlmSrcMepIdCounter
}

type marshalPatternFlowCfmSlmSrcMepIdCounter interface {
	// ToProto marshals PatternFlowCfmSlmSrcMepIdCounter to protobuf object *otg.PatternFlowCfmSlmSrcMepIdCounter
	ToProto() (*otg.PatternFlowCfmSlmSrcMepIdCounter, error)
	// ToPbText marshals PatternFlowCfmSlmSrcMepIdCounter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlmSrcMepIdCounter to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlmSrcMepIdCounter to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlmSrcMepIdCounter struct {
	obj *patternFlowCfmSlmSrcMepIdCounter
}

type unMarshalPatternFlowCfmSlmSrcMepIdCounter interface {
	// FromProto unmarshals PatternFlowCfmSlmSrcMepIdCounter from protobuf object *otg.PatternFlowCfmSlmSrcMepIdCounter
	FromProto(msg *otg.PatternFlowCfmSlmSrcMepIdCounter) (PatternFlowCfmSlmSrcMepIdCounter, error)
	// FromPbText unmarshals PatternFlowCfmSlmSrcMepIdCounter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlmSrcMepIdCounter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlmSrcMepIdCounter from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlmSrcMepIdCounter) Marshal() marshalPatternFlowCfmSlmSrcMepIdCounter {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlmSrcMepIdCounter{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlmSrcMepIdCounter) Unmarshal() unMarshalPatternFlowCfmSlmSrcMepIdCounter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlmSrcMepIdCounter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlmSrcMepIdCounter) ToProto() (*otg.PatternFlowCfmSlmSrcMepIdCounter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlmSrcMepIdCounter) FromProto(msg *otg.PatternFlowCfmSlmSrcMepIdCounter) (PatternFlowCfmSlmSrcMepIdCounter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlmSrcMepIdCounter) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmSrcMepIdCounter) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlmSrcMepIdCounter) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmSrcMepIdCounter) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlmSrcMepIdCounter) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmSrcMepIdCounter) FromJson(value string) error {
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

func (obj *patternFlowCfmSlmSrcMepIdCounter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmSrcMepIdCounter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmSrcMepIdCounter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlmSrcMepIdCounter) Clone() (PatternFlowCfmSlmSrcMepIdCounter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlmSrcMepIdCounter()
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

// PatternFlowCfmSlmSrcMepIdCounter is integer counter pattern
type PatternFlowCfmSlmSrcMepIdCounter interface {
	Validation
	// msg marshals PatternFlowCfmSlmSrcMepIdCounter to protobuf object *otg.PatternFlowCfmSlmSrcMepIdCounter
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlmSrcMepIdCounter
	// setMsg unmarshals PatternFlowCfmSlmSrcMepIdCounter from protobuf object *otg.PatternFlowCfmSlmSrcMepIdCounter
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlmSrcMepIdCounter) PatternFlowCfmSlmSrcMepIdCounter
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlmSrcMepIdCounter
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlmSrcMepIdCounter
	// validate validates PatternFlowCfmSlmSrcMepIdCounter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlmSrcMepIdCounter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in PatternFlowCfmSlmSrcMepIdCounter.
	Start() uint32
	// SetStart assigns uint32 provided by user to PatternFlowCfmSlmSrcMepIdCounter
	SetStart(value uint32) PatternFlowCfmSlmSrcMepIdCounter
	// HasStart checks if Start has been set in PatternFlowCfmSlmSrcMepIdCounter
	HasStart() bool
	// Step returns uint32, set in PatternFlowCfmSlmSrcMepIdCounter.
	Step() uint32
	// SetStep assigns uint32 provided by user to PatternFlowCfmSlmSrcMepIdCounter
	SetStep(value uint32) PatternFlowCfmSlmSrcMepIdCounter
	// HasStep checks if Step has been set in PatternFlowCfmSlmSrcMepIdCounter
	HasStep() bool
	// Count returns uint32, set in PatternFlowCfmSlmSrcMepIdCounter.
	Count() uint32
	// SetCount assigns uint32 provided by user to PatternFlowCfmSlmSrcMepIdCounter
	SetCount(value uint32) PatternFlowCfmSlmSrcMepIdCounter
	// HasCount checks if Count has been set in PatternFlowCfmSlmSrcMepIdCounter
	HasCount() bool
}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlmSrcMepIdCounter) Start() uint32 {

	return *obj.obj.Start

}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlmSrcMepIdCounter) HasStart() bool {
	return obj.obj.Start != nil
}

// description is TBD
// SetStart sets the uint32 value in the PatternFlowCfmSlmSrcMepIdCounter object
func (obj *patternFlowCfmSlmSrcMepIdCounter) SetStart(value uint32) PatternFlowCfmSlmSrcMepIdCounter {

	obj.obj.Start = &value
	return obj
}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlmSrcMepIdCounter) Step() uint32 {

	return *obj.obj.Step

}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlmSrcMepIdCounter) HasStep() bool {
	return obj.obj.Step != nil
}

// description is TBD
// SetStep sets the uint32 value in the PatternFlowCfmSlmSrcMepIdCounter object
func (obj *patternFlowCfmSlmSrcMepIdCounter) SetStep(value uint32) PatternFlowCfmSlmSrcMepIdCounter {

	obj.obj.Step = &value
	return obj
}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlmSrcMepIdCounter) Count() uint32 {

	return *obj.obj.Count

}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlmSrcMepIdCounter) HasCount() bool {
	return obj.obj.Count != nil
}

// description is TBD
// SetCount sets the uint32 value in the PatternFlowCfmSlmSrcMepIdCounter object
func (obj *patternFlowCfmSlmSrcMepIdCounter) SetCount(value uint32) PatternFlowCfmSlmSrcMepIdCounter {

	obj.obj.Count = &value
	return obj
}

func (obj *patternFlowCfmSlmSrcMepIdCounter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Start != nil {

		if *obj.obj.Start > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlmSrcMepIdCounter.Start <= 65535 but Got %d", *obj.obj.Start))
		}

	}

	if obj.obj.Step != nil {

		if *obj.obj.Step > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlmSrcMepIdCounter.Step <= 65535 but Got %d", *obj.obj.Step))
		}

	}

	if obj.obj.Count != nil {

		if *obj.obj.Count > 65536 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlmSrcMepIdCounter.Count <= 65536 but Got %d", *obj.obj.Count))
		}

	}

}

func (obj *patternFlowCfmSlmSrcMepIdCounter) setDefault() {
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
