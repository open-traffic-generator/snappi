package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetCbfcReceiver *****
type ultraEthernetCbfcReceiver struct {
	validation
	obj                   *otg.UltraEthernetCbfcReceiver
	marshaller            marshalUltraEthernetCbfcReceiver
	unMarshaller          unMarshalUltraEthernetCbfcReceiver
	creditLimitHolder     UltraEthernetCbfcCreditLimit
	ccMessageHolder       UltraEthernetCbfcReceiverCcMessage
	virtualChannelsHolder UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter
}

func NewUltraEthernetCbfcReceiver() UltraEthernetCbfcReceiver {
	obj := ultraEthernetCbfcReceiver{obj: &otg.UltraEthernetCbfcReceiver{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetCbfcReceiver) msg() *otg.UltraEthernetCbfcReceiver {
	return obj.obj
}

func (obj *ultraEthernetCbfcReceiver) setMsg(msg *otg.UltraEthernetCbfcReceiver) UltraEthernetCbfcReceiver {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetCbfcReceiver struct {
	obj *ultraEthernetCbfcReceiver
}

type marshalUltraEthernetCbfcReceiver interface {
	// ToProto marshals UltraEthernetCbfcReceiver to protobuf object *otg.UltraEthernetCbfcReceiver
	ToProto() (*otg.UltraEthernetCbfcReceiver, error)
	// ToPbText marshals UltraEthernetCbfcReceiver to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetCbfcReceiver to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetCbfcReceiver to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetCbfcReceiver struct {
	obj *ultraEthernetCbfcReceiver
}

type unMarshalUltraEthernetCbfcReceiver interface {
	// FromProto unmarshals UltraEthernetCbfcReceiver from protobuf object *otg.UltraEthernetCbfcReceiver
	FromProto(msg *otg.UltraEthernetCbfcReceiver) (UltraEthernetCbfcReceiver, error)
	// FromPbText unmarshals UltraEthernetCbfcReceiver from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetCbfcReceiver from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetCbfcReceiver from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetCbfcReceiver) Marshal() marshalUltraEthernetCbfcReceiver {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetCbfcReceiver{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetCbfcReceiver) Unmarshal() unMarshalUltraEthernetCbfcReceiver {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetCbfcReceiver{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetCbfcReceiver) ToProto() (*otg.UltraEthernetCbfcReceiver, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetCbfcReceiver) FromProto(msg *otg.UltraEthernetCbfcReceiver) (UltraEthernetCbfcReceiver, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetCbfcReceiver) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetCbfcReceiver) FromPbText(value string) error {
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

func (m *marshalultraEthernetCbfcReceiver) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetCbfcReceiver) FromYaml(value string) error {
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

func (m *marshalultraEthernetCbfcReceiver) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetCbfcReceiver) FromJson(value string) error {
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

func (obj *ultraEthernetCbfcReceiver) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcReceiver) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcReceiver) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetCbfcReceiver) Clone() (UltraEthernetCbfcReceiver, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetCbfcReceiver()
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

func (obj *ultraEthernetCbfcReceiver) setNil() {
	obj.creditLimitHolder = nil
	obj.ccMessageHolder = nil
	obj.virtualChannelsHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// UltraEthernetCbfcReceiver is cBFC receiver direction configuration.
type UltraEthernetCbfcReceiver interface {
	Validation
	// msg marshals UltraEthernetCbfcReceiver to protobuf object *otg.UltraEthernetCbfcReceiver
	// and doesn't set defaults
	msg() *otg.UltraEthernetCbfcReceiver
	// setMsg unmarshals UltraEthernetCbfcReceiver from protobuf object *otg.UltraEthernetCbfcReceiver
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetCbfcReceiver) UltraEthernetCbfcReceiver
	// provides marshal interface
	Marshal() marshalUltraEthernetCbfcReceiver
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetCbfcReceiver
	// validate validates UltraEthernetCbfcReceiver
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetCbfcReceiver, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// CreditLimit returns UltraEthernetCbfcCreditLimit, set in UltraEthernetCbfcReceiver.
	// UltraEthernetCbfcCreditLimit is the method used to set CBFC credit limits.
	CreditLimit() UltraEthernetCbfcCreditLimit
	// SetCreditLimit assigns UltraEthernetCbfcCreditLimit provided by user to UltraEthernetCbfcReceiver.
	// UltraEthernetCbfcCreditLimit is the method used to set CBFC credit limits.
	SetCreditLimit(value UltraEthernetCbfcCreditLimit) UltraEthernetCbfcReceiver
	// HasCreditLimit checks if CreditLimit has been set in UltraEthernetCbfcReceiver
	HasCreditLimit() bool
	// CreditSize returns uint32, set in UltraEthernetCbfcReceiver.
	CreditSize() uint32
	// SetCreditSize assigns uint32 provided by user to UltraEthernetCbfcReceiver
	SetCreditSize(value uint32) UltraEthernetCbfcReceiver
	// HasCreditSize checks if CreditSize has been set in UltraEthernetCbfcReceiver
	HasCreditSize() bool
	// PacketOverhead returns int32, set in UltraEthernetCbfcReceiver.
	PacketOverhead() int32
	// SetPacketOverhead assigns int32 provided by user to UltraEthernetCbfcReceiver
	SetPacketOverhead(value int32) UltraEthernetCbfcReceiver
	// HasPacketOverhead checks if PacketOverhead has been set in UltraEthernetCbfcReceiver
	HasPacketOverhead() bool
	// ClassifierPrecedence returns []UltraEthernetCbfcReceiverClassifierPrecedenceEnum, set in UltraEthernetCbfcReceiver
	ClassifierPrecedence() []UltraEthernetCbfcReceiverClassifierPrecedenceEnum
	// SetClassifierPrecedence assigns []UltraEthernetCbfcReceiverClassifierPrecedenceEnum provided by user to UltraEthernetCbfcReceiver
	SetClassifierPrecedence(value []UltraEthernetCbfcReceiverClassifierPrecedenceEnum) UltraEthernetCbfcReceiver
	// CcMessage returns UltraEthernetCbfcReceiverCcMessage, set in UltraEthernetCbfcReceiver.
	// UltraEthernetCbfcReceiverCcMessage is cBFC CC_Update (credit consumed) message reception configuration. Each spacing
	// check is made only when its value is set; when a value is absent, that check
	// is not made.
	CcMessage() UltraEthernetCbfcReceiverCcMessage
	// SetCcMessage assigns UltraEthernetCbfcReceiverCcMessage provided by user to UltraEthernetCbfcReceiver.
	// UltraEthernetCbfcReceiverCcMessage is cBFC CC_Update (credit consumed) message reception configuration. Each spacing
	// check is made only when its value is set; when a value is absent, that check
	// is not made.
	SetCcMessage(value UltraEthernetCbfcReceiverCcMessage) UltraEthernetCbfcReceiver
	// HasCcMessage checks if CcMessage has been set in UltraEthernetCbfcReceiver
	HasCcMessage() bool
	// VirtualChannels returns UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIterIter, set in UltraEthernetCbfcReceiver
	VirtualChannels() UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter
	// CfMinTimer returns uint32, set in UltraEthernetCbfcReceiver.
	CfMinTimer() uint32
	// SetCfMinTimer assigns uint32 provided by user to UltraEthernetCbfcReceiver
	SetCfMinTimer(value uint32) UltraEthernetCbfcReceiver
	// HasCfMinTimer checks if CfMinTimer has been set in UltraEthernetCbfcReceiver
	HasCfMinTimer() bool
	// CfMaxTimer returns uint32, set in UltraEthernetCbfcReceiver.
	CfMaxTimer() uint32
	// SetCfMaxTimer assigns uint32 provided by user to UltraEthernetCbfcReceiver
	SetCfMaxTimer(value uint32) UltraEthernetCbfcReceiver
	// HasCfMaxTimer checks if CfMaxTimer has been set in UltraEthernetCbfcReceiver
	HasCfMaxTimer() bool
	setNil()
}

// The method used to set credit limits (UE-Specification-1.1 Section
// 5.2.5.2, Table 5-14). Mixing the two methods is not allowed.
// CreditLimit returns a UltraEthernetCbfcCreditLimit
func (obj *ultraEthernetCbfcReceiver) CreditLimit() UltraEthernetCbfcCreditLimit {
	if obj.obj.CreditLimit == nil {
		obj.obj.CreditLimit = NewUltraEthernetCbfcCreditLimit().msg()
	}
	if obj.creditLimitHolder == nil {
		obj.creditLimitHolder = &ultraEthernetCbfcCreditLimit{obj: obj.obj.CreditLimit}
	}
	return obj.creditLimitHolder
}

// The method used to set credit limits (UE-Specification-1.1 Section
// 5.2.5.2, Table 5-14). Mixing the two methods is not allowed.
// CreditLimit returns a UltraEthernetCbfcCreditLimit
func (obj *ultraEthernetCbfcReceiver) HasCreditLimit() bool {
	return obj.obj.CreditLimit != nil
}

// The method used to set credit limits (UE-Specification-1.1 Section
// 5.2.5.2, Table 5-14). Mixing the two methods is not allowed.
// SetCreditLimit sets the UltraEthernetCbfcCreditLimit value in the UltraEthernetCbfcReceiver object
func (obj *ultraEthernetCbfcReceiver) SetCreditLimit(value UltraEthernetCbfcCreditLimit) UltraEthernetCbfcReceiver {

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
func (obj *ultraEthernetCbfcReceiver) CreditSize() uint32 {

	return *obj.obj.CreditSize

}

// The number of bytes represented by each credit.
// The specification requires support for 32, 64, 128, 256, 512, 1024 and
// 2048 bytes. The sender's credit_size must be less than
// or equal to the receiver's credit_size. A value the implementation does
// not support is an error.
// CreditSize returns a uint32
func (obj *ultraEthernetCbfcReceiver) HasCreditSize() bool {
	return obj.obj.CreditSize != nil
}

// The number of bytes represented by each credit.
// The specification requires support for 32, 64, 128, 256, 512, 1024 and
// 2048 bytes. The sender's credit_size must be less than
// or equal to the receiver's credit_size. A value the implementation does
// not support is an error.
// SetCreditSize sets the uint32 value in the UltraEthernetCbfcReceiver object
func (obj *ultraEthernetCbfcReceiver) SetCreditSize(value uint32) UltraEthernetCbfcReceiver {

	obj.obj.CreditSize = &value
	return obj
}

// The number of bytes of per-packet overhead in the receiver's input buffer.
// May be negative if part of each packet is not stored in the receiver's
// input buffer (for example if the CRC is stripped before storing). The
// sender's packet_overhead must be greater than or equal to the receiver's
// packet_overhead.
// PacketOverhead returns a int32
func (obj *ultraEthernetCbfcReceiver) PacketOverhead() int32 {

	return *obj.obj.PacketOverhead

}

// The number of bytes of per-packet overhead in the receiver's input buffer.
// May be negative if part of each packet is not stored in the receiver's
// input buffer (for example if the CRC is stripped before storing). The
// sender's packet_overhead must be greater than or equal to the receiver's
// packet_overhead.
// PacketOverhead returns a int32
func (obj *ultraEthernetCbfcReceiver) HasPacketOverhead() bool {
	return obj.obj.PacketOverhead != nil
}

// The number of bytes of per-packet overhead in the receiver's input buffer.
// May be negative if part of each packet is not stored in the receiver's
// input buffer (for example if the CRC is stripped before storing). The
// sender's packet_overhead must be greater than or equal to the receiver's
// packet_overhead.
// SetPacketOverhead sets the int32 value in the UltraEthernetCbfcReceiver object
func (obj *ultraEthernetCbfcReceiver) SetPacketOverhead(value int32) UltraEthernetCbfcReceiver {

	obj.obj.PacketOverhead = &value
	return obj
}

type UltraEthernetCbfcReceiverClassifierPrecedenceEnum string

// Enum of ClassifierPrecedence on UltraEthernetCbfcReceiver
var UltraEthernetCbfcReceiverClassifierPrecedence = struct {
	VLAN_PCP_DEI UltraEthernetCbfcReceiverClassifierPrecedenceEnum
	IPV4_DSCP    UltraEthernetCbfcReceiverClassifierPrecedenceEnum
	IPV6_DSCP    UltraEthernetCbfcReceiverClassifierPrecedenceEnum
}{
	VLAN_PCP_DEI: UltraEthernetCbfcReceiverClassifierPrecedenceEnum("vlan_pcp_dei"),
	IPV4_DSCP:    UltraEthernetCbfcReceiverClassifierPrecedenceEnum("ipv4_dscp"),
	IPV6_DSCP:    UltraEthernetCbfcReceiverClassifierPrecedenceEnum("ipv6_dscp"),
}

func (obj *ultraEthernetCbfcReceiver) ClassifierPrecedence() []UltraEthernetCbfcReceiverClassifierPrecedenceEnum {
	items := []UltraEthernetCbfcReceiverClassifierPrecedenceEnum{}
	for _, item := range obj.obj.ClassifierPrecedence {
		items = append(items, UltraEthernetCbfcReceiverClassifierPrecedenceEnum(item.String()))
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
// SetClassifierPrecedence sets the []string value in the UltraEthernetCbfcReceiver object
func (obj *ultraEthernetCbfcReceiver) SetClassifierPrecedence(value []UltraEthernetCbfcReceiverClassifierPrecedenceEnum) UltraEthernetCbfcReceiver {

	items := []otg.UltraEthernetCbfcReceiver_ClassifierPrecedence_Enum{}
	for _, item := range value {
		intValue := otg.UltraEthernetCbfcReceiver_ClassifierPrecedence_Enum_value[string(item)]
		items = append(items, otg.UltraEthernetCbfcReceiver_ClassifierPrecedence_Enum(intValue))
	}
	obj.obj.ClassifierPrecedence = items
	return obj
}

// CC_Update (credit consumed) message reception configuration.
// CcMessage returns a UltraEthernetCbfcReceiverCcMessage
func (obj *ultraEthernetCbfcReceiver) CcMessage() UltraEthernetCbfcReceiverCcMessage {
	if obj.obj.CcMessage == nil {
		obj.obj.CcMessage = NewUltraEthernetCbfcReceiverCcMessage().msg()
	}
	if obj.ccMessageHolder == nil {
		obj.ccMessageHolder = &ultraEthernetCbfcReceiverCcMessage{obj: obj.obj.CcMessage}
	}
	return obj.ccMessageHolder
}

// CC_Update (credit consumed) message reception configuration.
// CcMessage returns a UltraEthernetCbfcReceiverCcMessage
func (obj *ultraEthernetCbfcReceiver) HasCcMessage() bool {
	return obj.obj.CcMessage != nil
}

// CC_Update (credit consumed) message reception configuration.
// SetCcMessage sets the UltraEthernetCbfcReceiverCcMessage value in the UltraEthernetCbfcReceiver object
func (obj *ultraEthernetCbfcReceiver) SetCcMessage(value UltraEthernetCbfcReceiverCcMessage) UltraEthernetCbfcReceiver {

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
// VirtualChannels returns a []UltraEthernetCbfcReceiverVc
func (obj *ultraEthernetCbfcReceiver) VirtualChannels() UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter {
	if len(obj.obj.VirtualChannels) == 0 {
		obj.obj.VirtualChannels = []*otg.UltraEthernetCbfcReceiverVc{}
	}
	if obj.virtualChannelsHolder == nil {
		obj.virtualChannelsHolder = newUltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter(&obj.obj.VirtualChannels).setMsg(obj)
	}
	return obj.virtualChannelsHolder
}

type ultraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter struct {
	obj                              *ultraEthernetCbfcReceiver
	ultraEthernetCbfcReceiverVcSlice []UltraEthernetCbfcReceiverVc
	fieldPtr                         *[]*otg.UltraEthernetCbfcReceiverVc
}

func newUltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter(ptr *[]*otg.UltraEthernetCbfcReceiverVc) UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter {
	return &ultraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter{fieldPtr: ptr}
}

type UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter interface {
	setMsg(*ultraEthernetCbfcReceiver) UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter
	Items() []UltraEthernetCbfcReceiverVc
	Add() UltraEthernetCbfcReceiverVc
	Append(items ...UltraEthernetCbfcReceiverVc) UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter
	Set(index int, newObj UltraEthernetCbfcReceiverVc) UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter
	Clear() UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter
	clearHolderSlice() UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter
	appendHolderSlice(item UltraEthernetCbfcReceiverVc) UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter
}

func (obj *ultraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter) setMsg(msg *ultraEthernetCbfcReceiver) UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&ultraEthernetCbfcReceiverVc{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *ultraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter) Items() []UltraEthernetCbfcReceiverVc {
	return obj.ultraEthernetCbfcReceiverVcSlice
}

func (obj *ultraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter) Add() UltraEthernetCbfcReceiverVc {
	newObj := &otg.UltraEthernetCbfcReceiverVc{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &ultraEthernetCbfcReceiverVc{obj: newObj}
	newLibObj.setDefault()
	obj.ultraEthernetCbfcReceiverVcSlice = append(obj.ultraEthernetCbfcReceiverVcSlice, newLibObj)
	return newLibObj
}

func (obj *ultraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter) Append(items ...UltraEthernetCbfcReceiverVc) UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.ultraEthernetCbfcReceiverVcSlice = append(obj.ultraEthernetCbfcReceiverVcSlice, item)
	}
	return obj
}

func (obj *ultraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter) Set(index int, newObj UltraEthernetCbfcReceiverVc) UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.ultraEthernetCbfcReceiverVcSlice[index] = newObj
	return obj
}
func (obj *ultraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter) Clear() UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.UltraEthernetCbfcReceiverVc{}
		obj.ultraEthernetCbfcReceiverVcSlice = []UltraEthernetCbfcReceiverVc{}
	}
	return obj
}
func (obj *ultraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter) clearHolderSlice() UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter {
	if len(obj.ultraEthernetCbfcReceiverVcSlice) > 0 {
		obj.ultraEthernetCbfcReceiverVcSlice = []UltraEthernetCbfcReceiverVc{}
	}
	return obj
}
func (obj *ultraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter) appendHolderSlice(item UltraEthernetCbfcReceiverVc) UltraEthernetCbfcReceiverUltraEthernetCbfcReceiverVcIter {
	obj.ultraEthernetCbfcReceiverVcSlice = append(obj.ultraEthernetCbfcReceiverVcSlice, item)
	return obj
}

// The minimum spacing, in bytes of wire time, between successive CF_Update
// CtlOS transmitted by this receiver. Guarantees a minimum spacing so that
// minimal bandwidth overhead is used for these messages. The specification
// (UE-Specification-1.1, Table 5-27) requires CF_min_timer of at least 800
// bytes of wire time; an implementation may enforce a higher floor.
// CfMinTimer returns a uint32
func (obj *ultraEthernetCbfcReceiver) CfMinTimer() uint32 {

	return *obj.obj.CfMinTimer

}

// The minimum spacing, in bytes of wire time, between successive CF_Update
// CtlOS transmitted by this receiver. Guarantees a minimum spacing so that
// minimal bandwidth overhead is used for these messages. The specification
// (UE-Specification-1.1, Table 5-27) requires CF_min_timer of at least 800
// bytes of wire time; an implementation may enforce a higher floor.
// CfMinTimer returns a uint32
func (obj *ultraEthernetCbfcReceiver) HasCfMinTimer() bool {
	return obj.obj.CfMinTimer != nil
}

// The minimum spacing, in bytes of wire time, between successive CF_Update
// CtlOS transmitted by this receiver. Guarantees a minimum spacing so that
// minimal bandwidth overhead is used for these messages. The specification
// (UE-Specification-1.1, Table 5-27) requires CF_min_timer of at least 800
// bytes of wire time; an implementation may enforce a higher floor.
// SetCfMinTimer sets the uint32 value in the UltraEthernetCbfcReceiver object
func (obj *ultraEthernetCbfcReceiver) SetCfMinTimer(value uint32) UltraEthernetCbfcReceiver {

	obj.obj.CfMinTimer = &value
	return obj
}

// The maximum spacing, in bytes of wire time, between successive CF_Update
// CtlOS transmitted by this receiver. Used to periodically refresh the
// credit freed values in case a previous CF_Update was lost. Applies to all
// VCs; a per-VC CF_max_timer[x] (Table 5-27) is not modeled.
// CfMaxTimer returns a uint32
func (obj *ultraEthernetCbfcReceiver) CfMaxTimer() uint32 {

	return *obj.obj.CfMaxTimer

}

// The maximum spacing, in bytes of wire time, between successive CF_Update
// CtlOS transmitted by this receiver. Used to periodically refresh the
// credit freed values in case a previous CF_Update was lost. Applies to all
// VCs; a per-VC CF_max_timer[x] (Table 5-27) is not modeled.
// CfMaxTimer returns a uint32
func (obj *ultraEthernetCbfcReceiver) HasCfMaxTimer() bool {
	return obj.obj.CfMaxTimer != nil
}

// The maximum spacing, in bytes of wire time, between successive CF_Update
// CtlOS transmitted by this receiver. Used to periodically refresh the
// credit freed values in case a previous CF_Update was lost. Applies to all
// VCs; a per-VC CF_max_timer[x] (Table 5-27) is not modeled.
// SetCfMaxTimer sets the uint32 value in the UltraEthernetCbfcReceiver object
func (obj *ultraEthernetCbfcReceiver) SetCfMaxTimer(value uint32) UltraEthernetCbfcReceiver {

	obj.obj.CfMaxTimer = &value
	return obj
}

func (obj *ultraEthernetCbfcReceiver) validateObj(vObj *validation, set_default bool) {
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
				fmt.Sprintf("32 <= UltraEthernetCbfcReceiver.CreditSize <= 2048 but Got %d", *obj.obj.CreditSize))
		}

	}

	if obj.obj.PacketOverhead != nil {

		if *obj.obj.PacketOverhead < -16 || *obj.obj.PacketOverhead > 127 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("-16 <= UltraEthernetCbfcReceiver.PacketOverhead <= 127 but Got %d", *obj.obj.PacketOverhead))
		}

	}

	if obj.obj.CcMessage != nil {

		obj.CcMessage().validateObj(vObj, set_default)
	}

	if len(obj.obj.VirtualChannels) != 0 {

		if set_default {
			obj.VirtualChannels().clearHolderSlice()
			for _, item := range obj.obj.VirtualChannels {
				obj.VirtualChannels().appendHolderSlice(&ultraEthernetCbfcReceiverVc{obj: item})
			}
		}
		for _, item := range obj.VirtualChannels().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if obj.obj.CfMinTimer != nil {

		if *obj.obj.CfMinTimer < 800 || *obj.obj.CfMinTimer > 131072 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("800 <= UltraEthernetCbfcReceiver.CfMinTimer <= 131072 but Got %d", *obj.obj.CfMinTimer))
		}

	}

	if obj.obj.CfMaxTimer != nil {

		if *obj.obj.CfMaxTimer < 16384 || *obj.obj.CfMaxTimer > 1048576 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("16384 <= UltraEthernetCbfcReceiver.CfMaxTimer <= 1048576 but Got %d", *obj.obj.CfMaxTimer))
		}

	}

}

func (obj *ultraEthernetCbfcReceiver) setDefault() {
	if obj.obj.CreditSize == nil {
		obj.SetCreditSize(64)
	}
	if obj.obj.PacketOverhead == nil {
		obj.SetPacketOverhead(-4)
	}
	if obj.obj.CfMinTimer == nil {
		obj.SetCfMinTimer(800)
	}
	if obj.obj.CfMaxTimer == nil {
		obj.SetCfMaxTimer(65536)
	}

}
