package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv4JoinPruneRangeStarG *****
type pimIpv4JoinPruneRangeStarG struct {
	validation
	obj                   *otg.PimIpv4JoinPruneRangeStarG
	marshaller            marshalPimIpv4JoinPruneRangeStarG
	unMarshaller          unMarshalPimIpv4JoinPruneRangeStarG
	rptPruneSourcesHolder PimIpv4SourceList
}

func NewPimIpv4JoinPruneRangeStarG() PimIpv4JoinPruneRangeStarG {
	obj := pimIpv4JoinPruneRangeStarG{obj: &otg.PimIpv4JoinPruneRangeStarG{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv4JoinPruneRangeStarG) msg() *otg.PimIpv4JoinPruneRangeStarG {
	return obj.obj
}

func (obj *pimIpv4JoinPruneRangeStarG) setMsg(msg *otg.PimIpv4JoinPruneRangeStarG) PimIpv4JoinPruneRangeStarG {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv4JoinPruneRangeStarG struct {
	obj *pimIpv4JoinPruneRangeStarG
}

type marshalPimIpv4JoinPruneRangeStarG interface {
	// ToProto marshals PimIpv4JoinPruneRangeStarG to protobuf object *otg.PimIpv4JoinPruneRangeStarG
	ToProto() (*otg.PimIpv4JoinPruneRangeStarG, error)
	// ToPbText marshals PimIpv4JoinPruneRangeStarG to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv4JoinPruneRangeStarG to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv4JoinPruneRangeStarG to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv4JoinPruneRangeStarG struct {
	obj *pimIpv4JoinPruneRangeStarG
}

type unMarshalPimIpv4JoinPruneRangeStarG interface {
	// FromProto unmarshals PimIpv4JoinPruneRangeStarG from protobuf object *otg.PimIpv4JoinPruneRangeStarG
	FromProto(msg *otg.PimIpv4JoinPruneRangeStarG) (PimIpv4JoinPruneRangeStarG, error)
	// FromPbText unmarshals PimIpv4JoinPruneRangeStarG from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv4JoinPruneRangeStarG from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv4JoinPruneRangeStarG from JSON text
	FromJson(value string) error
}

func (obj *pimIpv4JoinPruneRangeStarG) Marshal() marshalPimIpv4JoinPruneRangeStarG {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv4JoinPruneRangeStarG{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv4JoinPruneRangeStarG) Unmarshal() unMarshalPimIpv4JoinPruneRangeStarG {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv4JoinPruneRangeStarG{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv4JoinPruneRangeStarG) ToProto() (*otg.PimIpv4JoinPruneRangeStarG, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv4JoinPruneRangeStarG) FromProto(msg *otg.PimIpv4JoinPruneRangeStarG) (PimIpv4JoinPruneRangeStarG, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv4JoinPruneRangeStarG) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv4JoinPruneRangeStarG) FromPbText(value string) error {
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

func (m *marshalpimIpv4JoinPruneRangeStarG) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv4JoinPruneRangeStarG) FromYaml(value string) error {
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

func (m *marshalpimIpv4JoinPruneRangeStarG) ToJson() (string, error) {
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

func (m *unMarshalpimIpv4JoinPruneRangeStarG) FromJson(value string) error {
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

func (obj *pimIpv4JoinPruneRangeStarG) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv4JoinPruneRangeStarG) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv4JoinPruneRangeStarG) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv4JoinPruneRangeStarG) Clone() (PimIpv4JoinPruneRangeStarG, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv4JoinPruneRangeStarG()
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

func (obj *pimIpv4JoinPruneRangeStarG) setNil() {
	obj.rptPruneSourcesHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PimIpv4JoinPruneRangeStarG is (*,G) membership for a range of IPv4 groups (RFC 7761 Section 4.5.4). The Join carries the RP address as the source with the WC and RPT flags (RFC 7761 Section 4.9.5.1).
type PimIpv4JoinPruneRangeStarG interface {
	Validation
	// msg marshals PimIpv4JoinPruneRangeStarG to protobuf object *otg.PimIpv4JoinPruneRangeStarG
	// and doesn't set defaults
	msg() *otg.PimIpv4JoinPruneRangeStarG
	// setMsg unmarshals PimIpv4JoinPruneRangeStarG from protobuf object *otg.PimIpv4JoinPruneRangeStarG
	// and doesn't set defaults
	setMsg(*otg.PimIpv4JoinPruneRangeStarG) PimIpv4JoinPruneRangeStarG
	// provides marshal interface
	Marshal() marshalPimIpv4JoinPruneRangeStarG
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv4JoinPruneRangeStarG
	// validate validates PimIpv4JoinPruneRangeStarG
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv4JoinPruneRangeStarG, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// RpAddress returns string, set in PimIpv4JoinPruneRangeStarG.
	RpAddress() string
	// SetRpAddress assigns string provided by user to PimIpv4JoinPruneRangeStarG
	SetRpAddress(value string) PimIpv4JoinPruneRangeStarG
	// GroupAddress returns string, set in PimIpv4JoinPruneRangeStarG.
	GroupAddress() string
	// SetGroupAddress assigns string provided by user to PimIpv4JoinPruneRangeStarG
	SetGroupAddress(value string) PimIpv4JoinPruneRangeStarG
	// HasGroupAddress checks if GroupAddress has been set in PimIpv4JoinPruneRangeStarG
	HasGroupAddress() bool
	// GroupCount returns uint32, set in PimIpv4JoinPruneRangeStarG.
	GroupCount() uint32
	// SetGroupCount assigns uint32 provided by user to PimIpv4JoinPruneRangeStarG
	SetGroupCount(value uint32) PimIpv4JoinPruneRangeStarG
	// HasGroupCount checks if GroupCount has been set in PimIpv4JoinPruneRangeStarG
	HasGroupCount() bool
	// GroupPrefixLength returns uint32, set in PimIpv4JoinPruneRangeStarG.
	GroupPrefixLength() uint32
	// SetGroupPrefixLength assigns uint32 provided by user to PimIpv4JoinPruneRangeStarG
	SetGroupPrefixLength(value uint32) PimIpv4JoinPruneRangeStarG
	// HasGroupPrefixLength checks if GroupPrefixLength has been set in PimIpv4JoinPruneRangeStarG
	HasGroupPrefixLength() bool
	// RptPruneSources returns PimIpv4SourceList, set in PimIpv4JoinPruneRangeStarG.
	// PimIpv4SourceList is a range of IPv4 source addresses, incrementing by one. In a Join/Prune message the mask length of a source is the full address length, 32 (RFC 7761 Section 4.9.5.1).
	RptPruneSources() PimIpv4SourceList
	// SetRptPruneSources assigns PimIpv4SourceList provided by user to PimIpv4JoinPruneRangeStarG.
	// PimIpv4SourceList is a range of IPv4 source addresses, incrementing by one. In a Join/Prune message the mask length of a source is the full address length, 32 (RFC 7761 Section 4.9.5.1).
	SetRptPruneSources(value PimIpv4SourceList) PimIpv4JoinPruneRangeStarG
	// HasRptPruneSources checks if RptPruneSources has been set in PimIpv4JoinPruneRangeStarG
	HasRptPruneSources() bool
	setNil()
}

// The address of the RP, the root of the shared tree.
// RpAddress returns a string
func (obj *pimIpv4JoinPruneRangeStarG) RpAddress() string {

	return *obj.obj.RpAddress

}

// The address of the RP, the root of the shared tree.
// SetRpAddress sets the string value in the PimIpv4JoinPruneRangeStarG object
func (obj *pimIpv4JoinPruneRangeStarG) SetRpAddress(value string) PimIpv4JoinPruneRangeStarG {

	obj.obj.RpAddress = &value
	return obj
}

// The first IPv4 multicast group address.
// GroupAddress returns a string
func (obj *pimIpv4JoinPruneRangeStarG) GroupAddress() string {

	return *obj.obj.GroupAddress

}

// The first IPv4 multicast group address.
// GroupAddress returns a string
func (obj *pimIpv4JoinPruneRangeStarG) HasGroupAddress() bool {
	return obj.obj.GroupAddress != nil
}

// The first IPv4 multicast group address.
// SetGroupAddress sets the string value in the PimIpv4JoinPruneRangeStarG object
func (obj *pimIpv4JoinPruneRangeStarG) SetGroupAddress(value string) PimIpv4JoinPruneRangeStarG {

	obj.obj.GroupAddress = &value
	return obj
}

// The number of groups, incrementing by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv4JoinPruneRangeStarG) GroupCount() uint32 {

	return *obj.obj.GroupCount

}

// The number of groups, incrementing by one from group_address.
// GroupCount returns a uint32
func (obj *pimIpv4JoinPruneRangeStarG) HasGroupCount() bool {
	return obj.obj.GroupCount != nil
}

// The number of groups, incrementing by one from group_address.
// SetGroupCount sets the uint32 value in the PimIpv4JoinPruneRangeStarG object
func (obj *pimIpv4JoinPruneRangeStarG) SetGroupCount(value uint32) PimIpv4JoinPruneRangeStarG {

	obj.obj.GroupCount = &value
	return obj
}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// GroupPrefixLength returns a uint32
func (obj *pimIpv4JoinPruneRangeStarG) GroupPrefixLength() uint32 {

	return *obj.obj.GroupPrefixLength

}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// GroupPrefixLength returns a uint32
func (obj *pimIpv4JoinPruneRangeStarG) HasGroupPrefixLength() bool {
	return obj.obj.GroupPrefixLength != nil
}

// The prefix length of each group entry, the Mask Len of the Encoded Group Address (RFC 7761 Section 4.9.1). The default is the full address length, which joins a single group per entry. A shorter prefix joins a range of groups in one entry, so group_count then counts prefixes, each stepping by one prefix from group_address. RFC 7761 Section 4.5 defines the processing of a single group only, so a receiver may ignore a shorter prefix.
// SetGroupPrefixLength sets the uint32 value in the PimIpv4JoinPruneRangeStarG object
func (obj *pimIpv4JoinPruneRangeStarG) SetGroupPrefixLength(value uint32) PimIpv4JoinPruneRangeStarG {

	obj.obj.GroupPrefixLength = &value
	return obj
}

// When present, an (S,G,rpt) Prune is sent for each source in the list together with the (*,G) Join, to stop these sources on the shared tree (RFC 7761 Section 4.5.6). Omit to send none.
// RptPruneSources returns a PimIpv4SourceList
func (obj *pimIpv4JoinPruneRangeStarG) RptPruneSources() PimIpv4SourceList {
	if obj.obj.RptPruneSources == nil {
		obj.obj.RptPruneSources = NewPimIpv4SourceList().msg()
	}
	if obj.rptPruneSourcesHolder == nil {
		obj.rptPruneSourcesHolder = &pimIpv4SourceList{obj: obj.obj.RptPruneSources}
	}
	return obj.rptPruneSourcesHolder
}

// When present, an (S,G,rpt) Prune is sent for each source in the list together with the (*,G) Join, to stop these sources on the shared tree (RFC 7761 Section 4.5.6). Omit to send none.
// RptPruneSources returns a PimIpv4SourceList
func (obj *pimIpv4JoinPruneRangeStarG) HasRptPruneSources() bool {
	return obj.obj.RptPruneSources != nil
}

// When present, an (S,G,rpt) Prune is sent for each source in the list together with the (*,G) Join, to stop these sources on the shared tree (RFC 7761 Section 4.5.6). Omit to send none.
// SetRptPruneSources sets the PimIpv4SourceList value in the PimIpv4JoinPruneRangeStarG object
func (obj *pimIpv4JoinPruneRangeStarG) SetRptPruneSources(value PimIpv4SourceList) PimIpv4JoinPruneRangeStarG {

	obj.rptPruneSourcesHolder = nil
	obj.obj.RptPruneSources = value.msg()

	return obj
}

func (obj *pimIpv4JoinPruneRangeStarG) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// RpAddress is required
	if obj.obj.RpAddress == nil {
		vObj.validationErrors = append(vObj.validationErrors, "RpAddress is required field on interface PimIpv4JoinPruneRangeStarG")
	}
	if obj.obj.RpAddress != nil {

		err := obj.validateIpv4(obj.RpAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv4JoinPruneRangeStarG.RpAddress"))
		}

	}

	if obj.obj.GroupAddress != nil {

		err := obj.validateIpv4(obj.GroupAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv4JoinPruneRangeStarG.GroupAddress"))
		}

	}

	if obj.obj.GroupCount != nil {

		if *obj.obj.GroupCount < 1 || *obj.obj.GroupCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4JoinPruneRangeStarG.GroupCount <= 4294967295 but Got %d", *obj.obj.GroupCount))
		}

	}

	if obj.obj.GroupPrefixLength != nil {

		if *obj.obj.GroupPrefixLength < 4 || *obj.obj.GroupPrefixLength > 32 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("4 <= PimIpv4JoinPruneRangeStarG.GroupPrefixLength <= 32 but Got %d", *obj.obj.GroupPrefixLength))
		}

	}

	if obj.obj.RptPruneSources != nil {

		obj.RptPruneSources().validateObj(vObj, set_default)
	}

}

func (obj *pimIpv4JoinPruneRangeStarG) setDefault() {
	if obj.obj.GroupAddress == nil {
		obj.SetGroupAddress("225.0.0.0")
	}
	if obj.obj.GroupCount == nil {
		obj.SetGroupCount(1)
	}
	if obj.obj.GroupPrefixLength == nil {
		obj.SetGroupPrefixLength(32)
	}

}
