package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv6JoinPruneRangeSourceGroup *****
type pimIpv6JoinPruneRangeSourceGroup struct {
	validation
	obj           *otg.PimIpv6JoinPruneRangeSourceGroup
	marshaller    marshalPimIpv6JoinPruneRangeSourceGroup
	unMarshaller  unMarshalPimIpv6JoinPruneRangeSourceGroup
	sourcesHolder PimIpv6SourceList
}

func NewPimIpv6JoinPruneRangeSourceGroup() PimIpv6JoinPruneRangeSourceGroup {
	obj := pimIpv6JoinPruneRangeSourceGroup{obj: &otg.PimIpv6JoinPruneRangeSourceGroup{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv6JoinPruneRangeSourceGroup) msg() *otg.PimIpv6JoinPruneRangeSourceGroup {
	return obj.obj
}

func (obj *pimIpv6JoinPruneRangeSourceGroup) setMsg(msg *otg.PimIpv6JoinPruneRangeSourceGroup) PimIpv6JoinPruneRangeSourceGroup {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv6JoinPruneRangeSourceGroup struct {
	obj *pimIpv6JoinPruneRangeSourceGroup
}

type marshalPimIpv6JoinPruneRangeSourceGroup interface {
	// ToProto marshals PimIpv6JoinPruneRangeSourceGroup to protobuf object *otg.PimIpv6JoinPruneRangeSourceGroup
	ToProto() (*otg.PimIpv6JoinPruneRangeSourceGroup, error)
	// ToPbText marshals PimIpv6JoinPruneRangeSourceGroup to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv6JoinPruneRangeSourceGroup to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv6JoinPruneRangeSourceGroup to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv6JoinPruneRangeSourceGroup struct {
	obj *pimIpv6JoinPruneRangeSourceGroup
}

type unMarshalPimIpv6JoinPruneRangeSourceGroup interface {
	// FromProto unmarshals PimIpv6JoinPruneRangeSourceGroup from protobuf object *otg.PimIpv6JoinPruneRangeSourceGroup
	FromProto(msg *otg.PimIpv6JoinPruneRangeSourceGroup) (PimIpv6JoinPruneRangeSourceGroup, error)
	// FromPbText unmarshals PimIpv6JoinPruneRangeSourceGroup from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv6JoinPruneRangeSourceGroup from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv6JoinPruneRangeSourceGroup from JSON text
	FromJson(value string) error
}

func (obj *pimIpv6JoinPruneRangeSourceGroup) Marshal() marshalPimIpv6JoinPruneRangeSourceGroup {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv6JoinPruneRangeSourceGroup{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv6JoinPruneRangeSourceGroup) Unmarshal() unMarshalPimIpv6JoinPruneRangeSourceGroup {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv6JoinPruneRangeSourceGroup{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv6JoinPruneRangeSourceGroup) ToProto() (*otg.PimIpv6JoinPruneRangeSourceGroup, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv6JoinPruneRangeSourceGroup) FromProto(msg *otg.PimIpv6JoinPruneRangeSourceGroup) (PimIpv6JoinPruneRangeSourceGroup, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv6JoinPruneRangeSourceGroup) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv6JoinPruneRangeSourceGroup) FromPbText(value string) error {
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

func (m *marshalpimIpv6JoinPruneRangeSourceGroup) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv6JoinPruneRangeSourceGroup) FromYaml(value string) error {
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

func (m *marshalpimIpv6JoinPruneRangeSourceGroup) ToJson() (string, error) {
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

func (m *unMarshalpimIpv6JoinPruneRangeSourceGroup) FromJson(value string) error {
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

func (obj *pimIpv6JoinPruneRangeSourceGroup) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv6JoinPruneRangeSourceGroup) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv6JoinPruneRangeSourceGroup) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv6JoinPruneRangeSourceGroup) Clone() (PimIpv6JoinPruneRangeSourceGroup, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv6JoinPruneRangeSourceGroup()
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

func (obj *pimIpv6JoinPruneRangeSourceGroup) setNil() {
	obj.sourcesHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PimIpv6JoinPruneRangeSourceGroup is (S,G) membership for a range of IPv6 sources and groups (RFC 7761 Section 4.5.5). Joins in the SSM range, ff3x::/32 (RFC 4607), are sent the same way.
type PimIpv6JoinPruneRangeSourceGroup interface {
	Validation
	// msg marshals PimIpv6JoinPruneRangeSourceGroup to protobuf object *otg.PimIpv6JoinPruneRangeSourceGroup
	// and doesn't set defaults
	msg() *otg.PimIpv6JoinPruneRangeSourceGroup
	// setMsg unmarshals PimIpv6JoinPruneRangeSourceGroup from protobuf object *otg.PimIpv6JoinPruneRangeSourceGroup
	// and doesn't set defaults
	setMsg(*otg.PimIpv6JoinPruneRangeSourceGroup) PimIpv6JoinPruneRangeSourceGroup
	// provides marshal interface
	Marshal() marshalPimIpv6JoinPruneRangeSourceGroup
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv6JoinPruneRangeSourceGroup
	// validate validates PimIpv6JoinPruneRangeSourceGroup
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv6JoinPruneRangeSourceGroup, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// GroupAddress returns string, set in PimIpv6JoinPruneRangeSourceGroup.
	GroupAddress() string
	// SetGroupAddress assigns string provided by user to PimIpv6JoinPruneRangeSourceGroup
	SetGroupAddress(value string) PimIpv6JoinPruneRangeSourceGroup
	// HasGroupAddress checks if GroupAddress has been set in PimIpv6JoinPruneRangeSourceGroup
	HasGroupAddress() bool
	// GroupCount returns uint32, set in PimIpv6JoinPruneRangeSourceGroup.
	GroupCount() uint32
	// SetGroupCount assigns uint32 provided by user to PimIpv6JoinPruneRangeSourceGroup
	SetGroupCount(value uint32) PimIpv6JoinPruneRangeSourceGroup
	// HasGroupCount checks if GroupCount has been set in PimIpv6JoinPruneRangeSourceGroup
	HasGroupCount() bool
	// GroupPrefixLength returns uint32, set in PimIpv6JoinPruneRangeSourceGroup.
	GroupPrefixLength() uint32
	// SetGroupPrefixLength assigns uint32 provided by user to PimIpv6JoinPruneRangeSourceGroup
	SetGroupPrefixLength(value uint32) PimIpv6JoinPruneRangeSourceGroup
	// HasGroupPrefixLength checks if GroupPrefixLength has been set in PimIpv6JoinPruneRangeSourceGroup
	HasGroupPrefixLength() bool
	// Sources returns PimIpv6SourceList, set in PimIpv6JoinPruneRangeSourceGroup.
	// PimIpv6SourceList is a range of IPv6 source addresses, incrementing by one. In a Join/Prune message the mask length of a source is the full address length, 128 (RFC 7761 Section 4.9.5.1).
	Sources() PimIpv6SourceList
	// SetSources assigns PimIpv6SourceList provided by user to PimIpv6JoinPruneRangeSourceGroup.
	// PimIpv6SourceList is a range of IPv6 source addresses, incrementing by one. In a Join/Prune message the mask length of a source is the full address length, 128 (RFC 7761 Section 4.9.5.1).
	SetSources(value PimIpv6SourceList) PimIpv6JoinPruneRangeSourceGroup
	// HasSources checks if Sources has been set in PimIpv6JoinPruneRangeSourceGroup
	HasSources() bool
	// GroupSourceMapping returns PimIpv6JoinPruneRangeSourceGroupGroupSourceMappingEnum, set in PimIpv6JoinPruneRangeSourceGroup
	GroupSourceMapping() PimIpv6JoinPruneRangeSourceGroupGroupSourceMappingEnum
	// SetGroupSourceMapping assigns PimIpv6JoinPruneRangeSourceGroupGroupSourceMappingEnum provided by user to PimIpv6JoinPruneRangeSourceGroup
	SetGroupSourceMapping(value PimIpv6JoinPruneRangeSourceGroupGroupSourceMappingEnum) PimIpv6JoinPruneRangeSourceGroup
	// HasGroupSourceMapping checks if GroupSourceMapping has been set in PimIpv6JoinPruneRangeSourceGroup
	HasGroupSourceMapping() bool
	setNil()
}

// The first IPv6 multicast group address.
// GroupAddress returns a string
func (obj *pimIpv6JoinPruneRangeSourceGroup) GroupAddress() string {

	return *obj.obj.GroupAddress

}

// The first IPv6 multicast group address.
// GroupAddress returns a string
func (obj *pimIpv6JoinPruneRangeSourceGroup) HasGroupAddress() bool {
	return obj.obj.GroupAddress != nil
}

// The first IPv6 multicast group address.
// SetGroupAddress sets the string value in the PimIpv6JoinPruneRangeSourceGroup object
func (obj *pimIpv6JoinPruneRangeSourceGroup) SetGroupAddress(value string) PimIpv6JoinPruneRangeSourceGroup {

	obj.obj.GroupAddress = &value
	return obj
}

// The number of groups, incrementing by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv6JoinPruneRangeSourceGroup) GroupCount() uint32 {

	return *obj.obj.GroupCount

}

// The number of groups, incrementing by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv6JoinPruneRangeSourceGroup) HasGroupCount() bool {
	return obj.obj.GroupCount != nil
}

// The number of groups, incrementing by one from group_address.
// SetGroupCount sets the uint32 value in the PimIpv6JoinPruneRangeSourceGroup object
func (obj *pimIpv6JoinPruneRangeSourceGroup) SetGroupCount(value uint32) PimIpv6JoinPruneRangeSourceGroup {

	obj.obj.GroupCount = &value
	return obj
}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// GroupPrefixLength returns a uint32
func (obj *pimIpv6JoinPruneRangeSourceGroup) GroupPrefixLength() uint32 {

	return *obj.obj.GroupPrefixLength

}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// GroupPrefixLength returns a uint32
func (obj *pimIpv6JoinPruneRangeSourceGroup) HasGroupPrefixLength() bool {
	return obj.obj.GroupPrefixLength != nil
}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// SetGroupPrefixLength sets the uint32 value in the PimIpv6JoinPruneRangeSourceGroup object
func (obj *pimIpv6JoinPruneRangeSourceGroup) SetGroupPrefixLength(value uint32) PimIpv6JoinPruneRangeSourceGroup {

	obj.obj.GroupPrefixLength = &value
	return obj
}

// The sources joined.
// Sources returns a PimIpv6SourceList
func (obj *pimIpv6JoinPruneRangeSourceGroup) Sources() PimIpv6SourceList {
	if obj.obj.Sources == nil {
		obj.obj.Sources = NewPimIpv6SourceList().msg()
	}
	if obj.sourcesHolder == nil {
		obj.sourcesHolder = &pimIpv6SourceList{obj: obj.obj.Sources}
	}
	return obj.sourcesHolder
}

// The sources joined.
// Sources returns a PimIpv6SourceList
func (obj *pimIpv6JoinPruneRangeSourceGroup) HasSources() bool {
	return obj.obj.Sources != nil
}

// The sources joined.
// SetSources sets the PimIpv6SourceList value in the PimIpv6JoinPruneRangeSourceGroup object
func (obj *pimIpv6JoinPruneRangeSourceGroup) SetSources(value PimIpv6SourceList) PimIpv6JoinPruneRangeSourceGroup {

	obj.sourcesHolder = nil
	obj.obj.Sources = value.msg()

	return obj
}

type PimIpv6JoinPruneRangeSourceGroupGroupSourceMappingEnum string

// Enum of GroupSourceMapping on PimIpv6JoinPruneRangeSourceGroup
var PimIpv6JoinPruneRangeSourceGroupGroupSourceMapping = struct {
	MESH       PimIpv6JoinPruneRangeSourceGroupGroupSourceMappingEnum
	ONE_TO_ONE PimIpv6JoinPruneRangeSourceGroupGroupSourceMappingEnum
}{
	MESH:       PimIpv6JoinPruneRangeSourceGroupGroupSourceMappingEnum("mesh"),
	ONE_TO_ONE: PimIpv6JoinPruneRangeSourceGroupGroupSourceMappingEnum("one_to_one"),
}

func (obj *pimIpv6JoinPruneRangeSourceGroup) GroupSourceMapping() PimIpv6JoinPruneRangeSourceGroupGroupSourceMappingEnum {
	return PimIpv6JoinPruneRangeSourceGroupGroupSourceMappingEnum(obj.obj.GroupSourceMapping.Enum().String())
}

// How sources are paired with groups. mesh - every source with every group. one_to_one - the n-th source with the n-th group.
// GroupSourceMapping returns a string
func (obj *pimIpv6JoinPruneRangeSourceGroup) HasGroupSourceMapping() bool {
	return obj.obj.GroupSourceMapping != nil
}

func (obj *pimIpv6JoinPruneRangeSourceGroup) SetGroupSourceMapping(value PimIpv6JoinPruneRangeSourceGroupGroupSourceMappingEnum) PimIpv6JoinPruneRangeSourceGroup {
	intValue, ok := otg.PimIpv6JoinPruneRangeSourceGroup_GroupSourceMapping_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PimIpv6JoinPruneRangeSourceGroupGroupSourceMappingEnum", string(value)))
		return obj
	}
	enumValue := otg.PimIpv6JoinPruneRangeSourceGroup_GroupSourceMapping_Enum(intValue)
	obj.obj.GroupSourceMapping = &enumValue

	return obj
}

func (obj *pimIpv6JoinPruneRangeSourceGroup) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.GroupAddress != nil {

		err := obj.validateIpv6(obj.GroupAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv6JoinPruneRangeSourceGroup.GroupAddress"))
		}

	}

	if obj.obj.GroupCount != nil {

		if *obj.obj.GroupCount < 1 || *obj.obj.GroupCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6JoinPruneRangeSourceGroup.GroupCount <= 4294967295 but Got %d", *obj.obj.GroupCount))
		}

	}

	if obj.obj.GroupPrefixLength != nil {

		if *obj.obj.GroupPrefixLength < 8 || *obj.obj.GroupPrefixLength > 128 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("8 <= PimIpv6JoinPruneRangeSourceGroup.GroupPrefixLength <= 128 but Got %d", *obj.obj.GroupPrefixLength))
		}

	}

	if obj.obj.Sources != nil {

		obj.Sources().validateObj(vObj, set_default)
	}

}

func (obj *pimIpv6JoinPruneRangeSourceGroup) setDefault() {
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
		obj.SetGroupSourceMapping(PimIpv6JoinPruneRangeSourceGroupGroupSourceMapping.MESH)

	}

}
