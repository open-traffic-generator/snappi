package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv4JoinPruneRangeStarGToSourceGroup *****
type pimIpv4JoinPruneRangeStarGToSourceGroup struct {
	validation
	obj           *otg.PimIpv4JoinPruneRangeStarGToSourceGroup
	marshaller    marshalPimIpv4JoinPruneRangeStarGToSourceGroup
	unMarshaller  unMarshalPimIpv4JoinPruneRangeStarGToSourceGroup
	sourcesHolder PimIpv4SourceList
}

func NewPimIpv4JoinPruneRangeStarGToSourceGroup() PimIpv4JoinPruneRangeStarGToSourceGroup {
	obj := pimIpv4JoinPruneRangeStarGToSourceGroup{obj: &otg.PimIpv4JoinPruneRangeStarGToSourceGroup{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) msg() *otg.PimIpv4JoinPruneRangeStarGToSourceGroup {
	return obj.obj
}

func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) setMsg(msg *otg.PimIpv4JoinPruneRangeStarGToSourceGroup) PimIpv4JoinPruneRangeStarGToSourceGroup {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv4JoinPruneRangeStarGToSourceGroup struct {
	obj *pimIpv4JoinPruneRangeStarGToSourceGroup
}

type marshalPimIpv4JoinPruneRangeStarGToSourceGroup interface {
	// ToProto marshals PimIpv4JoinPruneRangeStarGToSourceGroup to protobuf object *otg.PimIpv4JoinPruneRangeStarGToSourceGroup
	ToProto() (*otg.PimIpv4JoinPruneRangeStarGToSourceGroup, error)
	// ToPbText marshals PimIpv4JoinPruneRangeStarGToSourceGroup to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv4JoinPruneRangeStarGToSourceGroup to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv4JoinPruneRangeStarGToSourceGroup to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv4JoinPruneRangeStarGToSourceGroup struct {
	obj *pimIpv4JoinPruneRangeStarGToSourceGroup
}

type unMarshalPimIpv4JoinPruneRangeStarGToSourceGroup interface {
	// FromProto unmarshals PimIpv4JoinPruneRangeStarGToSourceGroup from protobuf object *otg.PimIpv4JoinPruneRangeStarGToSourceGroup
	FromProto(msg *otg.PimIpv4JoinPruneRangeStarGToSourceGroup) (PimIpv4JoinPruneRangeStarGToSourceGroup, error)
	// FromPbText unmarshals PimIpv4JoinPruneRangeStarGToSourceGroup from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv4JoinPruneRangeStarGToSourceGroup from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv4JoinPruneRangeStarGToSourceGroup from JSON text
	FromJson(value string) error
}

func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) Marshal() marshalPimIpv4JoinPruneRangeStarGToSourceGroup {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv4JoinPruneRangeStarGToSourceGroup{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) Unmarshal() unMarshalPimIpv4JoinPruneRangeStarGToSourceGroup {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv4JoinPruneRangeStarGToSourceGroup{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv4JoinPruneRangeStarGToSourceGroup) ToProto() (*otg.PimIpv4JoinPruneRangeStarGToSourceGroup, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv4JoinPruneRangeStarGToSourceGroup) FromProto(msg *otg.PimIpv4JoinPruneRangeStarGToSourceGroup) (PimIpv4JoinPruneRangeStarGToSourceGroup, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv4JoinPruneRangeStarGToSourceGroup) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv4JoinPruneRangeStarGToSourceGroup) FromPbText(value string) error {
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

func (m *marshalpimIpv4JoinPruneRangeStarGToSourceGroup) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv4JoinPruneRangeStarGToSourceGroup) FromYaml(value string) error {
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

func (m *marshalpimIpv4JoinPruneRangeStarGToSourceGroup) ToJson() (string, error) {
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

func (m *unMarshalpimIpv4JoinPruneRangeStarGToSourceGroup) FromJson(value string) error {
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

func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) Clone() (PimIpv4JoinPruneRangeStarGToSourceGroup, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv4JoinPruneRangeStarGToSourceGroup()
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

func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) setNil() {
	obj.sourcesHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PimIpv4JoinPruneRangeStarGToSourceGroup is (*,G) membership that switches to (S,G) after switch_over_interval, the last-hop switchover to the shortest path tree (RFC 7761 Section 4.2.1).
type PimIpv4JoinPruneRangeStarGToSourceGroup interface {
	Validation
	// msg marshals PimIpv4JoinPruneRangeStarGToSourceGroup to protobuf object *otg.PimIpv4JoinPruneRangeStarGToSourceGroup
	// and doesn't set defaults
	msg() *otg.PimIpv4JoinPruneRangeStarGToSourceGroup
	// setMsg unmarshals PimIpv4JoinPruneRangeStarGToSourceGroup from protobuf object *otg.PimIpv4JoinPruneRangeStarGToSourceGroup
	// and doesn't set defaults
	setMsg(*otg.PimIpv4JoinPruneRangeStarGToSourceGroup) PimIpv4JoinPruneRangeStarGToSourceGroup
	// provides marshal interface
	Marshal() marshalPimIpv4JoinPruneRangeStarGToSourceGroup
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv4JoinPruneRangeStarGToSourceGroup
	// validate validates PimIpv4JoinPruneRangeStarGToSourceGroup
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv4JoinPruneRangeStarGToSourceGroup, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// RpAddress returns string, set in PimIpv4JoinPruneRangeStarGToSourceGroup.
	RpAddress() string
	// SetRpAddress assigns string provided by user to PimIpv4JoinPruneRangeStarGToSourceGroup
	SetRpAddress(value string) PimIpv4JoinPruneRangeStarGToSourceGroup
	// GroupAddress returns string, set in PimIpv4JoinPruneRangeStarGToSourceGroup.
	GroupAddress() string
	// SetGroupAddress assigns string provided by user to PimIpv4JoinPruneRangeStarGToSourceGroup
	SetGroupAddress(value string) PimIpv4JoinPruneRangeStarGToSourceGroup
	// HasGroupAddress checks if GroupAddress has been set in PimIpv4JoinPruneRangeStarGToSourceGroup
	HasGroupAddress() bool
	// GroupCount returns uint32, set in PimIpv4JoinPruneRangeStarGToSourceGroup.
	GroupCount() uint32
	// SetGroupCount assigns uint32 provided by user to PimIpv4JoinPruneRangeStarGToSourceGroup
	SetGroupCount(value uint32) PimIpv4JoinPruneRangeStarGToSourceGroup
	// HasGroupCount checks if GroupCount has been set in PimIpv4JoinPruneRangeStarGToSourceGroup
	HasGroupCount() bool
	// GroupPrefixLength returns uint32, set in PimIpv4JoinPruneRangeStarGToSourceGroup.
	GroupPrefixLength() uint32
	// SetGroupPrefixLength assigns uint32 provided by user to PimIpv4JoinPruneRangeStarGToSourceGroup
	SetGroupPrefixLength(value uint32) PimIpv4JoinPruneRangeStarGToSourceGroup
	// HasGroupPrefixLength checks if GroupPrefixLength has been set in PimIpv4JoinPruneRangeStarGToSourceGroup
	HasGroupPrefixLength() bool
	// Sources returns PimIpv4SourceList, set in PimIpv4JoinPruneRangeStarGToSourceGroup.
	// PimIpv4SourceList is a range of IPv4 source addresses, incrementing by one. In a Join/Prune message the mask length of a source is the full address length, 32 (RFC 7761 Section 4.9.5.1).
	Sources() PimIpv4SourceList
	// SetSources assigns PimIpv4SourceList provided by user to PimIpv4JoinPruneRangeStarGToSourceGroup.
	// PimIpv4SourceList is a range of IPv4 source addresses, incrementing by one. In a Join/Prune message the mask length of a source is the full address length, 32 (RFC 7761 Section 4.9.5.1).
	SetSources(value PimIpv4SourceList) PimIpv4JoinPruneRangeStarGToSourceGroup
	// HasSources checks if Sources has been set in PimIpv4JoinPruneRangeStarGToSourceGroup
	HasSources() bool
	// GroupSourceMapping returns PimIpv4JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum, set in PimIpv4JoinPruneRangeStarGToSourceGroup
	GroupSourceMapping() PimIpv4JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum
	// SetGroupSourceMapping assigns PimIpv4JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum provided by user to PimIpv4JoinPruneRangeStarGToSourceGroup
	SetGroupSourceMapping(value PimIpv4JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum) PimIpv4JoinPruneRangeStarGToSourceGroup
	// HasGroupSourceMapping checks if GroupSourceMapping has been set in PimIpv4JoinPruneRangeStarGToSourceGroup
	HasGroupSourceMapping() bool
	// SwitchOverInterval returns uint32, set in PimIpv4JoinPruneRangeStarGToSourceGroup.
	SwitchOverInterval() uint32
	// SetSwitchOverInterval assigns uint32 provided by user to PimIpv4JoinPruneRangeStarGToSourceGroup
	SetSwitchOverInterval(value uint32) PimIpv4JoinPruneRangeStarGToSourceGroup
	// HasSwitchOverInterval checks if SwitchOverInterval has been set in PimIpv4JoinPruneRangeStarGToSourceGroup
	HasSwitchOverInterval() bool
	setNil()
}

// The address of the RP, the root of the shared tree.
// RpAddress returns a string
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) RpAddress() string {

	return *obj.obj.RpAddress

}

// The address of the RP, the root of the shared tree.
// SetRpAddress sets the string value in the PimIpv4JoinPruneRangeStarGToSourceGroup object
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) SetRpAddress(value string) PimIpv4JoinPruneRangeStarGToSourceGroup {

	obj.obj.RpAddress = &value
	return obj
}

// The first IPv4 multicast group address.
// GroupAddress returns a string
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) GroupAddress() string {

	return *obj.obj.GroupAddress

}

// The first IPv4 multicast group address.
// GroupAddress returns a string
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) HasGroupAddress() bool {
	return obj.obj.GroupAddress != nil
}

// The first IPv4 multicast group address.
// SetGroupAddress sets the string value in the PimIpv4JoinPruneRangeStarGToSourceGroup object
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) SetGroupAddress(value string) PimIpv4JoinPruneRangeStarGToSourceGroup {

	obj.obj.GroupAddress = &value
	return obj
}

// The number of groups, incrementing by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) GroupCount() uint32 {

	return *obj.obj.GroupCount

}

// The number of groups, incrementing by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) HasGroupCount() bool {
	return obj.obj.GroupCount != nil
}

// The number of groups, incrementing by one from group_address.
// SetGroupCount sets the uint32 value in the PimIpv4JoinPruneRangeStarGToSourceGroup object
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) SetGroupCount(value uint32) PimIpv4JoinPruneRangeStarGToSourceGroup {

	obj.obj.GroupCount = &value
	return obj
}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// GroupPrefixLength returns a uint32
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) GroupPrefixLength() uint32 {

	return *obj.obj.GroupPrefixLength

}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// GroupPrefixLength returns a uint32
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) HasGroupPrefixLength() bool {
	return obj.obj.GroupPrefixLength != nil
}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// SetGroupPrefixLength sets the uint32 value in the PimIpv4JoinPruneRangeStarGToSourceGroup object
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) SetGroupPrefixLength(value uint32) PimIpv4JoinPruneRangeStarGToSourceGroup {

	obj.obj.GroupPrefixLength = &value
	return obj
}

// The sources for which the (S,G) Join is sent at the switchover.
// Sources returns a PimIpv4SourceList
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) Sources() PimIpv4SourceList {
	if obj.obj.Sources == nil {
		obj.obj.Sources = NewPimIpv4SourceList().msg()
	}
	if obj.sourcesHolder == nil {
		obj.sourcesHolder = &pimIpv4SourceList{obj: obj.obj.Sources}
	}
	return obj.sourcesHolder
}

// The sources for which the (S,G) Join is sent at the switchover.
// Sources returns a PimIpv4SourceList
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) HasSources() bool {
	return obj.obj.Sources != nil
}

// The sources for which the (S,G) Join is sent at the switchover.
// SetSources sets the PimIpv4SourceList value in the PimIpv4JoinPruneRangeStarGToSourceGroup object
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) SetSources(value PimIpv4SourceList) PimIpv4JoinPruneRangeStarGToSourceGroup {

	obj.sourcesHolder = nil
	obj.obj.Sources = value.msg()

	return obj
}

type PimIpv4JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum string

// Enum of GroupSourceMapping on PimIpv4JoinPruneRangeStarGToSourceGroup
var PimIpv4JoinPruneRangeStarGToSourceGroupGroupSourceMapping = struct {
	MESH       PimIpv4JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum
	ONE_TO_ONE PimIpv4JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum
}{
	MESH:       PimIpv4JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum("mesh"),
	ONE_TO_ONE: PimIpv4JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum("one_to_one"),
}

func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) GroupSourceMapping() PimIpv4JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum {
	return PimIpv4JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum(obj.obj.GroupSourceMapping.Enum().String())
}

// How sources are paired with groups. mesh - every source with every group. one_to_one - the n-th source with the n-th group.
// GroupSourceMapping returns a string
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) HasGroupSourceMapping() bool {
	return obj.obj.GroupSourceMapping != nil
}

func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) SetGroupSourceMapping(value PimIpv4JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum) PimIpv4JoinPruneRangeStarGToSourceGroup {
	intValue, ok := otg.PimIpv4JoinPruneRangeStarGToSourceGroup_GroupSourceMapping_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PimIpv4JoinPruneRangeStarGToSourceGroupGroupSourceMappingEnum", string(value)))
		return obj
	}
	enumValue := otg.PimIpv4JoinPruneRangeStarGToSourceGroup_GroupSourceMapping_Enum(intValue)
	obj.obj.GroupSourceMapping = &enumValue

	return obj
}

// The time in seconds between the (*,G) Join and the switch to the source tree.
// SwitchOverInterval returns a uint32
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) SwitchOverInterval() uint32 {

	return *obj.obj.SwitchOverInterval

}

// The time in seconds between the (*,G) Join and the switch to the source tree.
// SwitchOverInterval returns a uint32
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) HasSwitchOverInterval() bool {
	return obj.obj.SwitchOverInterval != nil
}

// The time in seconds between the (*,G) Join and the switch to the source tree.
// SetSwitchOverInterval sets the uint32 value in the PimIpv4JoinPruneRangeStarGToSourceGroup object
func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) SetSwitchOverInterval(value uint32) PimIpv4JoinPruneRangeStarGToSourceGroup {

	obj.obj.SwitchOverInterval = &value
	return obj
}

func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// RpAddress is required
	if obj.obj.RpAddress == nil {
		vObj.validationErrors = append(vObj.validationErrors, "RpAddress is required field on interface PimIpv4JoinPruneRangeStarGToSourceGroup")
	}
	if obj.obj.RpAddress != nil {

		err := obj.validateIpv4(obj.RpAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv4JoinPruneRangeStarGToSourceGroup.RpAddress"))
		}

	}

	if obj.obj.GroupAddress != nil {

		err := obj.validateIpv4(obj.GroupAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv4JoinPruneRangeStarGToSourceGroup.GroupAddress"))
		}

	}

	if obj.obj.GroupCount != nil {

		if *obj.obj.GroupCount < 1 || *obj.obj.GroupCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4JoinPruneRangeStarGToSourceGroup.GroupCount <= 4294967295 but Got %d", *obj.obj.GroupCount))
		}

	}

	if obj.obj.GroupPrefixLength != nil {

		if *obj.obj.GroupPrefixLength < 4 || *obj.obj.GroupPrefixLength > 32 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("4 <= PimIpv4JoinPruneRangeStarGToSourceGroup.GroupPrefixLength <= 32 but Got %d", *obj.obj.GroupPrefixLength))
		}

	}

	if obj.obj.Sources != nil {

		obj.Sources().validateObj(vObj, set_default)
	}

	if obj.obj.SwitchOverInterval != nil {

		if *obj.obj.SwitchOverInterval > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimIpv4JoinPruneRangeStarGToSourceGroup.SwitchOverInterval <= 65535 but Got %d", *obj.obj.SwitchOverInterval))
		}

	}

}

func (obj *pimIpv4JoinPruneRangeStarGToSourceGroup) setDefault() {
	if obj.obj.GroupAddress == nil {
		obj.SetGroupAddress("225.0.0.0")
	}
	if obj.obj.GroupCount == nil {
		obj.SetGroupCount(1)
	}
	if obj.obj.GroupPrefixLength == nil {
		obj.SetGroupPrefixLength(32)
	}
	if obj.obj.GroupSourceMapping == nil {
		obj.SetGroupSourceMapping(PimIpv4JoinPruneRangeStarGToSourceGroupGroupSourceMapping.MESH)

	}
	if obj.obj.SwitchOverInterval == nil {
		obj.SetSwitchOverInterval(5)
	}

}
