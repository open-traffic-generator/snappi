package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** FlowCfmExr *****
type flowCfmExr struct {
	validation
	obj             *otg.FlowCfmExr
	marshaller      marshalFlowCfmExr
	unMarshaller    unMarshalFlowCfmExr
	ouiHolder       PatternFlowCfmExrOui
	subOpcodeHolder PatternFlowCfmExrSubOpcode
	dataHolder      FlowCfmExperimentalData
}

func NewFlowCfmExr() FlowCfmExr {
	obj := flowCfmExr{obj: &otg.FlowCfmExr{}}
	obj.setDefault()
	return &obj
}

func (obj *flowCfmExr) msg() *otg.FlowCfmExr {
	return obj.obj
}

func (obj *flowCfmExr) setMsg(msg *otg.FlowCfmExr) FlowCfmExr {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalflowCfmExr struct {
	obj *flowCfmExr
}

type marshalFlowCfmExr interface {
	// ToProto marshals FlowCfmExr to protobuf object *otg.FlowCfmExr
	ToProto() (*otg.FlowCfmExr, error)
	// ToPbText marshals FlowCfmExr to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals FlowCfmExr to YAML text
	ToYaml() (string, error)
	// ToJson marshals FlowCfmExr to JSON text
	ToJson() (string, error)
}

type unMarshalflowCfmExr struct {
	obj *flowCfmExr
}

type unMarshalFlowCfmExr interface {
	// FromProto unmarshals FlowCfmExr from protobuf object *otg.FlowCfmExr
	FromProto(msg *otg.FlowCfmExr) (FlowCfmExr, error)
	// FromPbText unmarshals FlowCfmExr from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals FlowCfmExr from YAML text
	FromYaml(value string) error
	// FromJson unmarshals FlowCfmExr from JSON text
	FromJson(value string) error
}

func (obj *flowCfmExr) Marshal() marshalFlowCfmExr {
	if obj.marshaller == nil {
		obj.marshaller = &marshalflowCfmExr{obj: obj}
	}
	return obj.marshaller
}

func (obj *flowCfmExr) Unmarshal() unMarshalFlowCfmExr {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalflowCfmExr{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalflowCfmExr) ToProto() (*otg.FlowCfmExr, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalflowCfmExr) FromProto(msg *otg.FlowCfmExr) (FlowCfmExr, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalflowCfmExr) ToPbText() (string, error) {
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

func (m *unMarshalflowCfmExr) FromPbText(value string) error {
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

func (m *marshalflowCfmExr) ToYaml() (string, error) {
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

func (m *unMarshalflowCfmExr) FromYaml(value string) error {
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

func (m *marshalflowCfmExr) ToJson() (string, error) {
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

func (m *unMarshalflowCfmExr) FromJson(value string) error {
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

func (obj *flowCfmExr) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *flowCfmExr) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *flowCfmExr) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *flowCfmExr) Clone() (FlowCfmExr, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewFlowCfmExr()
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

func (obj *flowCfmExr) setNil() {
	obj.ouiHolder = nil
	obj.subOpcodeHolder = nil
	obj.dataHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// FlowCfmExr is experimental OAM Reply (EXR, OpCode 48) is the reply half of the experimental OAM pair; the request is the Experimental OAM Message (EXM, OpCode 49). It carries OAM operations outside the scope of the standard and is intended for experimental purposes only (ITU-T G.8013/Y.1731 clause 7.10, PDU format clause 9.18). The implementation sets OpCode 48, TLV Offset 4 and a zero flags byte in the CFM common header; the Recommendation leaves flags and TLV Offset to the organization using the PDU. A conforming EXR copies MEG level, version and OUI from the EXM it answers.
// The EXR PDU body is a 3-octet Organizationally Unique Identifier (OUI) followed by a 1-octet Sub-OpCode. The organization identified by the OUI defines the Sub-OpCode namespace and the meaning of any TLVs that follow. All fields are sent as configured.
type FlowCfmExr interface {
	Validation
	// msg marshals FlowCfmExr to protobuf object *otg.FlowCfmExr
	// and doesn't set defaults
	msg() *otg.FlowCfmExr
	// setMsg unmarshals FlowCfmExr from protobuf object *otg.FlowCfmExr
	// and doesn't set defaults
	setMsg(*otg.FlowCfmExr) FlowCfmExr
	// provides marshal interface
	Marshal() marshalFlowCfmExr
	// provides unmarshal interface
	Unmarshal() unMarshalFlowCfmExr
	// validate validates FlowCfmExr
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (FlowCfmExr, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Oui returns PatternFlowCfmExrOui, set in FlowCfmExr.
	// PatternFlowCfmExrOui is organizationally Unique Identifier: a 3-octet value assigned by the IEEE Registration Authority that identifies the organization defining the Sub-OpCode namespace. Transmitted in network byte order with the first assigned octet in the most significant byte.
	Oui() PatternFlowCfmExrOui
	// SetOui assigns PatternFlowCfmExrOui provided by user to FlowCfmExr.
	// PatternFlowCfmExrOui is organizationally Unique Identifier: a 3-octet value assigned by the IEEE Registration Authority that identifies the organization defining the Sub-OpCode namespace. Transmitted in network byte order with the first assigned octet in the most significant byte.
	SetOui(value PatternFlowCfmExrOui) FlowCfmExr
	// HasOui checks if Oui has been set in FlowCfmExr
	HasOui() bool
	// SubOpcode returns PatternFlowCfmExrSubOpcode, set in FlowCfmExr.
	// PatternFlowCfmExrSubOpcode is vendor-defined selector that identifies the specific experimental OAM operation. Values are defined by the organization identified by the OUI.
	SubOpcode() PatternFlowCfmExrSubOpcode
	// SetSubOpcode assigns PatternFlowCfmExrSubOpcode provided by user to FlowCfmExr.
	// PatternFlowCfmExrSubOpcode is vendor-defined selector that identifies the specific experimental OAM operation. Values are defined by the organization identified by the OUI.
	SetSubOpcode(value PatternFlowCfmExrSubOpcode) FlowCfmExr
	// HasSubOpcode checks if SubOpcode has been set in FlowCfmExr
	HasSubOpcode() bool
	// Data returns FlowCfmExperimentalData, set in FlowCfmExr.
	// FlowCfmExperimentalData is content of the experimental PDU body after the Sub-OpCode: the EXM / EXR Data of ITU-T G.8013/Y.1731 clauses 9.17.1 and 9.18.1, whose format and length are defined by the organization identified by the OUI and need not be TLV-encoded. Choose raw_data for octets that are not TLV-encoded, or tlvs for one or more TLVs. The implementation derives the TLV Offset in the CFM common header from the choice: 4 plus the number of raw_data octets, or 4 when TLVs start directly after the Sub-OpCode.
	Data() FlowCfmExperimentalData
	// SetData assigns FlowCfmExperimentalData provided by user to FlowCfmExr.
	// FlowCfmExperimentalData is content of the experimental PDU body after the Sub-OpCode: the EXM / EXR Data of ITU-T G.8013/Y.1731 clauses 9.17.1 and 9.18.1, whose format and length are defined by the organization identified by the OUI and need not be TLV-encoded. Choose raw_data for octets that are not TLV-encoded, or tlvs for one or more TLVs. The implementation derives the TLV Offset in the CFM common header from the choice: 4 plus the number of raw_data octets, or 4 when TLVs start directly after the Sub-OpCode.
	SetData(value FlowCfmExperimentalData) FlowCfmExr
	// HasData checks if Data has been set in FlowCfmExr
	HasData() bool
	// AppendEndTlv returns bool, set in FlowCfmExr.
	AppendEndTlv() bool
	// SetAppendEndTlv assigns bool provided by user to FlowCfmExr
	SetAppendEndTlv(value bool) FlowCfmExr
	// HasAppendEndTlv checks if AppendEndTlv has been set in FlowCfmExr
	HasAppendEndTlv() bool
	setNil()
}

// description is TBD
// Oui returns a PatternFlowCfmExrOui
func (obj *flowCfmExr) Oui() PatternFlowCfmExrOui {
	if obj.obj.Oui == nil {
		obj.obj.Oui = NewPatternFlowCfmExrOui().msg()
	}
	if obj.ouiHolder == nil {
		obj.ouiHolder = &patternFlowCfmExrOui{obj: obj.obj.Oui}
	}
	return obj.ouiHolder
}

// description is TBD
// Oui returns a PatternFlowCfmExrOui
func (obj *flowCfmExr) HasOui() bool {
	return obj.obj.Oui != nil
}

// description is TBD
// SetOui sets the PatternFlowCfmExrOui value in the FlowCfmExr object
func (obj *flowCfmExr) SetOui(value PatternFlowCfmExrOui) FlowCfmExr {

	obj.ouiHolder = nil
	obj.obj.Oui = value.msg()

	return obj
}

// description is TBD
// SubOpcode returns a PatternFlowCfmExrSubOpcode
func (obj *flowCfmExr) SubOpcode() PatternFlowCfmExrSubOpcode {
	if obj.obj.SubOpcode == nil {
		obj.obj.SubOpcode = NewPatternFlowCfmExrSubOpcode().msg()
	}
	if obj.subOpcodeHolder == nil {
		obj.subOpcodeHolder = &patternFlowCfmExrSubOpcode{obj: obj.obj.SubOpcode}
	}
	return obj.subOpcodeHolder
}

// description is TBD
// SubOpcode returns a PatternFlowCfmExrSubOpcode
func (obj *flowCfmExr) HasSubOpcode() bool {
	return obj.obj.SubOpcode != nil
}

// description is TBD
// SetSubOpcode sets the PatternFlowCfmExrSubOpcode value in the FlowCfmExr object
func (obj *flowCfmExr) SetSubOpcode(value PatternFlowCfmExrSubOpcode) FlowCfmExr {

	obj.subOpcodeHolder = nil
	obj.obj.SubOpcode = value.msg()

	return obj
}

// description is TBD
// Data returns a FlowCfmExperimentalData
func (obj *flowCfmExr) Data() FlowCfmExperimentalData {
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
func (obj *flowCfmExr) HasData() bool {
	return obj.obj.Data != nil
}

// description is TBD
// SetData sets the FlowCfmExperimentalData value in the FlowCfmExr object
func (obj *flowCfmExr) SetData(value FlowCfmExperimentalData) FlowCfmExr {

	obj.dataHolder = nil
	obj.obj.Data = value.msg()

	return obj
}

// When true, the implementation appends an End TLV (Type 0, IEEE 802.1Q-2018 Table 21-17) after all TLVs in the tlvs list. Set to false only when testing DUT behaviour with a deliberately missing End TLV.
// AppendEndTlv returns a bool
func (obj *flowCfmExr) AppendEndTlv() bool {

	return *obj.obj.AppendEndTlv

}

// When true, the implementation appends an End TLV (Type 0, IEEE 802.1Q-2018 Table 21-17) after all TLVs in the tlvs list. Set to false only when testing DUT behaviour with a deliberately missing End TLV.
// AppendEndTlv returns a bool
func (obj *flowCfmExr) HasAppendEndTlv() bool {
	return obj.obj.AppendEndTlv != nil
}

// When true, the implementation appends an End TLV (Type 0, IEEE 802.1Q-2018 Table 21-17) after all TLVs in the tlvs list. Set to false only when testing DUT behaviour with a deliberately missing End TLV.
// SetAppendEndTlv sets the bool value in the FlowCfmExr object
func (obj *flowCfmExr) SetAppendEndTlv(value bool) FlowCfmExr {

	obj.obj.AppendEndTlv = &value
	return obj
}

func (obj *flowCfmExr) validateObj(vObj *validation, set_default bool) {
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

func (obj *flowCfmExr) setDefault() {
	if obj.obj.AppendEndTlv == nil {
		obj.SetAppendEndTlv(true)
	}

}
