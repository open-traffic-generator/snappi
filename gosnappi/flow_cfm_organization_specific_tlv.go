package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** FlowCfmOrganizationSpecificTlv *****
type flowCfmOrganizationSpecificTlv struct {
	validation
	obj          *otg.FlowCfmOrganizationSpecificTlv
	marshaller   marshalFlowCfmOrganizationSpecificTlv
	unMarshaller unMarshalFlowCfmOrganizationSpecificTlv
}

func NewFlowCfmOrganizationSpecificTlv() FlowCfmOrganizationSpecificTlv {
	obj := flowCfmOrganizationSpecificTlv{obj: &otg.FlowCfmOrganizationSpecificTlv{}}
	obj.setDefault()
	return &obj
}

func (obj *flowCfmOrganizationSpecificTlv) msg() *otg.FlowCfmOrganizationSpecificTlv {
	return obj.obj
}

func (obj *flowCfmOrganizationSpecificTlv) setMsg(msg *otg.FlowCfmOrganizationSpecificTlv) FlowCfmOrganizationSpecificTlv {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalflowCfmOrganizationSpecificTlv struct {
	obj *flowCfmOrganizationSpecificTlv
}

type marshalFlowCfmOrganizationSpecificTlv interface {
	// ToProto marshals FlowCfmOrganizationSpecificTlv to protobuf object *otg.FlowCfmOrganizationSpecificTlv
	ToProto() (*otg.FlowCfmOrganizationSpecificTlv, error)
	// ToPbText marshals FlowCfmOrganizationSpecificTlv to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals FlowCfmOrganizationSpecificTlv to YAML text
	ToYaml() (string, error)
	// ToJson marshals FlowCfmOrganizationSpecificTlv to JSON text
	ToJson() (string, error)
}

type unMarshalflowCfmOrganizationSpecificTlv struct {
	obj *flowCfmOrganizationSpecificTlv
}

type unMarshalFlowCfmOrganizationSpecificTlv interface {
	// FromProto unmarshals FlowCfmOrganizationSpecificTlv from protobuf object *otg.FlowCfmOrganizationSpecificTlv
	FromProto(msg *otg.FlowCfmOrganizationSpecificTlv) (FlowCfmOrganizationSpecificTlv, error)
	// FromPbText unmarshals FlowCfmOrganizationSpecificTlv from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals FlowCfmOrganizationSpecificTlv from YAML text
	FromYaml(value string) error
	// FromJson unmarshals FlowCfmOrganizationSpecificTlv from JSON text
	FromJson(value string) error
}

func (obj *flowCfmOrganizationSpecificTlv) Marshal() marshalFlowCfmOrganizationSpecificTlv {
	if obj.marshaller == nil {
		obj.marshaller = &marshalflowCfmOrganizationSpecificTlv{obj: obj}
	}
	return obj.marshaller
}

func (obj *flowCfmOrganizationSpecificTlv) Unmarshal() unMarshalFlowCfmOrganizationSpecificTlv {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalflowCfmOrganizationSpecificTlv{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalflowCfmOrganizationSpecificTlv) ToProto() (*otg.FlowCfmOrganizationSpecificTlv, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalflowCfmOrganizationSpecificTlv) FromProto(msg *otg.FlowCfmOrganizationSpecificTlv) (FlowCfmOrganizationSpecificTlv, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalflowCfmOrganizationSpecificTlv) ToPbText() (string, error) {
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

func (m *unMarshalflowCfmOrganizationSpecificTlv) FromPbText(value string) error {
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

func (m *marshalflowCfmOrganizationSpecificTlv) ToYaml() (string, error) {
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

func (m *unMarshalflowCfmOrganizationSpecificTlv) FromYaml(value string) error {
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

func (m *marshalflowCfmOrganizationSpecificTlv) ToJson() (string, error) {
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

func (m *unMarshalflowCfmOrganizationSpecificTlv) FromJson(value string) error {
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

func (obj *flowCfmOrganizationSpecificTlv) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *flowCfmOrganizationSpecificTlv) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *flowCfmOrganizationSpecificTlv) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *flowCfmOrganizationSpecificTlv) Clone() (FlowCfmOrganizationSpecificTlv, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewFlowCfmOrganizationSpecificTlv()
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

// FlowCfmOrganizationSpecificTlv is organization-Specific TLV (Type 31, IEEE 802.1Q-2018 Table 21-17): OUI (3 octets), Sub-Type (1 octet) and an optional value. When the parent TLV length is auto, it is 4 plus the number of value octets.
type FlowCfmOrganizationSpecificTlv interface {
	Validation
	// msg marshals FlowCfmOrganizationSpecificTlv to protobuf object *otg.FlowCfmOrganizationSpecificTlv
	// and doesn't set defaults
	msg() *otg.FlowCfmOrganizationSpecificTlv
	// setMsg unmarshals FlowCfmOrganizationSpecificTlv from protobuf object *otg.FlowCfmOrganizationSpecificTlv
	// and doesn't set defaults
	setMsg(*otg.FlowCfmOrganizationSpecificTlv) FlowCfmOrganizationSpecificTlv
	// provides marshal interface
	Marshal() marshalFlowCfmOrganizationSpecificTlv
	// provides unmarshal interface
	Unmarshal() unMarshalFlowCfmOrganizationSpecificTlv
	// validate validates FlowCfmOrganizationSpecificTlv
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (FlowCfmOrganizationSpecificTlv, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Oui returns string, set in FlowCfmOrganizationSpecificTlv.
	Oui() string
	// SetOui assigns string provided by user to FlowCfmOrganizationSpecificTlv
	SetOui(value string) FlowCfmOrganizationSpecificTlv
	// HasOui checks if Oui has been set in FlowCfmOrganizationSpecificTlv
	HasOui() bool
	// SubType returns uint32, set in FlowCfmOrganizationSpecificTlv.
	SubType() uint32
	// SetSubType assigns uint32 provided by user to FlowCfmOrganizationSpecificTlv
	SetSubType(value uint32) FlowCfmOrganizationSpecificTlv
	// HasSubType checks if SubType has been set in FlowCfmOrganizationSpecificTlv
	HasSubType() bool
	// Value returns string, set in FlowCfmOrganizationSpecificTlv.
	Value() string
	// SetValue assigns string provided by user to FlowCfmOrganizationSpecificTlv
	SetValue(value string) FlowCfmOrganizationSpecificTlv
	// HasValue checks if Value has been set in FlowCfmOrganizationSpecificTlv
	HasValue() bool
}

// Organizationally Unique Identifier, 3 octets as 6 hex characters, first octet first ("001AC5" is the same three octets as the integer 0x001AC5 used by the EXM / EXR oui).
// Oui returns a string
func (obj *flowCfmOrganizationSpecificTlv) Oui() string {

	return *obj.obj.Oui

}

// Organizationally Unique Identifier, 3 octets as 6 hex characters, first octet first ("001AC5" is the same three octets as the integer 0x001AC5 used by the EXM / EXR oui).
// Oui returns a string
func (obj *flowCfmOrganizationSpecificTlv) HasOui() bool {
	return obj.obj.Oui != nil
}

// Organizationally Unique Identifier, 3 octets as 6 hex characters, first octet first ("001AC5" is the same three octets as the integer 0x001AC5 used by the EXM / EXR oui).
// SetOui sets the string value in the FlowCfmOrganizationSpecificTlv object
func (obj *flowCfmOrganizationSpecificTlv) SetOui(value string) FlowCfmOrganizationSpecificTlv {

	obj.obj.Oui = &value
	return obj
}

// Sub-Type defined by the organization identified by the OUI.
// SubType returns a uint32
func (obj *flowCfmOrganizationSpecificTlv) SubType() uint32 {

	return *obj.obj.SubType

}

// Sub-Type defined by the organization identified by the OUI.
// SubType returns a uint32
func (obj *flowCfmOrganizationSpecificTlv) HasSubType() bool {
	return obj.obj.SubType != nil
}

// Sub-Type defined by the organization identified by the OUI.
// SetSubType sets the uint32 value in the FlowCfmOrganizationSpecificTlv object
func (obj *flowCfmOrganizationSpecificTlv) SetSubType(value uint32) FlowCfmOrganizationSpecificTlv {

	obj.obj.SubType = &value
	return obj
}

// Optional value defined by the organization. Hex string, two characters per octet, no spaces or colons.
// Value returns a string
func (obj *flowCfmOrganizationSpecificTlv) Value() string {

	return *obj.obj.Value

}

// Optional value defined by the organization. Hex string, two characters per octet, no spaces or colons.
// Value returns a string
func (obj *flowCfmOrganizationSpecificTlv) HasValue() bool {
	return obj.obj.Value != nil
}

// Optional value defined by the organization. Hex string, two characters per octet, no spaces or colons.
// SetValue sets the string value in the FlowCfmOrganizationSpecificTlv object
func (obj *flowCfmOrganizationSpecificTlv) SetValue(value string) FlowCfmOrganizationSpecificTlv {

	obj.obj.Value = &value
	return obj
}

func (obj *flowCfmOrganizationSpecificTlv) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Oui != nil {

		if len(*obj.obj.Oui) < 6 || len(*obj.obj.Oui) > 6 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf(
					"6 <= length of FlowCfmOrganizationSpecificTlv.Oui <= 6 but Got %d",
					len(*obj.obj.Oui)))
		}

	}

	if obj.obj.SubType != nil {

		if *obj.obj.SubType > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= FlowCfmOrganizationSpecificTlv.SubType <= 255 but Got %d", *obj.obj.SubType))
		}

	}

	if obj.obj.Value != nil {

		err := obj.validateHex(obj.Value())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on FlowCfmOrganizationSpecificTlv.Value"))
		}

	}

}

func (obj *flowCfmOrganizationSpecificTlv) setDefault() {
	if obj.obj.Oui == nil {
		obj.SetOui("000000")
	}
	if obj.obj.SubType == nil {
		obj.SetSubType(0)
	}

}
