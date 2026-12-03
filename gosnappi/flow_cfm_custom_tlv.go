package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** FlowCfmCustomTlv *****
type flowCfmCustomTlv struct {
	validation
	obj          *otg.FlowCfmCustomTlv
	marshaller   marshalFlowCfmCustomTlv
	unMarshaller unMarshalFlowCfmCustomTlv
}

func NewFlowCfmCustomTlv() FlowCfmCustomTlv {
	obj := flowCfmCustomTlv{obj: &otg.FlowCfmCustomTlv{}}
	obj.setDefault()
	return &obj
}

func (obj *flowCfmCustomTlv) msg() *otg.FlowCfmCustomTlv {
	return obj.obj
}

func (obj *flowCfmCustomTlv) setMsg(msg *otg.FlowCfmCustomTlv) FlowCfmCustomTlv {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalflowCfmCustomTlv struct {
	obj *flowCfmCustomTlv
}

type marshalFlowCfmCustomTlv interface {
	// ToProto marshals FlowCfmCustomTlv to protobuf object *otg.FlowCfmCustomTlv
	ToProto() (*otg.FlowCfmCustomTlv, error)
	// ToPbText marshals FlowCfmCustomTlv to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals FlowCfmCustomTlv to YAML text
	ToYaml() (string, error)
	// ToJson marshals FlowCfmCustomTlv to JSON text
	ToJson() (string, error)
}

type unMarshalflowCfmCustomTlv struct {
	obj *flowCfmCustomTlv
}

type unMarshalFlowCfmCustomTlv interface {
	// FromProto unmarshals FlowCfmCustomTlv from protobuf object *otg.FlowCfmCustomTlv
	FromProto(msg *otg.FlowCfmCustomTlv) (FlowCfmCustomTlv, error)
	// FromPbText unmarshals FlowCfmCustomTlv from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals FlowCfmCustomTlv from YAML text
	FromYaml(value string) error
	// FromJson unmarshals FlowCfmCustomTlv from JSON text
	FromJson(value string) error
}

func (obj *flowCfmCustomTlv) Marshal() marshalFlowCfmCustomTlv {
	if obj.marshaller == nil {
		obj.marshaller = &marshalflowCfmCustomTlv{obj: obj}
	}
	return obj.marshaller
}

func (obj *flowCfmCustomTlv) Unmarshal() unMarshalFlowCfmCustomTlv {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalflowCfmCustomTlv{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalflowCfmCustomTlv) ToProto() (*otg.FlowCfmCustomTlv, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalflowCfmCustomTlv) FromProto(msg *otg.FlowCfmCustomTlv) (FlowCfmCustomTlv, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalflowCfmCustomTlv) ToPbText() (string, error) {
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

func (m *unMarshalflowCfmCustomTlv) FromPbText(value string) error {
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

func (m *marshalflowCfmCustomTlv) ToYaml() (string, error) {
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

func (m *unMarshalflowCfmCustomTlv) FromYaml(value string) error {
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

func (m *marshalflowCfmCustomTlv) ToJson() (string, error) {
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

func (m *unMarshalflowCfmCustomTlv) FromJson(value string) error {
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

func (obj *flowCfmCustomTlv) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *flowCfmCustomTlv) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *flowCfmCustomTlv) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *flowCfmCustomTlv) Clone() (FlowCfmCustomTlv, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewFlowCfmCustomTlv()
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

// FlowCfmCustomTlv is tLV with a configured Type and a hex value, for TLV types the model has no object for (IEEE 802.1 reserved 9-30 and 64-255, ITU-T defined 32-63). Type 0 is the End TLV and is added by append_end_tlv, so it is not valid here; types 1-8 and 31 have their own choices or are not modeled.
type FlowCfmCustomTlv interface {
	Validation
	// msg marshals FlowCfmCustomTlv to protobuf object *otg.FlowCfmCustomTlv
	// and doesn't set defaults
	msg() *otg.FlowCfmCustomTlv
	// setMsg unmarshals FlowCfmCustomTlv from protobuf object *otg.FlowCfmCustomTlv
	// and doesn't set defaults
	setMsg(*otg.FlowCfmCustomTlv) FlowCfmCustomTlv
	// provides marshal interface
	Marshal() marshalFlowCfmCustomTlv
	// provides unmarshal interface
	Unmarshal() unMarshalFlowCfmCustomTlv
	// validate validates FlowCfmCustomTlv
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (FlowCfmCustomTlv, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Type returns uint32, set in FlowCfmCustomTlv.
	Type() uint32
	// SetType assigns uint32 provided by user to FlowCfmCustomTlv
	SetType(value uint32) FlowCfmCustomTlv
	// HasType checks if Type has been set in FlowCfmCustomTlv
	HasType() bool
	// Value returns string, set in FlowCfmCustomTlv.
	Value() string
	// SetValue assigns string provided by user to FlowCfmCustomTlv
	SetValue(value string) FlowCfmCustomTlv
	// HasValue checks if Value has been set in FlowCfmCustomTlv
	HasValue() bool
}

// TLV Type byte.
// Type returns a uint32
func (obj *flowCfmCustomTlv) Type() uint32 {

	return *obj.obj.Type

}

// TLV Type byte.
// Type returns a uint32
func (obj *flowCfmCustomTlv) HasType() bool {
	return obj.obj.Type != nil
}

// TLV Type byte.
// SetType sets the uint32 value in the FlowCfmCustomTlv object
func (obj *flowCfmCustomTlv) SetType(value uint32) FlowCfmCustomTlv {

	obj.obj.Type = &value
	return obj
}

// TLV value. Hex string, two characters per octet, no spaces or colons. The parent TLV length is auto-derived from its octet count.
// Value returns a string
func (obj *flowCfmCustomTlv) Value() string {

	return *obj.obj.Value

}

// TLV value. Hex string, two characters per octet, no spaces or colons. The parent TLV length is auto-derived from its octet count.
// Value returns a string
func (obj *flowCfmCustomTlv) HasValue() bool {
	return obj.obj.Value != nil
}

// TLV value. Hex string, two characters per octet, no spaces or colons. The parent TLV length is auto-derived from its octet count.
// SetValue sets the string value in the FlowCfmCustomTlv object
func (obj *flowCfmCustomTlv) SetValue(value string) FlowCfmCustomTlv {

	obj.obj.Value = &value
	return obj
}

func (obj *flowCfmCustomTlv) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Type != nil {

		if *obj.obj.Type > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= FlowCfmCustomTlv.Type <= 255 but Got %d", *obj.obj.Type))
		}

	}

	if obj.obj.Value != nil {

		err := obj.validateHex(obj.Value())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on FlowCfmCustomTlv.Value"))
		}

	}

}

func (obj *flowCfmCustomTlv) setDefault() {
	if obj.obj.Type == nil {
		obj.SetType(64)
	}
	if obj.obj.Value == nil {
		obj.SetValue("00")
	}

}
