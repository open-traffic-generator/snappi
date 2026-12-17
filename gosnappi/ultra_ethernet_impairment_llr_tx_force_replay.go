package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetImpairmentLlrTxForceReplay *****
type ultraEthernetImpairmentLlrTxForceReplay struct {
	validation
	obj          *otg.UltraEthernetImpairmentLlrTxForceReplay
	marshaller   marshalUltraEthernetImpairmentLlrTxForceReplay
	unMarshaller unMarshalUltraEthernetImpairmentLlrTxForceReplay
}

func NewUltraEthernetImpairmentLlrTxForceReplay() UltraEthernetImpairmentLlrTxForceReplay {
	obj := ultraEthernetImpairmentLlrTxForceReplay{obj: &otg.UltraEthernetImpairmentLlrTxForceReplay{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetImpairmentLlrTxForceReplay) msg() *otg.UltraEthernetImpairmentLlrTxForceReplay {
	return obj.obj
}

func (obj *ultraEthernetImpairmentLlrTxForceReplay) setMsg(msg *otg.UltraEthernetImpairmentLlrTxForceReplay) UltraEthernetImpairmentLlrTxForceReplay {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetImpairmentLlrTxForceReplay struct {
	obj *ultraEthernetImpairmentLlrTxForceReplay
}

type marshalUltraEthernetImpairmentLlrTxForceReplay interface {
	// ToProto marshals UltraEthernetImpairmentLlrTxForceReplay to protobuf object *otg.UltraEthernetImpairmentLlrTxForceReplay
	ToProto() (*otg.UltraEthernetImpairmentLlrTxForceReplay, error)
	// ToPbText marshals UltraEthernetImpairmentLlrTxForceReplay to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetImpairmentLlrTxForceReplay to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetImpairmentLlrTxForceReplay to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetImpairmentLlrTxForceReplay struct {
	obj *ultraEthernetImpairmentLlrTxForceReplay
}

type unMarshalUltraEthernetImpairmentLlrTxForceReplay interface {
	// FromProto unmarshals UltraEthernetImpairmentLlrTxForceReplay from protobuf object *otg.UltraEthernetImpairmentLlrTxForceReplay
	FromProto(msg *otg.UltraEthernetImpairmentLlrTxForceReplay) (UltraEthernetImpairmentLlrTxForceReplay, error)
	// FromPbText unmarshals UltraEthernetImpairmentLlrTxForceReplay from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetImpairmentLlrTxForceReplay from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetImpairmentLlrTxForceReplay from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetImpairmentLlrTxForceReplay) Marshal() marshalUltraEthernetImpairmentLlrTxForceReplay {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetImpairmentLlrTxForceReplay{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetImpairmentLlrTxForceReplay) Unmarshal() unMarshalUltraEthernetImpairmentLlrTxForceReplay {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetImpairmentLlrTxForceReplay{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetImpairmentLlrTxForceReplay) ToProto() (*otg.UltraEthernetImpairmentLlrTxForceReplay, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetImpairmentLlrTxForceReplay) FromProto(msg *otg.UltraEthernetImpairmentLlrTxForceReplay) (UltraEthernetImpairmentLlrTxForceReplay, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetImpairmentLlrTxForceReplay) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrTxForceReplay) FromPbText(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrTxForceReplay) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrTxForceReplay) FromYaml(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrTxForceReplay) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrTxForceReplay) FromJson(value string) error {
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

func (obj *ultraEthernetImpairmentLlrTxForceReplay) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrTxForceReplay) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrTxForceReplay) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetImpairmentLlrTxForceReplay) Clone() (UltraEthernetImpairmentLlrTxForceReplay, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetImpairmentLlrTxForceReplay()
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

// UltraEthernetImpairmentLlrTxForceReplay is parameters for the LLR Tx Force Replay impairment. After skipping skip_count
// transmitted LLR-eligible frames, the transmit LLR is forced to replay frames
// held in the replay buffer.
type UltraEthernetImpairmentLlrTxForceReplay interface {
	Validation
	// msg marshals UltraEthernetImpairmentLlrTxForceReplay to protobuf object *otg.UltraEthernetImpairmentLlrTxForceReplay
	// and doesn't set defaults
	msg() *otg.UltraEthernetImpairmentLlrTxForceReplay
	// setMsg unmarshals UltraEthernetImpairmentLlrTxForceReplay from protobuf object *otg.UltraEthernetImpairmentLlrTxForceReplay
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetImpairmentLlrTxForceReplay) UltraEthernetImpairmentLlrTxForceReplay
	// provides marshal interface
	Marshal() marshalUltraEthernetImpairmentLlrTxForceReplay
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetImpairmentLlrTxForceReplay
	// validate validates UltraEthernetImpairmentLlrTxForceReplay
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetImpairmentLlrTxForceReplay, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// SkipCount returns uint32, set in UltraEthernetImpairmentLlrTxForceReplay.
	SkipCount() uint32
	// SetSkipCount assigns uint32 provided by user to UltraEthernetImpairmentLlrTxForceReplay
	SetSkipCount(value uint32) UltraEthernetImpairmentLlrTxForceReplay
	// HasSkipCount checks if SkipCount has been set in UltraEthernetImpairmentLlrTxForceReplay
	HasSkipCount() bool
}

// The number of transmitted LLR-eligible frames to send normally before
// forcing a replay.
// SkipCount returns a uint32
func (obj *ultraEthernetImpairmentLlrTxForceReplay) SkipCount() uint32 {

	return *obj.obj.SkipCount

}

// The number of transmitted LLR-eligible frames to send normally before
// forcing a replay.
// SkipCount returns a uint32
func (obj *ultraEthernetImpairmentLlrTxForceReplay) HasSkipCount() bool {
	return obj.obj.SkipCount != nil
}

// The number of transmitted LLR-eligible frames to send normally before
// forcing a replay.
// SetSkipCount sets the uint32 value in the UltraEthernetImpairmentLlrTxForceReplay object
func (obj *ultraEthernetImpairmentLlrTxForceReplay) SetSkipCount(value uint32) UltraEthernetImpairmentLlrTxForceReplay {

	obj.obj.SkipCount = &value
	return obj
}

func (obj *ultraEthernetImpairmentLlrTxForceReplay) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.SkipCount != nil {

		if *obj.obj.SkipCount > 524287 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= UltraEthernetImpairmentLlrTxForceReplay.SkipCount <= 524287 but Got %d", *obj.obj.SkipCount))
		}

	}

}

func (obj *ultraEthernetImpairmentLlrTxForceReplay) setDefault() {
	if obj.obj.SkipCount == nil {
		obj.SetSkipCount(0)
	}

}
