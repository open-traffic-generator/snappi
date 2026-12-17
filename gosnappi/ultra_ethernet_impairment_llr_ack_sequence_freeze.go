package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetImpairmentLlrAckSequenceFreeze *****
type ultraEthernetImpairmentLlrAckSequenceFreeze struct {
	validation
	obj          *otg.UltraEthernetImpairmentLlrAckSequenceFreeze
	marshaller   marshalUltraEthernetImpairmentLlrAckSequenceFreeze
	unMarshaller unMarshalUltraEthernetImpairmentLlrAckSequenceFreeze
}

func NewUltraEthernetImpairmentLlrAckSequenceFreeze() UltraEthernetImpairmentLlrAckSequenceFreeze {
	obj := ultraEthernetImpairmentLlrAckSequenceFreeze{obj: &otg.UltraEthernetImpairmentLlrAckSequenceFreeze{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetImpairmentLlrAckSequenceFreeze) msg() *otg.UltraEthernetImpairmentLlrAckSequenceFreeze {
	return obj.obj
}

func (obj *ultraEthernetImpairmentLlrAckSequenceFreeze) setMsg(msg *otg.UltraEthernetImpairmentLlrAckSequenceFreeze) UltraEthernetImpairmentLlrAckSequenceFreeze {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetImpairmentLlrAckSequenceFreeze struct {
	obj *ultraEthernetImpairmentLlrAckSequenceFreeze
}

type marshalUltraEthernetImpairmentLlrAckSequenceFreeze interface {
	// ToProto marshals UltraEthernetImpairmentLlrAckSequenceFreeze to protobuf object *otg.UltraEthernetImpairmentLlrAckSequenceFreeze
	ToProto() (*otg.UltraEthernetImpairmentLlrAckSequenceFreeze, error)
	// ToPbText marshals UltraEthernetImpairmentLlrAckSequenceFreeze to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetImpairmentLlrAckSequenceFreeze to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetImpairmentLlrAckSequenceFreeze to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetImpairmentLlrAckSequenceFreeze struct {
	obj *ultraEthernetImpairmentLlrAckSequenceFreeze
}

type unMarshalUltraEthernetImpairmentLlrAckSequenceFreeze interface {
	// FromProto unmarshals UltraEthernetImpairmentLlrAckSequenceFreeze from protobuf object *otg.UltraEthernetImpairmentLlrAckSequenceFreeze
	FromProto(msg *otg.UltraEthernetImpairmentLlrAckSequenceFreeze) (UltraEthernetImpairmentLlrAckSequenceFreeze, error)
	// FromPbText unmarshals UltraEthernetImpairmentLlrAckSequenceFreeze from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetImpairmentLlrAckSequenceFreeze from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetImpairmentLlrAckSequenceFreeze from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetImpairmentLlrAckSequenceFreeze) Marshal() marshalUltraEthernetImpairmentLlrAckSequenceFreeze {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetImpairmentLlrAckSequenceFreeze{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetImpairmentLlrAckSequenceFreeze) Unmarshal() unMarshalUltraEthernetImpairmentLlrAckSequenceFreeze {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetImpairmentLlrAckSequenceFreeze{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetImpairmentLlrAckSequenceFreeze) ToProto() (*otg.UltraEthernetImpairmentLlrAckSequenceFreeze, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetImpairmentLlrAckSequenceFreeze) FromProto(msg *otg.UltraEthernetImpairmentLlrAckSequenceFreeze) (UltraEthernetImpairmentLlrAckSequenceFreeze, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetImpairmentLlrAckSequenceFreeze) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrAckSequenceFreeze) FromPbText(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrAckSequenceFreeze) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrAckSequenceFreeze) FromYaml(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrAckSequenceFreeze) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrAckSequenceFreeze) FromJson(value string) error {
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

func (obj *ultraEthernetImpairmentLlrAckSequenceFreeze) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrAckSequenceFreeze) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrAckSequenceFreeze) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetImpairmentLlrAckSequenceFreeze) Clone() (UltraEthernetImpairmentLlrAckSequenceFreeze, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetImpairmentLlrAckSequenceFreeze()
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

// UltraEthernetImpairmentLlrAckSequenceFreeze is parameters for the LLR ACK Sequence Freeze impairment. After skipping
// skip_count transmitted LLR_ACK Control Ordered Sets, the sequence number
// carried in the LLR_ACKs stops incrementing.
type UltraEthernetImpairmentLlrAckSequenceFreeze interface {
	Validation
	// msg marshals UltraEthernetImpairmentLlrAckSequenceFreeze to protobuf object *otg.UltraEthernetImpairmentLlrAckSequenceFreeze
	// and doesn't set defaults
	msg() *otg.UltraEthernetImpairmentLlrAckSequenceFreeze
	// setMsg unmarshals UltraEthernetImpairmentLlrAckSequenceFreeze from protobuf object *otg.UltraEthernetImpairmentLlrAckSequenceFreeze
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetImpairmentLlrAckSequenceFreeze) UltraEthernetImpairmentLlrAckSequenceFreeze
	// provides marshal interface
	Marshal() marshalUltraEthernetImpairmentLlrAckSequenceFreeze
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetImpairmentLlrAckSequenceFreeze
	// validate validates UltraEthernetImpairmentLlrAckSequenceFreeze
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetImpairmentLlrAckSequenceFreeze, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// SkipCount returns uint32, set in UltraEthernetImpairmentLlrAckSequenceFreeze.
	SkipCount() uint32
	// SetSkipCount assigns uint32 provided by user to UltraEthernetImpairmentLlrAckSequenceFreeze
	SetSkipCount(value uint32) UltraEthernetImpairmentLlrAckSequenceFreeze
	// HasSkipCount checks if SkipCount has been set in UltraEthernetImpairmentLlrAckSequenceFreeze
	HasSkipCount() bool
}

// The number of transmitted LLR_ACK Control Ordered Sets to send normally
// before freezing the acknowledged sequence number.
// SkipCount returns a uint32
func (obj *ultraEthernetImpairmentLlrAckSequenceFreeze) SkipCount() uint32 {

	return *obj.obj.SkipCount

}

// The number of transmitted LLR_ACK Control Ordered Sets to send normally
// before freezing the acknowledged sequence number.
// SkipCount returns a uint32
func (obj *ultraEthernetImpairmentLlrAckSequenceFreeze) HasSkipCount() bool {
	return obj.obj.SkipCount != nil
}

// The number of transmitted LLR_ACK Control Ordered Sets to send normally
// before freezing the acknowledged sequence number.
// SetSkipCount sets the uint32 value in the UltraEthernetImpairmentLlrAckSequenceFreeze object
func (obj *ultraEthernetImpairmentLlrAckSequenceFreeze) SetSkipCount(value uint32) UltraEthernetImpairmentLlrAckSequenceFreeze {

	obj.obj.SkipCount = &value
	return obj
}

func (obj *ultraEthernetImpairmentLlrAckSequenceFreeze) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.SkipCount != nil {

		if *obj.obj.SkipCount > 524287 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= UltraEthernetImpairmentLlrAckSequenceFreeze.SkipCount <= 524287 but Got %d", *obj.obj.SkipCount))
		}

	}

}

func (obj *ultraEthernetImpairmentLlrAckSequenceFreeze) setDefault() {
	if obj.obj.SkipCount == nil {
		obj.SetSkipCount(0)
	}

}
