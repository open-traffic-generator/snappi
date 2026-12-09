package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** FlowCfmSlr *****
type flowCfmSlr struct {
	validation
	obj            *otg.FlowCfmSlr
	marshaller     marshalFlowCfmSlr
	unMarshaller   unMarshalFlowCfmSlr
	srcMepIdHolder PatternFlowCfmSlrSrcMepId
	rspMepIdHolder PatternFlowCfmSlrRspMepId
	testIdHolder   PatternFlowCfmSlrTestId
	txFcfHolder    PatternFlowCfmSlrTxFcf
	txFcbHolder    PatternFlowCfmSlrTxFcb
	tlvsHolder     FlowCfmSlrFlowCfmTlvsIter
}

func NewFlowCfmSlr() FlowCfmSlr {
	obj := flowCfmSlr{obj: &otg.FlowCfmSlr{}}
	obj.setDefault()
	return &obj
}

func (obj *flowCfmSlr) msg() *otg.FlowCfmSlr {
	return obj.obj
}

func (obj *flowCfmSlr) setMsg(msg *otg.FlowCfmSlr) FlowCfmSlr {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalflowCfmSlr struct {
	obj *flowCfmSlr
}

type marshalFlowCfmSlr interface {
	// ToProto marshals FlowCfmSlr to protobuf object *otg.FlowCfmSlr
	ToProto() (*otg.FlowCfmSlr, error)
	// ToPbText marshals FlowCfmSlr to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals FlowCfmSlr to YAML text
	ToYaml() (string, error)
	// ToJson marshals FlowCfmSlr to JSON text
	ToJson() (string, error)
}

type unMarshalflowCfmSlr struct {
	obj *flowCfmSlr
}

type unMarshalFlowCfmSlr interface {
	// FromProto unmarshals FlowCfmSlr from protobuf object *otg.FlowCfmSlr
	FromProto(msg *otg.FlowCfmSlr) (FlowCfmSlr, error)
	// FromPbText unmarshals FlowCfmSlr from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals FlowCfmSlr from YAML text
	FromYaml(value string) error
	// FromJson unmarshals FlowCfmSlr from JSON text
	FromJson(value string) error
}

func (obj *flowCfmSlr) Marshal() marshalFlowCfmSlr {
	if obj.marshaller == nil {
		obj.marshaller = &marshalflowCfmSlr{obj: obj}
	}
	return obj.marshaller
}

func (obj *flowCfmSlr) Unmarshal() unMarshalFlowCfmSlr {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalflowCfmSlr{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalflowCfmSlr) ToProto() (*otg.FlowCfmSlr, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalflowCfmSlr) FromProto(msg *otg.FlowCfmSlr) (FlowCfmSlr, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalflowCfmSlr) ToPbText() (string, error) {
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

func (m *unMarshalflowCfmSlr) FromPbText(value string) error {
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

func (m *marshalflowCfmSlr) ToYaml() (string, error) {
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

func (m *unMarshalflowCfmSlr) FromYaml(value string) error {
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

func (m *marshalflowCfmSlr) ToJson() (string, error) {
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

func (m *unMarshalflowCfmSlr) FromJson(value string) error {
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

func (obj *flowCfmSlr) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *flowCfmSlr) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *flowCfmSlr) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *flowCfmSlr) Clone() (FlowCfmSlr, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewFlowCfmSlr()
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

func (obj *flowCfmSlr) setNil() {
	obj.srcMepIdHolder = nil
	obj.rspMepIdHolder = nil
	obj.testIdHolder = nil
	obj.txFcfHolder = nil
	obj.txFcbHolder = nil
	obj.tlvsHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// FlowCfmSlr is synthetic Loss Reply (SLR, OpCode 54) is sent by a MEP in reply to a Synthetic Loss Message (SLM, OpCode 55) (ITU-T G.8013/Y.1731 clause 8.4, PDU format clause 9.23). The implementation sets OpCode 54, TLV Offset 16 and a zero flags byte in the CFM common header; a conforming SLR copies MEG level, version, flags, TLV Offset, TLVs and End TLV from the SLM it answers.
// A conforming SLR is sent in an Ethernet frame with EtherType 0x8902 to the unicast MAC address of the MEP that sent the SLM; set both in the Ethernet header. All fields are sent as configured: an SLR flow does not answer received SLMs, so it is for testing how a DUT that sends SLMs handles replies with known test ID and frame counts. RFC- style requirements (MUST / MUST NOT) described for this PDU apply to a conforming frame. The model does not enforce them, so any value the fields can encode may be configured for conformance and negative testing.
type FlowCfmSlr interface {
	Validation
	// msg marshals FlowCfmSlr to protobuf object *otg.FlowCfmSlr
	// and doesn't set defaults
	msg() *otg.FlowCfmSlr
	// setMsg unmarshals FlowCfmSlr from protobuf object *otg.FlowCfmSlr
	// and doesn't set defaults
	setMsg(*otg.FlowCfmSlr) FlowCfmSlr
	// provides marshal interface
	Marshal() marshalFlowCfmSlr
	// provides unmarshal interface
	Unmarshal() unMarshalFlowCfmSlr
	// validate validates FlowCfmSlr
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (FlowCfmSlr, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// SrcMepId returns PatternFlowCfmSlrSrcMepId, set in FlowCfmSlr.
	// PatternFlowCfmSlrSrcMepId is source MEP ID: a conforming SLR copies this value from the SLM it answers (ITU-T G.8013/Y.1731 clause 9.23).
	SrcMepId() PatternFlowCfmSlrSrcMepId
	// SetSrcMepId assigns PatternFlowCfmSlrSrcMepId provided by user to FlowCfmSlr.
	// PatternFlowCfmSlrSrcMepId is source MEP ID: a conforming SLR copies this value from the SLM it answers (ITU-T G.8013/Y.1731 clause 9.23).
	SetSrcMepId(value PatternFlowCfmSlrSrcMepId) FlowCfmSlr
	// HasSrcMepId checks if SrcMepId has been set in FlowCfmSlr
	HasSrcMepId() bool
	// RspMepId returns PatternFlowCfmSlrRspMepId, set in FlowCfmSlr.
	// PatternFlowCfmSlrRspMepId is responder MEP ID: identifier (1-8191, IEEE 802.1Q-2018 Clause 19.2) of the MEP that transmits the SLR. Carried in the 2 octets that are Reserved in the SLM (ITU-T G.8013/Y.1731 clause 9.23).
	RspMepId() PatternFlowCfmSlrRspMepId
	// SetRspMepId assigns PatternFlowCfmSlrRspMepId provided by user to FlowCfmSlr.
	// PatternFlowCfmSlrRspMepId is responder MEP ID: identifier (1-8191, IEEE 802.1Q-2018 Clause 19.2) of the MEP that transmits the SLR. Carried in the 2 octets that are Reserved in the SLM (ITU-T G.8013/Y.1731 clause 9.23).
	SetRspMepId(value PatternFlowCfmSlrRspMepId) FlowCfmSlr
	// HasRspMepId checks if RspMepId has been set in FlowCfmSlr
	HasRspMepId() bool
	// TestId returns PatternFlowCfmSlrTestId, set in FlowCfmSlr.
	// PatternFlowCfmSlrTestId is test ID: a conforming SLR copies this value from the SLM it answers (ITU-T G.8013/Y.1731 clause 9.23).
	TestId() PatternFlowCfmSlrTestId
	// SetTestId assigns PatternFlowCfmSlrTestId provided by user to FlowCfmSlr.
	// PatternFlowCfmSlrTestId is test ID: a conforming SLR copies this value from the SLM it answers (ITU-T G.8013/Y.1731 clause 9.23).
	SetTestId(value PatternFlowCfmSlrTestId) FlowCfmSlr
	// HasTestId checks if TestId has been set in FlowCfmSlr
	HasTestId() bool
	// TxFcf returns PatternFlowCfmSlrTxFcf, set in FlowCfmSlr.
	// PatternFlowCfmSlrTxFcf is txFCf: a conforming SLR copies the originator's SLM TxFCf value so the initiator can correlate near-end loss (ITU-T G.8013/Y.1731 clause 9.23).
	TxFcf() PatternFlowCfmSlrTxFcf
	// SetTxFcf assigns PatternFlowCfmSlrTxFcf provided by user to FlowCfmSlr.
	// PatternFlowCfmSlrTxFcf is txFCf: a conforming SLR copies the originator's SLM TxFCf value so the initiator can correlate near-end loss (ITU-T G.8013/Y.1731 clause 9.23).
	SetTxFcf(value PatternFlowCfmSlrTxFcf) FlowCfmSlr
	// HasTxFcf checks if TxFcf has been set in FlowCfmSlr
	HasTxFcf() bool
	// TxFcb returns PatternFlowCfmSlrTxFcb, set in FlowCfmSlr.
	// PatternFlowCfmSlrTxFcb is txFCb: the responder's cumulative count of SLR frames transmitted up to and including this one, used by the initiator to compute far-end loss (ITU-T G.8013/Y.1731 clause 9.23).
	TxFcb() PatternFlowCfmSlrTxFcb
	// SetTxFcb assigns PatternFlowCfmSlrTxFcb provided by user to FlowCfmSlr.
	// PatternFlowCfmSlrTxFcb is txFCb: the responder's cumulative count of SLR frames transmitted up to and including this one, used by the initiator to compute far-end loss (ITU-T G.8013/Y.1731 clause 9.23).
	SetTxFcb(value PatternFlowCfmSlrTxFcb) FlowCfmSlr
	// HasTxFcb checks if TxFcb has been set in FlowCfmSlr
	HasTxFcb() bool
	// Tlvs returns FlowCfmSlrFlowCfmTlvsIterIter, set in FlowCfmSlr
	Tlvs() FlowCfmSlrFlowCfmTlvsIter
	// AppendEndTlv returns bool, set in FlowCfmSlr.
	AppendEndTlv() bool
	// SetAppendEndTlv assigns bool provided by user to FlowCfmSlr
	SetAppendEndTlv(value bool) FlowCfmSlr
	// HasAppendEndTlv checks if AppendEndTlv has been set in FlowCfmSlr
	HasAppendEndTlv() bool
	setNil()
}

// description is TBD
// SrcMepId returns a PatternFlowCfmSlrSrcMepId
func (obj *flowCfmSlr) SrcMepId() PatternFlowCfmSlrSrcMepId {
	if obj.obj.SrcMepId == nil {
		obj.obj.SrcMepId = NewPatternFlowCfmSlrSrcMepId().msg()
	}
	if obj.srcMepIdHolder == nil {
		obj.srcMepIdHolder = &patternFlowCfmSlrSrcMepId{obj: obj.obj.SrcMepId}
	}
	return obj.srcMepIdHolder
}

// description is TBD
// SrcMepId returns a PatternFlowCfmSlrSrcMepId
func (obj *flowCfmSlr) HasSrcMepId() bool {
	return obj.obj.SrcMepId != nil
}

// description is TBD
// SetSrcMepId sets the PatternFlowCfmSlrSrcMepId value in the FlowCfmSlr object
func (obj *flowCfmSlr) SetSrcMepId(value PatternFlowCfmSlrSrcMepId) FlowCfmSlr {

	obj.srcMepIdHolder = nil
	obj.obj.SrcMepId = value.msg()

	return obj
}

// description is TBD
// RspMepId returns a PatternFlowCfmSlrRspMepId
func (obj *flowCfmSlr) RspMepId() PatternFlowCfmSlrRspMepId {
	if obj.obj.RspMepId == nil {
		obj.obj.RspMepId = NewPatternFlowCfmSlrRspMepId().msg()
	}
	if obj.rspMepIdHolder == nil {
		obj.rspMepIdHolder = &patternFlowCfmSlrRspMepId{obj: obj.obj.RspMepId}
	}
	return obj.rspMepIdHolder
}

// description is TBD
// RspMepId returns a PatternFlowCfmSlrRspMepId
func (obj *flowCfmSlr) HasRspMepId() bool {
	return obj.obj.RspMepId != nil
}

// description is TBD
// SetRspMepId sets the PatternFlowCfmSlrRspMepId value in the FlowCfmSlr object
func (obj *flowCfmSlr) SetRspMepId(value PatternFlowCfmSlrRspMepId) FlowCfmSlr {

	obj.rspMepIdHolder = nil
	obj.obj.RspMepId = value.msg()

	return obj
}

// description is TBD
// TestId returns a PatternFlowCfmSlrTestId
func (obj *flowCfmSlr) TestId() PatternFlowCfmSlrTestId {
	if obj.obj.TestId == nil {
		obj.obj.TestId = NewPatternFlowCfmSlrTestId().msg()
	}
	if obj.testIdHolder == nil {
		obj.testIdHolder = &patternFlowCfmSlrTestId{obj: obj.obj.TestId}
	}
	return obj.testIdHolder
}

// description is TBD
// TestId returns a PatternFlowCfmSlrTestId
func (obj *flowCfmSlr) HasTestId() bool {
	return obj.obj.TestId != nil
}

// description is TBD
// SetTestId sets the PatternFlowCfmSlrTestId value in the FlowCfmSlr object
func (obj *flowCfmSlr) SetTestId(value PatternFlowCfmSlrTestId) FlowCfmSlr {

	obj.testIdHolder = nil
	obj.obj.TestId = value.msg()

	return obj
}

// description is TBD
// TxFcf returns a PatternFlowCfmSlrTxFcf
func (obj *flowCfmSlr) TxFcf() PatternFlowCfmSlrTxFcf {
	if obj.obj.TxFcf == nil {
		obj.obj.TxFcf = NewPatternFlowCfmSlrTxFcf().msg()
	}
	if obj.txFcfHolder == nil {
		obj.txFcfHolder = &patternFlowCfmSlrTxFcf{obj: obj.obj.TxFcf}
	}
	return obj.txFcfHolder
}

// description is TBD
// TxFcf returns a PatternFlowCfmSlrTxFcf
func (obj *flowCfmSlr) HasTxFcf() bool {
	return obj.obj.TxFcf != nil
}

// description is TBD
// SetTxFcf sets the PatternFlowCfmSlrTxFcf value in the FlowCfmSlr object
func (obj *flowCfmSlr) SetTxFcf(value PatternFlowCfmSlrTxFcf) FlowCfmSlr {

	obj.txFcfHolder = nil
	obj.obj.TxFcf = value.msg()

	return obj
}

// description is TBD
// TxFcb returns a PatternFlowCfmSlrTxFcb
func (obj *flowCfmSlr) TxFcb() PatternFlowCfmSlrTxFcb {
	if obj.obj.TxFcb == nil {
		obj.obj.TxFcb = NewPatternFlowCfmSlrTxFcb().msg()
	}
	if obj.txFcbHolder == nil {
		obj.txFcbHolder = &patternFlowCfmSlrTxFcb{obj: obj.obj.TxFcb}
	}
	return obj.txFcbHolder
}

// description is TBD
// TxFcb returns a PatternFlowCfmSlrTxFcb
func (obj *flowCfmSlr) HasTxFcb() bool {
	return obj.obj.TxFcb != nil
}

// description is TBD
// SetTxFcb sets the PatternFlowCfmSlrTxFcb value in the FlowCfmSlr object
func (obj *flowCfmSlr) SetTxFcb(value PatternFlowCfmSlrTxFcb) FlowCfmSlr {

	obj.txFcbHolder = nil
	obj.obj.TxFcb = value.msg()

	return obj
}

// Optional TLVs placed after the SLR fields. A responder normally returns the Data TLV of the SLM it answers, so set the same Data TLV as the SLM to build a realistic reply. Note the default TLV choice is sender_id, so choose data explicitly.
// Tlvs returns a []FlowCfmTlvs
func (obj *flowCfmSlr) Tlvs() FlowCfmSlrFlowCfmTlvsIter {
	if len(obj.obj.Tlvs) == 0 {
		obj.obj.Tlvs = []*otg.FlowCfmTlvs{}
	}
	if obj.tlvsHolder == nil {
		obj.tlvsHolder = newFlowCfmSlrFlowCfmTlvsIter(&obj.obj.Tlvs).setMsg(obj)
	}
	return obj.tlvsHolder
}

type flowCfmSlrFlowCfmTlvsIter struct {
	obj              *flowCfmSlr
	flowCfmTlvsSlice []FlowCfmTlvs
	fieldPtr         *[]*otg.FlowCfmTlvs
}

func newFlowCfmSlrFlowCfmTlvsIter(ptr *[]*otg.FlowCfmTlvs) FlowCfmSlrFlowCfmTlvsIter {
	return &flowCfmSlrFlowCfmTlvsIter{fieldPtr: ptr}
}

type FlowCfmSlrFlowCfmTlvsIter interface {
	setMsg(*flowCfmSlr) FlowCfmSlrFlowCfmTlvsIter
	Items() []FlowCfmTlvs
	Add() FlowCfmTlvs
	Append(items ...FlowCfmTlvs) FlowCfmSlrFlowCfmTlvsIter
	Set(index int, newObj FlowCfmTlvs) FlowCfmSlrFlowCfmTlvsIter
	Clear() FlowCfmSlrFlowCfmTlvsIter
	clearHolderSlice() FlowCfmSlrFlowCfmTlvsIter
	appendHolderSlice(item FlowCfmTlvs) FlowCfmSlrFlowCfmTlvsIter
}

func (obj *flowCfmSlrFlowCfmTlvsIter) setMsg(msg *flowCfmSlr) FlowCfmSlrFlowCfmTlvsIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&flowCfmTlvs{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *flowCfmSlrFlowCfmTlvsIter) Items() []FlowCfmTlvs {
	return obj.flowCfmTlvsSlice
}

func (obj *flowCfmSlrFlowCfmTlvsIter) Add() FlowCfmTlvs {
	newObj := &otg.FlowCfmTlvs{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &flowCfmTlvs{obj: newObj}
	newLibObj.setDefault()
	obj.flowCfmTlvsSlice = append(obj.flowCfmTlvsSlice, newLibObj)
	return newLibObj
}

func (obj *flowCfmSlrFlowCfmTlvsIter) Append(items ...FlowCfmTlvs) FlowCfmSlrFlowCfmTlvsIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.flowCfmTlvsSlice = append(obj.flowCfmTlvsSlice, item)
	}
	return obj
}

func (obj *flowCfmSlrFlowCfmTlvsIter) Set(index int, newObj FlowCfmTlvs) FlowCfmSlrFlowCfmTlvsIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.flowCfmTlvsSlice[index] = newObj
	return obj
}
func (obj *flowCfmSlrFlowCfmTlvsIter) Clear() FlowCfmSlrFlowCfmTlvsIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.FlowCfmTlvs{}
		obj.flowCfmTlvsSlice = []FlowCfmTlvs{}
	}
	return obj
}
func (obj *flowCfmSlrFlowCfmTlvsIter) clearHolderSlice() FlowCfmSlrFlowCfmTlvsIter {
	if len(obj.flowCfmTlvsSlice) > 0 {
		obj.flowCfmTlvsSlice = []FlowCfmTlvs{}
	}
	return obj
}
func (obj *flowCfmSlrFlowCfmTlvsIter) appendHolderSlice(item FlowCfmTlvs) FlowCfmSlrFlowCfmTlvsIter {
	obj.flowCfmTlvsSlice = append(obj.flowCfmTlvsSlice, item)
	return obj
}

// When true, the implementation appends an End TLV (Type 0, IEEE 802.1Q-2018 Table 21-17) after all TLVs in the tlvs list. Set to false only when testing DUT behaviour with a deliberately missing End TLV.
// AppendEndTlv returns a bool
func (obj *flowCfmSlr) AppendEndTlv() bool {

	return *obj.obj.AppendEndTlv

}

// When true, the implementation appends an End TLV (Type 0, IEEE 802.1Q-2018 Table 21-17) after all TLVs in the tlvs list. Set to false only when testing DUT behaviour with a deliberately missing End TLV.
// AppendEndTlv returns a bool
func (obj *flowCfmSlr) HasAppendEndTlv() bool {
	return obj.obj.AppendEndTlv != nil
}

// When true, the implementation appends an End TLV (Type 0, IEEE 802.1Q-2018 Table 21-17) after all TLVs in the tlvs list. Set to false only when testing DUT behaviour with a deliberately missing End TLV.
// SetAppendEndTlv sets the bool value in the FlowCfmSlr object
func (obj *flowCfmSlr) SetAppendEndTlv(value bool) FlowCfmSlr {

	obj.obj.AppendEndTlv = &value
	return obj
}

func (obj *flowCfmSlr) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.SrcMepId != nil {

		obj.SrcMepId().validateObj(vObj, set_default)
	}

	if obj.obj.RspMepId != nil {

		obj.RspMepId().validateObj(vObj, set_default)
	}

	if obj.obj.TestId != nil {

		obj.TestId().validateObj(vObj, set_default)
	}

	if obj.obj.TxFcf != nil {

		obj.TxFcf().validateObj(vObj, set_default)
	}

	if obj.obj.TxFcb != nil {

		obj.TxFcb().validateObj(vObj, set_default)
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

func (obj *flowCfmSlr) setDefault() {
	if obj.obj.AppendEndTlv == nil {
		obj.SetAppendEndTlv(true)
	}

}
