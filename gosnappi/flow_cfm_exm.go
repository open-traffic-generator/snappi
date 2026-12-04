package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** FlowCfmExm *****
type flowCfmExm struct {
	validation
	obj             *otg.FlowCfmExm
	marshaller      marshalFlowCfmExm
	unMarshaller    unMarshalFlowCfmExm
	ouiHolder       PatternFlowCfmExmOui
	subOpcodeHolder PatternFlowCfmExmSubOpcode
	dataHolder      FlowCfmExperimentalData
}

func NewFlowCfmExm() FlowCfmExm {
	obj := flowCfmExm{obj: &otg.FlowCfmExm{}}
	obj.setDefault()
	return &obj
}

func (obj *flowCfmExm) msg() *otg.FlowCfmExm {
	return obj.obj
}

func (obj *flowCfmExm) setMsg(msg *otg.FlowCfmExm) FlowCfmExm {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalflowCfmExm struct {
	obj *flowCfmExm
}

type marshalFlowCfmExm interface {
	// ToProto marshals FlowCfmExm to protobuf object *otg.FlowCfmExm
	ToProto() (*otg.FlowCfmExm, error)
	// ToPbText marshals FlowCfmExm to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals FlowCfmExm to YAML text
	ToYaml() (string, error)
	// ToJson marshals FlowCfmExm to JSON text
	ToJson() (string, error)
}

type unMarshalflowCfmExm struct {
	obj *flowCfmExm
}

type unMarshalFlowCfmExm interface {
	// FromProto unmarshals FlowCfmExm from protobuf object *otg.FlowCfmExm
	FromProto(msg *otg.FlowCfmExm) (FlowCfmExm, error)
	// FromPbText unmarshals FlowCfmExm from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals FlowCfmExm from YAML text
	FromYaml(value string) error
	// FromJson unmarshals FlowCfmExm from JSON text
	FromJson(value string) error
}

func (obj *flowCfmExm) Marshal() marshalFlowCfmExm {
	if obj.marshaller == nil {
		obj.marshaller = &marshalflowCfmExm{obj: obj}
	}
	return obj.marshaller
}

func (obj *flowCfmExm) Unmarshal() unMarshalFlowCfmExm {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalflowCfmExm{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalflowCfmExm) ToProto() (*otg.FlowCfmExm, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalflowCfmExm) FromProto(msg *otg.FlowCfmExm) (FlowCfmExm, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalflowCfmExm) ToPbText() (string, error) {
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

func (m *unMarshalflowCfmExm) FromPbText(value string) error {
	retObj := proto.Unmarshal([]byte(value), m.obj.msg())
	if retObj != nil {
		return retObj
	}
	m.obj.setNil()
	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return retObj
}

func (m *marshalflowCfmExm) ToYaml() (string, error) {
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

func (m *unMarshalflowCfmExm) FromYaml(value string) error {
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
	m.obj.setNil()
	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return nil
}

func (m *marshalflowCfmExm) ToJson() (string, error) {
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

func (m *unMarshalflowCfmExm) FromJson(value string) error {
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
	m.obj.setNil()
	err := m.obj.validateToAndFrom()
	if err != nil {
		return err
	}
	return nil
}

func (obj *flowCfmExm) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *flowCfmExm) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *flowCfmExm) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *flowCfmExm) Clone() (FlowCfmExm, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewFlowCfmExm()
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

func (obj *flowCfmExm) setNil() {
	obj.ouiHolder = nil
	obj.subOpcodeHolder = nil
	obj.dataHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// FlowCfmExm is experimental OAM Message (EXM, OpCode 49) is the request half of the experimental OAM pair; the answer is the Experimental OAM Reply (EXR, OpCode 48). It carries OAM operations outside the scope of the standard and is intended for experimental purposes only (ITU-T G.8013/Y.1731 clause 7.10, PDU format clause 9.17). The implementation sets OpCode 49, TLV Offset 4 and a zero flags byte in the CFM common header; the Recommendation leaves flags and TLV Offset to the organization using the PDU.
// The EXM PDU body is a 3-octet Organizationally Unique Identifier (OUI) followed by a 1-octet Sub-OpCode. The organization identified by the OUI defines the Sub-OpCode namespace and the meaning of any TLVs that follow. All fields are sent as configured.
type FlowCfmExm interface {
	Validation
	// msg marshals FlowCfmExm to protobuf object *otg.FlowCfmExm
	// and doesn't set defaults
	msg() *otg.FlowCfmExm
	// setMsg unmarshals FlowCfmExm from protobuf object *otg.FlowCfmExm
	// and doesn't set defaults
	setMsg(*otg.FlowCfmExm) FlowCfmExm
	// provides marshal interface
	Marshal() marshalFlowCfmExm
	// provides unmarshal interface
	Unmarshal() unMarshalFlowCfmExm
	// validate validates FlowCfmExm
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (FlowCfmExm, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Oui returns PatternFlowCfmExmOui, set in FlowCfmExm.
	// PatternFlowCfmExmOui is organizationally Unique Identifier: a 3-octet value assigned by the IEEE Registration Authority that identifies the organization defining the Sub-OpCode namespace. Transmitted in network byte order with the first assigned octet in the most significant byte.
	Oui() PatternFlowCfmExmOui
	// SetOui assigns PatternFlowCfmExmOui provided by user to FlowCfmExm.
	// PatternFlowCfmExmOui is organizationally Unique Identifier: a 3-octet value assigned by the IEEE Registration Authority that identifies the organization defining the Sub-OpCode namespace. Transmitted in network byte order with the first assigned octet in the most significant byte.
	SetOui(value PatternFlowCfmExmOui) FlowCfmExm
	// HasOui checks if Oui has been set in FlowCfmExm
	HasOui() bool
	// SubOpcode returns PatternFlowCfmExmSubOpcode, set in FlowCfmExm.
	// PatternFlowCfmExmSubOpcode is vendor-defined selector that identifies the specific experimental OAM operation. Values are defined by the organization identified by the OUI.
	SubOpcode() PatternFlowCfmExmSubOpcode
	// SetSubOpcode assigns PatternFlowCfmExmSubOpcode provided by user to FlowCfmExm.
	// PatternFlowCfmExmSubOpcode is vendor-defined selector that identifies the specific experimental OAM operation. Values are defined by the organization identified by the OUI.
	SetSubOpcode(value PatternFlowCfmExmSubOpcode) FlowCfmExm
	// HasSubOpcode checks if SubOpcode has been set in FlowCfmExm
	HasSubOpcode() bool
	// Data returns FlowCfmExperimentalData, set in FlowCfmExm.
	// FlowCfmExperimentalData is content of the experimental PDU body after the Sub-OpCode: the EXM / EXR Data of ITU-T G.8013/Y.1731 clauses 9.17.1 and 9.18.1, whose format and length are defined by the organization identified by the OUI and need not be TLV-encoded. Choose raw_data for octets that are not TLV-encoded, or tlvs for one or more TLVs. The implementation derives the TLV Offset in the CFM common header from the choice: 4 plus the number of raw_data octets, or 4 when TLVs start directly after the Sub-OpCode.
	Data() FlowCfmExperimentalData
	// SetData assigns FlowCfmExperimentalData provided by user to FlowCfmExm.
	// FlowCfmExperimentalData is content of the experimental PDU body after the Sub-OpCode: the EXM / EXR Data of ITU-T G.8013/Y.1731 clauses 9.17.1 and 9.18.1, whose format and length are defined by the organization identified by the OUI and need not be TLV-encoded. Choose raw_data for octets that are not TLV-encoded, or tlvs for one or more TLVs. The implementation derives the TLV Offset in the CFM common header from the choice: 4 plus the number of raw_data octets, or 4 when TLVs start directly after the Sub-OpCode.
	SetData(value FlowCfmExperimentalData) FlowCfmExm
	// HasData checks if Data has been set in FlowCfmExm
	HasData() bool
	// AppendEndTlv returns bool, set in FlowCfmExm.
	AppendEndTlv() bool
	// SetAppendEndTlv assigns bool provided by user to FlowCfmExm
	SetAppendEndTlv(value bool) FlowCfmExm
	// HasAppendEndTlv checks if AppendEndTlv has been set in FlowCfmExm
	HasAppendEndTlv() bool
	setNil()
}

// description is TBD
// Oui returns a PatternFlowCfmExmOui
func (obj *flowCfmExm) Oui() PatternFlowCfmExmOui {
	if obj.obj.Oui == nil {
		obj.obj.Oui = NewPatternFlowCfmExmOui().msg()
	}
	if obj.ouiHolder == nil {
		obj.ouiHolder = &patternFlowCfmExmOui{obj: obj.obj.Oui}
	}
	return obj.ouiHolder
}

// description is TBD
// Oui returns a PatternFlowCfmExmOui
func (obj *flowCfmExm) HasOui() bool {
	return obj.obj.Oui != nil
}

// description is TBD
// SetOui sets the PatternFlowCfmExmOui value in the FlowCfmExm object
func (obj *flowCfmExm) SetOui(value PatternFlowCfmExmOui) FlowCfmExm {

	obj.ouiHolder = nil
	obj.obj.Oui = value.msg()

	return obj
}

// description is TBD
// SubOpcode returns a PatternFlowCfmExmSubOpcode
func (obj *flowCfmExm) SubOpcode() PatternFlowCfmExmSubOpcode {
	if obj.obj.SubOpcode == nil {
		obj.obj.SubOpcode = NewPatternFlowCfmExmSubOpcode().msg()
	}
	if obj.subOpcodeHolder == nil {
		obj.subOpcodeHolder = &patternFlowCfmExmSubOpcode{obj: obj.obj.SubOpcode}
	}
	return obj.subOpcodeHolder
}

// description is TBD
// SubOpcode returns a PatternFlowCfmExmSubOpcode
func (obj *flowCfmExm) HasSubOpcode() bool {
	return obj.obj.SubOpcode != nil
}

// description is TBD
// SetSubOpcode sets the PatternFlowCfmExmSubOpcode value in the FlowCfmExm object
func (obj *flowCfmExm) SetSubOpcode(value PatternFlowCfmExmSubOpcode) FlowCfmExm {

	obj.subOpcodeHolder = nil
	obj.obj.SubOpcode = value.msg()

	return obj
}

// description is TBD
// Data returns a FlowCfmExperimentalData
func (obj *flowCfmExm) Data() FlowCfmExperimentalData {
	if obj.obj.Data == nil {
		obj.obj.Data = NewFlowCfmExperimentalData().msg()
	}
	if obj.dataHolder == nil {
		obj.dataHolder = &flowCfmExperimentalData{obj: obj.obj.Data}
	}
	return obj.dataHolder
}

// description is TBD
// Data returns a FlowCfmExperimentalData
func (obj *flowCfmExm) HasData() bool {
	return obj.obj.Data != nil
}

// description is TBD
// SetData sets the FlowCfmExperimentalData value in the FlowCfmExm object
func (obj *flowCfmExm) SetData(value FlowCfmExperimentalData) FlowCfmExm {

	obj.dataHolder = nil
	obj.obj.Data = value.msg()

	return obj
}

// When true, the implementation appends an End TLV (Type 0, IEEE 802.1Q-2018 Table 21-17) after all TLVs in the tlvs list. Set to false only when testing DUT behaviour with a deliberately missing End TLV.
// AppendEndTlv returns a bool
func (obj *flowCfmExm) AppendEndTlv() bool {

	return *obj.obj.AppendEndTlv

}

// When true, the implementation appends an End TLV (Type 0, IEEE 802.1Q-2018 Table 21-17) after all TLVs in the tlvs list. Set to false only when testing DUT behaviour with a deliberately missing End TLV.
// AppendEndTlv returns a bool
func (obj *flowCfmExm) HasAppendEndTlv() bool {
	return obj.obj.AppendEndTlv != nil
}

// When true, the implementation appends an End TLV (Type 0, IEEE 802.1Q-2018 Table 21-17) after all TLVs in the tlvs list. Set to false only when testing DUT behaviour with a deliberately missing End TLV.
// SetAppendEndTlv sets the bool value in the FlowCfmExm object
func (obj *flowCfmExm) SetAppendEndTlv(value bool) FlowCfmExm {

	obj.obj.AppendEndTlv = &value
	return obj
}

func (obj *flowCfmExm) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Oui != nil {

		obj.Oui().validateObj(vObj, set_default)
	}

	if obj.obj.SubOpcode != nil {

		obj.SubOpcode().validateObj(vObj, set_default)
	}

	if obj.obj.Data != nil {

		obj.Data().validateObj(vObj, set_default)
	}

}

func (obj *flowCfmExm) setDefault() {
	if obj.obj.AppendEndTlv == nil {
		obj.SetAppendEndTlv(true)
	}

}
