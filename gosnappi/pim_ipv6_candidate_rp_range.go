package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv6CandidateRpRange *****
type pimIpv6CandidateRpRange struct {
	validation
	obj          *otg.PimIpv6CandidateRpRange
	marshaller   marshalPimIpv6CandidateRpRange
	unMarshaller unMarshalPimIpv6CandidateRpRange
}

func NewPimIpv6CandidateRpRange() PimIpv6CandidateRpRange {
	obj := pimIpv6CandidateRpRange{obj: &otg.PimIpv6CandidateRpRange{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv6CandidateRpRange) msg() *otg.PimIpv6CandidateRpRange {
	return obj.obj
}

func (obj *pimIpv6CandidateRpRange) setMsg(msg *otg.PimIpv6CandidateRpRange) PimIpv6CandidateRpRange {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv6CandidateRpRange struct {
	obj *pimIpv6CandidateRpRange
}

type marshalPimIpv6CandidateRpRange interface {
	// ToProto marshals PimIpv6CandidateRpRange to protobuf object *otg.PimIpv6CandidateRpRange
	ToProto() (*otg.PimIpv6CandidateRpRange, error)
	// ToPbText marshals PimIpv6CandidateRpRange to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv6CandidateRpRange to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv6CandidateRpRange to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv6CandidateRpRange struct {
	obj *pimIpv6CandidateRpRange
}

type unMarshalPimIpv6CandidateRpRange interface {
	// FromProto unmarshals PimIpv6CandidateRpRange from protobuf object *otg.PimIpv6CandidateRpRange
	FromProto(msg *otg.PimIpv6CandidateRpRange) (PimIpv6CandidateRpRange, error)
	// FromPbText unmarshals PimIpv6CandidateRpRange from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv6CandidateRpRange from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv6CandidateRpRange from JSON text
	FromJson(value string) error
}

func (obj *pimIpv6CandidateRpRange) Marshal() marshalPimIpv6CandidateRpRange {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv6CandidateRpRange{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv6CandidateRpRange) Unmarshal() unMarshalPimIpv6CandidateRpRange {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv6CandidateRpRange{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv6CandidateRpRange) ToProto() (*otg.PimIpv6CandidateRpRange, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv6CandidateRpRange) FromProto(msg *otg.PimIpv6CandidateRpRange) (PimIpv6CandidateRpRange, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv6CandidateRpRange) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv6CandidateRpRange) FromPbText(value string) error {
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

func (m *marshalpimIpv6CandidateRpRange) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv6CandidateRpRange) FromYaml(value string) error {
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

func (m *marshalpimIpv6CandidateRpRange) ToJson() (string, error) {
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

func (m *unMarshalpimIpv6CandidateRpRange) FromJson(value string) error {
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

func (obj *pimIpv6CandidateRpRange) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv6CandidateRpRange) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv6CandidateRpRange) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv6CandidateRpRange) Clone() (PimIpv6CandidateRpRange, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv6CandidateRpRange()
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

// PimIpv6CandidateRpRange is a range of candidate RPs (C-RPs) for a range of IPv6 groups. The router sends Candidate-RP-Advertisement messages by unicast to the elected BSR, which puts the RPs in the RP-Set of its Bootstrap messages (RFC 5059 Sections 3.2 and 3.3). The interface needs no bootstrap object. The advertisements are sent once the BSR is known. When the range is withdrawn (see State.Protocol.Pim), an advertisement with Holdtime 0 is sent (RFC 5059 Section 3.2).
type PimIpv6CandidateRpRange interface {
	Validation
	// msg marshals PimIpv6CandidateRpRange to protobuf object *otg.PimIpv6CandidateRpRange
	// and doesn't set defaults
	msg() *otg.PimIpv6CandidateRpRange
	// setMsg unmarshals PimIpv6CandidateRpRange from protobuf object *otg.PimIpv6CandidateRpRange
	// and doesn't set defaults
	setMsg(*otg.PimIpv6CandidateRpRange) PimIpv6CandidateRpRange
	// provides marshal interface
	Marshal() marshalPimIpv6CandidateRpRange
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv6CandidateRpRange
	// validate validates PimIpv6CandidateRpRange
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv6CandidateRpRange, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in PimIpv6CandidateRpRange.
	Name() string
	// SetName assigns string provided by user to PimIpv6CandidateRpRange
	SetName(value string) PimIpv6CandidateRpRange
	// GroupAddress returns string, set in PimIpv6CandidateRpRange.
	GroupAddress() string
	// SetGroupAddress assigns string provided by user to PimIpv6CandidateRpRange
	SetGroupAddress(value string) PimIpv6CandidateRpRange
	// HasGroupAddress checks if GroupAddress has been set in PimIpv6CandidateRpRange
	HasGroupAddress() bool
	// GroupPrefixLength returns uint32, set in PimIpv6CandidateRpRange.
	GroupPrefixLength() uint32
	// SetGroupPrefixLength assigns uint32 provided by user to PimIpv6CandidateRpRange
	SetGroupPrefixLength(value uint32) PimIpv6CandidateRpRange
	// HasGroupPrefixLength checks if GroupPrefixLength has been set in PimIpv6CandidateRpRange
	HasGroupPrefixLength() bool
	// GroupCount returns uint32, set in PimIpv6CandidateRpRange.
	GroupCount() uint32
	// SetGroupCount assigns uint32 provided by user to PimIpv6CandidateRpRange
	SetGroupCount(value uint32) PimIpv6CandidateRpRange
	// HasGroupCount checks if GroupCount has been set in PimIpv6CandidateRpRange
	HasGroupCount() bool
	// RpAddress returns string, set in PimIpv6CandidateRpRange.
	RpAddress() string
	// SetRpAddress assigns string provided by user to PimIpv6CandidateRpRange
	SetRpAddress(value string) PimIpv6CandidateRpRange
	// HasRpAddress checks if RpAddress has been set in PimIpv6CandidateRpRange
	HasRpAddress() bool
	// RpCount returns uint32, set in PimIpv6CandidateRpRange.
	RpCount() uint32
	// SetRpCount assigns uint32 provided by user to PimIpv6CandidateRpRange
	SetRpCount(value uint32) PimIpv6CandidateRpRange
	// HasRpCount checks if RpCount has been set in PimIpv6CandidateRpRange
	HasRpCount() bool
	// RpGroupMapping returns PimIpv6CandidateRpRangeRpGroupMappingEnum, set in PimIpv6CandidateRpRange
	RpGroupMapping() PimIpv6CandidateRpRangeRpGroupMappingEnum
	// SetRpGroupMapping assigns PimIpv6CandidateRpRangeRpGroupMappingEnum provided by user to PimIpv6CandidateRpRange
	SetRpGroupMapping(value PimIpv6CandidateRpRangeRpGroupMappingEnum) PimIpv6CandidateRpRange
	// HasRpGroupMapping checks if RpGroupMapping has been set in PimIpv6CandidateRpRange
	HasRpGroupMapping() bool
	// Priority returns uint32, set in PimIpv6CandidateRpRange.
	Priority() uint32
	// SetPriority assigns uint32 provided by user to PimIpv6CandidateRpRange
	SetPriority(value uint32) PimIpv6CandidateRpRange
	// HasPriority checks if Priority has been set in PimIpv6CandidateRpRange
	HasPriority() bool
	// PriorityMode returns PimIpv6CandidateRpRangePriorityModeEnum, set in PimIpv6CandidateRpRange
	PriorityMode() PimIpv6CandidateRpRangePriorityModeEnum
	// SetPriorityMode assigns PimIpv6CandidateRpRangePriorityModeEnum provided by user to PimIpv6CandidateRpRange
	SetPriorityMode(value PimIpv6CandidateRpRangePriorityModeEnum) PimIpv6CandidateRpRange
	// HasPriorityMode checks if PriorityMode has been set in PimIpv6CandidateRpRange
	HasPriorityMode() bool
	// PriorityChangeInterval returns uint32, set in PimIpv6CandidateRpRange.
	PriorityChangeInterval() uint32
	// SetPriorityChangeInterval assigns uint32 provided by user to PimIpv6CandidateRpRange
	SetPriorityChangeInterval(value uint32) PimIpv6CandidateRpRange
	// HasPriorityChangeInterval checks if PriorityChangeInterval has been set in PimIpv6CandidateRpRange
	HasPriorityChangeInterval() bool
	// AdvertisementInterval returns uint32, set in PimIpv6CandidateRpRange.
	AdvertisementInterval() uint32
	// SetAdvertisementInterval assigns uint32 provided by user to PimIpv6CandidateRpRange
	SetAdvertisementInterval(value uint32) PimIpv6CandidateRpRange
	// HasAdvertisementInterval checks if AdvertisementInterval has been set in PimIpv6CandidateRpRange
	HasAdvertisementInterval() bool
	// HoldTime returns uint32, set in PimIpv6CandidateRpRange.
	HoldTime() uint32
	// SetHoldTime assigns uint32 provided by user to PimIpv6CandidateRpRange
	SetHoldTime(value uint32) PimIpv6CandidateRpRange
	// HasHoldTime checks if HoldTime has been set in PimIpv6CandidateRpRange
	HasHoldTime() bool
	// BackoffInterval returns uint32, set in PimIpv6CandidateRpRange.
	BackoffInterval() uint32
	// SetBackoffInterval assigns uint32 provided by user to PimIpv6CandidateRpRange
	SetBackoffInterval(value uint32) PimIpv6CandidateRpRange
	// HasBackoffInterval checks if BackoffInterval has been set in PimIpv6CandidateRpRange
	HasBackoffInterval() bool
	// TriggeredMessageCount returns uint32, set in PimIpv6CandidateRpRange.
	TriggeredMessageCount() uint32
	// SetTriggeredMessageCount assigns uint32 provided by user to PimIpv6CandidateRpRange
	SetTriggeredMessageCount(value uint32) PimIpv6CandidateRpRange
	// HasTriggeredMessageCount checks if TriggeredMessageCount has been set in PimIpv6CandidateRpRange
	HasTriggeredMessageCount() bool
}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// Name returns a string
func (obj *pimIpv6CandidateRpRange) Name() string {

	return *obj.obj.Name

}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// SetName sets the string value in the PimIpv6CandidateRpRange object
func (obj *pimIpv6CandidateRpRange) SetName(value string) PimIpv6CandidateRpRange {

	obj.obj.Name = &value
	return obj
}

// The first group prefix of the range of groups for which the RPs advertise candidacy.
// GroupAddress returns a string
func (obj *pimIpv6CandidateRpRange) GroupAddress() string {

	return *obj.obj.GroupAddress

}

// The first group prefix of the range of groups for which the RPs advertise candidacy.
// GroupAddress returns a string
func (obj *pimIpv6CandidateRpRange) HasGroupAddress() bool {
	return obj.obj.GroupAddress != nil
}

// The first group prefix of the range of groups for which the RPs advertise candidacy.
// SetGroupAddress sets the string value in the PimIpv6CandidateRpRange object
func (obj *pimIpv6CandidateRpRange) SetGroupAddress(value string) PimIpv6CandidateRpRange {

	obj.obj.GroupAddress = &value
	return obj
}

// The prefix length of each group prefix, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which advertises candidacy for a single group per prefix; a shorter prefix advertises a range. The group prefixes of the range increment by one prefix from group_address.
// GroupPrefixLength returns a uint32
func (obj *pimIpv6CandidateRpRange) GroupPrefixLength() uint32 {

	return *obj.obj.GroupPrefixLength

}

// The prefix length of each group prefix, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which advertises candidacy for a single group per prefix; a shorter prefix advertises a range. The group prefixes of the range increment by one prefix from group_address.
// GroupPrefixLength returns a uint32
func (obj *pimIpv6CandidateRpRange) HasGroupPrefixLength() bool {
	return obj.obj.GroupPrefixLength != nil
}

// The prefix length of each group prefix, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which advertises candidacy for a single group per prefix; a shorter prefix advertises a range. The group prefixes of the range increment by one prefix from group_address.
// SetGroupPrefixLength sets the uint32 value in the PimIpv6CandidateRpRange object
func (obj *pimIpv6CandidateRpRange) SetGroupPrefixLength(value uint32) PimIpv6CandidateRpRange {

	obj.obj.GroupPrefixLength = &value
	return obj
}

// The number of group prefixes in the range.
// GroupCount returns a uint32
func (obj *pimIpv6CandidateRpRange) GroupCount() uint32 {

	return *obj.obj.GroupCount

}

// The number of group prefixes in the range.
// GroupCount returns a uint32
func (obj *pimIpv6CandidateRpRange) HasGroupCount() bool {
	return obj.obj.GroupCount != nil
}

// The number of group prefixes in the range.
// SetGroupCount sets the uint32 value in the PimIpv6CandidateRpRange object
func (obj *pimIpv6CandidateRpRange) SetGroupCount(value uint32) PimIpv6CandidateRpRange {

	obj.obj.GroupCount = &value
	return obj
}

// The first candidate RP address. It is a unicast address of this router, or of an address the router answers for.
// RpAddress returns a string
func (obj *pimIpv6CandidateRpRange) RpAddress() string {

	return *obj.obj.RpAddress

}

// The first candidate RP address. It is a unicast address of this router, or of an address the router answers for.
// RpAddress returns a string
func (obj *pimIpv6CandidateRpRange) HasRpAddress() bool {
	return obj.obj.RpAddress != nil
}

// The first candidate RP address. It is a unicast address of this router, or of an address the router answers for.
// SetRpAddress sets the string value in the PimIpv6CandidateRpRange object
func (obj *pimIpv6CandidateRpRange) SetRpAddress(value string) PimIpv6CandidateRpRange {

	obj.obj.RpAddress = &value
	return obj
}

// The number of candidate RPs simulated, with addresses incrementing by one from rp_address.
// RpCount returns a uint32
func (obj *pimIpv6CandidateRpRange) RpCount() uint32 {

	return *obj.obj.RpCount

}

// The number of candidate RPs simulated, with addresses incrementing by one from rp_address.
// RpCount returns a uint32
func (obj *pimIpv6CandidateRpRange) HasRpCount() bool {
	return obj.obj.RpCount != nil
}

// The number of candidate RPs simulated, with addresses incrementing by one from rp_address.
// SetRpCount sets the uint32 value in the PimIpv6CandidateRpRange object
func (obj *pimIpv6CandidateRpRange) SetRpCount(value uint32) PimIpv6CandidateRpRange {

	obj.obj.RpCount = &value
	return obj
}

type PimIpv6CandidateRpRangeRpGroupMappingEnum string

// Enum of RpGroupMapping on PimIpv6CandidateRpRange
var PimIpv6CandidateRpRangeRpGroupMapping = struct {
	MESH       PimIpv6CandidateRpRangeRpGroupMappingEnum
	ONE_TO_ONE PimIpv6CandidateRpRangeRpGroupMappingEnum
}{
	MESH:       PimIpv6CandidateRpRangeRpGroupMappingEnum("mesh"),
	ONE_TO_ONE: PimIpv6CandidateRpRangeRpGroupMappingEnum("one_to_one"),
}

func (obj *pimIpv6CandidateRpRange) RpGroupMapping() PimIpv6CandidateRpRangeRpGroupMappingEnum {
	return PimIpv6CandidateRpRangeRpGroupMappingEnum(obj.obj.RpGroupMapping.Enum().String())
}

// How RPs are paired with group prefixes. mesh - every RP advertises every group prefix. one_to_one - the n-th RP advertises the n-th group prefix only.
// RpGroupMapping returns a string
func (obj *pimIpv6CandidateRpRange) HasRpGroupMapping() bool {
	return obj.obj.RpGroupMapping != nil
}

func (obj *pimIpv6CandidateRpRange) SetRpGroupMapping(value PimIpv6CandidateRpRangeRpGroupMappingEnum) PimIpv6CandidateRpRange {
	intValue, ok := otg.PimIpv6CandidateRpRange_RpGroupMapping_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PimIpv6CandidateRpRangeRpGroupMappingEnum", string(value)))
		return obj
	}
	enumValue := otg.PimIpv6CandidateRpRange_RpGroupMapping_Enum(intValue)
	obj.obj.RpGroupMapping = &enumValue

	return obj
}

// The RP Priority sent in Candidate-RP-Advertisement messages (RFC 5059 Section 4.2). A lower value is a higher priority. RFC 5059 Section 3.2 gives 192 as the default.
// Priority returns a uint32
func (obj *pimIpv6CandidateRpRange) Priority() uint32 {

	return *obj.obj.Priority

}

// The RP Priority sent in Candidate-RP-Advertisement messages (RFC 5059 Section 4.2). A lower value is a higher priority. RFC 5059 Section 3.2 gives 192 as the default.
// Priority returns a uint32
func (obj *pimIpv6CandidateRpRange) HasPriority() bool {
	return obj.obj.Priority != nil
}

// The RP Priority sent in Candidate-RP-Advertisement messages (RFC 5059 Section 4.2). A lower value is a higher priority. RFC 5059 Section 3.2 gives 192 as the default.
// SetPriority sets the uint32 value in the PimIpv6CandidateRpRange object
func (obj *pimIpv6CandidateRpRange) SetPriority(value uint32) PimIpv6CandidateRpRange {

	obj.obj.Priority = &value
	return obj
}

type PimIpv6CandidateRpRangePriorityModeEnum string

// Enum of PriorityMode on PimIpv6CandidateRpRange
var PimIpv6CandidateRpRangePriorityMode = struct {
	FIXED       PimIpv6CandidateRpRangePriorityModeEnum
	INCREMENTAL PimIpv6CandidateRpRangePriorityModeEnum
	RANDOM      PimIpv6CandidateRpRangePriorityModeEnum
}{
	FIXED:       PimIpv6CandidateRpRangePriorityModeEnum("fixed"),
	INCREMENTAL: PimIpv6CandidateRpRangePriorityModeEnum("incremental"),
	RANDOM:      PimIpv6CandidateRpRangePriorityModeEnum("random"),
}

func (obj *pimIpv6CandidateRpRange) PriorityMode() PimIpv6CandidateRpRangePriorityModeEnum {
	return PimIpv6CandidateRpRangePriorityModeEnum(obj.obj.PriorityMode.Enum().String())
}

// How the priority of the candidate RPs is chosen. fixed - every RP sends priority. incremental - the priority of each RP is increased by one at every priority_change_interval, starting from priority. random - each RP takes a random priority at every priority_change_interval. Changing the priority changes which RP the BSR elects for a group.
// PriorityMode returns a string
func (obj *pimIpv6CandidateRpRange) HasPriorityMode() bool {
	return obj.obj.PriorityMode != nil
}

func (obj *pimIpv6CandidateRpRange) SetPriorityMode(value PimIpv6CandidateRpRangePriorityModeEnum) PimIpv6CandidateRpRange {
	intValue, ok := otg.PimIpv6CandidateRpRange_PriorityMode_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PimIpv6CandidateRpRangePriorityModeEnum", string(value)))
		return obj
	}
	enumValue := otg.PimIpv6CandidateRpRange_PriorityMode_Enum(intValue)
	obj.obj.PriorityMode = &enumValue

	return obj
}

// The interval in seconds at which the priority changes. It has an effect only when priority_mode is not fixed.
// PriorityChangeInterval returns a uint32
func (obj *pimIpv6CandidateRpRange) PriorityChangeInterval() uint32 {

	return *obj.obj.PriorityChangeInterval

}

// The interval in seconds at which the priority changes. It has an effect only when priority_mode is not fixed.
// PriorityChangeInterval returns a uint32
func (obj *pimIpv6CandidateRpRange) HasPriorityChangeInterval() bool {
	return obj.obj.PriorityChangeInterval != nil
}

// The interval in seconds at which the priority changes. It has an effect only when priority_mode is not fixed.
// SetPriorityChangeInterval sets the uint32 value in the PimIpv6CandidateRpRange object
func (obj *pimIpv6CandidateRpRange) SetPriorityChangeInterval(value uint32) PimIpv6CandidateRpRange {

	obj.obj.PriorityChangeInterval = &value
	return obj
}

// C-RP-Adv_Period in seconds, the interval between advertisements (RFC 5059 Section 5). Default 60.
// AdvertisementInterval returns a uint32
func (obj *pimIpv6CandidateRpRange) AdvertisementInterval() uint32 {

	return *obj.obj.AdvertisementInterval

}

// C-RP-Adv_Period in seconds, the interval between advertisements (RFC 5059 Section 5). Default 60.
// AdvertisementInterval returns a uint32
func (obj *pimIpv6CandidateRpRange) HasAdvertisementInterval() bool {
	return obj.obj.AdvertisementInterval != nil
}

// C-RP-Adv_Period in seconds, the interval between advertisements (RFC 5059 Section 5). Default 60.
// SetAdvertisementInterval sets the uint32 value in the PimIpv6CandidateRpRange object
func (obj *pimIpv6CandidateRpRange) SetAdvertisementInterval(value uint32) PimIpv6CandidateRpRange {

	obj.obj.AdvertisementInterval = &value
	return obj
}

// The Holdtime in seconds sent in advertisements: how long the BSR keeps the RP in the RP-Set (RFC 5059 Section 4.2), which sets it to 2.5 times advertisement_interval, 150 seconds by default.
// HoldTime returns a uint32
func (obj *pimIpv6CandidateRpRange) HoldTime() uint32 {

	return *obj.obj.HoldTime

}

// The Holdtime in seconds sent in advertisements: how long the BSR keeps the RP in the RP-Set (RFC 5059 Section 4.2), which sets it to 2.5 times advertisement_interval, 150 seconds by default.
// HoldTime returns a uint32
func (obj *pimIpv6CandidateRpRange) HasHoldTime() bool {
	return obj.obj.HoldTime != nil
}

// The Holdtime in seconds sent in advertisements: how long the BSR keeps the RP in the RP-Set (RFC 5059 Section 4.2), which sets it to 2.5 times advertisement_interval, 150 seconds by default.
// SetHoldTime sets the uint32 value in the PimIpv6CandidateRpRange object
func (obj *pimIpv6CandidateRpRange) SetHoldTime(value uint32) PimIpv6CandidateRpRange {

	obj.obj.HoldTime = &value
	return obj
}

// C-RP-Adv_Backoff in seconds (RFC 5059 Section 5): when a new BSR is found, the first advertisement is delayed by a random time up to this value.
// BackoffInterval returns a uint32
func (obj *pimIpv6CandidateRpRange) BackoffInterval() uint32 {

	return *obj.obj.BackoffInterval

}

// C-RP-Adv_Backoff in seconds (RFC 5059 Section 5): when a new BSR is found, the first advertisement is delayed by a random time up to this value.
// BackoffInterval returns a uint32
func (obj *pimIpv6CandidateRpRange) HasBackoffInterval() bool {
	return obj.obj.BackoffInterval != nil
}

// C-RP-Adv_Backoff in seconds (RFC 5059 Section 5): when a new BSR is found, the first advertisement is delayed by a random time up to this value.
// SetBackoffInterval sets the uint32 value in the PimIpv6CandidateRpRange object
func (obj *pimIpv6CandidateRpRange) SetBackoffInterval(value uint32) PimIpv6CandidateRpRange {

	obj.obj.BackoffInterval = &value
	return obj
}

// The number of times an advertisement is sent to a newly elected BSR, before the periodic advertisements continue. RFC 5059 Section 3.2 requires one to three and recommends three.
// TriggeredMessageCount returns a uint32
func (obj *pimIpv6CandidateRpRange) TriggeredMessageCount() uint32 {

	return *obj.obj.TriggeredMessageCount

}

// The number of times an advertisement is sent to a newly elected BSR, before the periodic advertisements continue. RFC 5059 Section 3.2 requires one to three and recommends three.
// TriggeredMessageCount returns a uint32
func (obj *pimIpv6CandidateRpRange) HasTriggeredMessageCount() bool {
	return obj.obj.TriggeredMessageCount != nil
}

// The number of times an advertisement is sent to a newly elected BSR, before the periodic advertisements continue. RFC 5059 Section 3.2 requires one to three and recommends three.
// SetTriggeredMessageCount sets the uint32 value in the PimIpv6CandidateRpRange object
func (obj *pimIpv6CandidateRpRange) SetTriggeredMessageCount(value uint32) PimIpv6CandidateRpRange {

	obj.obj.TriggeredMessageCount = &value
	return obj
}

func (obj *pimIpv6CandidateRpRange) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Name is required
	if obj.obj.Name == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Name is required field on interface PimIpv6CandidateRpRange")
	}

	if obj.obj.GroupAddress != nil {

		err := obj.validateIpv6(obj.GroupAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv6CandidateRpRange.GroupAddress"))
		}

	}

	if obj.obj.GroupPrefixLength != nil {

		if *obj.obj.GroupPrefixLength < 8 || *obj.obj.GroupPrefixLength > 128 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("8 <= PimIpv6CandidateRpRange.GroupPrefixLength <= 128 but Got %d", *obj.obj.GroupPrefixLength))
		}

	}

	if obj.obj.GroupCount != nil {

		if *obj.obj.GroupCount < 1 || *obj.obj.GroupCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6CandidateRpRange.GroupCount <= 4294967295 but Got %d", *obj.obj.GroupCount))
		}

	}

	if obj.obj.RpAddress != nil {

		err := obj.validateIpv6(obj.RpAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv6CandidateRpRange.RpAddress"))
		}

	}

	if obj.obj.RpCount != nil {

		if *obj.obj.RpCount < 1 || *obj.obj.RpCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6CandidateRpRange.RpCount <= 4294967295 but Got %d", *obj.obj.RpCount))
		}

	}

	if obj.obj.Priority != nil {

		if *obj.obj.Priority > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimIpv6CandidateRpRange.Priority <= 255 but Got %d", *obj.obj.Priority))
		}

	}

	if obj.obj.PriorityChangeInterval != nil {

		if *obj.obj.PriorityChangeInterval < 1 || *obj.obj.PriorityChangeInterval > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6CandidateRpRange.PriorityChangeInterval <= 65535 but Got %d", *obj.obj.PriorityChangeInterval))
		}

	}

	if obj.obj.AdvertisementInterval != nil {

		if *obj.obj.AdvertisementInterval < 1 || *obj.obj.AdvertisementInterval > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6CandidateRpRange.AdvertisementInterval <= 65535 but Got %d", *obj.obj.AdvertisementInterval))
		}

	}

	if obj.obj.HoldTime != nil {

		if *obj.obj.HoldTime < 1 || *obj.obj.HoldTime > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6CandidateRpRange.HoldTime <= 65535 but Got %d", *obj.obj.HoldTime))
		}

	}

	if obj.obj.BackoffInterval != nil {

		if *obj.obj.BackoffInterval > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimIpv6CandidateRpRange.BackoffInterval <= 255 but Got %d", *obj.obj.BackoffInterval))
		}

	}

	if obj.obj.TriggeredMessageCount != nil {

		if *obj.obj.TriggeredMessageCount < 1 || *obj.obj.TriggeredMessageCount > 3 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6CandidateRpRange.TriggeredMessageCount <= 3 but Got %d", *obj.obj.TriggeredMessageCount))
		}

	}

}

func (obj *pimIpv6CandidateRpRange) setDefault() {
	if obj.obj.GroupAddress == nil {
		obj.SetGroupAddress("ff15::1")
	}
	if obj.obj.GroupPrefixLength == nil {
		obj.SetGroupPrefixLength(128)
	}
	if obj.obj.GroupCount == nil {
		obj.SetGroupCount(1)
	}
	if obj.obj.RpAddress == nil {
		obj.SetRpAddress("2001::1")
	}
	if obj.obj.RpCount == nil {
		obj.SetRpCount(1)
	}
	if obj.obj.RpGroupMapping == nil {
		obj.SetRpGroupMapping(PimIpv6CandidateRpRangeRpGroupMapping.MESH)

	}
	if obj.obj.Priority == nil {
		obj.SetPriority(192)
	}
	if obj.obj.PriorityMode == nil {
		obj.SetPriorityMode(PimIpv6CandidateRpRangePriorityMode.FIXED)

	}
	if obj.obj.PriorityChangeInterval == nil {
		obj.SetPriorityChangeInterval(60)
	}
	if obj.obj.AdvertisementInterval == nil {
		obj.SetAdvertisementInterval(60)
	}
	if obj.obj.HoldTime == nil {
		obj.SetHoldTime(150)
	}
	if obj.obj.BackoffInterval == nil {
		obj.SetBackoffInterval(3)
	}
	if obj.obj.TriggeredMessageCount == nil {
		obj.SetTriggeredMessageCount(3)
	}

}
