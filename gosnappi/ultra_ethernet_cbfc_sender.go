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
	// Mapping returns UltraEthernetCbfcSenderMappingEnum, set in UltraEthernetCbfcSender
	Mapping() UltraEthernetCbfcSenderMappingEnum
	// SetMapping assigns UltraEthernetCbfcSenderMappingEnum provided by user to UltraEthernetCbfcSender
	SetMapping(value UltraEthernetCbfcSenderMappingEnum) UltraEthernetCbfcSender
	// HasMapping checks if Mapping has been set in UltraEthernetCbfcSender
	HasMapping() bool
	// Priority returns UltraEthernetCbfcSenderPriorityEnum, set in UltraEthernetCbfcSender
	Priority() UltraEthernetCbfcSenderPriorityEnum
	// SetPriority assigns UltraEthernetCbfcSenderPriorityEnum provided by user to UltraEthernetCbfcSender
	SetPriority(value UltraEthernetCbfcSenderPriorityEnum) UltraEthernetCbfcSender
	// HasPriority checks if Priority has been set in UltraEthernetCbfcSender
	HasPriority() bool
	// EsunEtherType returns uint32, set in UltraEthernetCbfcSender.
	EsunEtherType() uint32
	// SetEsunEtherType assigns uint32 provided by user to UltraEthernetCbfcSender
	SetEsunEtherType(value uint32) UltraEthernetCbfcSender
	// HasEsunEtherType checks if EsunEtherType has been set in UltraEthernetCbfcSender
	HasEsunEtherType() bool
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

type UltraEthernetCbfcSenderMappingEnum string

// Enum of Mapping on UltraEthernetCbfcSender
var UltraEthernetCbfcSenderMapping = struct {
	VLAN_PCP_DEI               UltraEthernetCbfcSenderMappingEnum
	IPV4_DSCP                  UltraEthernetCbfcSenderMappingEnum
	IPV6_DSCP                  UltraEthernetCbfcSenderMappingEnum
	VLAN_PCP_DEI_AND_IPV4_DSCP UltraEthernetCbfcSenderMappingEnum
	VLAN_PCP_DEI_AND_IPV6_DSCP UltraEthernetCbfcSenderMappingEnum
	ESUN_COS                   UltraEthernetCbfcSenderMappingEnum
	VLAN_PCP_DEI_AND_ESUN_COS  UltraEthernetCbfcSenderMappingEnum
}{
	VLAN_PCP_DEI:               UltraEthernetCbfcSenderMappingEnum("vlan_pcp_dei"),
	IPV4_DSCP:                  UltraEthernetCbfcSenderMappingEnum("ipv4_dscp"),
	IPV6_DSCP:                  UltraEthernetCbfcSenderMappingEnum("ipv6_dscp"),
	VLAN_PCP_DEI_AND_IPV4_DSCP: UltraEthernetCbfcSenderMappingEnum("vlan_pcp_dei_and_ipv4_dscp"),
	VLAN_PCP_DEI_AND_IPV6_DSCP: UltraEthernetCbfcSenderMappingEnum("vlan_pcp_dei_and_ipv6_dscp"),
	ESUN_COS:                   UltraEthernetCbfcSenderMappingEnum("esun_cos"),
	VLAN_PCP_DEI_AND_ESUN_COS:  UltraEthernetCbfcSenderMappingEnum("vlan_pcp_dei_and_esun_cos"),
}

func (obj *ultraEthernetCbfcSender) Mapping() UltraEthernetCbfcSenderMappingEnum {
	return UltraEthernetCbfcSenderMappingEnum(obj.obj.Mapping.Enum().String())
}

// The packet header field(s) used to classify packets into virtual channels.
// The mac.vlan.pcp_dei classifier may be used on its own or combined with
// one of the IPv4 ip.dscp, IPv6 ip.dscp or ESUN CoS classifiers; the IPv4
// ip.dscp, IPv6 ip.dscp and ESUN CoS classifiers cannot be combined with
// each other. ESUN CoS is the 3-bit class of service field of the OCP
// Ethernet for Scale-Up Networking (ESUN) header, identified by
// esun_ether_type.
// Mapping returns a string
func (obj *ultraEthernetCbfcSender) HasMapping() bool {
	return obj.obj.Mapping != nil
}

func (obj *ultraEthernetCbfcSender) SetMapping(value UltraEthernetCbfcSenderMappingEnum) UltraEthernetCbfcSender {
	intValue, ok := otg.UltraEthernetCbfcSender_Mapping_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetCbfcSenderMappingEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetCbfcSender_Mapping_Enum(intValue)
	obj.obj.Mapping = &enumValue

	return obj
}

type UltraEthernetCbfcSenderPriorityEnum string

// Enum of Priority on UltraEthernetCbfcSender
var UltraEthernetCbfcSenderPriority = struct {
	VLAN_PCP_DEI UltraEthernetCbfcSenderPriorityEnum
	IPV4_DSCP    UltraEthernetCbfcSenderPriorityEnum
	IPV6_DSCP    UltraEthernetCbfcSenderPriorityEnum
	ESUN_COS     UltraEthernetCbfcSenderPriorityEnum
}{
	VLAN_PCP_DEI: UltraEthernetCbfcSenderPriorityEnum("vlan_pcp_dei"),
	IPV4_DSCP:    UltraEthernetCbfcSenderPriorityEnum("ipv4_dscp"),
	IPV6_DSCP:    UltraEthernetCbfcSenderPriorityEnum("ipv6_dscp"),
	ESUN_COS:     UltraEthernetCbfcSenderPriorityEnum("esun_cos"),
}

func (obj *ultraEthernetCbfcSender) Priority() UltraEthernetCbfcSenderPriorityEnum {
	return UltraEthernetCbfcSenderPriorityEnum(obj.obj.Priority.Enum().String())
}

// The packet header field that takes precedence when a packet matches more
// than one active classifier while mapping it to a virtual channel.
// Priority returns a string
func (obj *ultraEthernetCbfcSender) HasPriority() bool {
	return obj.obj.Priority != nil
}

func (obj *ultraEthernetCbfcSender) SetPriority(value UltraEthernetCbfcSenderPriorityEnum) UltraEthernetCbfcSender {
	intValue, ok := otg.UltraEthernetCbfcSender_Priority_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetCbfcSenderPriorityEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetCbfcSender_Priority_Enum(intValue)
	obj.obj.Priority = &enumValue

	return obj
}

// The EtherType that identifies the ESUN header. Used only when mapping
// includes esun_cos. Must not be the EtherType of another protocol carried on
// the link (for example IPv4, IPv6, VLAN or MAC Control). The sender's and
// receiver's esun_ether_type must be equal.
// EsunEtherType returns a uint32
func (obj *ultraEthernetCbfcSender) EsunEtherType() uint32 {

	return *obj.obj.EsunEtherType

}

// The EtherType that identifies the ESUN header. Used only when mapping
// includes esun_cos. Must not be the EtherType of another protocol carried on
// the link (for example IPv4, IPv6, VLAN or MAC Control). The sender's and
// receiver's esun_ether_type must be equal.
// EsunEtherType returns a uint32
func (obj *ultraEthernetCbfcSender) HasEsunEtherType() bool {
	return obj.obj.EsunEtherType != nil
}

// The EtherType that identifies the ESUN header. Used only when mapping
// includes esun_cos. Must not be the EtherType of another protocol carried on
// the link (for example IPv4, IPv6, VLAN or MAC Control). The sender's and
// receiver's esun_ether_type must be equal.
// SetEsunEtherType sets the uint32 value in the UltraEthernetCbfcSender object
func (obj *ultraEthernetCbfcSender) SetEsunEtherType(value uint32) UltraEthernetCbfcSender {

	obj.obj.EsunEtherType = &value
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
// specific.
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

	if obj.obj.EsunEtherType != nil {

		if *obj.obj.EsunEtherType < 1536 || *obj.obj.EsunEtherType > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1536 <= UltraEthernetCbfcSender.EsunEtherType <= 65535 but Got %d", *obj.obj.EsunEtherType))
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
	if obj.obj.Mapping == nil {
		obj.SetMapping(UltraEthernetCbfcSenderMapping.VLAN_PCP_DEI)

	}
	if obj.obj.Priority == nil {
		obj.SetPriority(UltraEthernetCbfcSenderPriority.VLAN_PCP_DEI)

	}
	if obj.obj.EsunEtherType == nil {
		obj.SetEsunEtherType(65535)
	}

}
