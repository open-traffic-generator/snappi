package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlmReserved2Counter *****
type patternFlowCfmSlmReserved2Counter struct {
	validation
	obj          *otg.PatternFlowCfmSlmReserved2Counter
	marshaller   marshalPatternFlowCfmSlmReserved2Counter
	unMarshaller unMarshalPatternFlowCfmSlmReserved2Counter
}

func NewPatternFlowCfmSlmReserved2Counter() PatternFlowCfmSlmReserved2Counter {
	obj := patternFlowCfmSlmReserved2Counter{obj: &otg.PatternFlowCfmSlmReserved2Counter{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlmReserved2Counter) msg() *otg.PatternFlowCfmSlmReserved2Counter {
	return obj.obj
}

func (obj *patternFlowCfmSlmReserved2Counter) setMsg(msg *otg.PatternFlowCfmSlmReserved2Counter) PatternFlowCfmSlmReserved2Counter {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlmReserved2Counter struct {
	obj *patternFlowCfmSlmReserved2Counter
}

type marshalPatternFlowCfmSlmReserved2Counter interface {
	// ToProto marshals PatternFlowCfmSlmReserved2Counter to protobuf object *otg.PatternFlowCfmSlmReserved2Counter
	ToProto() (*otg.PatternFlowCfmSlmReserved2Counter, error)
	// ToPbText marshals PatternFlowCfmSlmReserved2Counter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlmReserved2Counter to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlmReserved2Counter to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlmReserved2Counter struct {
	obj *patternFlowCfmSlmReserved2Counter
}

type unMarshalPatternFlowCfmSlmReserved2Counter interface {
	// FromProto unmarshals PatternFlowCfmSlmReserved2Counter from protobuf object *otg.PatternFlowCfmSlmReserved2Counter
	FromProto(msg *otg.PatternFlowCfmSlmReserved2Counter) (PatternFlowCfmSlmReserved2Counter, error)
	// FromPbText unmarshals PatternFlowCfmSlmReserved2Counter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlmReserved2Counter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlmReserved2Counter from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlmReserved2Counter) Marshal() marshalPatternFlowCfmSlmReserved2Counter {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlmReserved2Counter{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlmReserved2Counter) Unmarshal() unMarshalPatternFlowCfmSlmReserved2Counter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlmReserved2Counter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlmReserved2Counter) ToProto() (*otg.PatternFlowCfmSlmReserved2Counter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlmReserved2Counter) FromProto(msg *otg.PatternFlowCfmSlmReserved2Counter) (PatternFlowCfmSlmReserved2Counter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlmReserved2Counter) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmReserved2Counter) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlmReserved2Counter) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmReserved2Counter) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlmReserved2Counter) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmReserved2Counter) FromJson(value string) error {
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

func (obj *patternFlowCfmSlmReserved2Counter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmReserved2Counter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmReserved2Counter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlmReserved2Counter) Clone() (PatternFlowCfmSlmReserved2Counter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlmReserved2Counter()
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

// PatternFlowCfmSlmReserved2Counter is integer counter pattern
type PatternFlowCfmSlmReserved2Counter interface {
	Validation
	// msg marshals PatternFlowCfmSlmReserved2Counter to protobuf object *otg.PatternFlowCfmSlmReserved2Counter
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlmReserved2Counter
	// setMsg unmarshals PatternFlowCfmSlmReserved2Counter from protobuf object *otg.PatternFlowCfmSlmReserved2Counter
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlmReserved2Counter) PatternFlowCfmSlmReserved2Counter
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlmReserved2Counter
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlmReserved2Counter
	// validate validates PatternFlowCfmSlmReserved2Counter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlmReserved2Counter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in PatternFlowCfmSlmReserved2Counter.
	Start() uint32
	// SetStart assigns uint32 provided by user to PatternFlowCfmSlmReserved2Counter
	SetStart(value uint32) PatternFlowCfmSlmReserved2Counter
	// HasStart checks if Start has been set in PatternFlowCfmSlmReserved2Counter
	HasStart() bool
	// Step returns uint32, set in PatternFlowCfmSlmReserved2Counter.
	Step() uint32
	// SetStep assigns uint32 provided by user to PatternFlowCfmSlmReserved2Counter
	SetStep(value uint32) PatternFlowCfmSlmReserved2Counter
	// HasStep checks if Step has been set in PatternFlowCfmSlmReserved2Counter
	HasStep() bool
	// Count returns uint32, set in PatternFlowCfmSlmReserved2Counter.
	Count() uint32
	// SetCount assigns uint32 provided by user to PatternFlowCfmSlmReserved2Counter
	SetCount(value uint32) PatternFlowCfmSlmReserved2Counter
	// HasCount checks if Count has been set in PatternFlowCfmSlmReserved2Counter
	HasCount() bool
}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlmReserved2Counter) Start() uint32 {

	return *obj.obj.Start

}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlmReserved2Counter) HasStart() bool {
	return obj.obj.Start != nil
}

// description is TBD
// SetStart sets the uint32 value in the PatternFlowCfmSlmReserved2Counter object
func (obj *patternFlowCfmSlmReserved2Counter) SetStart(value uint32) PatternFlowCfmSlmReserved2Counter {

	obj.obj.Start = &value
	return obj
}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlmReserved2Counter) Step() uint32 {

	return *obj.obj.Step

}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlmReserved2Counter) HasStep() bool {
	return obj.obj.Step != nil
}

// description is TBD
// SetStep sets the uint32 value in the PatternFlowCfmSlmReserved2Counter object
func (obj *patternFlowCfmSlmReserved2Counter) SetStep(value uint32) PatternFlowCfmSlmReserved2Counter {

	obj.obj.Step = &value
	return obj
}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlmReserved2Counter) Count() uint32 {

	return *obj.obj.Count

}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlmReserved2Counter) HasCount() bool {
	return obj.obj.Count != nil
}

// description is TBD
// SetCount sets the uint32 value in the PatternFlowCfmSlmReserved2Counter object
func (obj *patternFlowCfmSlmReserved2Counter) SetCount(value uint32) PatternFlowCfmSlmReserved2Counter {

	obj.obj.Count = &value
	return obj
}

func (obj *patternFlowCfmSlmReserved2Counter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *patternFlowCfmSlmReserved2Counter) setDefault() {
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
