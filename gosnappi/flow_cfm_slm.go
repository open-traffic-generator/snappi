package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** FlowCfmSlm *****
type flowCfmSlm struct {
	validation
	obj             *otg.FlowCfmSlm
	marshaller      marshalFlowCfmSlm
	unMarshaller    unMarshalFlowCfmSlm
	srcMepIdHolder  PatternFlowCfmSlmSrcMepId
	reserved1Holder PatternFlowCfmSlmReserved1
	testIdHolder    PatternFlowCfmSlmTestId
	txFcfHolder     PatternFlowCfmSlmTxFcf
	reserved2Holder PatternFlowCfmSlmReserved2
	tlvsHolder      FlowCfmSlmFlowCfmTlvsIter
}

func NewFlowCfmSlm() FlowCfmSlm {
	obj := flowCfmSlm{obj: &otg.FlowCfmSlm{}}
	obj.setDefault()
	return &obj
}

func (obj *flowCfmSlm) msg() *otg.FlowCfmSlm {
	return obj.obj
}

func (obj *flowCfmSlm) setMsg(msg *otg.FlowCfmSlm) FlowCfmSlm {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalflowCfmSlm struct {
	obj *flowCfmSlm
}

type marshalFlowCfmSlm interface {
	// ToProto marshals FlowCfmSlm to protobuf object *otg.FlowCfmSlm
	ToProto() (*otg.FlowCfmSlm, error)
	// ToPbText marshals FlowCfmSlm to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals FlowCfmSlm to YAML text
	ToYaml() (string, error)
	// ToJson marshals FlowCfmSlm to JSON text
	ToJson() (string, error)
}

type unMarshalflowCfmSlm struct {
	obj *flowCfmSlm
}

type unMarshalFlowCfmSlm interface {
	// FromProto unmarshals FlowCfmSlm from protobuf object *otg.FlowCfmSlm
	FromProto(msg *otg.FlowCfmSlm) (FlowCfmSlm, error)
	// FromPbText unmarshals FlowCfmSlm from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals FlowCfmSlm from YAML text
	FromYaml(value string) error
	// FromJson unmarshals FlowCfmSlm from JSON text
	FromJson(value string) error
}

func (obj *flowCfmSlm) Marshal() marshalFlowCfmSlm {
	if obj.marshaller == nil {
		obj.marshaller = &marshalflowCfmSlm{obj: obj}
	}
	return obj.marshaller
}

func (obj *flowCfmSlm) Unmarshal() unMarshalFlowCfmSlm {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalflowCfmSlm{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalflowCfmSlm) ToProto() (*otg.FlowCfmSlm, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalflowCfmSlm) FromProto(msg *otg.FlowCfmSlm) (FlowCfmSlm, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalflowCfmSlm) ToPbText() (string, error) {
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

func (m *unMarshalflowCfmSlm) FromPbText(value string) error {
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

func (m *marshalflowCfmSlm) ToYaml() (string, error) {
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

func (m *unMarshalflowCfmSlm) FromYaml(value string) error {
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

func (m *marshalflowCfmSlm) ToJson() (string, error) {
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

func (m *unMarshalflowCfmSlm) FromJson(value string) error {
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

func (obj *flowCfmSlm) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *flowCfmSlm) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *flowCfmSlm) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *flowCfmSlm) Clone() (FlowCfmSlm, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewFlowCfmSlm()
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

func (obj *flowCfmSlm) setNil() {
	obj.srcMepIdHolder = nil
	obj.reserved1Holder = nil
	obj.testIdHolder = nil
	obj.txFcfHolder = nil
	obj.reserved2Holder = nil
	obj.tlvsHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// FlowCfmSlm is synthetic Loss Message (SLM, OpCode 55) is sent by a MEP to a peer MEP to measure frame loss using synthetic (test) frames rather than service traffic (ITU-T G.8013/Y.1731 clause 8.4, PDU format clause 9.22). The peer answers with a Synthetic Loss Reply (SLR, OpCode 54). The implementation sets OpCode 55 and TLV Offset 16 in the CFM common header and emits the flags byte as zero (all bits reserved).
// A conforming SLM is sent in an Ethernet frame with EtherType 0x8902, normally to the unicast MAC address of the peer MEP; set both in the Ethernet header. RFC-style requirements (MUST / MUST NOT) described for this PDU apply to a conforming frame. The model does not enforce them, so any value the fields can encode may be configured for conformance and negative testing.
type FlowCfmSlm interface {
	Validation
	// msg marshals FlowCfmSlm to protobuf object *otg.FlowCfmSlm
	// and doesn't set defaults
	msg() *otg.FlowCfmSlm
	// setMsg unmarshals FlowCfmSlm from protobuf object *otg.FlowCfmSlm
	// and doesn't set defaults
	setMsg(*otg.FlowCfmSlm) FlowCfmSlm
	// provides marshal interface
	Marshal() marshalFlowCfmSlm
	// provides unmarshal interface
	Unmarshal() unMarshalFlowCfmSlm
	// validate validates FlowCfmSlm
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (FlowCfmSlm, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// SrcMepId returns PatternFlowCfmSlmSrcMepId, set in FlowCfmSlm.
	// PatternFlowCfmSlmSrcMepId is source MEP ID: identifier (1-8191, IEEE 802.1Q-2018 Clause 19.2) of the MEP that originates the SLM.
	SrcMepId() PatternFlowCfmSlmSrcMepId
	// SetSrcMepId assigns PatternFlowCfmSlmSrcMepId provided by user to FlowCfmSlm.
	// PatternFlowCfmSlmSrcMepId is source MEP ID: identifier (1-8191, IEEE 802.1Q-2018 Clause 19.2) of the MEP that originates the SLM.
	SetSrcMepId(value PatternFlowCfmSlmSrcMepId) FlowCfmSlm
	// HasSrcMepId checks if SrcMepId has been set in FlowCfmSlm
	HasSrcMepId() bool
	// Reserved1 returns PatternFlowCfmSlmReserved1, set in FlowCfmSlm.
	// PatternFlowCfmSlmReserved1 is reserved (ITU-T G.8013/Y.1731 clause 9.22): zero in a conforming SLM. On the wire the responder repurposes these 2 octets for the SLR Responder MEP ID. A non-zero value is sent as configured.
	Reserved1() PatternFlowCfmSlmReserved1
	// SetReserved1 assigns PatternFlowCfmSlmReserved1 provided by user to FlowCfmSlm.
	// PatternFlowCfmSlmReserved1 is reserved (ITU-T G.8013/Y.1731 clause 9.22): zero in a conforming SLM. On the wire the responder repurposes these 2 octets for the SLR Responder MEP ID. A non-zero value is sent as configured.
	SetReserved1(value PatternFlowCfmSlmReserved1) FlowCfmSlm
	// HasReserved1 checks if Reserved1 has been set in FlowCfmSlm
	HasReserved1() bool
	// TestId returns PatternFlowCfmSlmTestId, set in FlowCfmSlm.
	// PatternFlowCfmSlmTestId is test ID identifying the synthetic loss measurement session (ITU-T G.8013/Y.1731 clause 9.22). The responder copies this value into the SLR.
	TestId() PatternFlowCfmSlmTestId
	// SetTestId assigns PatternFlowCfmSlmTestId provided by user to FlowCfmSlm.
	// PatternFlowCfmSlmTestId is test ID identifying the synthetic loss measurement session (ITU-T G.8013/Y.1731 clause 9.22). The responder copies this value into the SLR.
	SetTestId(value PatternFlowCfmSlmTestId) FlowCfmSlm
	// HasTestId checks if TestId has been set in FlowCfmSlm
	HasTestId() bool
	// TxFcf returns PatternFlowCfmSlmTxFcf, set in FlowCfmSlm.
	// PatternFlowCfmSlmTxFcf is txFCf: the originator's cumulative count of SLM frames transmitted up to and including this one, in the direction of the responder (ITU-T G.8013/Y.1731 clause 9.22).
	TxFcf() PatternFlowCfmSlmTxFcf
	// SetTxFcf assigns PatternFlowCfmSlmTxFcf provided by user to FlowCfmSlm.
	// PatternFlowCfmSlmTxFcf is txFCf: the originator's cumulative count of SLM frames transmitted up to and including this one, in the direction of the responder (ITU-T G.8013/Y.1731 clause 9.22).
	SetTxFcf(value PatternFlowCfmSlmTxFcf) FlowCfmSlm
	// HasTxFcf checks if TxFcf has been set in FlowCfmSlm
	HasTxFcf() bool
	// Reserved2 returns PatternFlowCfmSlmReserved2, set in FlowCfmSlm.
	// PatternFlowCfmSlmReserved2 is reserved for TxFCb (ITU-T G.8013/Y.1731 clause 9.22): zero in a conforming SLM. The responder records its cumulative SLR transmit count here when forming the SLR. A non-zero value is sent as configured.
	Reserved2() PatternFlowCfmSlmReserved2
	// SetReserved2 assigns PatternFlowCfmSlmReserved2 provided by user to FlowCfmSlm.
	// PatternFlowCfmSlmReserved2 is reserved for TxFCb (ITU-T G.8013/Y.1731 clause 9.22): zero in a conforming SLM. The responder records its cumulative SLR transmit count here when forming the SLR. A non-zero value is sent as configured.
	SetReserved2(value PatternFlowCfmSlmReserved2) FlowCfmSlm
	// HasReserved2 checks if Reserved2 has been set in FlowCfmSlm
	HasReserved2() bool
	// Tlvs returns FlowCfmSlmFlowCfmTlvsIterIter, set in FlowCfmSlm
	Tlvs() FlowCfmSlmFlowCfmTlvsIter
	// AppendEndTlv returns bool, set in FlowCfmSlm.
	AppendEndTlv() bool
	// SetAppendEndTlv assigns bool provided by user to FlowCfmSlm
	SetAppendEndTlv(value bool) FlowCfmSlm
	// HasAppendEndTlv checks if AppendEndTlv has been set in FlowCfmSlm
	HasAppendEndTlv() bool
	setNil()
}

// description is TBD
// SrcMepId returns a PatternFlowCfmSlmSrcMepId
func (obj *flowCfmSlm) SrcMepId() PatternFlowCfmSlmSrcMepId {
	if obj.obj.SrcMepId == nil {
		obj.obj.SrcMepId = NewPatternFlowCfmSlmSrcMepId().msg()
	}
	if obj.srcMepIdHolder == nil {
		obj.srcMepIdHolder = &patternFlowCfmSlmSrcMepId{obj: obj.obj.SrcMepId}
	}
	return obj.srcMepIdHolder
}

// description is TBD
// SrcMepId returns a PatternFlowCfmSlmSrcMepId
func (obj *flowCfmSlm) HasSrcMepId() bool {
	return obj.obj.SrcMepId != nil
}

// description is TBD
// SetSrcMepId sets the PatternFlowCfmSlmSrcMepId value in the FlowCfmSlm object
func (obj *flowCfmSlm) SetSrcMepId(value PatternFlowCfmSlmSrcMepId) FlowCfmSlm {

	obj.srcMepIdHolder = nil
	obj.obj.SrcMepId = value.msg()

	return obj
}

// description is TBD
// Reserved1 returns a PatternFlowCfmSlmReserved1
func (obj *flowCfmSlm) Reserved1() PatternFlowCfmSlmReserved1 {
	if obj.obj.Reserved1 == nil {
		obj.obj.Reserved1 = NewPatternFlowCfmSlmReserved1().msg()
	}
	if obj.reserved1Holder == nil {
		obj.reserved1Holder = &patternFlowCfmSlmReserved1{obj: obj.obj.Reserved1}
	}
	return obj.reserved1Holder
}

// description is TBD
// Reserved1 returns a PatternFlowCfmSlmReserved1
func (obj *flowCfmSlm) HasReserved1() bool {
	return obj.obj.Reserved1 != nil
}

// description is TBD
// SetReserved1 sets the PatternFlowCfmSlmReserved1 value in the FlowCfmSlm object
func (obj *flowCfmSlm) SetReserved1(value PatternFlowCfmSlmReserved1) FlowCfmSlm {

	obj.reserved1Holder = nil
	obj.obj.Reserved1 = value.msg()

	return obj
}

// description is TBD
// TestId returns a PatternFlowCfmSlmTestId
func (obj *flowCfmSlm) TestId() PatternFlowCfmSlmTestId {
	if obj.obj.TestId == nil {
		obj.obj.TestId = NewPatternFlowCfmSlmTestId().msg()
	}
	if obj.testIdHolder == nil {
		obj.testIdHolder = &patternFlowCfmSlmTestId{obj: obj.obj.TestId}
	}
	return obj.testIdHolder
}

// description is TBD
// TestId returns a PatternFlowCfmSlmTestId
func (obj *flowCfmSlm) HasTestId() bool {
	return obj.obj.TestId != nil
}

// description is TBD
// SetTestId sets the PatternFlowCfmSlmTestId value in the FlowCfmSlm object
func (obj *flowCfmSlm) SetTestId(value PatternFlowCfmSlmTestId) FlowCfmSlm {

	obj.testIdHolder = nil
	obj.obj.TestId = value.msg()

	return obj
}

// description is TBD
// TxFcf returns a PatternFlowCfmSlmTxFcf
func (obj *flowCfmSlm) TxFcf() PatternFlowCfmSlmTxFcf {
	if obj.obj.TxFcf == nil {
		obj.obj.TxFcf = NewPatternFlowCfmSlmTxFcf().msg()
	}
	if obj.txFcfHolder == nil {
		obj.txFcfHolder = &patternFlowCfmSlmTxFcf{obj: obj.obj.TxFcf}
	}
	return obj.txFcfHolder
}

// description is TBD
// TxFcf returns a PatternFlowCfmSlmTxFcf
func (obj *flowCfmSlm) HasTxFcf() bool {
	return obj.obj.TxFcf != nil
}

// description is TBD
// SetTxFcf sets the PatternFlowCfmSlmTxFcf value in the FlowCfmSlm object
func (obj *flowCfmSlm) SetTxFcf(value PatternFlowCfmSlmTxFcf) FlowCfmSlm {

	obj.txFcfHolder = nil
	obj.obj.TxFcf = value.msg()

	return obj
}

// description is TBD
// Reserved2 returns a PatternFlowCfmSlmReserved2
func (obj *flowCfmSlm) Reserved2() PatternFlowCfmSlmReserved2 {
	if obj.obj.Reserved2 == nil {
		obj.obj.Reserved2 = NewPatternFlowCfmSlmReserved2().msg()
	}
	if obj.reserved2Holder == nil {
		obj.reserved2Holder = &patternFlowCfmSlmReserved2{obj: obj.obj.Reserved2}
	}
	return obj.reserved2Holder
}

// description is TBD
// Reserved2 returns a PatternFlowCfmSlmReserved2
func (obj *flowCfmSlm) HasReserved2() bool {
	return obj.obj.Reserved2 != nil
}

// description is TBD
// SetReserved2 sets the PatternFlowCfmSlmReserved2 value in the FlowCfmSlm object
func (obj *flowCfmSlm) SetReserved2(value PatternFlowCfmSlmReserved2) FlowCfmSlm {

	obj.reserved2Holder = nil
	obj.obj.Reserved2 = value.msg()

	return obj
}

// Optional TLVs placed after the SLM fields. A Data TLV may be used to pad the frame to the size under test. Note the default TLV choice is sender_id, so choose data explicitly.
// Tlvs returns a []FlowCfmTlvs
func (obj *flowCfmSlm) Tlvs() FlowCfmSlmFlowCfmTlvsIter {
	if len(obj.obj.Tlvs) == 0 {
		obj.obj.Tlvs = []*otg.FlowCfmTlvs{}
	}
	if obj.tlvsHolder == nil {
		obj.tlvsHolder = newFlowCfmSlmFlowCfmTlvsIter(&obj.obj.Tlvs).setMsg(obj)
	}
	return obj.tlvsHolder
}

type flowCfmSlmFlowCfmTlvsIter struct {
	obj              *flowCfmSlm
	flowCfmTlvsSlice []FlowCfmTlvs
	fieldPtr         *[]*otg.FlowCfmTlvs
}

func newFlowCfmSlmFlowCfmTlvsIter(ptr *[]*otg.FlowCfmTlvs) FlowCfmSlmFlowCfmTlvsIter {
	return &flowCfmSlmFlowCfmTlvsIter{fieldPtr: ptr}
}

type FlowCfmSlmFlowCfmTlvsIter interface {
	setMsg(*flowCfmSlm) FlowCfmSlmFlowCfmTlvsIter
	Items() []FlowCfmTlvs
	Add() FlowCfmTlvs
	Append(items ...FlowCfmTlvs) FlowCfmSlmFlowCfmTlvsIter
	Set(index int, newObj FlowCfmTlvs) FlowCfmSlmFlowCfmTlvsIter
	Clear() FlowCfmSlmFlowCfmTlvsIter
	clearHolderSlice() FlowCfmSlmFlowCfmTlvsIter
	appendHolderSlice(item FlowCfmTlvs) FlowCfmSlmFlowCfmTlvsIter
}

func (obj *flowCfmSlmFlowCfmTlvsIter) setMsg(msg *flowCfmSlm) FlowCfmSlmFlowCfmTlvsIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&flowCfmTlvs{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *flowCfmSlmFlowCfmTlvsIter) Items() []FlowCfmTlvs {
	return obj.flowCfmTlvsSlice
}

func (obj *flowCfmSlmFlowCfmTlvsIter) Add() FlowCfmTlvs {
	newObj := &otg.FlowCfmTlvs{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &flowCfmTlvs{obj: newObj}
	newLibObj.setDefault()
	obj.flowCfmTlvsSlice = append(obj.flowCfmTlvsSlice, newLibObj)
	return newLibObj
}

func (obj *flowCfmSlmFlowCfmTlvsIter) Append(items ...FlowCfmTlvs) FlowCfmSlmFlowCfmTlvsIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.flowCfmTlvsSlice = append(obj.flowCfmTlvsSlice, item)
	}
	return obj
}

func (obj *flowCfmSlmFlowCfmTlvsIter) Set(index int, newObj FlowCfmTlvs) FlowCfmSlmFlowCfmTlvsIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.flowCfmTlvsSlice[index] = newObj
	return obj
}
func (obj *flowCfmSlmFlowCfmTlvsIter) Clear() FlowCfmSlmFlowCfmTlvsIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.FlowCfmTlvs{}
		obj.flowCfmTlvsSlice = []FlowCfmTlvs{}
	}
	return obj
}
func (obj *flowCfmSlmFlowCfmTlvsIter) clearHolderSlice() FlowCfmSlmFlowCfmTlvsIter {
	if len(obj.flowCfmTlvsSlice) > 0 {
		obj.flowCfmTlvsSlice = []FlowCfmTlvs{}
	}
	return obj
}
func (obj *flowCfmSlmFlowCfmTlvsIter) appendHolderSlice(item FlowCfmTlvs) FlowCfmSlmFlowCfmTlvsIter {
	obj.flowCfmTlvsSlice = append(obj.flowCfmTlvsSlice, item)
	return obj
}

// When true, the implementation appends an End TLV (Type 0, IEEE 802.1Q-2018 Table 21-17) after all TLVs in the tlvs list. Set to false only when testing DUT behaviour with a deliberately missing End TLV.
// AppendEndTlv returns a bool
func (obj *flowCfmSlm) AppendEndTlv() bool {

	return *obj.obj.AppendEndTlv

}

// When true, the implementation appends an End TLV (Type 0, IEEE 802.1Q-2018 Table 21-17) after all TLVs in the tlvs list. Set to false only when testing DUT behaviour with a deliberately missing End TLV.
// AppendEndTlv returns a bool
func (obj *flowCfmSlm) HasAppendEndTlv() bool {
	return obj.obj.AppendEndTlv != nil
}

// When true, the implementation appends an End TLV (Type 0, IEEE 802.1Q-2018 Table 21-17) after all TLVs in the tlvs list. Set to false only when testing DUT behaviour with a deliberately missing End TLV.
// SetAppendEndTlv sets the bool value in the FlowCfmSlm object
func (obj *flowCfmSlm) SetAppendEndTlv(value bool) FlowCfmSlm {

	obj.obj.AppendEndTlv = &value
	return obj
}

func (obj *flowCfmSlm) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.SrcMepId != nil {

		obj.SrcMepId().validateObj(vObj, set_default)
	}

	if obj.obj.Reserved1 != nil {

		obj.Reserved1().validateObj(vObj, set_default)
	}

	if obj.obj.TestId != nil {

		obj.TestId().validateObj(vObj, set_default)
	}

	if obj.obj.TxFcf != nil {

		obj.TxFcf().validateObj(vObj, set_default)
	}

	if obj.obj.Reserved2 != nil {

		obj.Reserved2().validateObj(vObj, set_default)
	}

	if len(obj.obj.Tlvs) != 0 {

		if set_default {
			obj.Tlvs().clearHolderSlice()
			for _, item := range obj.obj.Tlvs {
				obj.Tlvs().appendHolderSlice(&flowCfmTlvs{obj: item})
			}
		}
		for _, item := range obj.Tlvs().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *flowCfmSlm) setDefault() {
	if obj.obj.AppendEndTlv == nil {
		obj.SetAppendEndTlv(true)
	}

}
