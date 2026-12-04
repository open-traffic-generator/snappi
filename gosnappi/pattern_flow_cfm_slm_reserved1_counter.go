package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PatternFlowCfmSlmReserved1Counter *****
type patternFlowCfmSlmReserved1Counter struct {
	validation
	obj          *otg.PatternFlowCfmSlmReserved1Counter
	marshaller   marshalPatternFlowCfmSlmReserved1Counter
	unMarshaller unMarshalPatternFlowCfmSlmReserved1Counter
}

func NewPatternFlowCfmSlmReserved1Counter() PatternFlowCfmSlmReserved1Counter {
	obj := patternFlowCfmSlmReserved1Counter{obj: &otg.PatternFlowCfmSlmReserved1Counter{}}
	obj.setDefault()
	return &obj
}

func (obj *patternFlowCfmSlmReserved1Counter) msg() *otg.PatternFlowCfmSlmReserved1Counter {
	return obj.obj
}

func (obj *patternFlowCfmSlmReserved1Counter) setMsg(msg *otg.PatternFlowCfmSlmReserved1Counter) PatternFlowCfmSlmReserved1Counter {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpatternFlowCfmSlmReserved1Counter struct {
	obj *patternFlowCfmSlmReserved1Counter
}

type marshalPatternFlowCfmSlmReserved1Counter interface {
	// ToProto marshals PatternFlowCfmSlmReserved1Counter to protobuf object *otg.PatternFlowCfmSlmReserved1Counter
	ToProto() (*otg.PatternFlowCfmSlmReserved1Counter, error)
	// ToPbText marshals PatternFlowCfmSlmReserved1Counter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PatternFlowCfmSlmReserved1Counter to YAML text
	ToYaml() (string, error)
	// ToJson marshals PatternFlowCfmSlmReserved1Counter to JSON text
	ToJson() (string, error)
}

type unMarshalpatternFlowCfmSlmReserved1Counter struct {
	obj *patternFlowCfmSlmReserved1Counter
}

type unMarshalPatternFlowCfmSlmReserved1Counter interface {
	// FromProto unmarshals PatternFlowCfmSlmReserved1Counter from protobuf object *otg.PatternFlowCfmSlmReserved1Counter
	FromProto(msg *otg.PatternFlowCfmSlmReserved1Counter) (PatternFlowCfmSlmReserved1Counter, error)
	// FromPbText unmarshals PatternFlowCfmSlmReserved1Counter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PatternFlowCfmSlmReserved1Counter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PatternFlowCfmSlmReserved1Counter from JSON text
	FromJson(value string) error
}

func (obj *patternFlowCfmSlmReserved1Counter) Marshal() marshalPatternFlowCfmSlmReserved1Counter {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpatternFlowCfmSlmReserved1Counter{obj: obj}
	}
	return obj.marshaller
}

func (obj *patternFlowCfmSlmReserved1Counter) Unmarshal() unMarshalPatternFlowCfmSlmReserved1Counter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpatternFlowCfmSlmReserved1Counter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpatternFlowCfmSlmReserved1Counter) ToProto() (*otg.PatternFlowCfmSlmReserved1Counter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpatternFlowCfmSlmReserved1Counter) FromProto(msg *otg.PatternFlowCfmSlmReserved1Counter) (PatternFlowCfmSlmReserved1Counter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpatternFlowCfmSlmReserved1Counter) ToPbText() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmReserved1Counter) FromPbText(value string) error {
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

func (m *marshalpatternFlowCfmSlmReserved1Counter) ToYaml() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmReserved1Counter) FromYaml(value string) error {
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

func (m *marshalpatternFlowCfmSlmReserved1Counter) ToJson() (string, error) {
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

func (m *unMarshalpatternFlowCfmSlmReserved1Counter) FromJson(value string) error {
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

func (obj *patternFlowCfmSlmReserved1Counter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmReserved1Counter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *patternFlowCfmSlmReserved1Counter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *patternFlowCfmSlmReserved1Counter) Clone() (PatternFlowCfmSlmReserved1Counter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPatternFlowCfmSlmReserved1Counter()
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

// PatternFlowCfmSlmReserved1Counter is integer counter pattern
type PatternFlowCfmSlmReserved1Counter interface {
	Validation
	// msg marshals PatternFlowCfmSlmReserved1Counter to protobuf object *otg.PatternFlowCfmSlmReserved1Counter
	// and doesn't set defaults
	msg() *otg.PatternFlowCfmSlmReserved1Counter
	// setMsg unmarshals PatternFlowCfmSlmReserved1Counter from protobuf object *otg.PatternFlowCfmSlmReserved1Counter
	// and doesn't set defaults
	setMsg(*otg.PatternFlowCfmSlmReserved1Counter) PatternFlowCfmSlmReserved1Counter
	// provides marshal interface
	Marshal() marshalPatternFlowCfmSlmReserved1Counter
	// provides unmarshal interface
	Unmarshal() unMarshalPatternFlowCfmSlmReserved1Counter
	// validate validates PatternFlowCfmSlmReserved1Counter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PatternFlowCfmSlmReserved1Counter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in PatternFlowCfmSlmReserved1Counter.
	Start() uint32
	// SetStart assigns uint32 provided by user to PatternFlowCfmSlmReserved1Counter
	SetStart(value uint32) PatternFlowCfmSlmReserved1Counter
	// HasStart checks if Start has been set in PatternFlowCfmSlmReserved1Counter
	HasStart() bool
	// Step returns uint32, set in PatternFlowCfmSlmReserved1Counter.
	Step() uint32
	// SetStep assigns uint32 provided by user to PatternFlowCfmSlmReserved1Counter
	SetStep(value uint32) PatternFlowCfmSlmReserved1Counter
	// HasStep checks if Step has been set in PatternFlowCfmSlmReserved1Counter
	HasStep() bool
	// Count returns uint32, set in PatternFlowCfmSlmReserved1Counter.
	Count() uint32
	// SetCount assigns uint32 provided by user to PatternFlowCfmSlmReserved1Counter
	SetCount(value uint32) PatternFlowCfmSlmReserved1Counter
	// HasCount checks if Count has been set in PatternFlowCfmSlmReserved1Counter
	HasCount() bool
}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlmReserved1Counter) Start() uint32 {

	return *obj.obj.Start

}

// description is TBD
// Start returns a uint32
func (obj *patternFlowCfmSlmReserved1Counter) HasStart() bool {
	return obj.obj.Start != nil
}

// description is TBD
// SetStart sets the uint32 value in the PatternFlowCfmSlmReserved1Counter object
func (obj *patternFlowCfmSlmReserved1Counter) SetStart(value uint32) PatternFlowCfmSlmReserved1Counter {

	obj.obj.Start = &value
	return obj
}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlmReserved1Counter) Step() uint32 {

	return *obj.obj.Step

}

// description is TBD
// Step returns a uint32
func (obj *patternFlowCfmSlmReserved1Counter) HasStep() bool {
	return obj.obj.Step != nil
}

// description is TBD
// SetStep sets the uint32 value in the PatternFlowCfmSlmReserved1Counter object
func (obj *patternFlowCfmSlmReserved1Counter) SetStep(value uint32) PatternFlowCfmSlmReserved1Counter {

	obj.obj.Step = &value
	return obj
}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlmReserved1Counter) Count() uint32 {

	return *obj.obj.Count

}

// description is TBD
// Count returns a uint32
func (obj *patternFlowCfmSlmReserved1Counter) HasCount() bool {
	return obj.obj.Count != nil
}

// description is TBD
// SetCount sets the uint32 value in the PatternFlowCfmSlmReserved1Counter object
func (obj *patternFlowCfmSlmReserved1Counter) SetCount(value uint32) PatternFlowCfmSlmReserved1Counter {

	obj.obj.Count = &value
	return obj
}

func (obj *patternFlowCfmSlmReserved1Counter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Start != nil {

		if *obj.obj.Start > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlmReserved1Counter.Start <= 65535 but Got %d", *obj.obj.Start))
		}

	}

	if obj.obj.Step != nil {

		if *obj.obj.Step > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlmReserved1Counter.Step <= 65535 but Got %d", *obj.obj.Step))
		}

	}

	if obj.obj.Count != nil {

		if *obj.obj.Count > 65536 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PatternFlowCfmSlmReserved1Counter.Count <= 65536 but Got %d", *obj.obj.Count))
		}

	}

}

func (obj *patternFlowCfmSlmReserved1Counter) setDefault() {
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
