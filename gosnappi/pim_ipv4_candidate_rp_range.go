package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv4CandidateRpRange *****
type pimIpv4CandidateRpRange struct {
	validation
	obj          *otg.PimIpv4CandidateRpRange
	marshaller   marshalPimIpv4CandidateRpRange
	unMarshaller unMarshalPimIpv4CandidateRpRange
}

func NewPimIpv4CandidateRpRange() PimIpv4CandidateRpRange {
	obj := pimIpv4CandidateRpRange{obj: &otg.PimIpv4CandidateRpRange{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv4CandidateRpRange) msg() *otg.PimIpv4CandidateRpRange {
	return obj.obj
}

func (obj *pimIpv4CandidateRpRange) setMsg(msg *otg.PimIpv4CandidateRpRange) PimIpv4CandidateRpRange {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv4CandidateRpRange struct {
	obj *pimIpv4CandidateRpRange
}

type marshalPimIpv4CandidateRpRange interface {
	// ToProto marshals PimIpv4CandidateRpRange to protobuf object *otg.PimIpv4CandidateRpRange
	ToProto() (*otg.PimIpv4CandidateRpRange, error)
	// ToPbText marshals PimIpv4CandidateRpRange to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv4CandidateRpRange to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv4CandidateRpRange to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv4CandidateRpRange struct {
	obj *pimIpv4CandidateRpRange
}

type unMarshalPimIpv4CandidateRpRange interface {
	// FromProto unmarshals PimIpv4CandidateRpRange from protobuf object *otg.PimIpv4CandidateRpRange
	FromProto(msg *otg.PimIpv4CandidateRpRange) (PimIpv4CandidateRpRange, error)
	// FromPbText unmarshals PimIpv4CandidateRpRange from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv4CandidateRpRange from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv4CandidateRpRange from JSON text
	FromJson(value string) error
}

func (obj *pimIpv4CandidateRpRange) Marshal() marshalPimIpv4CandidateRpRange {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv4CandidateRpRange{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv4CandidateRpRange) Unmarshal() unMarshalPimIpv4CandidateRpRange {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv4CandidateRpRange{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv4CandidateRpRange) ToProto() (*otg.PimIpv4CandidateRpRange, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv4CandidateRpRange) FromProto(msg *otg.PimIpv4CandidateRpRange) (PimIpv4CandidateRpRange, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv4CandidateRpRange) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv4CandidateRpRange) FromPbText(value string) error {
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

func (m *marshalpimIpv4CandidateRpRange) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv4CandidateRpRange) FromYaml(value string) error {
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

func (m *marshalpimIpv4CandidateRpRange) ToJson() (string, error) {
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

func (m *unMarshalpimIpv4CandidateRpRange) FromJson(value string) error {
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

func (obj *pimIpv4CandidateRpRange) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv4CandidateRpRange) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv4CandidateRpRange) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv4CandidateRpRange) Clone() (PimIpv4CandidateRpRange, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv4CandidateRpRange()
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

// PimIpv4CandidateRpRange is a range of candidate RPs (C-RPs) for a range of IPv4 groups. The router sends Candidate-RP-Advertisement messages by unicast to the elected BSR, which puts the RPs in the RP-Set of its Bootstrap messages (RFC 5059 Sections 3.2 and 3.3). The interface needs no bootstrap object. The advertisements are sent once the BSR is known. When the range is withdrawn (see State.Protocol.Pim), an advertisement with Holdtime 0 is sent (RFC 5059 Section 3.2).
type PimIpv4CandidateRpRange interface {
	Validation
	// msg marshals PimIpv4CandidateRpRange to protobuf object *otg.PimIpv4CandidateRpRange
	// and doesn't set defaults
	msg() *otg.PimIpv4CandidateRpRange
	// setMsg unmarshals PimIpv4CandidateRpRange from protobuf object *otg.PimIpv4CandidateRpRange
	// and doesn't set defaults
	setMsg(*otg.PimIpv4CandidateRpRange) PimIpv4CandidateRpRange
	// provides marshal interface
	Marshal() marshalPimIpv4CandidateRpRange
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv4CandidateRpRange
	// validate validates PimIpv4CandidateRpRange
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv4CandidateRpRange, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in PimIpv4CandidateRpRange.
	Name() string
	// SetName assigns string provided by user to PimIpv4CandidateRpRange
	SetName(value string) PimIpv4CandidateRpRange
	// GroupAddress returns string, set in PimIpv4CandidateRpRange.
	GroupAddress() string
	// SetGroupAddress assigns string provided by user to PimIpv4CandidateRpRange
	SetGroupAddress(value string) PimIpv4CandidateRpRange
	// HasGroupAddress checks if GroupAddress has been set in PimIpv4CandidateRpRange
	HasGroupAddress() bool
	// GroupPrefixLength returns uint32, set in PimIpv4CandidateRpRange.
	GroupPrefixLength() uint32
	// SetGroupPrefixLength assigns uint32 provided by user to PimIpv4CandidateRpRange
	SetGroupPrefixLength(value uint32) PimIpv4CandidateRpRange
	// HasGroupPrefixLength checks if GroupPrefixLength has been set in PimIpv4CandidateRpRange
	HasGroupPrefixLength() bool
	// GroupCount returns uint32, set in PimIpv4CandidateRpRange.
	GroupCount() uint32
	// SetGroupCount assigns uint32 provided by user to PimIpv4CandidateRpRange
	SetGroupCount(value uint32) PimIpv4CandidateRpRange
	// HasGroupCount checks if GroupCount has been set in PimIpv4CandidateRpRange
	HasGroupCount() bool
	// RpAddress returns string, set in PimIpv4CandidateRpRange.
	RpAddress() string
	// SetRpAddress assigns string provided by user to PimIpv4CandidateRpRange
	SetRpAddress(value string) PimIpv4CandidateRpRange
	// HasRpAddress checks if RpAddress has been set in PimIpv4CandidateRpRange
	HasRpAddress() bool
	// RpCount returns uint32, set in PimIpv4CandidateRpRange.
	RpCount() uint32
	// SetRpCount assigns uint32 provided by user to PimIpv4CandidateRpRange
	SetRpCount(value uint32) PimIpv4CandidateRpRange
	// HasRpCount checks if RpCount has been set in PimIpv4CandidateRpRange
	HasRpCount() bool
	// RpGroupMapping returns PimIpv4CandidateRpRangeRpGroupMappingEnum, set in PimIpv4CandidateRpRange
	RpGroupMapping() PimIpv4CandidateRpRangeRpGroupMappingEnum
	// SetRpGroupMapping assigns PimIpv4CandidateRpRangeRpGroupMappingEnum provided by user to PimIpv4CandidateRpRange
	SetRpGroupMapping(value PimIpv4CandidateRpRangeRpGroupMappingEnum) PimIpv4CandidateRpRange
	// HasRpGroupMapping checks if RpGroupMapping has been set in PimIpv4CandidateRpRange
	HasRpGroupMapping() bool
	// Priority returns uint32, set in PimIpv4CandidateRpRange.
	Priority() uint32
	// SetPriority assigns uint32 provided by user to PimIpv4CandidateRpRange
	SetPriority(value uint32) PimIpv4CandidateRpRange
	// HasPriority checks if Priority has been set in PimIpv4CandidateRpRange
	HasPriority() bool
	// PriorityMode returns PimIpv4CandidateRpRangePriorityModeEnum, set in PimIpv4CandidateRpRange
	PriorityMode() PimIpv4CandidateRpRangePriorityModeEnum
	// SetPriorityMode assigns PimIpv4CandidateRpRangePriorityModeEnum provided by user to PimIpv4CandidateRpRange
	SetPriorityMode(value PimIpv4CandidateRpRangePriorityModeEnum) PimIpv4CandidateRpRange
	// HasPriorityMode checks if PriorityMode has been set in PimIpv4CandidateRpRange
	HasPriorityMode() bool
	// PriorityChangeInterval returns uint32, set in PimIpv4CandidateRpRange.
	PriorityChangeInterval() uint32
	// SetPriorityChangeInterval assigns uint32 provided by user to PimIpv4CandidateRpRange
	SetPriorityChangeInterval(value uint32) PimIpv4CandidateRpRange
	// HasPriorityChangeInterval checks if PriorityChangeInterval has been set in PimIpv4CandidateRpRange
	HasPriorityChangeInterval() bool
	// AdvertisementInterval returns uint32, set in PimIpv4CandidateRpRange.
	AdvertisementInterval() uint32
	// SetAdvertisementInterval assigns uint32 provided by user to PimIpv4CandidateRpRange
	SetAdvertisementInterval(value uint32) PimIpv4CandidateRpRange
	// HasAdvertisementInterval checks if AdvertisementInterval has been set in PimIpv4CandidateRpRange
	HasAdvertisementInterval() bool
	// HoldTime returns uint32, set in PimIpv4CandidateRpRange.
	HoldTime() uint32
	// SetHoldTime assigns uint32 provided by user to PimIpv4CandidateRpRange
	SetHoldTime(value uint32) PimIpv4CandidateRpRange
	// HasHoldTime checks if HoldTime has been set in PimIpv4CandidateRpRange
	HasHoldTime() bool
	// BackoffInterval returns uint32, set in PimIpv4CandidateRpRange.
	BackoffInterval() uint32
	// SetBackoffInterval assigns uint32 provided by user to PimIpv4CandidateRpRange
	SetBackoffInterval(value uint32) PimIpv4CandidateRpRange
	// HasBackoffInterval checks if BackoffInterval has been set in PimIpv4CandidateRpRange
	HasBackoffInterval() bool
	// TriggeredMessageCount returns uint32, set in PimIpv4CandidateRpRange.
	TriggeredMessageCount() uint32
	// SetTriggeredMessageCount assigns uint32 provided by user to PimIpv4CandidateRpRange
	SetTriggeredMessageCount(value uint32) PimIpv4CandidateRpRange
	// HasTriggeredMessageCount checks if TriggeredMessageCount has been set in PimIpv4CandidateRpRange
	HasTriggeredMessageCount() bool
}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// Name returns a string
func (obj *pimIpv4CandidateRpRange) Name() string {

	return *obj.obj.Name

}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// SetName sets the string value in the PimIpv4CandidateRpRange object
func (obj *pimIpv4CandidateRpRange) SetName(value string) PimIpv4CandidateRpRange {

	obj.obj.Name = &value
	return obj
}

// The first group prefix of the range of groups for which the RPs advertise candidacy.
// GroupAddress returns a string
func (obj *pimIpv4CandidateRpRange) GroupAddress() string {

	return *obj.obj.GroupAddress

}

// The first group prefix of the range of groups for which the RPs advertise candidacy.
// GroupAddress returns a string
func (obj *pimIpv4CandidateRpRange) HasGroupAddress() bool {
	return obj.obj.GroupAddress != nil
}

// The first group prefix of the range of groups for which the RPs advertise candidacy.
// SetGroupAddress sets the string value in the PimIpv4CandidateRpRange object
func (obj *pimIpv4CandidateRpRange) SetGroupAddress(value string) PimIpv4CandidateRpRange {

	obj.obj.GroupAddress = &value
	return obj
}

// The prefix length of each group prefix, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which advertises candidacy for a single group per prefix; a shorter prefix advertises a range. The group prefixes of the range increment by one prefix from group_address.
// GroupPrefixLength returns a uint32
func (obj *pimIpv4CandidateRpRange) GroupPrefixLength() uint32 {

	return *obj.obj.GroupPrefixLength

}

// The prefix length of each group prefix, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which advertises candidacy for a single group per prefix; a shorter prefix advertises a range. The group prefixes of the range increment by one prefix from group_address.
// GroupPrefixLength returns a uint32
func (obj *pimIpv4CandidateRpRange) HasGroupPrefixLength() bool {
	return obj.obj.GroupPrefixLength != nil
}

// The prefix length of each group prefix, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which advertises candidacy for a single group per prefix; a shorter prefix advertises a range. The group prefixes of the range increment by one prefix from group_address.
// SetGroupPrefixLength sets the uint32 value in the PimIpv4CandidateRpRange object
func (obj *pimIpv4CandidateRpRange) SetGroupPrefixLength(value uint32) PimIpv4CandidateRpRange {

	obj.obj.GroupPrefixLength = &value
	return obj
}

// The number of group prefixes in the range.
// GroupCount returns a uint32
func (obj *pimIpv4CandidateRpRange) GroupCount() uint32 {

	return *obj.obj.GroupCount

}

// The number of group prefixes in the range.
// GroupCount returns a uint32
func (obj *pimIpv4CandidateRpRange) HasGroupCount() bool {
	return obj.obj.GroupCount != nil
}

// The number of group prefixes in the range.
// SetGroupCount sets the uint32 value in the PimIpv4CandidateRpRange object
func (obj *pimIpv4CandidateRpRange) SetGroupCount(value uint32) PimIpv4CandidateRpRange {

	obj.obj.GroupCount = &value
	return obj
}

// The first candidate RP address. It is a unicast address of this router, or of an address the router answers for.
// RpAddress returns a string
func (obj *pimIpv4CandidateRpRange) RpAddress() string {

	return *obj.obj.RpAddress

}

// The first candidate RP address. It is a unicast address of this router, or of an address the router answers for.
// RpAddress returns a string
func (obj *pimIpv4CandidateRpRange) HasRpAddress() bool {
	return obj.obj.RpAddress != nil
}

// The first candidate RP address. It is a unicast address of this router, or of an address the router answers for.
// SetRpAddress sets the string value in the PimIpv4CandidateRpRange object
func (obj *pimIpv4CandidateRpRange) SetRpAddress(value string) PimIpv4CandidateRpRange {

	obj.obj.RpAddress = &value
	return obj
}

// The number of candidate RPs simulated, with addresses incrementing by one from rp_address.
// RpCount returns a uint32
func (obj *pimIpv4CandidateRpRange) RpCount() uint32 {

	return *obj.obj.RpCount

}

// The number of candidate RPs simulated, with addresses incrementing by one from rp_address.
// RpCount returns a uint32
func (obj *pimIpv4CandidateRpRange) HasRpCount() bool {
	return obj.obj.RpCount != nil
}

// The number of candidate RPs simulated, with addresses incrementing by one from rp_address.
// SetRpCount sets the uint32 value in the PimIpv4CandidateRpRange object
func (obj *pimIpv4CandidateRpRange) SetRpCount(value uint32) PimIpv4CandidateRpRange {

	obj.obj.RpCount = &value
	return obj
}

type PimIpv4CandidateRpRangeRpGroupMappingEnum string

// Enum of RpGroupMapping on PimIpv4CandidateRpRange
var PimIpv4CandidateRpRangeRpGroupMapping = struct {
	MESH       PimIpv4CandidateRpRangeRpGroupMappingEnum
	ONE_TO_ONE PimIpv4CandidateRpRangeRpGroupMappingEnum
}{
	MESH:       PimIpv4CandidateRpRangeRpGroupMappingEnum("mesh"),
	ONE_TO_ONE: PimIpv4CandidateRpRangeRpGroupMappingEnum("one_to_one"),
}

func (obj *pimIpv4CandidateRpRange) RpGroupMapping() PimIpv4CandidateRpRangeRpGroupMappingEnum {
	return PimIpv4CandidateRpRangeRpGroupMappingEnum(obj.obj.RpGroupMapping.Enum().String())
}

// How RPs are paired with group prefixes. mesh - every RP advertises every group prefix. one_to_one - the n-th RP advertises the n-th group prefix only.
// RpGroupMapping returns a string
func (obj *pimIpv4CandidateRpRange) HasRpGroupMapping() bool {
	return obj.obj.RpGroupMapping != nil
}

func (obj *pimIpv4CandidateRpRange) SetRpGroupMapping(value PimIpv4CandidateRpRangeRpGroupMappingEnum) PimIpv4CandidateRpRange {
	intValue, ok := otg.PimIpv4CandidateRpRange_RpGroupMapping_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PimIpv4CandidateRpRangeRpGroupMappingEnum", string(value)))
		return obj
	}
	enumValue := otg.PimIpv4CandidateRpRange_RpGroupMapping_Enum(intValue)
	obj.obj.RpGroupMapping = &enumValue

	return obj
}

// The RP Priority sent in Candidate-RP-Advertisement messages (RFC 5059 Section 4.2). A lower value is a higher priority. RFC 5059 Section 3.2 gives 192 as the default.
// Priority returns a uint32
func (obj *pimIpv4CandidateRpRange) Priority() uint32 {

	return *obj.obj.Priority

}

// The RP Priority sent in Candidate-RP-Advertisement messages (RFC 5059 Section 4.2). A lower value is a higher priority. RFC 5059 Section 3.2 gives 192 as the default.
// Priority returns a uint32
func (obj *pimIpv4CandidateRpRange) HasPriority() bool {
	return obj.obj.Priority != nil
}

// The RP Priority sent in Candidate-RP-Advertisement messages (RFC 5059 Section 4.2). A lower value is a higher priority. RFC 5059 Section 3.2 gives 192 as the default.
// SetPriority sets the uint32 value in the PimIpv4CandidateRpRange object
func (obj *pimIpv4CandidateRpRange) SetPriority(value uint32) PimIpv4CandidateRpRange {

	obj.obj.Priority = &value
	return obj
}

type PimIpv4CandidateRpRangePriorityModeEnum string

// Enum of PriorityMode on PimIpv4CandidateRpRange
var PimIpv4CandidateRpRangePriorityMode = struct {
	FIXED       PimIpv4CandidateRpRangePriorityModeEnum
	INCREMENTAL PimIpv4CandidateRpRangePriorityModeEnum
	RANDOM      PimIpv4CandidateRpRangePriorityModeEnum
}{
	FIXED:       PimIpv4CandidateRpRangePriorityModeEnum("fixed"),
	INCREMENTAL: PimIpv4CandidateRpRangePriorityModeEnum("incremental"),
	RANDOM:      PimIpv4CandidateRpRangePriorityModeEnum("random"),
}

func (obj *pimIpv4CandidateRpRange) PriorityMode() PimIpv4CandidateRpRangePriorityModeEnum {
	return PimIpv4CandidateRpRangePriorityModeEnum(obj.obj.PriorityMode.Enum().String())
}

// How the priority of the candidate RPs is chosen. fixed - every RP sends priority. incremental - the priority of each RP is increased by one at every priority_change_interval, starting from priority. random - each RP takes a random priority at every priority_change_interval. Changing the priority changes which RP the BSR elects for a group.
// PriorityMode returns a string
func (obj *pimIpv4CandidateRpRange) HasPriorityMode() bool {
	return obj.obj.PriorityMode != nil
}

func (obj *pimIpv4CandidateRpRange) SetPriorityMode(value PimIpv4CandidateRpRangePriorityModeEnum) PimIpv4CandidateRpRange {
	intValue, ok := otg.PimIpv4CandidateRpRange_PriorityMode_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PimIpv4CandidateRpRangePriorityModeEnum", string(value)))
		return obj
	}
	enumValue := otg.PimIpv4CandidateRpRange_PriorityMode_Enum(intValue)
	obj.obj.PriorityMode = &enumValue

	return obj
}

// The interval in seconds at which the priority changes. It has an effect only when priority_mode is not fixed.
// PriorityChangeInterval returns a uint32
func (obj *pimIpv4CandidateRpRange) PriorityChangeInterval() uint32 {

	return *obj.obj.PriorityChangeInterval

}

// The interval in seconds at which the priority changes. It has an effect only when priority_mode is not fixed.
// PriorityChangeInterval returns a uint32
func (obj *pimIpv4CandidateRpRange) HasPriorityChangeInterval() bool {
	return obj.obj.PriorityChangeInterval != nil
}

// The interval in seconds at which the priority changes. It has an effect only when priority_mode is not fixed.
// SetPriorityChangeInterval sets the uint32 value in the PimIpv4CandidateRpRange object
func (obj *pimIpv4CandidateRpRange) SetPriorityChangeInterval(value uint32) PimIpv4CandidateRpRange {

	obj.obj.PriorityChangeInterval = &value
	return obj
}

// C-RP-Adv_Period in seconds, the interval between advertisements (RFC 5059 Section 5). Default 60.
// AdvertisementInterval returns a uint32
func (obj *pimIpv4CandidateRpRange) AdvertisementInterval() uint32 {

	return *obj.obj.AdvertisementInterval

}

// C-RP-Adv_Period in seconds, the interval between advertisements (RFC 5059 Section 5). Default 60.
// AdvertisementInterval returns a uint32
func (obj *pimIpv4CandidateRpRange) HasAdvertisementInterval() bool {
	return obj.obj.AdvertisementInterval != nil
}

// C-RP-Adv_Period in seconds, the interval between advertisements (RFC 5059 Section 5). Default 60.
// SetAdvertisementInterval sets the uint32 value in the PimIpv4CandidateRpRange object
func (obj *pimIpv4CandidateRpRange) SetAdvertisementInterval(value uint32) PimIpv4CandidateRpRange {

	obj.obj.AdvertisementInterval = &value
	return obj
}

// The Holdtime in seconds sent in advertisements: how long the BSR keeps the RP in the RP-Set (RFC 5059 Section 4.2), which sets it to 2.5 times advertisement_interval, 150 seconds by default.
// HoldTime returns a uint32
func (obj *pimIpv4CandidateRpRange) HoldTime() uint32 {

	return *obj.obj.HoldTime

}

// The Holdtime in seconds sent in advertisements: how long the BSR keeps the RP in the RP-Set (RFC 5059 Section 4.2), which sets it to 2.5 times advertisement_interval, 150 seconds by default.
// HoldTime returns a uint32
func (obj *pimIpv4CandidateRpRange) HasHoldTime() bool {
	return obj.obj.HoldTime != nil
}

// The Holdtime in seconds sent in advertisements: how long the BSR keeps the RP in the RP-Set (RFC 5059 Section 4.2), which sets it to 2.5 times advertisement_interval, 150 seconds by default.
// SetHoldTime sets the uint32 value in the PimIpv4CandidateRpRange object
func (obj *pimIpv4CandidateRpRange) SetHoldTime(value uint32) PimIpv4CandidateRpRange {

	obj.obj.HoldTime = &value
	return obj
}

// C-RP-Adv_Backoff in seconds (RFC 5059 Section 5): when a new BSR is found, the first advertisement is delayed by a random time up to this value.
// BackoffInterval returns a uint32
func (obj *pimIpv4CandidateRpRange) BackoffInterval() uint32 {

	return *obj.obj.BackoffInterval

}

// C-RP-Adv_Backoff in seconds (RFC 5059 Section 5): when a new BSR is found, the first advertisement is delayed by a random time up to this value.
// BackoffInterval returns a uint32
func (obj *pimIpv4CandidateRpRange) HasBackoffInterval() bool {
	return obj.obj.BackoffInterval != nil
}

// C-RP-Adv_Backoff in seconds (RFC 5059 Section 5): when a new BSR is found, the first advertisement is delayed by a random time up to this value.
// SetBackoffInterval sets the uint32 value in the PimIpv4CandidateRpRange object
func (obj *pimIpv4CandidateRpRange) SetBackoffInterval(value uint32) PimIpv4CandidateRpRange {

	obj.obj.BackoffInterval = &value
	return obj
}

// The number of times an advertisement is sent to a newly elected BSR, before the periodic advertisements continue. RFC 5059 Section 3.2 requires one to three and recommends three.
// TriggeredMessageCount returns a uint32
func (obj *pimIpv4CandidateRpRange) TriggeredMessageCount() uint32 {

	return *obj.obj.TriggeredMessageCount

}

// The number of times an advertisement is sent to a newly elected BSR, before the periodic advertisements continue. RFC 5059 Section 3.2 requires one to three and recommends three.
// TriggeredMessageCount returns a uint32
func (obj *pimIpv4CandidateRpRange) HasTriggeredMessageCount() bool {
	return obj.obj.TriggeredMessageCount != nil
}

// The number of times an advertisement is sent to a newly elected BSR, before the periodic advertisements continue. RFC 5059 Section 3.2 requires one to three and recommends three.
// SetTriggeredMessageCount sets the uint32 value in the PimIpv4CandidateRpRange object
func (obj *pimIpv4CandidateRpRange) SetTriggeredMessageCount(value uint32) PimIpv4CandidateRpRange {

	obj.obj.TriggeredMessageCount = &value
	return obj
}

func (obj *pimIpv4CandidateRpRange) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Name is required
	if obj.obj.Name == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Name is required field on interface PimIpv4CandidateRpRange")
	}

	if obj.obj.GroupAddress != nil {

		err := obj.validateIpv4(obj.GroupAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv4CandidateRpRange.GroupAddress"))
		}

	}

	if obj.obj.GroupPrefixLength != nil {

		if *obj.obj.GroupPrefixLength < 4 || *obj.obj.GroupPrefixLength > 32 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("4 <= PimIpv4CandidateRpRange.GroupPrefixLength <= 32 but Got %d", *obj.obj.GroupPrefixLength))
		}

	}

	if obj.obj.GroupCount != nil {

		if *obj.obj.GroupCount < 1 || *obj.obj.GroupCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4CandidateRpRange.GroupCount <= 4294967295 but Got %d", *obj.obj.GroupCount))
		}

	}

	if obj.obj.RpAddress != nil {

		err := obj.validateIpv4(obj.RpAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv4CandidateRpRange.RpAddress"))
		}

	}

	if obj.obj.RpCount != nil {

		if *obj.obj.RpCount < 1 || *obj.obj.RpCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4CandidateRpRange.RpCount <= 4294967295 but Got %d", *obj.obj.RpCount))
		}

	}

	if obj.obj.Priority != nil {

		if *obj.obj.Priority > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimIpv4CandidateRpRange.Priority <= 255 but Got %d", *obj.obj.Priority))
		}

	}

	if obj.obj.PriorityChangeInterval != nil {

		if *obj.obj.PriorityChangeInterval < 1 || *obj.obj.PriorityChangeInterval > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4CandidateRpRange.PriorityChangeInterval <= 65535 but Got %d", *obj.obj.PriorityChangeInterval))
		}

	}

	if obj.obj.AdvertisementInterval != nil {

		if *obj.obj.AdvertisementInterval < 1 || *obj.obj.AdvertisementInterval > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4CandidateRpRange.AdvertisementInterval <= 65535 but Got %d", *obj.obj.AdvertisementInterval))
		}

	}

	if obj.obj.HoldTime != nil {

		if *obj.obj.HoldTime < 1 || *obj.obj.HoldTime > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4CandidateRpRange.HoldTime <= 65535 but Got %d", *obj.obj.HoldTime))
		}

	}

	if obj.obj.BackoffInterval != nil {

		if *obj.obj.BackoffInterval > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimIpv4CandidateRpRange.BackoffInterval <= 255 but Got %d", *obj.obj.BackoffInterval))
		}

	}

	if obj.obj.TriggeredMessageCount != nil {

		if *obj.obj.TriggeredMessageCount < 1 || *obj.obj.TriggeredMessageCount > 3 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4CandidateRpRange.TriggeredMessageCount <= 3 but Got %d", *obj.obj.TriggeredMessageCount))
		}

	}

}

func (obj *pimIpv4CandidateRpRange) setDefault() {
	if obj.obj.GroupAddress == nil {
		obj.SetGroupAddress("225.0.0.0")
	}
	if obj.obj.GroupPrefixLength == nil {
		obj.SetGroupPrefixLength(32)
	}
	if obj.obj.GroupCount == nil {
		obj.SetGroupCount(1)
	}
	if obj.obj.RpAddress == nil {
		obj.SetRpAddress("0.0.0.1")
	}
	if obj.obj.RpCount == nil {
		obj.SetRpCount(1)
	}
	if obj.obj.RpGroupMapping == nil {
		obj.SetRpGroupMapping(PimIpv4CandidateRpRangeRpGroupMapping.MESH)

	}
	if obj.obj.Priority == nil {
		obj.SetPriority(192)
	}
	if obj.obj.PriorityMode == nil {
		obj.SetPriorityMode(PimIpv4CandidateRpRangePriorityMode.FIXED)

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
