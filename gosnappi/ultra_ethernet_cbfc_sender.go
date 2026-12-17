package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetCbfcSender *****
type ultraEthernetCbfcSender struct {
	validation
	obj                   *otg.UltraEthernetCbfcSender
	marshaller            marshalUltraEthernetCbfcSender
	unMarshaller          unMarshalUltraEthernetCbfcSender
	creditLimitHolder     UltraEthernetCbfcCreditLimit
	ccMessageHolder       UltraEthernetCbfcSenderCcMessage
	virtualChannelsHolder UltraEthernetCbfcSenderUltraEthernetCbfcVcIter
}

func NewUltraEthernetCbfcSender() UltraEthernetCbfcSender {
	obj := ultraEthernetCbfcSender{obj: &otg.UltraEthernetCbfcSender{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetCbfcSender) msg() *otg.UltraEthernetCbfcSender {
	return obj.obj
}

func (obj *ultraEthernetCbfcSender) setMsg(msg *otg.UltraEthernetCbfcSender) UltraEthernetCbfcSender {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetCbfcSender struct {
	obj *ultraEthernetCbfcSender
}

type marshalUltraEthernetCbfcSender interface {
	// ToProto marshals UltraEthernetCbfcSender to protobuf object *otg.UltraEthernetCbfcSender
	ToProto() (*otg.UltraEthernetCbfcSender, error)
	// ToPbText marshals UltraEthernetCbfcSender to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetCbfcSender to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetCbfcSender to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetCbfcSender struct {
	obj *ultraEthernetCbfcSender
}

type unMarshalUltraEthernetCbfcSender interface {
	// FromProto unmarshals UltraEthernetCbfcSender from protobuf object *otg.UltraEthernetCbfcSender
	FromProto(msg *otg.UltraEthernetCbfcSender) (UltraEthernetCbfcSender, error)
	// FromPbText unmarshals UltraEthernetCbfcSender from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetCbfcSender from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetCbfcSender from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetCbfcSender) Marshal() marshalUltraEthernetCbfcSender {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetCbfcSender{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetCbfcSender) Unmarshal() unMarshalUltraEthernetCbfcSender {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetCbfcSender{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetCbfcSender) ToProto() (*otg.UltraEthernetCbfcSender, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetCbfcSender) FromProto(msg *otg.UltraEthernetCbfcSender) (UltraEthernetCbfcSender, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetCbfcSender) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetCbfcSender) FromPbText(value string) error {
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

func (m *marshalultraEthernetCbfcSender) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetCbfcSender) FromYaml(value string) error {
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

func (m *marshalultraEthernetCbfcSender) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetCbfcSender) FromJson(value string) error {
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

func (obj *ultraEthernetCbfcSender) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcSender) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcSender) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetCbfcSender) Clone() (UltraEthernetCbfcSender, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetCbfcSender()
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

func (obj *ultraEthernetCbfcSender) setNil() {
	obj.creditLimitHolder = nil
	obj.ccMessageHolder = nil
	obj.virtualChannelsHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// UltraEthernetCbfcSender is cBFC sender direction configuration.
type UltraEthernetCbfcSender interface {
	Validation
	// msg marshals UltraEthernetCbfcSender to protobuf object *otg.UltraEthernetCbfcSender
	// and doesn't set defaults
	msg() *otg.UltraEthernetCbfcSender
	// setMsg unmarshals UltraEthernetCbfcSender from protobuf object *otg.UltraEthernetCbfcSender
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetCbfcSender) UltraEthernetCbfcSender
	// provides marshal interface
	Marshal() marshalUltraEthernetCbfcSender
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetCbfcSender
	// validate validates UltraEthernetCbfcSender
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetCbfcSender, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// CreditLimit returns UltraEthernetCbfcCreditLimit, set in UltraEthernetCbfcSender.
	// UltraEthernetCbfcCreditLimit is the method used to set CBFC credit limits.
	CreditLimit() UltraEthernetCbfcCreditLimit
	// SetCreditLimit assigns UltraEthernetCbfcCreditLimit provided by user to UltraEthernetCbfcSender.
	// UltraEthernetCbfcCreditLimit is the method used to set CBFC credit limits.
	SetCreditLimit(value UltraEthernetCbfcCreditLimit) UltraEthernetCbfcSender
	// HasCreditLimit checks if CreditLimit has been set in UltraEthernetCbfcSender
	HasCreditLimit() bool
	// CreditSize returns uint32, set in UltraEthernetCbfcSender.
	CreditSize() uint32
	// SetCreditSize assigns uint32 provided by user to UltraEthernetCbfcSender
	SetCreditSize(value uint32) UltraEthernetCbfcSender
	// HasCreditSize checks if CreditSize has been set in UltraEthernetCbfcSender
	HasCreditSize() bool
	// PacketOverhead returns int32, set in UltraEthernetCbfcSender.
	PacketOverhead() int32
	// SetPacketOverhead assigns int32 provided by user to UltraEthernetCbfcSender
	SetPacketOverhead(value int32) UltraEthernetCbfcSender
	// HasPacketOverhead checks if PacketOverhead has been set in UltraEthernetCbfcSender
	HasPacketOverhead() bool
	// ClassifierPrecedence returns []UltraEthernetCbfcSenderClassifierPrecedenceEnum, set in UltraEthernetCbfcSender
	ClassifierPrecedence() []UltraEthernetCbfcSenderClassifierPrecedenceEnum
	// SetClassifierPrecedence assigns []UltraEthernetCbfcSenderClassifierPrecedenceEnum provided by user to UltraEthernetCbfcSender
	SetClassifierPrecedence(value []UltraEthernetCbfcSenderClassifierPrecedenceEnum) UltraEthernetCbfcSender
	// CcMessage returns UltraEthernetCbfcSenderCcMessage, set in UltraEthernetCbfcSender.
	// UltraEthernetCbfcSenderCcMessage is cBFC CC_Update (credit consumed) message configuration. CC_Update messages are
	// periodically generated by the sender to recover credits that may have leaked
	// due to packet drops from link errors.
	CcMessage() UltraEthernetCbfcSenderCcMessage
	// SetCcMessage assigns UltraEthernetCbfcSenderCcMessage provided by user to UltraEthernetCbfcSender.
	// UltraEthernetCbfcSenderCcMessage is cBFC CC_Update (credit consumed) message configuration. CC_Update messages are
	// periodically generated by the sender to recover credits that may have leaked
	// due to packet drops from link errors.
	SetCcMessage(value UltraEthernetCbfcSenderCcMessage) UltraEthernetCbfcSender
	// HasCcMessage checks if CcMessage has been set in UltraEthernetCbfcSender
	HasCcMessage() bool
	// VirtualChannels returns UltraEthernetCbfcSenderUltraEthernetCbfcVcIterIter, set in UltraEthernetCbfcSender
	VirtualChannels() UltraEthernetCbfcSenderUltraEthernetCbfcVcIter
	setNil()
}

// The method used to set credit limits. Mixing the two methods is not allowed.
// CreditLimit returns a UltraEthernetCbfcCreditLimit
func (obj *ultraEthernetCbfcSender) CreditLimit() UltraEthernetCbfcCreditLimit {
	if obj.obj.CreditLimit == nil {
		obj.obj.CreditLimit = NewUltraEthernetCbfcCreditLimit().msg()
	}
	if obj.creditLimitHolder == nil {
		obj.creditLimitHolder = &ultraEthernetCbfcCreditLimit{obj: obj.obj.CreditLimit}
	}
	return obj.creditLimitHolder
}

// The method used to set credit limits. Mixing the two methods is not allowed.
// CreditLimit returns a UltraEthernetCbfcCreditLimit
func (obj *ultraEthernetCbfcSender) HasCreditLimit() bool {
	return obj.obj.CreditLimit != nil
}

// The method used to set credit limits. Mixing the two methods is not allowed.
// SetCreditLimit sets the UltraEthernetCbfcCreditLimit value in the UltraEthernetCbfcSender object
func (obj *ultraEthernetCbfcSender) SetCreditLimit(value UltraEthernetCbfcCreditLimit) UltraEthernetCbfcSender {

	obj.creditLimitHolder = nil
	obj.obj.CreditLimit = value.msg()

	return obj
}

// The number of bytes represented by each credit.
// The specification requires support for 32, 64, 128, 256, 512, 1024 and
// 2048 bytes. The sender's credit_size must be less than
// or equal to the receiver's credit_size. A value the implementation does
// not support is an error.
// CreditSize returns a uint32
func (obj *ultraEthernetCbfcSender) CreditSize() uint32 {

	return *obj.obj.CreditSize

}

// The number of bytes represented by each credit.
// The specification requires support for 32, 64, 128, 256, 512, 1024 and
// 2048 bytes. The sender's credit_size must be less than
// or equal to the receiver's credit_size. A value the implementation does
// not support is an error.
// CreditSize returns a uint32
func (obj *ultraEthernetCbfcSender) HasCreditSize() bool {
	return obj.obj.CreditSize != nil
}

// The number of bytes represented by each credit.
// The specification requires support for 32, 64, 128, 256, 512, 1024 and
// 2048 bytes. The sender's credit_size must be less than
// or equal to the receiver's credit_size. A value the implementation does
// not support is an error.
// SetCreditSize sets the uint32 value in the UltraEthernetCbfcSender object
func (obj *ultraEthernetCbfcSender) SetCreditSize(value uint32) UltraEthernetCbfcSender {

	obj.obj.CreditSize = &value
	return obj
}

// The number of bytes of per-packet overhead in the receiver's input buffer.
// May be negative if part of each packet is not stored in the receiver's
// input buffer (for example if the CRC is stripped before storing). The
// sender's packet_overhead must be greater than or equal to the receiver's
// packet_overhead.
// PacketOverhead returns a int32
func (obj *ultraEthernetCbfcSender) PacketOverhead() int32 {

	return *obj.obj.PacketOverhead

}

// The number of bytes of per-packet overhead in the receiver's input buffer.
// May be negative if part of each packet is not stored in the receiver's
// input buffer (for example if the CRC is stripped before storing). The
// sender's packet_overhead must be greater than or equal to the receiver's
// packet_overhead.
// PacketOverhead returns a int32
func (obj *ultraEthernetCbfcSender) HasPacketOverhead() bool {
	return obj.obj.PacketOverhead != nil
}

// The number of bytes of per-packet overhead in the receiver's input buffer.
// May be negative if part of each packet is not stored in the receiver's
// input buffer (for example if the CRC is stripped before storing). The
// sender's packet_overhead must be greater than or equal to the receiver's
// packet_overhead.
// SetPacketOverhead sets the int32 value in the UltraEthernetCbfcSender object
func (obj *ultraEthernetCbfcSender) SetPacketOverhead(value int32) UltraEthernetCbfcSender {

	obj.obj.PacketOverhead = &value
	return obj
}

type UltraEthernetCbfcSenderClassifierPrecedenceEnum string

// Enum of ClassifierPrecedence on UltraEthernetCbfcSender
var UltraEthernetCbfcSenderClassifierPrecedence = struct {
	VLAN_PCP_DEI UltraEthernetCbfcSenderClassifierPrecedenceEnum
	IPV4_DSCP    UltraEthernetCbfcSenderClassifierPrecedenceEnum
	IPV6_DSCP    UltraEthernetCbfcSenderClassifierPrecedenceEnum
}{
	VLAN_PCP_DEI: UltraEthernetCbfcSenderClassifierPrecedenceEnum("vlan_pcp_dei"),
	IPV4_DSCP:    UltraEthernetCbfcSenderClassifierPrecedenceEnum("ipv4_dscp"),
	IPV6_DSCP:    UltraEthernetCbfcSenderClassifierPrecedenceEnum("ipv6_dscp"),
}

func (obj *ultraEthernetCbfcSender) ClassifierPrecedence() []UltraEthernetCbfcSenderClassifierPrecedenceEnum {
	items := []UltraEthernetCbfcSenderClassifierPrecedenceEnum{}
	for _, item := range obj.obj.ClassifierPrecedence {
		items = append(items, UltraEthernetCbfcSenderClassifierPrecedenceEnum(item.String()))
	}
	return items
}

// The packet header fields used to classify packets into virtual channels,
// in order of precedence. Only the classifiers in this list are active;
// their per-VC values are set in each VC's mapping. When a packet matches
// more than one active classifier, the first one in the list decides its VC
// (UE-Specification-1.1 Section 5.2.5.2, Table 5-14 implementation note).
// Any subset of the classifiers may be used. The sender and receiver of a
// link must use the same classifier_precedence and the same per-VC mapping
// values, so that both assign the same VC to any given packet. When absent,
// [vlan_pcp_dei] is used.
// - vlan_pcp_dei: mac.vlan.pcp_dei of VLAN tagged packets.
// - ipv4_dscp: ip.dscp of IPv4 packets.
// - ipv6_dscp: ip.dscp of IPv6 packets.
// SetClassifierPrecedence sets the []string value in the UltraEthernetCbfcSender object
func (obj *ultraEthernetCbfcSender) SetClassifierPrecedence(value []UltraEthernetCbfcSenderClassifierPrecedenceEnum) UltraEthernetCbfcSender {

	items := []otg.UltraEthernetCbfcSender_ClassifierPrecedence_Enum{}
	for _, item := range value {
		intValue := otg.UltraEthernetCbfcSender_ClassifierPrecedence_Enum_value[string(item)]
		items = append(items, otg.UltraEthernetCbfcSender_ClassifierPrecedence_Enum(intValue))
	}
	obj.obj.ClassifierPrecedence = items
	return obj
}

// CC_Update (credit consumed) message configuration.
// CcMessage returns a UltraEthernetCbfcSenderCcMessage
func (obj *ultraEthernetCbfcSender) CcMessage() UltraEthernetCbfcSenderCcMessage {
	if obj.obj.CcMessage == nil {
		obj.obj.CcMessage = NewUltraEthernetCbfcSenderCcMessage().msg()
	}
	if obj.ccMessageHolder == nil {
		obj.ccMessageHolder = &ultraEthernetCbfcSenderCcMessage{obj: obj.obj.CcMessage}
	}
	return obj.ccMessageHolder
}

// CC_Update (credit consumed) message configuration.
// CcMessage returns a UltraEthernetCbfcSenderCcMessage
func (obj *ultraEthernetCbfcSender) HasCcMessage() bool {
	return obj.obj.CcMessage != nil
}

// CC_Update (credit consumed) message configuration.
// SetCcMessage sets the UltraEthernetCbfcSenderCcMessage value in the UltraEthernetCbfcSender object
func (obj *ultraEthernetCbfcSender) SetCcMessage(value UltraEthernetCbfcSenderCcMessage) UltraEthernetCbfcSender {

	obj.ccMessageHolder = nil
	obj.obj.CcMessage = value.msg()

	return obj
}

// The list of virtual channels (VCs). The position of a VC in the list is its
// VC number (zero based). A maximum of 32 VCs are supported per port. The
// number of VCs that can be configured as lossless is implementation
// specific. An empty or absent list configures no lossless VC: all traffic
// is best effort and no credits are used. An implementation must support at
// least 2 VCs (UE-Specification-1.1, Table 5-27).
// VirtualChannels returns a []UltraEthernetCbfcVc
func (obj *ultraEthernetCbfcSender) VirtualChannels() UltraEthernetCbfcSenderUltraEthernetCbfcVcIter {
	if len(obj.obj.VirtualChannels) == 0 {
		obj.obj.VirtualChannels = []*otg.UltraEthernetCbfcVc{}
	}
	if obj.virtualChannelsHolder == nil {
		obj.virtualChannelsHolder = newUltraEthernetCbfcSenderUltraEthernetCbfcVcIter(&obj.obj.VirtualChannels).setMsg(obj)
	}
	return obj.virtualChannelsHolder
}

type ultraEthernetCbfcSenderUltraEthernetCbfcVcIter struct {
	obj                      *ultraEthernetCbfcSender
	ultraEthernetCbfcVcSlice []UltraEthernetCbfcVc
	fieldPtr                 *[]*otg.UltraEthernetCbfcVc
}

func newUltraEthernetCbfcSenderUltraEthernetCbfcVcIter(ptr *[]*otg.UltraEthernetCbfcVc) UltraEthernetCbfcSenderUltraEthernetCbfcVcIter {
	return &ultraEthernetCbfcSenderUltraEthernetCbfcVcIter{fieldPtr: ptr}
}

type UltraEthernetCbfcSenderUltraEthernetCbfcVcIter interface {
	setMsg(*ultraEthernetCbfcSender) UltraEthernetCbfcSenderUltraEthernetCbfcVcIter
	Items() []UltraEthernetCbfcVc
	Add() UltraEthernetCbfcVc
	Append(items ...UltraEthernetCbfcVc) UltraEthernetCbfcSenderUltraEthernetCbfcVcIter
	Set(index int, newObj UltraEthernetCbfcVc) UltraEthernetCbfcSenderUltraEthernetCbfcVcIter
	Clear() UltraEthernetCbfcSenderUltraEthernetCbfcVcIter
	clearHolderSlice() UltraEthernetCbfcSenderUltraEthernetCbfcVcIter
	appendHolderSlice(item UltraEthernetCbfcVc) UltraEthernetCbfcSenderUltraEthernetCbfcVcIter
}

func (obj *ultraEthernetCbfcSenderUltraEthernetCbfcVcIter) setMsg(msg *ultraEthernetCbfcSender) UltraEthernetCbfcSenderUltraEthernetCbfcVcIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&ultraEthernetCbfcVc{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *ultraEthernetCbfcSenderUltraEthernetCbfcVcIter) Items() []UltraEthernetCbfcVc {
	return obj.ultraEthernetCbfcVcSlice
}

func (obj *ultraEthernetCbfcSenderUltraEthernetCbfcVcIter) Add() UltraEthernetCbfcVc {
	newObj := &otg.UltraEthernetCbfcVc{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &ultraEthernetCbfcVc{obj: newObj}
	newLibObj.setDefault()
	obj.ultraEthernetCbfcVcSlice = append(obj.ultraEthernetCbfcVcSlice, newLibObj)
	return newLibObj
}

func (obj *ultraEthernetCbfcSenderUltraEthernetCbfcVcIter) Append(items ...UltraEthernetCbfcVc) UltraEthernetCbfcSenderUltraEthernetCbfcVcIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.ultraEthernetCbfcVcSlice = append(obj.ultraEthernetCbfcVcSlice, item)
	}
	return obj
}

func (obj *ultraEthernetCbfcSenderUltraEthernetCbfcVcIter) Set(index int, newObj UltraEthernetCbfcVc) UltraEthernetCbfcSenderUltraEthernetCbfcVcIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.ultraEthernetCbfcVcSlice[index] = newObj
	return obj
}
func (obj *ultraEthernetCbfcSenderUltraEthernetCbfcVcIter) Clear() UltraEthernetCbfcSenderUltraEthernetCbfcVcIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.UltraEthernetCbfcVc{}
		obj.ultraEthernetCbfcVcSlice = []UltraEthernetCbfcVc{}
	}
	return obj
}
func (obj *ultraEthernetCbfcSenderUltraEthernetCbfcVcIter) clearHolderSlice() UltraEthernetCbfcSenderUltraEthernetCbfcVcIter {
	if len(obj.ultraEthernetCbfcVcSlice) > 0 {
		obj.ultraEthernetCbfcVcSlice = []UltraEthernetCbfcVc{}
	}
	return obj
}
func (obj *ultraEthernetCbfcSenderUltraEthernetCbfcVcIter) appendHolderSlice(item UltraEthernetCbfcVc) UltraEthernetCbfcSenderUltraEthernetCbfcVcIter {
	obj.ultraEthernetCbfcVcSlice = append(obj.ultraEthernetCbfcVcSlice, item)
	return obj
}

func (obj *ultraEthernetCbfcSender) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.CreditLimit != nil {

		obj.CreditLimit().validateObj(vObj, set_default)
	}

	if obj.obj.CreditSize != nil {

		if *obj.obj.CreditSize < 32 || *obj.obj.CreditSize > 2048 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("32 <= UltraEthernetCbfcSender.CreditSize <= 2048 but Got %d", *obj.obj.CreditSize))
		}

	}

	if obj.obj.PacketOverhead != nil {

		if *obj.obj.PacketOverhead < -16 || *obj.obj.PacketOverhead > 127 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("-16 <= UltraEthernetCbfcSender.PacketOverhead <= 127 but Got %d", *obj.obj.PacketOverhead))
		}

	}

	if obj.obj.CcMessage != nil {

		obj.CcMessage().validateObj(vObj, set_default)
	}

	if len(obj.obj.VirtualChannels) != 0 {

		if set_default {
			obj.VirtualChannels().clearHolderSlice()
			for _, item := range obj.obj.VirtualChannels {
				obj.VirtualChannels().appendHolderSlice(&ultraEthernetCbfcVc{obj: item})
			}
		}
		for _, item := range obj.VirtualChannels().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *ultraEthernetCbfcSender) setDefault() {
	if obj.obj.CreditSize == nil {
		obj.SetCreditSize(64)
	}
	if obj.obj.PacketOverhead == nil {
		obj.SetPacketOverhead(-4)
	}

}
