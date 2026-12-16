package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv6SourceRange *****
type pimIpv6SourceRange struct {
	validation
	obj          *otg.PimIpv6SourceRange
	marshaller   marshalPimIpv6SourceRange
	unMarshaller unMarshalPimIpv6SourceRange
}

func NewPimIpv6SourceRange() PimIpv6SourceRange {
	obj := pimIpv6SourceRange{obj: &otg.PimIpv6SourceRange{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv6SourceRange) msg() *otg.PimIpv6SourceRange {
	return obj.obj
}

func (obj *pimIpv6SourceRange) setMsg(msg *otg.PimIpv6SourceRange) PimIpv6SourceRange {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv6SourceRange struct {
	obj *pimIpv6SourceRange
}

type marshalPimIpv6SourceRange interface {
	// ToProto marshals PimIpv6SourceRange to protobuf object *otg.PimIpv6SourceRange
	ToProto() (*otg.PimIpv6SourceRange, error)
	// ToPbText marshals PimIpv6SourceRange to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv6SourceRange to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv6SourceRange to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv6SourceRange struct {
	obj *pimIpv6SourceRange
}

type unMarshalPimIpv6SourceRange interface {
	// FromProto unmarshals PimIpv6SourceRange from protobuf object *otg.PimIpv6SourceRange
	FromProto(msg *otg.PimIpv6SourceRange) (PimIpv6SourceRange, error)
	// FromPbText unmarshals PimIpv6SourceRange from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv6SourceRange from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv6SourceRange from JSON text
	FromJson(value string) error
}

func (obj *pimIpv6SourceRange) Marshal() marshalPimIpv6SourceRange {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv6SourceRange{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv6SourceRange) Unmarshal() unMarshalPimIpv6SourceRange {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv6SourceRange{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv6SourceRange) ToProto() (*otg.PimIpv6SourceRange, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv6SourceRange) FromProto(msg *otg.PimIpv6SourceRange) (PimIpv6SourceRange, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv6SourceRange) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv6SourceRange) FromPbText(value string) error {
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

func (m *marshalpimIpv6SourceRange) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv6SourceRange) FromYaml(value string) error {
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

func (m *marshalpimIpv6SourceRange) ToJson() (string, error) {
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

func (m *unMarshalpimIpv6SourceRange) FromJson(value string) error {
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

func (obj *pimIpv6SourceRange) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv6SourceRange) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv6SourceRange) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv6SourceRange) Clone() (PimIpv6SourceRange, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv6SourceRange()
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

// PimIpv6SourceRange is a range of IPv6 multicast sources behind this router. The router acts as the Designated Router of the sources: it sends PIM Register messages with the encapsulated data packet, or Null-Register messages, to the RP of each group, and stops sending data when it receives a Register-Stop (RFC 7761 Sections 4.4.1 and 4.4.2). A Null-Register is also sent for each (S,G) during the Register_Probe_Time before the Register-Stop timer ends. Flow endpoint: the range can be named in tx_names of a flow. The name selects the port of the interface that carries the range. Nothing is taken from the range into the packet headers: set the source and destination IP addresses and the Ethernet destination of the flow explicitly. For a multicast group the Ethernet destination is 33:33 followed by the low 32 bits of the group (RFC 2464 Section 7). The multicast data that this router encapsulates in Register messages is generated by the router itself, it is not a flow.
type PimIpv6SourceRange interface {
	Validation
	// msg marshals PimIpv6SourceRange to protobuf object *otg.PimIpv6SourceRange
	// and doesn't set defaults
	msg() *otg.PimIpv6SourceRange
	// setMsg unmarshals PimIpv6SourceRange from protobuf object *otg.PimIpv6SourceRange
	// and doesn't set defaults
	setMsg(*otg.PimIpv6SourceRange) PimIpv6SourceRange
	// provides marshal interface
	Marshal() marshalPimIpv6SourceRange
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv6SourceRange
	// validate validates PimIpv6SourceRange
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv6SourceRange, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in PimIpv6SourceRange.
	Name() string
	// SetName assigns string provided by user to PimIpv6SourceRange
	SetName(value string) PimIpv6SourceRange
	// RpAddress returns string, set in PimIpv6SourceRange.
	RpAddress() string
	// SetRpAddress assigns string provided by user to PimIpv6SourceRange
	SetRpAddress(value string) PimIpv6SourceRange
	// GroupAddress returns string, set in PimIpv6SourceRange.
	GroupAddress() string
	// SetGroupAddress assigns string provided by user to PimIpv6SourceRange
	SetGroupAddress(value string) PimIpv6SourceRange
	// HasGroupAddress checks if GroupAddress has been set in PimIpv6SourceRange
	HasGroupAddress() bool
	// GroupCount returns uint32, set in PimIpv6SourceRange.
	GroupCount() uint32
	// SetGroupCount assigns uint32 provided by user to PimIpv6SourceRange
	SetGroupCount(value uint32) PimIpv6SourceRange
	// HasGroupCount checks if GroupCount has been set in PimIpv6SourceRange
	HasGroupCount() bool
	// SourceAddress returns string, set in PimIpv6SourceRange.
	SourceAddress() string
	// SetSourceAddress assigns string provided by user to PimIpv6SourceRange
	SetSourceAddress(value string) PimIpv6SourceRange
	// HasSourceAddress checks if SourceAddress has been set in PimIpv6SourceRange
	HasSourceAddress() bool
	// SourceCount returns uint32, set in PimIpv6SourceRange.
	SourceCount() uint32
	// SetSourceCount assigns uint32 provided by user to PimIpv6SourceRange
	SetSourceCount(value uint32) PimIpv6SourceRange
	// HasSourceCount checks if SourceCount has been set in PimIpv6SourceRange
	HasSourceCount() bool
	// GroupSourceMapping returns PimIpv6SourceRangeGroupSourceMappingEnum, set in PimIpv6SourceRange
	GroupSourceMapping() PimIpv6SourceRangeGroupSourceMappingEnum
	// SetGroupSourceMapping assigns PimIpv6SourceRangeGroupSourceMappingEnum provided by user to PimIpv6SourceRange
	SetGroupSourceMapping(value PimIpv6SourceRangeGroupSourceMappingEnum) PimIpv6SourceRange
	// HasGroupSourceMapping checks if GroupSourceMapping has been set in PimIpv6SourceRange
	HasGroupSourceMapping() bool
	// SendNullRegisterFirst returns bool, set in PimIpv6SourceRange.
	SendNullRegisterFirst() bool
	// SetSendNullRegisterFirst assigns bool provided by user to PimIpv6SourceRange
	SetSendNullRegisterFirst(value bool) PimIpv6SourceRange
	// HasSendNullRegisterFirst checks if SendNullRegisterFirst has been set in PimIpv6SourceRange
	HasSendNullRegisterFirst() bool
	// RegisterDataLength returns uint32, set in PimIpv6SourceRange.
	RegisterDataLength() uint32
	// SetRegisterDataLength assigns uint32 provided by user to PimIpv6SourceRange
	SetRegisterDataLength(value uint32) PimIpv6SourceRange
	// HasRegisterDataLength checks if RegisterDataLength has been set in PimIpv6SourceRange
	HasRegisterDataLength() bool
	// UdpSourcePort returns uint32, set in PimIpv6SourceRange.
	UdpSourcePort() uint32
	// SetUdpSourcePort assigns uint32 provided by user to PimIpv6SourceRange
	SetUdpSourcePort(value uint32) PimIpv6SourceRange
	// HasUdpSourcePort checks if UdpSourcePort has been set in PimIpv6SourceRange
	HasUdpSourcePort() bool
	// UdpDestinationPort returns uint32, set in PimIpv6SourceRange.
	UdpDestinationPort() uint32
	// SetUdpDestinationPort assigns uint32 provided by user to PimIpv6SourceRange
	SetUdpDestinationPort(value uint32) PimIpv6SourceRange
	// HasUdpDestinationPort checks if UdpDestinationPort has been set in PimIpv6SourceRange
	HasUdpDestinationPort() bool
	// RegisterSuppressionTime returns uint32, set in PimIpv6SourceRange.
	RegisterSuppressionTime() uint32
	// SetRegisterSuppressionTime assigns uint32 provided by user to PimIpv6SourceRange
	SetRegisterSuppressionTime(value uint32) PimIpv6SourceRange
	// HasRegisterSuppressionTime checks if RegisterSuppressionTime has been set in PimIpv6SourceRange
	HasRegisterSuppressionTime() bool
	// RegisterProbeTime returns uint32, set in PimIpv6SourceRange.
	RegisterProbeTime() uint32
	// SetRegisterProbeTime assigns uint32 provided by user to PimIpv6SourceRange
	SetRegisterProbeTime(value uint32) PimIpv6SourceRange
	// HasRegisterProbeTime checks if RegisterProbeTime has been set in PimIpv6SourceRange
	HasRegisterProbeTime() bool
}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// Name returns a string
func (obj *pimIpv6SourceRange) Name() string {

	return *obj.obj.Name

}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// SetName sets the string value in the PimIpv6SourceRange object
func (obj *pimIpv6SourceRange) SetName(value string) PimIpv6SourceRange {

	obj.obj.Name = &value
	return obj
}

// The address of the Rendezvous Point to which the Register messages are sent (RFC 7761 Section 4.4.1). It is a unicast address, and the same RP is used for every group of the range.
// RpAddress returns a string
func (obj *pimIpv6SourceRange) RpAddress() string {

	return *obj.obj.RpAddress

}

// The address of the Rendezvous Point to which the Register messages are sent (RFC 7761 Section 4.4.1). It is a unicast address, and the same RP is used for every group of the range.
// SetRpAddress sets the string value in the PimIpv6SourceRange object
func (obj *pimIpv6SourceRange) SetRpAddress(value string) PimIpv6SourceRange {

	obj.obj.RpAddress = &value
	return obj
}

// The first IPv6 multicast group address of the range.
// GroupAddress returns a string
func (obj *pimIpv6SourceRange) GroupAddress() string {

	return *obj.obj.GroupAddress

}

// The first IPv6 multicast group address of the range.
// GroupAddress returns a string
func (obj *pimIpv6SourceRange) HasGroupAddress() bool {
	return obj.obj.GroupAddress != nil
}

// The first IPv6 multicast group address of the range.
// SetGroupAddress sets the string value in the PimIpv6SourceRange object
func (obj *pimIpv6SourceRange) SetGroupAddress(value string) PimIpv6SourceRange {

	obj.obj.GroupAddress = &value
	return obj
}

// The number of groups in the range. Group addresses increment by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv6SourceRange) GroupCount() uint32 {

	return *obj.obj.GroupCount

}

// The number of groups in the range. Group addresses increment by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv6SourceRange) HasGroupCount() bool {
	return obj.obj.GroupCount != nil
}

// The number of groups in the range. Group addresses increment by one from group_address.
// SetGroupCount sets the uint32 value in the PimIpv6SourceRange object
func (obj *pimIpv6SourceRange) SetGroupCount(value uint32) PimIpv6SourceRange {

	obj.obj.GroupCount = &value
	return obj
}

// The first IPv6 source address of the range. It should be a unicast address.
// SourceAddress returns a string
func (obj *pimIpv6SourceRange) SourceAddress() string {

	return *obj.obj.SourceAddress

}

// The first IPv6 source address of the range. It should be a unicast address.
// SourceAddress returns a string
func (obj *pimIpv6SourceRange) HasSourceAddress() bool {
	return obj.obj.SourceAddress != nil
}

// The first IPv6 source address of the range. It should be a unicast address.
// SetSourceAddress sets the string value in the PimIpv6SourceRange object
func (obj *pimIpv6SourceRange) SetSourceAddress(value string) PimIpv6SourceRange {

	obj.obj.SourceAddress = &value
	return obj
}

// The number of sources in the range. Source addresses increment by one from source_address.
// SourceCount returns a uint32
func (obj *pimIpv6SourceRange) SourceCount() uint32 {

	return *obj.obj.SourceCount

}

// The number of sources in the range. Source addresses increment by one from source_address.
// SourceCount returns a uint32
func (obj *pimIpv6SourceRange) HasSourceCount() bool {
	return obj.obj.SourceCount != nil
}

// The number of sources in the range. Source addresses increment by one from source_address.
// SetSourceCount sets the uint32 value in the PimIpv6SourceRange object
func (obj *pimIpv6SourceRange) SetSourceCount(value uint32) PimIpv6SourceRange {

	obj.obj.SourceCount = &value
	return obj
}

type PimIpv6SourceRangeGroupSourceMappingEnum string

// Enum of GroupSourceMapping on PimIpv6SourceRange
var PimIpv6SourceRangeGroupSourceMapping = struct {
	MESH       PimIpv6SourceRangeGroupSourceMappingEnum
	ONE_TO_ONE PimIpv6SourceRangeGroupSourceMappingEnum
}{
	MESH:       PimIpv6SourceRangeGroupSourceMappingEnum("mesh"),
	ONE_TO_ONE: PimIpv6SourceRangeGroupSourceMappingEnum("one_to_one"),
}

func (obj *pimIpv6SourceRange) GroupSourceMapping() PimIpv6SourceRangeGroupSourceMappingEnum {
	return PimIpv6SourceRangeGroupSourceMappingEnum(obj.obj.GroupSourceMapping.Enum().String())
}

// How sources are paired with groups. mesh - every source with every group, so source_count times group_count (S,G) pairs. one_to_one - the n-th source with the n-th group, so the smaller of source_count and group_count pairs.
// GroupSourceMapping returns a string
func (obj *pimIpv6SourceRange) HasGroupSourceMapping() bool {
	return obj.obj.GroupSourceMapping != nil
}

func (obj *pimIpv6SourceRange) SetGroupSourceMapping(value PimIpv6SourceRangeGroupSourceMappingEnum) PimIpv6SourceRange {
	intValue, ok := otg.PimIpv6SourceRange_GroupSourceMapping_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PimIpv6SourceRangeGroupSourceMappingEnum", string(value)))
		return obj
	}
	enumValue := otg.PimIpv6SourceRange_GroupSourceMapping_Enum(intValue)
	obj.obj.GroupSourceMapping = &enumValue

	return obj
}

// When true a Null-Register (RFC 7761 Section 4.9.3) is sent for each (S,G) before the first Register that carries data. When false the first message for an (S,G) is a Register with data.
// SendNullRegisterFirst returns a bool
func (obj *pimIpv6SourceRange) SendNullRegisterFirst() bool {

	return *obj.obj.SendNullRegisterFirst

}

// When true a Null-Register (RFC 7761 Section 4.9.3) is sent for each (S,G) before the first Register that carries data. When false the first message for an (S,G) is a Register with data.
// SendNullRegisterFirst returns a bool
func (obj *pimIpv6SourceRange) HasSendNullRegisterFirst() bool {
	return obj.obj.SendNullRegisterFirst != nil
}

// When true a Null-Register (RFC 7761 Section 4.9.3) is sent for each (S,G) before the first Register that carries data. When false the first message for an (S,G) is a Register with data.
// SetSendNullRegisterFirst sets the bool value in the PimIpv6SourceRange object
func (obj *pimIpv6SourceRange) SetSendNullRegisterFirst(value bool) PimIpv6SourceRange {

	obj.obj.SendNullRegisterFirst = &value
	return obj
}

// The length in bytes of the UDP payload of the multicast data packet that the router encapsulates in a Register message.
// RegisterDataLength returns a uint32
func (obj *pimIpv6SourceRange) RegisterDataLength() uint32 {

	return *obj.obj.RegisterDataLength

}

// The length in bytes of the UDP payload of the multicast data packet that the router encapsulates in a Register message.
// RegisterDataLength returns a uint32
func (obj *pimIpv6SourceRange) HasRegisterDataLength() bool {
	return obj.obj.RegisterDataLength != nil
}

// The length in bytes of the UDP payload of the multicast data packet that the router encapsulates in a Register message.
// SetRegisterDataLength sets the uint32 value in the PimIpv6SourceRange object
func (obj *pimIpv6SourceRange) SetRegisterDataLength(value uint32) PimIpv6SourceRange {

	obj.obj.RegisterDataLength = &value
	return obj
}

// The UDP source port of the encapsulated data packet.
// UdpSourcePort returns a uint32
func (obj *pimIpv6SourceRange) UdpSourcePort() uint32 {

	return *obj.obj.UdpSourcePort

}

// The UDP source port of the encapsulated data packet.
// UdpSourcePort returns a uint32
func (obj *pimIpv6SourceRange) HasUdpSourcePort() bool {
	return obj.obj.UdpSourcePort != nil
}

// The UDP source port of the encapsulated data packet.
// SetUdpSourcePort sets the uint32 value in the PimIpv6SourceRange object
func (obj *pimIpv6SourceRange) SetUdpSourcePort(value uint32) PimIpv6SourceRange {

	obj.obj.UdpSourcePort = &value
	return obj
}

// The UDP destination port of the encapsulated data packet.
// UdpDestinationPort returns a uint32
func (obj *pimIpv6SourceRange) UdpDestinationPort() uint32 {

	return *obj.obj.UdpDestinationPort

}

// The UDP destination port of the encapsulated data packet.
// UdpDestinationPort returns a uint32
func (obj *pimIpv6SourceRange) HasUdpDestinationPort() bool {
	return obj.obj.UdpDestinationPort != nil
}

// The UDP destination port of the encapsulated data packet.
// SetUdpDestinationPort sets the uint32 value in the PimIpv6SourceRange object
func (obj *pimIpv6SourceRange) SetUdpDestinationPort(value uint32) PimIpv6SourceRange {

	obj.obj.UdpDestinationPort = &value
	return obj
}

// Register_Suppression_Time in seconds (RFC 7761 Section 4.11): how long the router stops sending data Registers after a Register-Stop. The Register-Stop timer is set to a random value between 0.5 and 1.5 times this value, minus register_probe_time (RFC 7761 Section 4.4.1). Default 60. RFC 7761 Section 4.11 requires register_probe_time to be less than half this value, otherwise the Register-Stop timer can go negative.
// RegisterSuppressionTime returns a uint32
func (obj *pimIpv6SourceRange) RegisterSuppressionTime() uint32 {

	return *obj.obj.RegisterSuppressionTime

}

// Register_Suppression_Time in seconds (RFC 7761 Section 4.11): how long the router stops sending data Registers after a Register-Stop. The Register-Stop timer is set to a random value between 0.5 and 1.5 times this value, minus register_probe_time (RFC 7761 Section 4.4.1). Default 60. RFC 7761 Section 4.11 requires register_probe_time to be less than half this value, otherwise the Register-Stop timer can go negative.
// RegisterSuppressionTime returns a uint32
func (obj *pimIpv6SourceRange) HasRegisterSuppressionTime() bool {
	return obj.obj.RegisterSuppressionTime != nil
}

// Register_Suppression_Time in seconds (RFC 7761 Section 4.11): how long the router stops sending data Registers after a Register-Stop. The Register-Stop timer is set to a random value between 0.5 and 1.5 times this value, minus register_probe_time (RFC 7761 Section 4.4.1). Default 60. RFC 7761 Section 4.11 requires register_probe_time to be less than half this value, otherwise the Register-Stop timer can go negative.
// SetRegisterSuppressionTime sets the uint32 value in the PimIpv6SourceRange object
func (obj *pimIpv6SourceRange) SetRegisterSuppressionTime(value uint32) PimIpv6SourceRange {

	obj.obj.RegisterSuppressionTime = &value
	return obj
}

// Register_Probe_Time in seconds (RFC 7761 Section 4.11): how long before the Register-Stop timer ends the router sends a Null-Register to the RP. It must be less than half register_suppression_time (RFC 7761 Section 4.11). Default 5.
// RegisterProbeTime returns a uint32
func (obj *pimIpv6SourceRange) RegisterProbeTime() uint32 {

	return *obj.obj.RegisterProbeTime

}

// Register_Probe_Time in seconds (RFC 7761 Section 4.11): how long before the Register-Stop timer ends the router sends a Null-Register to the RP. It must be less than half register_suppression_time (RFC 7761 Section 4.11). Default 5.
// RegisterProbeTime returns a uint32
func (obj *pimIpv6SourceRange) HasRegisterProbeTime() bool {
	return obj.obj.RegisterProbeTime != nil
}

// Register_Probe_Time in seconds (RFC 7761 Section 4.11): how long before the Register-Stop timer ends the router sends a Null-Register to the RP. It must be less than half register_suppression_time (RFC 7761 Section 4.11). Default 5.
// SetRegisterProbeTime sets the uint32 value in the PimIpv6SourceRange object
func (obj *pimIpv6SourceRange) SetRegisterProbeTime(value uint32) PimIpv6SourceRange {

	obj.obj.RegisterProbeTime = &value
	return obj
}

func (obj *pimIpv6SourceRange) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Name is required
	if obj.obj.Name == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Name is required field on interface PimIpv6SourceRange")
	}

	// RpAddress is required
	if obj.obj.RpAddress == nil {
		vObj.validationErrors = append(vObj.validationErrors, "RpAddress is required field on interface PimIpv6SourceRange")
	}
	if obj.obj.RpAddress != nil {

		err := obj.validateIpv6(obj.RpAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv6SourceRange.RpAddress"))
		}

	}

	if obj.obj.GroupAddress != nil {

		err := obj.validateIpv6(obj.GroupAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv6SourceRange.GroupAddress"))
		}

	}

	if obj.obj.GroupCount != nil {

		if *obj.obj.GroupCount < 1 || *obj.obj.GroupCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6SourceRange.GroupCount <= 4294967295 but Got %d", *obj.obj.GroupCount))
		}

	}

	if obj.obj.SourceAddress != nil {

		err := obj.validateIpv6(obj.SourceAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv6SourceRange.SourceAddress"))
		}

	}

	if obj.obj.SourceCount != nil {

		if *obj.obj.SourceCount < 1 || *obj.obj.SourceCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6SourceRange.SourceCount <= 4294967295 but Got %d", *obj.obj.SourceCount))
		}

	}

	if obj.obj.RegisterDataLength != nil {

		if *obj.obj.RegisterDataLength < 1 || *obj.obj.RegisterDataLength > 1024 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6SourceRange.RegisterDataLength <= 1024 but Got %d", *obj.obj.RegisterDataLength))
		}

	}

	if obj.obj.UdpSourcePort != nil {

		if *obj.obj.UdpSourcePort > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimIpv6SourceRange.UdpSourcePort <= 65535 but Got %d", *obj.obj.UdpSourcePort))
		}

	}

	if obj.obj.UdpDestinationPort != nil {

		if *obj.obj.UdpDestinationPort > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimIpv6SourceRange.UdpDestinationPort <= 65535 but Got %d", *obj.obj.UdpDestinationPort))
		}

	}

	if obj.obj.RegisterSuppressionTime != nil {

		if *obj.obj.RegisterSuppressionTime < 12 || *obj.obj.RegisterSuppressionTime > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("12 <= PimIpv6SourceRange.RegisterSuppressionTime <= 65535 but Got %d", *obj.obj.RegisterSuppressionTime))
		}

	}

	if obj.obj.RegisterProbeTime != nil {

		if *obj.obj.RegisterProbeTime > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimIpv6SourceRange.RegisterProbeTime <= 65535 but Got %d", *obj.obj.RegisterProbeTime))
		}

	}

}

func (obj *pimIpv6SourceRange) setDefault() {
	if obj.obj.GroupAddress == nil {
		obj.SetGroupAddress("ff15::1")
	}
	if obj.obj.GroupCount == nil {
		obj.SetGroupCount(1)
	}
	if obj.obj.SourceAddress == nil {
		obj.SetSourceAddress("2001::1")
	}
	if obj.obj.SourceCount == nil {
		obj.SetSourceCount(1)
	}
	if obj.obj.GroupSourceMapping == nil {
		obj.SetGroupSourceMapping(PimIpv6SourceRangeGroupSourceMapping.MESH)

	}
	if obj.obj.SendNullRegisterFirst == nil {
		obj.SetSendNullRegisterFirst(false)
	}
	if obj.obj.RegisterDataLength == nil {
		obj.SetRegisterDataLength(64)
	}
	if obj.obj.UdpSourcePort == nil {
		obj.SetUdpSourcePort(3000)
	}
	if obj.obj.UdpDestinationPort == nil {
		obj.SetUdpDestinationPort(3000)
	}
	if obj.obj.RegisterSuppressionTime == nil {
		obj.SetRegisterSuppressionTime(60)
	}
	if obj.obj.RegisterProbeTime == nil {
		obj.SetRegisterProbeTime(5)
	}

}
