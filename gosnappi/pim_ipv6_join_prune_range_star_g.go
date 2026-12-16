package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv6JoinPruneRangeStarG *****
type pimIpv6JoinPruneRangeStarG struct {
	validation
	obj                   *otg.PimIpv6JoinPruneRangeStarG
	marshaller            marshalPimIpv6JoinPruneRangeStarG
	unMarshaller          unMarshalPimIpv6JoinPruneRangeStarG
	rptPruneSourcesHolder PimIpv6SourceList
}

func NewPimIpv6JoinPruneRangeStarG() PimIpv6JoinPruneRangeStarG {
	obj := pimIpv6JoinPruneRangeStarG{obj: &otg.PimIpv6JoinPruneRangeStarG{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv6JoinPruneRangeStarG) msg() *otg.PimIpv6JoinPruneRangeStarG {
	return obj.obj
}

func (obj *pimIpv6JoinPruneRangeStarG) setMsg(msg *otg.PimIpv6JoinPruneRangeStarG) PimIpv6JoinPruneRangeStarG {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv6JoinPruneRangeStarG struct {
	obj *pimIpv6JoinPruneRangeStarG
}

type marshalPimIpv6JoinPruneRangeStarG interface {
	// ToProto marshals PimIpv6JoinPruneRangeStarG to protobuf object *otg.PimIpv6JoinPruneRangeStarG
	ToProto() (*otg.PimIpv6JoinPruneRangeStarG, error)
	// ToPbText marshals PimIpv6JoinPruneRangeStarG to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv6JoinPruneRangeStarG to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv6JoinPruneRangeStarG to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv6JoinPruneRangeStarG struct {
	obj *pimIpv6JoinPruneRangeStarG
}

type unMarshalPimIpv6JoinPruneRangeStarG interface {
	// FromProto unmarshals PimIpv6JoinPruneRangeStarG from protobuf object *otg.PimIpv6JoinPruneRangeStarG
	FromProto(msg *otg.PimIpv6JoinPruneRangeStarG) (PimIpv6JoinPruneRangeStarG, error)
	// FromPbText unmarshals PimIpv6JoinPruneRangeStarG from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv6JoinPruneRangeStarG from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv6JoinPruneRangeStarG from JSON text
	FromJson(value string) error
}

func (obj *pimIpv6JoinPruneRangeStarG) Marshal() marshalPimIpv6JoinPruneRangeStarG {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv6JoinPruneRangeStarG{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv6JoinPruneRangeStarG) Unmarshal() unMarshalPimIpv6JoinPruneRangeStarG {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv6JoinPruneRangeStarG{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv6JoinPruneRangeStarG) ToProto() (*otg.PimIpv6JoinPruneRangeStarG, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv6JoinPruneRangeStarG) FromProto(msg *otg.PimIpv6JoinPruneRangeStarG) (PimIpv6JoinPruneRangeStarG, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv6JoinPruneRangeStarG) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv6JoinPruneRangeStarG) FromPbText(value string) error {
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

func (m *marshalpimIpv6JoinPruneRangeStarG) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv6JoinPruneRangeStarG) FromYaml(value string) error {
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

func (m *marshalpimIpv6JoinPruneRangeStarG) ToJson() (string, error) {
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

func (m *unMarshalpimIpv6JoinPruneRangeStarG) FromJson(value string) error {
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

func (obj *pimIpv6JoinPruneRangeStarG) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv6JoinPruneRangeStarG) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv6JoinPruneRangeStarG) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv6JoinPruneRangeStarG) Clone() (PimIpv6JoinPruneRangeStarG, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv6JoinPruneRangeStarG()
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

func (obj *pimIpv6JoinPruneRangeStarG) setNil() {
	obj.rptPruneSourcesHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PimIpv6JoinPruneRangeStarG is (*,G) membership for a range of IPv6 groups (RFC 7761 Section 4.5.4). The Join carries the RP address as the source with the WC and RPT flags (RFC 7761 Section 4.9.5.1).
type PimIpv6JoinPruneRangeStarG interface {
	Validation
	// msg marshals PimIpv6JoinPruneRangeStarG to protobuf object *otg.PimIpv6JoinPruneRangeStarG
	// and doesn't set defaults
	msg() *otg.PimIpv6JoinPruneRangeStarG
	// setMsg unmarshals PimIpv6JoinPruneRangeStarG from protobuf object *otg.PimIpv6JoinPruneRangeStarG
	// and doesn't set defaults
	setMsg(*otg.PimIpv6JoinPruneRangeStarG) PimIpv6JoinPruneRangeStarG
	// provides marshal interface
	Marshal() marshalPimIpv6JoinPruneRangeStarG
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv6JoinPruneRangeStarG
	// validate validates PimIpv6JoinPruneRangeStarG
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv6JoinPruneRangeStarG, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// RpAddress returns string, set in PimIpv6JoinPruneRangeStarG.
	RpAddress() string
	// SetRpAddress assigns string provided by user to PimIpv6JoinPruneRangeStarG
	SetRpAddress(value string) PimIpv6JoinPruneRangeStarG
	// GroupAddress returns string, set in PimIpv6JoinPruneRangeStarG.
	GroupAddress() string
	// SetGroupAddress assigns string provided by user to PimIpv6JoinPruneRangeStarG
	SetGroupAddress(value string) PimIpv6JoinPruneRangeStarG
	// HasGroupAddress checks if GroupAddress has been set in PimIpv6JoinPruneRangeStarG
	HasGroupAddress() bool
	// GroupCount returns uint32, set in PimIpv6JoinPruneRangeStarG.
	GroupCount() uint32
	// SetGroupCount assigns uint32 provided by user to PimIpv6JoinPruneRangeStarG
	SetGroupCount(value uint32) PimIpv6JoinPruneRangeStarG
	// HasGroupCount checks if GroupCount has been set in PimIpv6JoinPruneRangeStarG
	HasGroupCount() bool
	// GroupPrefixLength returns uint32, set in PimIpv6JoinPruneRangeStarG.
	GroupPrefixLength() uint32
	// SetGroupPrefixLength assigns uint32 provided by user to PimIpv6JoinPruneRangeStarG
	SetGroupPrefixLength(value uint32) PimIpv6JoinPruneRangeStarG
	// HasGroupPrefixLength checks if GroupPrefixLength has been set in PimIpv6JoinPruneRangeStarG
	HasGroupPrefixLength() bool
	// RptPruneSources returns PimIpv6SourceList, set in PimIpv6JoinPruneRangeStarG.
	// PimIpv6SourceList is a range of IPv6 source addresses, incrementing by one. In a Join/Prune message the mask length of a source is the full address length, 128 (RFC 7761 Section 4.9.5.1).
	RptPruneSources() PimIpv6SourceList
	// SetRptPruneSources assigns PimIpv6SourceList provided by user to PimIpv6JoinPruneRangeStarG.
	// PimIpv6SourceList is a range of IPv6 source addresses, incrementing by one. In a Join/Prune message the mask length of a source is the full address length, 128 (RFC 7761 Section 4.9.5.1).
	SetRptPruneSources(value PimIpv6SourceList) PimIpv6JoinPruneRangeStarG
	// HasRptPruneSources checks if RptPruneSources has been set in PimIpv6JoinPruneRangeStarG
	HasRptPruneSources() bool
	setNil()
}

// The address of the RP, the root of the shared tree.
// RpAddress returns a string
func (obj *pimIpv6JoinPruneRangeStarG) RpAddress() string {

	return *obj.obj.RpAddress

}

// The address of the RP, the root of the shared tree.
// SetRpAddress sets the string value in the PimIpv6JoinPruneRangeStarG object
func (obj *pimIpv6JoinPruneRangeStarG) SetRpAddress(value string) PimIpv6JoinPruneRangeStarG {

	obj.obj.RpAddress = &value
	return obj
}

// The first IPv6 multicast group address.
// GroupAddress returns a string
func (obj *pimIpv6JoinPruneRangeStarG) GroupAddress() string {

	return *obj.obj.GroupAddress

}

// The first IPv6 multicast group address.
// GroupAddress returns a string
func (obj *pimIpv6JoinPruneRangeStarG) HasGroupAddress() bool {
	return obj.obj.GroupAddress != nil
}

// The first IPv6 multicast group address.
// SetGroupAddress sets the string value in the PimIpv6JoinPruneRangeStarG object
func (obj *pimIpv6JoinPruneRangeStarG) SetGroupAddress(value string) PimIpv6JoinPruneRangeStarG {

	obj.obj.GroupAddress = &value
	return obj
}

// The number of groups, incrementing by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv6JoinPruneRangeStarG) GroupCount() uint32 {

	return *obj.obj.GroupCount

}

// The number of groups, incrementing by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv6JoinPruneRangeStarG) HasGroupCount() bool {
	return obj.obj.GroupCount != nil
}

// The number of groups, incrementing by one from group_address.
// SetGroupCount sets the uint32 value in the PimIpv6JoinPruneRangeStarG object
func (obj *pimIpv6JoinPruneRangeStarG) SetGroupCount(value uint32) PimIpv6JoinPruneRangeStarG {

	obj.obj.GroupCount = &value
	return obj
}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// GroupPrefixLength returns a uint32
func (obj *pimIpv6JoinPruneRangeStarG) GroupPrefixLength() uint32 {

	return *obj.obj.GroupPrefixLength

}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// GroupPrefixLength returns a uint32
func (obj *pimIpv6JoinPruneRangeStarG) HasGroupPrefixLength() bool {
	return obj.obj.GroupPrefixLength != nil
}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// SetGroupPrefixLength sets the uint32 value in the PimIpv6JoinPruneRangeStarG object
func (obj *pimIpv6JoinPruneRangeStarG) SetGroupPrefixLength(value uint32) PimIpv6JoinPruneRangeStarG {

	obj.obj.GroupPrefixLength = &value
	return obj
}

// When present, an (S,G,rpt) Prune is sent for each source in the list together with the (*,G) Join, to stop these sources on the shared tree (RFC 7761 Section 4.5.6). Omit to send none.
// RptPruneSources returns a PimIpv6SourceList
func (obj *pimIpv6JoinPruneRangeStarG) RptPruneSources() PimIpv6SourceList {
	if obj.obj.RptPruneSources == nil {
		obj.obj.RptPruneSources = NewPimIpv6SourceList().msg()
	}
	if obj.rptPruneSourcesHolder == nil {
		obj.rptPruneSourcesHolder = &pimIpv6SourceList{obj: obj.obj.RptPruneSources}
	}
	return obj.rptPruneSourcesHolder
}

// When present, an (S,G,rpt) Prune is sent for each source in the list together with the (*,G) Join, to stop these sources on the shared tree (RFC 7761 Section 4.5.6). Omit to send none.
// RptPruneSources returns a PimIpv6SourceList
func (obj *pimIpv6JoinPruneRangeStarG) HasRptPruneSources() bool {
	return obj.obj.RptPruneSources != nil
}

// When present, an (S,G,rpt) Prune is sent for each source in the list together with the (*,G) Join, to stop these sources on the shared tree (RFC 7761 Section 4.5.6). Omit to send none.
// SetRptPruneSources sets the PimIpv6SourceList value in the PimIpv6JoinPruneRangeStarG object
func (obj *pimIpv6JoinPruneRangeStarG) SetRptPruneSources(value PimIpv6SourceList) PimIpv6JoinPruneRangeStarG {

	obj.rptPruneSourcesHolder = nil
	obj.obj.RptPruneSources = value.msg()

	return obj
}

func (obj *pimIpv6JoinPruneRangeStarG) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// RpAddress is required
	if obj.obj.RpAddress == nil {
		vObj.validationErrors = append(vObj.validationErrors, "RpAddress is required field on interface PimIpv6JoinPruneRangeStarG")
	}
	if obj.obj.RpAddress != nil {

		err := obj.validateIpv6(obj.RpAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv6JoinPruneRangeStarG.RpAddress"))
		}

	}

	if obj.obj.GroupAddress != nil {

		err := obj.validateIpv6(obj.GroupAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv6JoinPruneRangeStarG.GroupAddress"))
		}

	}

	if obj.obj.GroupCount != nil {

		if *obj.obj.GroupCount < 1 || *obj.obj.GroupCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6JoinPruneRangeStarG.GroupCount <= 4294967295 but Got %d", *obj.obj.GroupCount))
		}

	}

	if obj.obj.GroupPrefixLength != nil {

		if *obj.obj.GroupPrefixLength < 8 || *obj.obj.GroupPrefixLength > 128 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("8 <= PimIpv6JoinPruneRangeStarG.GroupPrefixLength <= 128 but Got %d", *obj.obj.GroupPrefixLength))
		}

	}

	if obj.obj.RptPruneSources != nil {

		obj.RptPruneSources().validateObj(vObj, set_default)
	}

}

func (obj *pimIpv6JoinPruneRangeStarG) setDefault() {
	if obj.obj.GroupAddress == nil {
		obj.SetGroupAddress("ff15::1")
	}
	if obj.obj.GroupCount == nil {
		obj.SetGroupCount(1)
	}
	if obj.obj.GroupPrefixLength == nil {
		obj.SetGroupPrefixLength(128)
	}

}
