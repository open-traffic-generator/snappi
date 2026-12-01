package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsRankRange *****
type collectiveCommunicationsRankRange struct {
	validation
	obj          *otg.CollectiveCommunicationsRankRange
	marshaller   marshalCollectiveCommunicationsRankRange
	unMarshaller unMarshalCollectiveCommunicationsRankRange
}

func NewCollectiveCommunicationsRankRange() CollectiveCommunicationsRankRange {
	obj := collectiveCommunicationsRankRange{obj: &otg.CollectiveCommunicationsRankRange{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsRankRange) msg() *otg.CollectiveCommunicationsRankRange {
	return obj.obj
}

func (obj *collectiveCommunicationsRankRange) setMsg(msg *otg.CollectiveCommunicationsRankRange) CollectiveCommunicationsRankRange {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsRankRange struct {
	obj *collectiveCommunicationsRankRange
}

type marshalCollectiveCommunicationsRankRange interface {
	// ToProto marshals CollectiveCommunicationsRankRange to protobuf object *otg.CollectiveCommunicationsRankRange
	ToProto() (*otg.CollectiveCommunicationsRankRange, error)
	// ToPbText marshals CollectiveCommunicationsRankRange to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsRankRange to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsRankRange to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsRankRange struct {
	obj *collectiveCommunicationsRankRange
}

type unMarshalCollectiveCommunicationsRankRange interface {
	// FromProto unmarshals CollectiveCommunicationsRankRange from protobuf object *otg.CollectiveCommunicationsRankRange
	FromProto(msg *otg.CollectiveCommunicationsRankRange) (CollectiveCommunicationsRankRange, error)
	// FromPbText unmarshals CollectiveCommunicationsRankRange from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsRankRange from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsRankRange from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsRankRange) Marshal() marshalCollectiveCommunicationsRankRange {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsRankRange{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsRankRange) Unmarshal() unMarshalCollectiveCommunicationsRankRange {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsRankRange{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsRankRange) ToProto() (*otg.CollectiveCommunicationsRankRange, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsRankRange) FromProto(msg *otg.CollectiveCommunicationsRankRange) (CollectiveCommunicationsRankRange, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsRankRange) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsRankRange) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsRankRange) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsRankRange) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsRankRange) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsRankRange) FromJson(value string) error {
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

func (obj *collectiveCommunicationsRankRange) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsRankRange) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsRankRange) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsRankRange) Clone() (CollectiveCommunicationsRankRange, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsRankRange()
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

// CollectiveCommunicationsRankRange is a range of ranks, starting at `start` and advancing by `step`, up to a total of `length` ranks.
type CollectiveCommunicationsRankRange interface {
	Validation
	// msg marshals CollectiveCommunicationsRankRange to protobuf object *otg.CollectiveCommunicationsRankRange
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsRankRange
	// setMsg unmarshals CollectiveCommunicationsRankRange from protobuf object *otg.CollectiveCommunicationsRankRange
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsRankRange) CollectiveCommunicationsRankRange
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsRankRange
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsRankRange
	// validate validates CollectiveCommunicationsRankRange
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsRankRange, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in CollectiveCommunicationsRankRange.
	Start() uint32
	// SetStart assigns uint32 provided by user to CollectiveCommunicationsRankRange
	SetStart(value uint32) CollectiveCommunicationsRankRange
	// Step returns int32, set in CollectiveCommunicationsRankRange.
	Step() int32
	// SetStep assigns int32 provided by user to CollectiveCommunicationsRankRange
	SetStep(value int32) CollectiveCommunicationsRankRange
	// HasStep checks if Step has been set in CollectiveCommunicationsRankRange
	HasStep() bool
	// Length returns uint32, set in CollectiveCommunicationsRankRange.
	Length() uint32
	// SetLength assigns uint32 provided by user to CollectiveCommunicationsRankRange
	SetLength(value uint32) CollectiveCommunicationsRankRange
}

// The first rank in the range.
// Start returns a uint32
func (obj *collectiveCommunicationsRankRange) Start() uint32 {

	return *obj.obj.Start

}

// The first rank in the range.
// SetStart sets the uint32 value in the CollectiveCommunicationsRankRange object
func (obj *collectiveCommunicationsRankRange) SetStart(value uint32) CollectiveCommunicationsRankRange {

	obj.obj.Start = &value
	return obj
}

// The increment between successive ranks in the range. May not be 0.
// Step returns a int32
func (obj *collectiveCommunicationsRankRange) Step() int32 {

	return *obj.obj.Step

}

// The increment between successive ranks in the range. May not be 0.
// Step returns a int32
func (obj *collectiveCommunicationsRankRange) HasStep() bool {
	return obj.obj.Step != nil
}

// The increment between successive ranks in the range. May not be 0.
// SetStep sets the int32 value in the CollectiveCommunicationsRankRange object
func (obj *collectiveCommunicationsRankRange) SetStep(value int32) CollectiveCommunicationsRankRange {

	obj.obj.Step = &value
	return obj
}

// The number of ranks in the range.
// Length returns a uint32
func (obj *collectiveCommunicationsRankRange) Length() uint32 {

	return *obj.obj.Length

}

// The number of ranks in the range.
// SetLength sets the uint32 value in the CollectiveCommunicationsRankRange object
func (obj *collectiveCommunicationsRankRange) SetLength(value uint32) CollectiveCommunicationsRankRange {

	obj.obj.Length = &value
	return obj
}

func (obj *collectiveCommunicationsRankRange) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Start is required
	if obj.obj.Start == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Start is required field on interface CollectiveCommunicationsRankRange")
	}
	if obj.obj.Start != nil {

		if *obj.obj.Start > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= CollectiveCommunicationsRankRange.Start <= 4294967295 but Got %d", *obj.obj.Start))
		}

	}

	// Length is required
	if obj.obj.Length == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Length is required field on interface CollectiveCommunicationsRankRange")
	}
	if obj.obj.Length != nil {

		if *obj.obj.Length < 1 || *obj.obj.Length > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= CollectiveCommunicationsRankRange.Length <= 4294967295 but Got %d", *obj.obj.Length))
		}

	}

}

func (obj *collectiveCommunicationsRankRange) setDefault() {
	if obj.obj.Step == nil {
		obj.SetStep(1)
	}

}
