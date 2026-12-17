package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetImpairmentLlrFrameSequenceJump *****
type ultraEthernetImpairmentLlrFrameSequenceJump struct {
	validation
	obj          *otg.UltraEthernetImpairmentLlrFrameSequenceJump
	marshaller   marshalUltraEthernetImpairmentLlrFrameSequenceJump
	unMarshaller unMarshalUltraEthernetImpairmentLlrFrameSequenceJump
}

func NewUltraEthernetImpairmentLlrFrameSequenceJump() UltraEthernetImpairmentLlrFrameSequenceJump {
	obj := ultraEthernetImpairmentLlrFrameSequenceJump{obj: &otg.UltraEthernetImpairmentLlrFrameSequenceJump{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) msg() *otg.UltraEthernetImpairmentLlrFrameSequenceJump {
	return obj.obj
}

func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) setMsg(msg *otg.UltraEthernetImpairmentLlrFrameSequenceJump) UltraEthernetImpairmentLlrFrameSequenceJump {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetImpairmentLlrFrameSequenceJump struct {
	obj *ultraEthernetImpairmentLlrFrameSequenceJump
}

type marshalUltraEthernetImpairmentLlrFrameSequenceJump interface {
	// ToProto marshals UltraEthernetImpairmentLlrFrameSequenceJump to protobuf object *otg.UltraEthernetImpairmentLlrFrameSequenceJump
	ToProto() (*otg.UltraEthernetImpairmentLlrFrameSequenceJump, error)
	// ToPbText marshals UltraEthernetImpairmentLlrFrameSequenceJump to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetImpairmentLlrFrameSequenceJump to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetImpairmentLlrFrameSequenceJump to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetImpairmentLlrFrameSequenceJump struct {
	obj *ultraEthernetImpairmentLlrFrameSequenceJump
}

type unMarshalUltraEthernetImpairmentLlrFrameSequenceJump interface {
	// FromProto unmarshals UltraEthernetImpairmentLlrFrameSequenceJump from protobuf object *otg.UltraEthernetImpairmentLlrFrameSequenceJump
	FromProto(msg *otg.UltraEthernetImpairmentLlrFrameSequenceJump) (UltraEthernetImpairmentLlrFrameSequenceJump, error)
	// FromPbText unmarshals UltraEthernetImpairmentLlrFrameSequenceJump from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetImpairmentLlrFrameSequenceJump from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetImpairmentLlrFrameSequenceJump from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) Marshal() marshalUltraEthernetImpairmentLlrFrameSequenceJump {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetImpairmentLlrFrameSequenceJump{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) Unmarshal() unMarshalUltraEthernetImpairmentLlrFrameSequenceJump {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetImpairmentLlrFrameSequenceJump{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetImpairmentLlrFrameSequenceJump) ToProto() (*otg.UltraEthernetImpairmentLlrFrameSequenceJump, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetImpairmentLlrFrameSequenceJump) FromProto(msg *otg.UltraEthernetImpairmentLlrFrameSequenceJump) (UltraEthernetImpairmentLlrFrameSequenceJump, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetImpairmentLlrFrameSequenceJump) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrFrameSequenceJump) FromPbText(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrFrameSequenceJump) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrFrameSequenceJump) FromYaml(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrFrameSequenceJump) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrFrameSequenceJump) FromJson(value string) error {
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

func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) Clone() (UltraEthernetImpairmentLlrFrameSequenceJump, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetImpairmentLlrFrameSequenceJump()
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

// UltraEthernetImpairmentLlrFrameSequenceJump is parameters for the LLR Frame Sequence Jump impairment. After skipping
// skip_count LLR-eligible frames, the sequence number of the next transmitted
// frame is offset by delta_error.
type UltraEthernetImpairmentLlrFrameSequenceJump interface {
	Validation
	// msg marshals UltraEthernetImpairmentLlrFrameSequenceJump to protobuf object *otg.UltraEthernetImpairmentLlrFrameSequenceJump
	// and doesn't set defaults
	msg() *otg.UltraEthernetImpairmentLlrFrameSequenceJump
	// setMsg unmarshals UltraEthernetImpairmentLlrFrameSequenceJump from protobuf object *otg.UltraEthernetImpairmentLlrFrameSequenceJump
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetImpairmentLlrFrameSequenceJump) UltraEthernetImpairmentLlrFrameSequenceJump
	// provides marshal interface
	Marshal() marshalUltraEthernetImpairmentLlrFrameSequenceJump
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetImpairmentLlrFrameSequenceJump
	// validate validates UltraEthernetImpairmentLlrFrameSequenceJump
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetImpairmentLlrFrameSequenceJump, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// SkipCount returns uint32, set in UltraEthernetImpairmentLlrFrameSequenceJump.
	SkipCount() uint32
	// SetSkipCount assigns uint32 provided by user to UltraEthernetImpairmentLlrFrameSequenceJump
	SetSkipCount(value uint32) UltraEthernetImpairmentLlrFrameSequenceJump
	// HasSkipCount checks if SkipCount has been set in UltraEthernetImpairmentLlrFrameSequenceJump
	HasSkipCount() bool
	// DeltaError returns uint32, set in UltraEthernetImpairmentLlrFrameSequenceJump.
	DeltaError() uint32
	// SetDeltaError assigns uint32 provided by user to UltraEthernetImpairmentLlrFrameSequenceJump
	SetDeltaError(value uint32) UltraEthernetImpairmentLlrFrameSequenceJump
	// HasDeltaError checks if DeltaError has been set in UltraEthernetImpairmentLlrFrameSequenceJump
	HasDeltaError() bool
}

// The number of LLR-eligible frames to transmit normally before injecting the
// sequence number jump.
// SkipCount returns a uint32
func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) SkipCount() uint32 {

	return *obj.obj.SkipCount

}

// The number of LLR-eligible frames to transmit normally before injecting the
// sequence number jump.
// SkipCount returns a uint32
func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) HasSkipCount() bool {
	return obj.obj.SkipCount != nil
}

// The number of LLR-eligible frames to transmit normally before injecting the
// sequence number jump.
// SetSkipCount sets the uint32 value in the UltraEthernetImpairmentLlrFrameSequenceJump object
func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) SetSkipCount(value uint32) UltraEthernetImpairmentLlrFrameSequenceJump {

	obj.obj.SkipCount = &value
	return obj
}

// The amount by which the transmitted frame sequence number is jumped.
// DeltaError returns a uint32
func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) DeltaError() uint32 {

	return *obj.obj.DeltaError

}

// The amount by which the transmitted frame sequence number is jumped.
// DeltaError returns a uint32
func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) HasDeltaError() bool {
	return obj.obj.DeltaError != nil
}

// The amount by which the transmitted frame sequence number is jumped.
// SetDeltaError sets the uint32 value in the UltraEthernetImpairmentLlrFrameSequenceJump object
func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) SetDeltaError(value uint32) UltraEthernetImpairmentLlrFrameSequenceJump {

	obj.obj.DeltaError = &value
	return obj
}

func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.SkipCount != nil {

		if *obj.obj.SkipCount > 524287 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= UltraEthernetImpairmentLlrFrameSequenceJump.SkipCount <= 524287 but Got %d", *obj.obj.SkipCount))
		}

	}

	if obj.obj.DeltaError != nil {

		if *obj.obj.DeltaError < 1 || *obj.obj.DeltaError > 524287 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= UltraEthernetImpairmentLlrFrameSequenceJump.DeltaError <= 524287 but Got %d", *obj.obj.DeltaError))
		}

	}

}

func (obj *ultraEthernetImpairmentLlrFrameSequenceJump) setDefault() {
	if obj.obj.SkipCount == nil {
		obj.SetSkipCount(0)
	}
	if obj.obj.DeltaError == nil {
		obj.SetDeltaError(1)
	}

}
