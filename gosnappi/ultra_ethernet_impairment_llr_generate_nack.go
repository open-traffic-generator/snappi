package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetImpairmentLlrGenerateNack *****
type ultraEthernetImpairmentLlrGenerateNack struct {
	validation
	obj          *otg.UltraEthernetImpairmentLlrGenerateNack
	marshaller   marshalUltraEthernetImpairmentLlrGenerateNack
	unMarshaller unMarshalUltraEthernetImpairmentLlrGenerateNack
}

func NewUltraEthernetImpairmentLlrGenerateNack() UltraEthernetImpairmentLlrGenerateNack {
	obj := ultraEthernetImpairmentLlrGenerateNack{obj: &otg.UltraEthernetImpairmentLlrGenerateNack{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetImpairmentLlrGenerateNack) msg() *otg.UltraEthernetImpairmentLlrGenerateNack {
	return obj.obj
}

func (obj *ultraEthernetImpairmentLlrGenerateNack) setMsg(msg *otg.UltraEthernetImpairmentLlrGenerateNack) UltraEthernetImpairmentLlrGenerateNack {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetImpairmentLlrGenerateNack struct {
	obj *ultraEthernetImpairmentLlrGenerateNack
}

type marshalUltraEthernetImpairmentLlrGenerateNack interface {
	// ToProto marshals UltraEthernetImpairmentLlrGenerateNack to protobuf object *otg.UltraEthernetImpairmentLlrGenerateNack
	ToProto() (*otg.UltraEthernetImpairmentLlrGenerateNack, error)
	// ToPbText marshals UltraEthernetImpairmentLlrGenerateNack to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetImpairmentLlrGenerateNack to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetImpairmentLlrGenerateNack to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetImpairmentLlrGenerateNack struct {
	obj *ultraEthernetImpairmentLlrGenerateNack
}

type unMarshalUltraEthernetImpairmentLlrGenerateNack interface {
	// FromProto unmarshals UltraEthernetImpairmentLlrGenerateNack from protobuf object *otg.UltraEthernetImpairmentLlrGenerateNack
	FromProto(msg *otg.UltraEthernetImpairmentLlrGenerateNack) (UltraEthernetImpairmentLlrGenerateNack, error)
	// FromPbText unmarshals UltraEthernetImpairmentLlrGenerateNack from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetImpairmentLlrGenerateNack from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetImpairmentLlrGenerateNack from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetImpairmentLlrGenerateNack) Marshal() marshalUltraEthernetImpairmentLlrGenerateNack {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetImpairmentLlrGenerateNack{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetImpairmentLlrGenerateNack) Unmarshal() unMarshalUltraEthernetImpairmentLlrGenerateNack {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetImpairmentLlrGenerateNack{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetImpairmentLlrGenerateNack) ToProto() (*otg.UltraEthernetImpairmentLlrGenerateNack, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetImpairmentLlrGenerateNack) FromProto(msg *otg.UltraEthernetImpairmentLlrGenerateNack) (UltraEthernetImpairmentLlrGenerateNack, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetImpairmentLlrGenerateNack) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrGenerateNack) FromPbText(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrGenerateNack) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrGenerateNack) FromYaml(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrGenerateNack) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrGenerateNack) FromJson(value string) error {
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

func (obj *ultraEthernetImpairmentLlrGenerateNack) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrGenerateNack) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrGenerateNack) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetImpairmentLlrGenerateNack) Clone() (UltraEthernetImpairmentLlrGenerateNack, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetImpairmentLlrGenerateNack()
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

// UltraEthernetImpairmentLlrGenerateNack is parameters for the LLR Generate NACK (Rx Frame Drop) impairment. After
// skipping skip_count received LLR-eligible frames, simulated_frame_loss_count
// frames are dropped so that the receiver generates an LLR_NACK.
type UltraEthernetImpairmentLlrGenerateNack interface {
	Validation
	// msg marshals UltraEthernetImpairmentLlrGenerateNack to protobuf object *otg.UltraEthernetImpairmentLlrGenerateNack
	// and doesn't set defaults
	msg() *otg.UltraEthernetImpairmentLlrGenerateNack
	// setMsg unmarshals UltraEthernetImpairmentLlrGenerateNack from protobuf object *otg.UltraEthernetImpairmentLlrGenerateNack
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetImpairmentLlrGenerateNack) UltraEthernetImpairmentLlrGenerateNack
	// provides marshal interface
	Marshal() marshalUltraEthernetImpairmentLlrGenerateNack
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetImpairmentLlrGenerateNack
	// validate validates UltraEthernetImpairmentLlrGenerateNack
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetImpairmentLlrGenerateNack, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// SkipCount returns uint32, set in UltraEthernetImpairmentLlrGenerateNack.
	SkipCount() uint32
	// SetSkipCount assigns uint32 provided by user to UltraEthernetImpairmentLlrGenerateNack
	SetSkipCount(value uint32) UltraEthernetImpairmentLlrGenerateNack
	// HasSkipCount checks if SkipCount has been set in UltraEthernetImpairmentLlrGenerateNack
	HasSkipCount() bool
	// SimulatedFrameLossCount returns uint32, set in UltraEthernetImpairmentLlrGenerateNack.
	SimulatedFrameLossCount() uint32
	// SetSimulatedFrameLossCount assigns uint32 provided by user to UltraEthernetImpairmentLlrGenerateNack
	SetSimulatedFrameLossCount(value uint32) UltraEthernetImpairmentLlrGenerateNack
	// HasSimulatedFrameLossCount checks if SimulatedFrameLossCount has been set in UltraEthernetImpairmentLlrGenerateNack
	HasSimulatedFrameLossCount() bool
}

// The number of received LLR-eligible frames to accept normally before
// simulating frame loss.
// SkipCount returns a uint32
func (obj *ultraEthernetImpairmentLlrGenerateNack) SkipCount() uint32 {

	return *obj.obj.SkipCount

}

// The number of received LLR-eligible frames to accept normally before
// simulating frame loss.
// SkipCount returns a uint32
func (obj *ultraEthernetImpairmentLlrGenerateNack) HasSkipCount() bool {
	return obj.obj.SkipCount != nil
}

// The number of received LLR-eligible frames to accept normally before
// simulating frame loss.
// SetSkipCount sets the uint32 value in the UltraEthernetImpairmentLlrGenerateNack object
func (obj *ultraEthernetImpairmentLlrGenerateNack) SetSkipCount(value uint32) UltraEthernetImpairmentLlrGenerateNack {

	obj.obj.SkipCount = &value
	return obj
}

// The number of consecutive received frames to drop to simulate loss.
// SimulatedFrameLossCount returns a uint32
func (obj *ultraEthernetImpairmentLlrGenerateNack) SimulatedFrameLossCount() uint32 {

	return *obj.obj.SimulatedFrameLossCount

}

// The number of consecutive received frames to drop to simulate loss.
// SimulatedFrameLossCount returns a uint32
func (obj *ultraEthernetImpairmentLlrGenerateNack) HasSimulatedFrameLossCount() bool {
	return obj.obj.SimulatedFrameLossCount != nil
}

// The number of consecutive received frames to drop to simulate loss.
// SetSimulatedFrameLossCount sets the uint32 value in the UltraEthernetImpairmentLlrGenerateNack object
func (obj *ultraEthernetImpairmentLlrGenerateNack) SetSimulatedFrameLossCount(value uint32) UltraEthernetImpairmentLlrGenerateNack {

	obj.obj.SimulatedFrameLossCount = &value
	return obj
}

func (obj *ultraEthernetImpairmentLlrGenerateNack) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.SkipCount != nil {

		if *obj.obj.SkipCount > 524287 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= UltraEthernetImpairmentLlrGenerateNack.SkipCount <= 524287 but Got %d", *obj.obj.SkipCount))
		}

	}

	if obj.obj.SimulatedFrameLossCount != nil {

		if *obj.obj.SimulatedFrameLossCount > 524287 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= UltraEthernetImpairmentLlrGenerateNack.SimulatedFrameLossCount <= 524287 but Got %d", *obj.obj.SimulatedFrameLossCount))
		}

	}

}

func (obj *ultraEthernetImpairmentLlrGenerateNack) setDefault() {
	if obj.obj.SkipCount == nil {
		obj.SetSkipCount(0)
	}
	if obj.obj.SimulatedFrameLossCount == nil {
		obj.SetSimulatedFrameLossCount(1)
	}

}
