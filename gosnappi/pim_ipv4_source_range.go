package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv4SourceRange *****
type pimIpv4SourceRange struct {
	validation
	obj          *otg.PimIpv4SourceRange
	marshaller   marshalPimIpv4SourceRange
	unMarshaller unMarshalPimIpv4SourceRange
}

func NewPimIpv4SourceRange() PimIpv4SourceRange {
	obj := pimIpv4SourceRange{obj: &otg.PimIpv4SourceRange{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv4SourceRange) msg() *otg.PimIpv4SourceRange {
	return obj.obj
}

func (obj *pimIpv4SourceRange) setMsg(msg *otg.PimIpv4SourceRange) PimIpv4SourceRange {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv4SourceRange struct {
	obj *pimIpv4SourceRange
}

type marshalPimIpv4SourceRange interface {
	// ToProto marshals PimIpv4SourceRange to protobuf object *otg.PimIpv4SourceRange
	ToProto() (*otg.PimIpv4SourceRange, error)
	// ToPbText marshals PimIpv4SourceRange to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv4SourceRange to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv4SourceRange to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv4SourceRange struct {
	obj *pimIpv4SourceRange
}

type unMarshalPimIpv4SourceRange interface {
	// FromProto unmarshals PimIpv4SourceRange from protobuf object *otg.PimIpv4SourceRange
	FromProto(msg *otg.PimIpv4SourceRange) (PimIpv4SourceRange, error)
	// FromPbText unmarshals PimIpv4SourceRange from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv4SourceRange from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv4SourceRange from JSON text
	FromJson(value string) error
}

func (obj *pimIpv4SourceRange) Marshal() marshalPimIpv4SourceRange {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv4SourceRange{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv4SourceRange) Unmarshal() unMarshalPimIpv4SourceRange {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv4SourceRange{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv4SourceRange) ToProto() (*otg.PimIpv4SourceRange, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv4SourceRange) FromProto(msg *otg.PimIpv4SourceRange) (PimIpv4SourceRange, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv4SourceRange) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv4SourceRange) FromPbText(value string) error {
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

func (m *marshalpimIpv4SourceRange) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv4SourceRange) FromYaml(value string) error {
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

func (m *marshalpimIpv4SourceRange) ToJson() (string, error) {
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

func (m *unMarshalpimIpv4SourceRange) FromJson(value string) error {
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

func (obj *pimIpv4SourceRange) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv4SourceRange) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv4SourceRange) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv4SourceRange) Clone() (PimIpv4SourceRange, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv4SourceRange()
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

// PimIpv4SourceRange is a range of IPv4 multicast sources behind this router. The router acts as the Designated Router of the sources: it sends PIM Register messages with the encapsulated data packet, or Null-Register messages, to the RP of each group, and stops sending data when it receives a Register-Stop (RFC 7761 Sections 4.4.1 and 4.4.2). A Null-Register is also sent for each (S,G) during the Register_Probe_Time before the Register-Stop timer ends. Flow endpoint: the range can be named in tx_names of a flow. The name selects the port of the interface that carries the range. Nothing is taken from the range into the packet headers: set the source and destination IP addresses and the Ethernet destination of the flow explicitly. For a multicast group the Ethernet destination is 01:00:5e followed by the low 23 bits of the group (RFC 1112 Section 6.4). The multicast data that this router encapsulates in Register messages is generated by the router itself, it is not a flow.
type PimIpv4SourceRange interface {
	Validation
	// msg marshals PimIpv4SourceRange to protobuf object *otg.PimIpv4SourceRange
	// and doesn't set defaults
	msg() *otg.PimIpv4SourceRange
	// setMsg unmarshals PimIpv4SourceRange from protobuf object *otg.PimIpv4SourceRange
	// and doesn't set defaults
	setMsg(*otg.PimIpv4SourceRange) PimIpv4SourceRange
	// provides marshal interface
	Marshal() marshalPimIpv4SourceRange
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv4SourceRange
	// validate validates PimIpv4SourceRange
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv4SourceRange, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in PimIpv4SourceRange.
	Name() string
	// SetName assigns string provided by user to PimIpv4SourceRange
	SetName(value string) PimIpv4SourceRange
	// RpAddress returns string, set in PimIpv4SourceRange.
	RpAddress() string
	// SetRpAddress assigns string provided by user to PimIpv4SourceRange
	SetRpAddress(value string) PimIpv4SourceRange
	// GroupAddress returns string, set in PimIpv4SourceRange.
	GroupAddress() string
	// SetGroupAddress assigns string provided by user to PimIpv4SourceRange
	SetGroupAddress(value string) PimIpv4SourceRange
	// HasGroupAddress checks if GroupAddress has been set in PimIpv4SourceRange
	HasGroupAddress() bool
	// GroupCount returns uint32, set in PimIpv4SourceRange.
	GroupCount() uint32
	// SetGroupCount assigns uint32 provided by user to PimIpv4SourceRange
	SetGroupCount(value uint32) PimIpv4SourceRange
	// HasGroupCount checks if GroupCount has been set in PimIpv4SourceRange
	HasGroupCount() bool
	// SourceAddress returns string, set in PimIpv4SourceRange.
	SourceAddress() string
	// SetSourceAddress assigns string provided by user to PimIpv4SourceRange
	SetSourceAddress(value string) PimIpv4SourceRange
	// HasSourceAddress checks if SourceAddress has been set in PimIpv4SourceRange
	HasSourceAddress() bool
	// SourceCount returns uint32, set in PimIpv4SourceRange.
	SourceCount() uint32
	// SetSourceCount assigns uint32 provided by user to PimIpv4SourceRange
	SetSourceCount(value uint32) PimIpv4SourceRange
	// HasSourceCount checks if SourceCount has been set in PimIpv4SourceRange
	HasSourceCount() bool
	// GroupSourceMapping returns PimIpv4SourceRangeGroupSourceMappingEnum, set in PimIpv4SourceRange
	GroupSourceMapping() PimIpv4SourceRangeGroupSourceMappingEnum
	// SetGroupSourceMapping assigns PimIpv4SourceRangeGroupSourceMappingEnum provided by user to PimIpv4SourceRange
	SetGroupSourceMapping(value PimIpv4SourceRangeGroupSourceMappingEnum) PimIpv4SourceRange
	// HasGroupSourceMapping checks if GroupSourceMapping has been set in PimIpv4SourceRange
	HasGroupSourceMapping() bool
	// SendNullRegisterFirst returns bool, set in PimIpv4SourceRange.
	SendNullRegisterFirst() bool
	// SetSendNullRegisterFirst assigns bool provided by user to PimIpv4SourceRange
	SetSendNullRegisterFirst(value bool) PimIpv4SourceRange
	// HasSendNullRegisterFirst checks if SendNullRegisterFirst has been set in PimIpv4SourceRange
	HasSendNullRegisterFirst() bool
	// RegisterDataLength returns uint32, set in PimIpv4SourceRange.
	RegisterDataLength() uint32
	// SetRegisterDataLength assigns uint32 provided by user to PimIpv4SourceRange
	SetRegisterDataLength(value uint32) PimIpv4SourceRange
	// HasRegisterDataLength checks if RegisterDataLength has been set in PimIpv4SourceRange
	HasRegisterDataLength() bool
	// UdpSourcePort returns uint32, set in PimIpv4SourceRange.
	UdpSourcePort() uint32
	// SetUdpSourcePort assigns uint32 provided by user to PimIpv4SourceRange
	SetUdpSourcePort(value uint32) PimIpv4SourceRange
	// HasUdpSourcePort checks if UdpSourcePort has been set in PimIpv4SourceRange
	HasUdpSourcePort() bool
	// UdpDestinationPort returns uint32, set in PimIpv4SourceRange.
	UdpDestinationPort() uint32
	// SetUdpDestinationPort assigns uint32 provided by user to PimIpv4SourceRange
	SetUdpDestinationPort(value uint32) PimIpv4SourceRange
	// HasUdpDestinationPort checks if UdpDestinationPort has been set in PimIpv4SourceRange
	HasUdpDestinationPort() bool
	// RegisterSuppressionTime returns uint32, set in PimIpv4SourceRange.
	RegisterSuppressionTime() uint32
	// SetRegisterSuppressionTime assigns uint32 provided by user to PimIpv4SourceRange
	SetRegisterSuppressionTime(value uint32) PimIpv4SourceRange
	// HasRegisterSuppressionTime checks if RegisterSuppressionTime has been set in PimIpv4SourceRange
	HasRegisterSuppressionTime() bool
	// RegisterProbeTime returns uint32, set in PimIpv4SourceRange.
	RegisterProbeTime() uint32
	// SetRegisterProbeTime assigns uint32 provided by user to PimIpv4SourceRange
	SetRegisterProbeTime(value uint32) PimIpv4SourceRange
	// HasRegisterProbeTime checks if RegisterProbeTime has been set in PimIpv4SourceRange
	HasRegisterProbeTime() bool
}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// Name returns a string
func (obj *pimIpv4SourceRange) Name() string {

	return *obj.obj.Name

}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// SetName sets the string value in the PimIpv4SourceRange object
func (obj *pimIpv4SourceRange) SetName(value string) PimIpv4SourceRange {

	obj.obj.Name = &value
	return obj
}

// The address of the Rendezvous Point to which the Register messages are sent (RFC 7761 Section 4.4.1). It is a unicast address, and the same RP is used for every group of the range.
// RpAddress returns a string
func (obj *pimIpv4SourceRange) RpAddress() string {

	return *obj.obj.RpAddress

}

// The address of the Rendezvous Point to which the Register messages are sent (RFC 7761 Section 4.4.1). It is a unicast address, and the same RP is used for every group of the range.
// SetRpAddress sets the string value in the PimIpv4SourceRange object
func (obj *pimIpv4SourceRange) SetRpAddress(value string) PimIpv4SourceRange {

	obj.obj.RpAddress = &value
	return obj
}

// The first IPv4 multicast group address of the range.
// GroupAddress returns a string
func (obj *pimIpv4SourceRange) GroupAddress() string {

	return *obj.obj.GroupAddress

}

// The first IPv4 multicast group address of the range.
// GroupAddress returns a string
func (obj *pimIpv4SourceRange) HasGroupAddress() bool {
	return obj.obj.GroupAddress != nil
}

// The first IPv4 multicast group address of the range.
// SetGroupAddress sets the string value in the PimIpv4SourceRange object
func (obj *pimIpv4SourceRange) SetGroupAddress(value string) PimIpv4SourceRange {

	obj.obj.GroupAddress = &value
	return obj
}

// The number of groups in the range. Group addresses increment by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv4SourceRange) GroupCount() uint32 {

	return *obj.obj.GroupCount

}

// The number of groups in the range. Group addresses increment by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv4SourceRange) HasGroupCount() bool {
	return obj.obj.GroupCount != nil
}

// The number of groups in the range. Group addresses increment by one from group_address.
// SetGroupCount sets the uint32 value in the PimIpv4SourceRange object
func (obj *pimIpv4SourceRange) SetGroupCount(value uint32) PimIpv4SourceRange {

	obj.obj.GroupCount = &value
	return obj
}

// The first IPv4 source address of the range. It should be a unicast address.
// SourceAddress returns a string
func (obj *pimIpv4SourceRange) SourceAddress() string {

	return *obj.obj.SourceAddress

}

// The first IPv4 source address of the range. It should be a unicast address.
// SourceAddress returns a string
func (obj *pimIpv4SourceRange) HasSourceAddress() bool {
	return obj.obj.SourceAddress != nil
}

// The first IPv4 source address of the range. It should be a unicast address.
// SetSourceAddress sets the string value in the PimIpv4SourceRange object
func (obj *pimIpv4SourceRange) SetSourceAddress(value string) PimIpv4SourceRange {

	obj.obj.SourceAddress = &value
	return obj
}

// The number of sources in the range. Source addresses increment by one from source_address.
// SourceCount returns a uint32
func (obj *pimIpv4SourceRange) SourceCount() uint32 {

	return *obj.obj.SourceCount

}

// The number of sources in the range. Source addresses increment by one from source_address.
// SourceCount returns a uint32
func (obj *pimIpv4SourceRange) HasSourceCount() bool {
	return obj.obj.SourceCount != nil
}

// The number of sources in the range. Source addresses increment by one from source_address.
// SetSourceCount sets the uint32 value in the PimIpv4SourceRange object
func (obj *pimIpv4SourceRange) SetSourceCount(value uint32) PimIpv4SourceRange {

	obj.obj.SourceCount = &value
	return obj
}

type PimIpv4SourceRangeGroupSourceMappingEnum string

// Enum of GroupSourceMapping on PimIpv4SourceRange
var PimIpv4SourceRangeGroupSourceMapping = struct {
	MESH       PimIpv4SourceRangeGroupSourceMappingEnum
	ONE_TO_ONE PimIpv4SourceRangeGroupSourceMappingEnum
}{
	MESH:       PimIpv4SourceRangeGroupSourceMappingEnum("mesh"),
	ONE_TO_ONE: PimIpv4SourceRangeGroupSourceMappingEnum("one_to_one"),
}

func (obj *pimIpv4SourceRange) GroupSourceMapping() PimIpv4SourceRangeGroupSourceMappingEnum {
	return PimIpv4SourceRangeGroupSourceMappingEnum(obj.obj.GroupSourceMapping.Enum().String())
}

// How sources are paired with groups. mesh - every source with every group, so source_count times group_count (S,G) pairs. one_to_one - the n-th source with the n-th group, so the smaller of source_count and group_count pairs.
// GroupSourceMapping returns a string
func (obj *pimIpv4SourceRange) HasGroupSourceMapping() bool {
	return obj.obj.GroupSourceMapping != nil
}

func (obj *pimIpv4SourceRange) SetGroupSourceMapping(value PimIpv4SourceRangeGroupSourceMappingEnum) PimIpv4SourceRange {
	intValue, ok := otg.PimIpv4SourceRange_GroupSourceMapping_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PimIpv4SourceRangeGroupSourceMappingEnum", string(value)))
		return obj
	}
	enumValue := otg.PimIpv4SourceRange_GroupSourceMapping_Enum(intValue)
	obj.obj.GroupSourceMapping = &enumValue

	return obj
}

// When true a Null-Register (RFC 7761 Section 4.9.3) is sent for each (S,G) before the first Register that carries data. When false the first message for an (S,G) is a Register with data.
// SendNullRegisterFirst returns a bool
func (obj *pimIpv4SourceRange) SendNullRegisterFirst() bool {

	return *obj.obj.SendNullRegisterFirst

}

// When true a Null-Register (RFC 7761 Section 4.9.3) is sent for each (S,G) before the first Register that carries data. When false the first message for an (S,G) is a Register with data.
// SendNullRegisterFirst returns a bool
func (obj *pimIpv4SourceRange) HasSendNullRegisterFirst() bool {
	return obj.obj.SendNullRegisterFirst != nil
}

// When true a Null-Register (RFC 7761 Section 4.9.3) is sent for each (S,G) before the first Register that carries data. When false the first message for an (S,G) is a Register with data.
// SetSendNullRegisterFirst sets the bool value in the PimIpv4SourceRange object
func (obj *pimIpv4SourceRange) SetSendNullRegisterFirst(value bool) PimIpv4SourceRange {

	obj.obj.SendNullRegisterFirst = &value
	return obj
}

// The length in bytes of the UDP payload of the multicast data packet that the router encapsulates in a Register message.
// RegisterDataLength returns a uint32
func (obj *pimIpv4SourceRange) RegisterDataLength() uint32 {

	return *obj.obj.RegisterDataLength

}

// The length in bytes of the UDP payload of the multicast data packet that the router encapsulates in a Register message.
// RegisterDataLength returns a uint32
func (obj *pimIpv4SourceRange) HasRegisterDataLength() bool {
	return obj.obj.RegisterDataLength != nil
}

// The length in bytes of the UDP payload of the multicast data packet that the router encapsulates in a Register message.
// SetRegisterDataLength sets the uint32 value in the PimIpv4SourceRange object
func (obj *pimIpv4SourceRange) SetRegisterDataLength(value uint32) PimIpv4SourceRange {

	obj.obj.RegisterDataLength = &value
	return obj
}

// The UDP source port of the encapsulated data packet.
// UdpSourcePort returns a uint32
func (obj *pimIpv4SourceRange) UdpSourcePort() uint32 {

	return *obj.obj.UdpSourcePort

}

// The UDP source port of the encapsulated data packet.
// UdpSourcePort returns a uint32
func (obj *pimIpv4SourceRange) HasUdpSourcePort() bool {
	return obj.obj.UdpSourcePort != nil
}

// The UDP source port of the encapsulated data packet.
// SetUdpSourcePort sets the uint32 value in the PimIpv4SourceRange object
func (obj *pimIpv4SourceRange) SetUdpSourcePort(value uint32) PimIpv4SourceRange {

	obj.obj.UdpSourcePort = &value
	return obj
}

// The UDP destination port of the encapsulated data packet.
// UdpDestinationPort returns a uint32
func (obj *pimIpv4SourceRange) UdpDestinationPort() uint32 {

	return *obj.obj.UdpDestinationPort

}

// The UDP destination port of the encapsulated data packet.
// UdpDestinationPort returns a uint32
func (obj *pimIpv4SourceRange) HasUdpDestinationPort() bool {
	return obj.obj.UdpDestinationPort != nil
}

// The UDP destination port of the encapsulated data packet.
// SetUdpDestinationPort sets the uint32 value in the PimIpv4SourceRange object
func (obj *pimIpv4SourceRange) SetUdpDestinationPort(value uint32) PimIpv4SourceRange {

	obj.obj.UdpDestinationPort = &value
	return obj
}

// Register_Suppression_Time in seconds (RFC 7761 Section 4.11): how long the router stops sending data Registers after a Register-Stop. The Register-Stop timer is set to a random value between 0.5 and 1.5 times this value, minus register_probe_time (RFC 7761 Section 4.4.1). Default 60. RFC 7761 Section 4.11 requires register_probe_time to be less than half this value, otherwise the Register-Stop timer can go negative.
// RegisterSuppressionTime returns a uint32
func (obj *pimIpv4SourceRange) RegisterSuppressionTime() uint32 {

	return *obj.obj.RegisterSuppressionTime

}

// Register_Suppression_Time in seconds (RFC 7761 Section 4.11): how long the router stops sending data Registers after a Register-Stop. The Register-Stop timer is set to a random value between 0.5 and 1.5 times this value, minus register_probe_time (RFC 7761 Section 4.4.1). Default 60. RFC 7761 Section 4.11 requires register_probe_time to be less than half this value, otherwise the Register-Stop timer can go negative.
// RegisterSuppressionTime returns a uint32
func (obj *pimIpv4SourceRange) HasRegisterSuppressionTime() bool {
	return obj.obj.RegisterSuppressionTime != nil
}

// Register_Suppression_Time in seconds (RFC 7761 Section 4.11): how long the router stops sending data Registers after a Register-Stop. The Register-Stop timer is set to a random value between 0.5 and 1.5 times this value, minus register_probe_time (RFC 7761 Section 4.4.1). Default 60. RFC 7761 Section 4.11 requires register_probe_time to be less than half this value, otherwise the Register-Stop timer can go negative.
// SetRegisterSuppressionTime sets the uint32 value in the PimIpv4SourceRange object
func (obj *pimIpv4SourceRange) SetRegisterSuppressionTime(value uint32) PimIpv4SourceRange {

	obj.obj.RegisterSuppressionTime = &value
	return obj
}

// Register_Probe_Time in seconds (RFC 7761 Section 4.11): how long before the Register-Stop timer ends the router sends a Null-Register to the RP. It must be less than half register_suppression_time (RFC 7761 Section 4.11). Default 5.
// RegisterProbeTime returns a uint32
func (obj *pimIpv4SourceRange) RegisterProbeTime() uint32 {

	return *obj.obj.RegisterProbeTime

}

// Register_Probe_Time in seconds (RFC 7761 Section 4.11): how long before the Register-Stop timer ends the router sends a Null-Register to the RP. It must be less than half register_suppression_time (RFC 7761 Section 4.11). Default 5.
// RegisterProbeTime returns a uint32
func (obj *pimIpv4SourceRange) HasRegisterProbeTime() bool {
	return obj.obj.RegisterProbeTime != nil
}

// Register_Probe_Time in seconds (RFC 7761 Section 4.11): how long before the Register-Stop timer ends the router sends a Null-Register to the RP. It must be less than half register_suppression_time (RFC 7761 Section 4.11). Default 5.
// SetRegisterProbeTime sets the uint32 value in the PimIpv4SourceRange object
func (obj *pimIpv4SourceRange) SetRegisterProbeTime(value uint32) PimIpv4SourceRange {

	obj.obj.RegisterProbeTime = &value
	return obj
}

func (obj *pimIpv4SourceRange) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Name is required
	if obj.obj.Name == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Name is required field on interface PimIpv4SourceRange")
	}

	// RpAddress is required
	if obj.obj.RpAddress == nil {
		vObj.validationErrors = append(vObj.validationErrors, "RpAddress is required field on interface PimIpv4SourceRange")
	}
	if obj.obj.RpAddress != nil {

		err := obj.validateIpv4(obj.RpAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv4SourceRange.RpAddress"))
		}

	}

	if obj.obj.GroupAddress != nil {

		err := obj.validateIpv4(obj.GroupAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv4SourceRange.GroupAddress"))
		}

	}

	if obj.obj.GroupCount != nil {

		if *obj.obj.GroupCount < 1 || *obj.obj.GroupCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4SourceRange.GroupCount <= 4294967295 but Got %d", *obj.obj.GroupCount))
		}

	}

	if obj.obj.SourceAddress != nil {

		err := obj.validateIpv4(obj.SourceAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv4SourceRange.SourceAddress"))
		}

	}

	if obj.obj.SourceCount != nil {

		if *obj.obj.SourceCount < 1 || *obj.obj.SourceCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4SourceRange.SourceCount <= 4294967295 but Got %d", *obj.obj.SourceCount))
		}

	}

	if obj.obj.RegisterDataLength != nil {

		if *obj.obj.RegisterDataLength < 1 || *obj.obj.RegisterDataLength > 1024 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4SourceRange.RegisterDataLength <= 1024 but Got %d", *obj.obj.RegisterDataLength))
		}

	}

	if obj.obj.UdpSourcePort != nil {

		if *obj.obj.UdpSourcePort > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimIpv4SourceRange.UdpSourcePort <= 65535 but Got %d", *obj.obj.UdpSourcePort))
		}

	}

	if obj.obj.UdpDestinationPort != nil {

		if *obj.obj.UdpDestinationPort > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimIpv4SourceRange.UdpDestinationPort <= 65535 but Got %d", *obj.obj.UdpDestinationPort))
		}

	}

	if obj.obj.RegisterSuppressionTime != nil {

		if *obj.obj.RegisterSuppressionTime < 12 || *obj.obj.RegisterSuppressionTime > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("12 <= PimIpv4SourceRange.RegisterSuppressionTime <= 65535 but Got %d", *obj.obj.RegisterSuppressionTime))
		}

	}

	if obj.obj.RegisterProbeTime != nil {

		if *obj.obj.RegisterProbeTime > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimIpv4SourceRange.RegisterProbeTime <= 65535 but Got %d", *obj.obj.RegisterProbeTime))
		}

	}

}

func (obj *pimIpv4SourceRange) setDefault() {
	if obj.obj.GroupAddress == nil {
		obj.SetGroupAddress("225.0.0.0")
	}
	if obj.obj.GroupCount == nil {
		obj.SetGroupCount(1)
	}
	if obj.obj.SourceAddress == nil {
		obj.SetSourceAddress("0.0.0.1")
	}
	if obj.obj.SourceCount == nil {
		obj.SetSourceCount(1)
	}
	if obj.obj.GroupSourceMapping == nil {
		obj.SetGroupSourceMapping(PimIpv4SourceRangeGroupSourceMapping.MESH)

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
