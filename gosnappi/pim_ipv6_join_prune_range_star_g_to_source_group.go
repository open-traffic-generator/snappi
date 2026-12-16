package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv6JoinPruneRangeStarGToSourceGroup *****
type pimIpv6JoinPruneRangeStarGToSourceGroup struct {
	validation
	obj           *otg.PimIpv6JoinPruneRangeStarGToSourceGroup
	marshaller    marshalPimIpv6JoinPruneRangeStarGToSourceGroup
	unMarshaller  unMarshalPimIpv6JoinPruneRangeStarGToSourceGroup
	sourcesHolder PimIpv6SourceList
}

func NewPimIpv6JoinPruneRangeStarGToSourceGroup() PimIpv6JoinPruneRangeStarGToSourceGroup {
	obj := pimIpv6JoinPruneRangeStarGToSourceGroup{obj: &otg.PimIpv6JoinPruneRangeStarGToSourceGroup{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) msg() *otg.PimIpv6JoinPruneRangeStarGToSourceGroup {
	return obj.obj
}

func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) setMsg(msg *otg.PimIpv6JoinPruneRangeStarGToSourceGroup) PimIpv6JoinPruneRangeStarGToSourceGroup {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv6JoinPruneRangeStarGToSourceGroup struct {
	obj *pimIpv6JoinPruneRangeStarGToSourceGroup
}

type marshalPimIpv6JoinPruneRangeStarGToSourceGroup interface {
	// ToProto marshals PimIpv6JoinPruneRangeStarGToSourceGroup to protobuf object *otg.PimIpv6JoinPruneRangeStarGToSourceGroup
	ToProto() (*otg.PimIpv6JoinPruneRangeStarGToSourceGroup, error)
	// ToPbText marshals PimIpv6JoinPruneRangeStarGToSourceGroup to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv6JoinPruneRangeStarGToSourceGroup to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv6JoinPruneRangeStarGToSourceGroup to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv6JoinPruneRangeStarGToSourceGroup struct {
	obj *pimIpv6JoinPruneRangeStarGToSourceGroup
}

type unMarshalPimIpv6JoinPruneRangeStarGToSourceGroup interface {
	// FromProto unmarshals PimIpv6JoinPruneRangeStarGToSourceGroup from protobuf object *otg.PimIpv6JoinPruneRangeStarGToSourceGroup
	FromProto(msg *otg.PimIpv6JoinPruneRangeStarGToSourceGroup) (PimIpv6JoinPruneRangeStarGToSourceGroup, error)
	// FromPbText unmarshals PimIpv6JoinPruneRangeStarGToSourceGroup from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv6JoinPruneRangeStarGToSourceGroup from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv6JoinPruneRangeStarGToSourceGroup from JSON text
	FromJson(value string) error
}

func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) Marshal() marshalPimIpv6JoinPruneRangeStarGToSourceGroup {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv6JoinPruneRangeStarGToSourceGroup{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) Unmarshal() unMarshalPimIpv6JoinPruneRangeStarGToSourceGroup {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv6JoinPruneRangeStarGToSourceGroup{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv6JoinPruneRangeStarGToSourceGroup) ToProto() (*otg.PimIpv6JoinPruneRangeStarGToSourceGroup, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv6JoinPruneRangeStarGToSourceGroup) FromProto(msg *otg.PimIpv6JoinPruneRangeStarGToSourceGroup) (PimIpv6JoinPruneRangeStarGToSourceGroup, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv6JoinPruneRangeStarGToSourceGroup) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv6JoinPruneRangeStarGToSourceGroup) FromPbText(value string) error {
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

func (m *marshalpimIpv6JoinPruneRangeStarGToSourceGroup) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv6JoinPruneRangeStarGToSourceGroup) FromYaml(value string) error {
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

func (m *marshalpimIpv6JoinPruneRangeStarGToSourceGroup) ToJson() (string, error) {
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

func (m *unMarshalpimIpv6JoinPruneRangeStarGToSourceGroup) FromJson(value string) error {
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

func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) Clone() (PimIpv6JoinPruneRangeStarGToSourceGroup, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv6JoinPruneRangeStarGToSourceGroup()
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

func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) setNil() {
	obj.sourcesHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PimIpv6JoinPruneRangeStarGToSourceGroup is (*,G) membership that switches to (S,G) after switch_over_interval, the last-hop switchover to the shortest path tree (RFC 7761 Section 4.2.1).
type PimIpv6JoinPruneRangeStarGToSourceGroup interface {
	Validation
	// msg marshals PimIpv6JoinPruneRangeStarGToSourceGroup to protobuf object *otg.PimIpv6JoinPruneRangeStarGToSourceGroup
	// and doesn't set defaults
	msg() *otg.PimIpv6JoinPruneRangeStarGToSourceGroup
	// setMsg unmarshals PimIpv6JoinPruneRangeStarGToSourceGroup from protobuf object *otg.PimIpv6JoinPruneRangeStarGToSourceGroup
	// and doesn't set defaults
	setMsg(*otg.PimIpv6JoinPruneRangeStarGToSourceGroup) PimIpv6JoinPruneRangeStarGToSourceGroup
	// provides marshal interface
	Marshal() marshalPimIpv6JoinPruneRangeStarGToSourceGroup
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv6JoinPruneRangeStarGToSourceGroup
	// validate validates PimIpv6JoinPruneRangeStarGToSourceGroup
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv6JoinPruneRangeStarGToSourceGroup, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// RpAddress returns string, set in PimIpv6JoinPruneRangeStarGToSourceGroup.
	RpAddress() string
	// SetRpAddress assigns string provided by user to PimIpv6JoinPruneRangeStarGToSourceGroup
	SetRpAddress(value string) PimIpv6JoinPruneRangeStarGToSourceGroup
	// GroupAddress returns string, set in PimIpv6JoinPruneRangeStarGToSourceGroup.
	GroupAddress() string
	// SetGroupAddress assigns string provided by user to PimIpv6JoinPruneRangeStarGToSourceGroup
	SetGroupAddress(value string) PimIpv6JoinPruneRangeStarGToSourceGroup
	// HasGroupAddress checks if GroupAddress has been set in PimIpv6JoinPruneRangeStarGToSourceGroup
	HasGroupAddress() bool
	// GroupCount returns uint32, set in PimIpv6JoinPruneRangeStarGToSourceGroup.
	GroupCount() uint32
	// SetGroupCount assigns uint32 provided by user to PimIpv6JoinPruneRangeStarGToSourceGroup
	SetGroupCount(value uint32) PimIpv6JoinPruneRangeStarGToSourceGroup
	// HasGroupCount checks if GroupCount has been set in PimIpv6JoinPruneRangeStarGToSourceGroup
	HasGroupCount() bool
	// GroupPrefixLength returns uint32, set in PimIpv6JoinPruneRangeStarGToSourceGroup.
	GroupPrefixLength() uint32
	// SetGroupPrefixLength assigns uint32 provided by user to PimIpv6JoinPruneRangeStarGToSourceGroup
	SetGroupPrefixLength(value uint32) PimIpv6JoinPruneRangeStarGToSourceGroup
	// HasGroupPrefixLength checks if GroupPrefixLength has been set in PimIpv6JoinPruneRangeStarGToSourceGroup
	HasGroupPrefixLength() bool
	// Sources returns PimIpv6SourceList, set in PimIpv6JoinPruneRangeStarGToSourceGroup.
	// PimIpv6SourceList is a range of IPv6 source addresses, incrementing by one. In a Join/Prune message the mask length of a source is the full address length, 128 (RFC 7761 Section 4.9.5.1).
	Sources() PimIpv6SourceList
	// SetSources assigns PimIpv6SourceList provided by user to PimIpv6JoinPruneRangeStarGToSourceGroup.
	// PimIpv6SourceList is a range of IPv6 source addresses, incrementing by one. In a Join/Prune message the mask length of a source is the full address length, 128 (RFC 7761 Section 4.9.5.1).
	SetSources(value PimIpv6SourceList) PimIpv6JoinPruneRangeStarGToSourceGroup
	// HasSources checks if Sources has been set in PimIpv6JoinPruneRangeStarGToSourceGroup
	HasSources() bool
	// GroupSourceMapping returns PimIpv6JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum, set in PimIpv6JoinPruneRangeStarGToSourceGroup
	GroupSourceMapping() PimIpv6JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum
	// SetGroupSourceMapping assigns PimIpv6JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum provided by user to PimIpv6JoinPruneRangeStarGToSourceGroup
	SetGroupSourceMapping(value PimIpv6JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum) PimIpv6JoinPruneRangeStarGToSourceGroup
	// HasGroupSourceMapping checks if GroupSourceMapping has been set in PimIpv6JoinPruneRangeStarGToSourceGroup
	HasGroupSourceMapping() bool
	// SwitchOverInterval returns uint32, set in PimIpv6JoinPruneRangeStarGToSourceGroup.
	SwitchOverInterval() uint32
	// SetSwitchOverInterval assigns uint32 provided by user to PimIpv6JoinPruneRangeStarGToSourceGroup
	SetSwitchOverInterval(value uint32) PimIpv6JoinPruneRangeStarGToSourceGroup
	// HasSwitchOverInterval checks if SwitchOverInterval has been set in PimIpv6JoinPruneRangeStarGToSourceGroup
	HasSwitchOverInterval() bool
	setNil()
}

// The address of the RP, the root of the shared tree.
// RpAddress returns a string
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) RpAddress() string {

	return *obj.obj.RpAddress

}

// The address of the RP, the root of the shared tree.
// SetRpAddress sets the string value in the PimIpv6JoinPruneRangeStarGToSourceGroup object
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) SetRpAddress(value string) PimIpv6JoinPruneRangeStarGToSourceGroup {

	obj.obj.RpAddress = &value
	return obj
}

// The first IPv6 multicast group address.
// GroupAddress returns a string
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) GroupAddress() string {

	return *obj.obj.GroupAddress

}

// The first IPv6 multicast group address.
// GroupAddress returns a string
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) HasGroupAddress() bool {
	return obj.obj.GroupAddress != nil
}

// The first IPv6 multicast group address.
// SetGroupAddress sets the string value in the PimIpv6JoinPruneRangeStarGToSourceGroup object
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) SetGroupAddress(value string) PimIpv6JoinPruneRangeStarGToSourceGroup {

	obj.obj.GroupAddress = &value
	return obj
}

// The number of groups, incrementing by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) GroupCount() uint32 {

	return *obj.obj.GroupCount

}

// The number of groups, incrementing by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) HasGroupCount() bool {
	return obj.obj.GroupCount != nil
}

// The number of groups, incrementing by one from group_address.
// SetGroupCount sets the uint32 value in the PimIpv6JoinPruneRangeStarGToSourceGroup object
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) SetGroupCount(value uint32) PimIpv6JoinPruneRangeStarGToSourceGroup {

	obj.obj.GroupCount = &value
	return obj
}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// GroupPrefixLength returns a uint32
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) GroupPrefixLength() uint32 {

	return *obj.obj.GroupPrefixLength

}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// GroupPrefixLength returns a uint32
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) HasGroupPrefixLength() bool {
	return obj.obj.GroupPrefixLength != nil
}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// SetGroupPrefixLength sets the uint32 value in the PimIpv6JoinPruneRangeStarGToSourceGroup object
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) SetGroupPrefixLength(value uint32) PimIpv6JoinPruneRangeStarGToSourceGroup {

	obj.obj.GroupPrefixLength = &value
	return obj
}

// The sources for which the (S,G) Join is sent at the switchover.
// Sources returns a PimIpv6SourceList
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) Sources() PimIpv6SourceList {
	if obj.obj.Sources == nil {
		obj.obj.Sources = NewPimIpv6SourceList().msg()
	}
	if obj.sourcesHolder == nil {
		obj.sourcesHolder = &pimIpv6SourceList{obj: obj.obj.Sources}
	}
	return obj.sourcesHolder
}

// The sources for which the (S,G) Join is sent at the switchover.
// Sources returns a PimIpv6SourceList
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) HasSources() bool {
	return obj.obj.Sources != nil
}

// The sources for which the (S,G) Join is sent at the switchover.
// SetSources sets the PimIpv6SourceList value in the PimIpv6JoinPruneRangeStarGToSourceGroup object
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) SetSources(value PimIpv6SourceList) PimIpv6JoinPruneRangeStarGToSourceGroup {

	obj.sourcesHolder = nil
	obj.obj.Sources = value.msg()

	return obj
}

type PimIpv6JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum string

// Enum of GroupSourceMapping on PimIpv6JoinPruneRangeStarGToSourceGroup
var PimIpv6JoinPruneRangeStarGToSourceGroupGroupSourceMapping = struct {
	MESH       PimIpv6JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum
	ONE_TO_ONE PimIpv6JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum
}{
	MESH:       PimIpv6JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum("mesh"),
	ONE_TO_ONE: PimIpv6JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum("one_to_one"),
}

func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) GroupSourceMapping() PimIpv6JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum {
	return PimIpv6JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum(obj.obj.GroupSourceMapping.Enum().String())
}

// How sources are paired with groups. mesh - every source with every group. one_to_one - the n-th source with the n-th group.
// GroupSourceMapping returns a string
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) HasGroupSourceMapping() bool {
	return obj.obj.GroupSourceMapping != nil
}

func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) SetGroupSourceMapping(value PimIpv6JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum) PimIpv6JoinPruneRangeStarGToSourceGroup {
	intValue, ok := otg.PimIpv6JoinPruneRangeStarGToSourceGroup_GroupSourceMapping_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PimIpv6JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum", string(value)))
		return obj
	}
	enumValue := otg.PimIpv6JoinPruneRangeStarGToSourceGroup_GroupSourceMapping_Enum(intValue)
	obj.obj.GroupSourceMapping = &enumValue

	return obj
}

// The time in seconds between the (*,G) Join and the switch to the source tree.
// SwitchOverInterval returns a uint32
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) SwitchOverInterval() uint32 {

	return *obj.obj.SwitchOverInterval

}

// The time in seconds between the (*,G) Join and the switch to the source tree.
// SwitchOverInterval returns a uint32
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) HasSwitchOverInterval() bool {
	return obj.obj.SwitchOverInterval != nil
}

// The time in seconds between the (*,G) Join and the switch to the source tree.
// SetSwitchOverInterval sets the uint32 value in the PimIpv6JoinPruneRangeStarGToSourceGroup object
func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) SetSwitchOverInterval(value uint32) PimIpv6JoinPruneRangeStarGToSourceGroup {

	obj.obj.SwitchOverInterval = &value
	return obj
}

func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// RpAddress is required
	if obj.obj.RpAddress == nil {
		vObj.validationErrors = append(vObj.validationErrors, "RpAddress is required field on interface PimIpv6JoinPruneRangeStarGToSourceGroup")
	}
	if obj.obj.RpAddress != nil {

		err := obj.validateIpv6(obj.RpAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv6JoinPruneRangeStarGToSourceGroup.RpAddress"))
		}

	}

	if obj.obj.GroupAddress != nil {

		err := obj.validateIpv6(obj.GroupAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv6JoinPruneRangeStarGToSourceGroup.GroupAddress"))
		}

	}

	if obj.obj.GroupCount != nil {

		if *obj.obj.GroupCount < 1 || *obj.obj.GroupCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6JoinPruneRangeStarGToSourceGroup.GroupCount <= 4294967295 but Got %d", *obj.obj.GroupCount))
		}

	}

	if obj.obj.GroupPrefixLength != nil {

		if *obj.obj.GroupPrefixLength < 8 || *obj.obj.GroupPrefixLength > 128 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("8 <= PimIpv6JoinPruneRangeStarGToSourceGroup.GroupPrefixLength <= 128 but Got %d", *obj.obj.GroupPrefixLength))
		}

	}

	if obj.obj.Sources != nil {

		obj.Sources().validateObj(vObj, set_default)
	}

	if obj.obj.SwitchOverInterval != nil {

		if *obj.obj.SwitchOverInterval > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimIpv6JoinPruneRangeStarGToSourceGroup.SwitchOverInterval <= 65535 but Got %d", *obj.obj.SwitchOverInterval))
		}

	}

}

func (obj *pimIpv6JoinPruneRangeStarGToSourceGroup) setDefault() {
	if obj.obj.GroupAddress == nil {
		obj.SetGroupAddress("ff15::1")
	}
	if obj.obj.GroupCount == nil {
		obj.SetGroupCount(1)
	}
	if obj.obj.GroupPrefixLength == nil {
		obj.SetGroupPrefixLength(128)
	}
	if obj.obj.GroupSourceMapping == nil {
		obj.SetGroupSourceMapping(PimIpv6JoinPruneRangeStarGToSourceGroupGroupSourceMapping.MESH)

	}
	if obj.obj.SwitchOverInterval == nil {
		obj.SetSwitchOverInterval(5)
	}

}
