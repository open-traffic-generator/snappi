package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv4JoinPruneRangeSourceGroup *****
type pimIpv4JoinPruneRangeSourceGroup struct {
	validation
	obj           *otg.PimIpv4JoinPruneRangeSourceGroup
	marshaller    marshalPimIpv4JoinPruneRangeSourceGroup
	unMarshaller  unMarshalPimIpv4JoinPruneRangeSourceGroup
	sourcesHolder PimIpv4SourceList
}

func NewPimIpv4JoinPruneRangeSourceGroup() PimIpv4JoinPruneRangeSourceGroup {
	obj := pimIpv4JoinPruneRangeSourceGroup{obj: &otg.PimIpv4JoinPruneRangeSourceGroup{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv4JoinPruneRangeSourceGroup) msg() *otg.PimIpv4JoinPruneRangeSourceGroup {
	return obj.obj
}

func (obj *pimIpv4JoinPruneRangeSourceGroup) setMsg(msg *otg.PimIpv4JoinPruneRangeSourceGroup) PimIpv4JoinPruneRangeSourceGroup {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv4JoinPruneRangeSourceGroup struct {
	obj *pimIpv4JoinPruneRangeSourceGroup
}

type marshalPimIpv4JoinPruneRangeSourceGroup interface {
	// ToProto marshals PimIpv4JoinPruneRangeSourceGroup to protobuf object *otg.PimIpv4JoinPruneRangeSourceGroup
	ToProto() (*otg.PimIpv4JoinPruneRangeSourceGroup, error)
	// ToPbText marshals PimIpv4JoinPruneRangeSourceGroup to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv4JoinPruneRangeSourceGroup to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv4JoinPruneRangeSourceGroup to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv4JoinPruneRangeSourceGroup struct {
	obj *pimIpv4JoinPruneRangeSourceGroup
}

type unMarshalPimIpv4JoinPruneRangeSourceGroup interface {
	// FromProto unmarshals PimIpv4JoinPruneRangeSourceGroup from protobuf object *otg.PimIpv4JoinPruneRangeSourceGroup
	FromProto(msg *otg.PimIpv4JoinPruneRangeSourceGroup) (PimIpv4JoinPruneRangeSourceGroup, error)
	// FromPbText unmarshals PimIpv4JoinPruneRangeSourceGroup from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv4JoinPruneRangeSourceGroup from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv4JoinPruneRangeSourceGroup from JSON text
	FromJson(value string) error
}

func (obj *pimIpv4JoinPruneRangeSourceGroup) Marshal() marshalPimIpv4JoinPruneRangeSourceGroup {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv4JoinPruneRangeSourceGroup{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv4JoinPruneRangeSourceGroup) Unmarshal() unMarshalPimIpv4JoinPruneRangeSourceGroup {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv4JoinPruneRangeSourceGroup{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv4JoinPruneRangeSourceGroup) ToProto() (*otg.PimIpv4JoinPruneRangeSourceGroup, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv4JoinPruneRangeSourceGroup) FromProto(msg *otg.PimIpv4JoinPruneRangeSourceGroup) (PimIpv4JoinPruneRangeSourceGroup, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv4JoinPruneRangeSourceGroup) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv4JoinPruneRangeSourceGroup) FromPbText(value string) error {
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

func (m *marshalpimIpv4JoinPruneRangeSourceGroup) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv4JoinPruneRangeSourceGroup) FromYaml(value string) error {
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

func (m *marshalpimIpv4JoinPruneRangeSourceGroup) ToJson() (string, error) {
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

func (m *unMarshalpimIpv4JoinPruneRangeSourceGroup) FromJson(value string) error {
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

func (obj *pimIpv4JoinPruneRangeSourceGroup) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv4JoinPruneRangeSourceGroup) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv4JoinPruneRangeSourceGroup) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv4JoinPruneRangeSourceGroup) Clone() (PimIpv4JoinPruneRangeSourceGroup, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv4JoinPruneRangeSourceGroup()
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

func (obj *pimIpv4JoinPruneRangeSourceGroup) setNil() {
	obj.sourcesHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PimIpv4JoinPruneRangeSourceGroup is (S,G) membership for a range of IPv4 sources and groups (RFC 7761 Section 4.5.5). Joins in the SSM range, 232.0.0.0/8 (RFC 4607), are sent the same way.
type PimIpv4JoinPruneRangeSourceGroup interface {
	Validation
	// msg marshals PimIpv4JoinPruneRangeSourceGroup to protobuf object *otg.PimIpv4JoinPruneRangeSourceGroup
	// and doesn't set defaults
	msg() *otg.PimIpv4JoinPruneRangeSourceGroup
	// setMsg unmarshals PimIpv4JoinPruneRangeSourceGroup from protobuf object *otg.PimIpv4JoinPruneRangeSourceGroup
	// and doesn't set defaults
	setMsg(*otg.PimIpv4JoinPruneRangeSourceGroup) PimIpv4JoinPruneRangeSourceGroup
	// provides marshal interface
	Marshal() marshalPimIpv4JoinPruneRangeSourceGroup
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv4JoinPruneRangeSourceGroup
	// validate validates PimIpv4JoinPruneRangeSourceGroup
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv4JoinPruneRangeSourceGroup, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// GroupAddress returns string, set in PimIpv4JoinPruneRangeSourceGroup.
	GroupAddress() string
	// SetGroupAddress assigns string provided by user to PimIpv4JoinPruneRangeSourceGroup
	SetGroupAddress(value string) PimIpv4JoinPruneRangeSourceGroup
	// HasGroupAddress checks if GroupAddress has been set in PimIpv4JoinPruneRangeSourceGroup
	HasGroupAddress() bool
	// GroupCount returns uint32, set in PimIpv4JoinPruneRangeSourceGroup.
	GroupCount() uint32
	// SetGroupCount assigns uint32 provided by user to PimIpv4JoinPruneRangeSourceGroup
	SetGroupCount(value uint32) PimIpv4JoinPruneRangeSourceGroup
	// HasGroupCount checks if GroupCount has been set in PimIpv4JoinPruneRangeSourceGroup
	HasGroupCount() bool
	// GroupPrefixLength returns uint32, set in PimIpv4JoinPruneRangeSourceGroup.
	GroupPrefixLength() uint32
	// SetGroupPrefixLength assigns uint32 provided by user to PimIpv4JoinPruneRangeSourceGroup
	SetGroupPrefixLength(value uint32) PimIpv4JoinPruneRangeSourceGroup
	// HasGroupPrefixLength checks if GroupPrefixLength has been set in PimIpv4JoinPruneRangeSourceGroup
	HasGroupPrefixLength() bool
	// Sources returns PimIpv4SourceList, set in PimIpv4JoinPruneRangeSourceGroup.
	// PimIpv4SourceList is a range of IPv4 source addresses, incrementing by one. In a Join/Prune message the mask length of a source is the full address length, 32 (RFC 7761 Section 4.9.5.1).
	Sources() PimIpv4SourceList
	// SetSources assigns PimIpv4SourceList provided by user to PimIpv4JoinPruneRangeSourceGroup.
	// PimIpv4SourceList is a range of IPv4 source addresses, incrementing by one. In a Join/Prune message the mask length of a source is the full address length, 32 (RFC 7761 Section 4.9.5.1).
	SetSources(value PimIpv4SourceList) PimIpv4JoinPruneRangeSourceGroup
	// HasSources checks if Sources has been set in PimIpv4JoinPruneRangeSourceGroup
	HasSources() bool
	// GroupSourceMapping returns PimIpv4JoinPruneRangeSourceGroupGroupSourceMappingEnum, set in PimIpv4JoinPruneRangeSourceGroup
	GroupSourceMapping() PimIpv4JoinPruneRangeSourceGroupGroupSourceMappingEnum
	// SetGroupSourceMapping assigns PimIpv4JoinPruneRangeSourceGroupGroupSourceMappingEnum provided by user to PimIpv4JoinPruneRangeSourceGroup
	SetGroupSourceMapping(value PimIpv4JoinPruneRangeSourceGroupGroupSourceMappingEnum) PimIpv4JoinPruneRangeSourceGroup
	// HasGroupSourceMapping checks if GroupSourceMapping has been set in PimIpv4JoinPruneRangeSourceGroup
	HasGroupSourceMapping() bool
	setNil()
}

// The first IPv4 multicast group address.
// GroupAddress returns a string
func (obj *pimIpv4JoinPruneRangeSourceGroup) GroupAddress() string {

	return *obj.obj.GroupAddress

}

// The first IPv4 multicast group address.
// GroupAddress returns a string
func (obj *pimIpv4JoinPruneRangeSourceGroup) HasGroupAddress() bool {
	return obj.obj.GroupAddress != nil
}

// The first IPv4 multicast group address.
// SetGroupAddress sets the string value in the PimIpv4JoinPruneRangeSourceGroup object
func (obj *pimIpv4JoinPruneRangeSourceGroup) SetGroupAddress(value string) PimIpv4JoinPruneRangeSourceGroup {

	obj.obj.GroupAddress = &value
	return obj
}

// The number of groups, incrementing by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv4JoinPruneRangeSourceGroup) GroupCount() uint32 {

	return *obj.obj.GroupCount

}

// The number of groups, incrementing by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv4JoinPruneRangeSourceGroup) HasGroupCount() bool {
	return obj.obj.GroupCount != nil
}

// The number of groups, incrementing by one from group_address.
// SetGroupCount sets the uint32 value in the PimIpv4JoinPruneRangeSourceGroup object
func (obj *pimIpv4JoinPruneRangeSourceGroup) SetGroupCount(value uint32) PimIpv4JoinPruneRangeSourceGroup {

	obj.obj.GroupCount = &value
	return obj
}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// GroupPrefixLength returns a uint32
func (obj *pimIpv4JoinPruneRangeSourceGroup) GroupPrefixLength() uint32 {

	return *obj.obj.GroupPrefixLength

}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// GroupPrefixLength returns a uint32
func (obj *pimIpv4JoinPruneRangeSourceGroup) HasGroupPrefixLength() bool {
	return obj.obj.GroupPrefixLength != nil
}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// SetGroupPrefixLength sets the uint32 value in the PimIpv4JoinPruneRangeSourceGroup object
func (obj *pimIpv4JoinPruneRangeSourceGroup) SetGroupPrefixLength(value uint32) PimIpv4JoinPruneRangeSourceGroup {

	obj.obj.GroupPrefixLength = &value
	return obj
}

// The sources joined.
// Sources returns a PimIpv4SourceList
func (obj *pimIpv4JoinPruneRangeSourceGroup) Sources() PimIpv4SourceList {
	if obj.obj.Sources == nil {
		obj.obj.Sources = NewPimIpv4SourceList().msg()
	}
	if obj.sourcesHolder == nil {
		obj.sourcesHolder = &pimIpv4SourceList{obj: obj.obj.Sources}
	}
	return obj.sourcesHolder
}

// The sources joined.
// Sources returns a PimIpv4SourceList
func (obj *pimIpv4JoinPruneRangeSourceGroup) HasSources() bool {
	return obj.obj.Sources != nil
}

// The sources joined.
// SetSources sets the PimIpv4SourceList value in the PimIpv4JoinPruneRangeSourceGroup object
func (obj *pimIpv4JoinPruneRangeSourceGroup) SetSources(value PimIpv4SourceList) PimIpv4JoinPruneRangeSourceGroup {

	obj.sourcesHolder = nil
	obj.obj.Sources = value.msg()

	return obj
}

type PimIpv4JoinPruneRangeSourceGroupGroupSourceMappingEnum string

// Enum of GroupSourceMapping on PimIpv4JoinPruneRangeSourceGroup
var PimIpv4JoinPruneRangeSourceGroupGroupSourceMapping = struct {
	MESH       PimIpv4JoinPruneRangeSourceGroupGroupSourceMappingEnum
	ONE_TO_ONE PimIpv4JoinPruneRangeSourceGroupGroupSourceMappingEnum
}{
	MESH:       PimIpv4JoinPruneRangeSourceGroupGroupSourceMappingEnum("mesh"),
	ONE_TO_ONE: PimIpv4JoinPruneRangeSourceGroupGroupSourceMappingEnum("one_to_one"),
}

func (obj *pimIpv4JoinPruneRangeSourceGroup) GroupSourceMapping() PimIpv4JoinPruneRangeSourceGroupGroupSourceMappingEnum {
	return PimIpv4JoinPruneRangeSourceGroupGroupSourceMappingEnum(obj.obj.GroupSourceMapping.Enum().String())
}

// How sources are paired with groups. mesh - every source with every group. one_to_one - the n-th source with the n-th group.
// GroupSourceMapping returns a string
func (obj *pimIpv4JoinPruneRangeSourceGroup) HasGroupSourceMapping() bool {
	return obj.obj.GroupSourceMapping != nil
}

func (obj *pimIpv4JoinPruneRangeSourceGroup) SetGroupSourceMapping(value PimIpv4JoinPruneRangeSourceGroupGroupSourceMappingEnum) PimIpv4JoinPruneRangeSourceGroup {
	intValue, ok := otg.PimIpv4JoinPruneRangeSourceGroup_GroupSourceMapping_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PimIpv4JoinPruneRangeSourceGroupGroupSourceMappingEnum", string(value)))
		return obj
	}
	enumValue := otg.PimIpv4JoinPruneRangeSourceGroup_GroupSourceMapping_Enum(intValue)
	obj.obj.GroupSourceMapping = &enumValue

	return obj
}

func (obj *pimIpv4JoinPruneRangeSourceGroup) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.GroupAddress != nil {

		err := obj.validateIpv4(obj.GroupAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv4JoinPruneRangeSourceGroup.GroupAddress"))
		}

	}

	if obj.obj.GroupCount != nil {

		if *obj.obj.GroupCount < 1 || *obj.obj.GroupCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4JoinPruneRangeSourceGroup.GroupCount <= 4294967295 but Got %d", *obj.obj.GroupCount))
		}

	}

	if obj.obj.GroupPrefixLength != nil {

		if *obj.obj.GroupPrefixLength < 4 || *obj.obj.GroupPrefixLength > 32 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("4 <= PimIpv4JoinPruneRangeSourceGroup.GroupPrefixLength <= 32 but Got %d", *obj.obj.GroupPrefixLength))
		}

	}

	if obj.obj.Sources != nil {

		obj.Sources().validateObj(vObj, set_default)
	}

}

func (obj *pimIpv4JoinPruneRangeSourceGroup) setDefault() {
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
		obj.SetGroupSourceMapping(PimIpv4JoinPruneRangeSourceGroupGroupSourceMapping.MESH)

	}

}
