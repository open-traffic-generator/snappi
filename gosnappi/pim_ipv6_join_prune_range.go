package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv6JoinPruneRange *****
type pimIpv6JoinPruneRange struct {
	validation
	obj                      *otg.PimIpv6JoinPruneRange
	marshaller               marshalPimIpv6JoinPruneRange
	unMarshaller             unMarshalPimIpv6JoinPruneRange
	starGHolder              PimIpv6JoinPruneRangeStarG
	sourceGroupHolder        PimIpv6JoinPruneRangeSourceGroup
	starGToSourceGroupHolder PimIpv6JoinPruneRangeStarGToSourceGroup
	flapHolder               PimJoinPruneRangeFlap
}

func NewPimIpv6JoinPruneRange() PimIpv6JoinPruneRange {
	obj := pimIpv6JoinPruneRange{obj: &otg.PimIpv6JoinPruneRange{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv6JoinPruneRange) msg() *otg.PimIpv6JoinPruneRange {
	return obj.obj
}

func (obj *pimIpv6JoinPruneRange) setMsg(msg *otg.PimIpv6JoinPruneRange) PimIpv6JoinPruneRange {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv6JoinPruneRange struct {
	obj *pimIpv6JoinPruneRange
}

type marshalPimIpv6JoinPruneRange interface {
	// ToProto marshals PimIpv6JoinPruneRange to protobuf object *otg.PimIpv6JoinPruneRange
	ToProto() (*otg.PimIpv6JoinPruneRange, error)
	// ToPbText marshals PimIpv6JoinPruneRange to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv6JoinPruneRange to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv6JoinPruneRange to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv6JoinPruneRange struct {
	obj *pimIpv6JoinPruneRange
}

type unMarshalPimIpv6JoinPruneRange interface {
	// FromProto unmarshals PimIpv6JoinPruneRange from protobuf object *otg.PimIpv6JoinPruneRange
	FromProto(msg *otg.PimIpv6JoinPruneRange) (PimIpv6JoinPruneRange, error)
	// FromPbText unmarshals PimIpv6JoinPruneRange from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv6JoinPruneRange from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv6JoinPruneRange from JSON text
	FromJson(value string) error
}

func (obj *pimIpv6JoinPruneRange) Marshal() marshalPimIpv6JoinPruneRange {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv6JoinPruneRange{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv6JoinPruneRange) Unmarshal() unMarshalPimIpv6JoinPruneRange {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv6JoinPruneRange{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv6JoinPruneRange) ToProto() (*otg.PimIpv6JoinPruneRange, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv6JoinPruneRange) FromProto(msg *otg.PimIpv6JoinPruneRange) (PimIpv6JoinPruneRange, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv6JoinPruneRange) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv6JoinPruneRange) FromPbText(value string) error {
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

func (m *marshalpimIpv6JoinPruneRange) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv6JoinPruneRange) FromYaml(value string) error {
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

func (m *marshalpimIpv6JoinPruneRange) ToJson() (string, error) {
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

func (m *unMarshalpimIpv6JoinPruneRange) FromJson(value string) error {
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

func (obj *pimIpv6JoinPruneRange) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv6JoinPruneRange) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv6JoinPruneRange) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv6JoinPruneRange) Clone() (PimIpv6JoinPruneRange, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv6JoinPruneRange()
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

func (obj *pimIpv6JoinPruneRange) setNil() {
	obj.starGHolder = nil
	obj.sourceGroupHolder = nil
	obj.starGToSourceGroupHolder = nil
	obj.flapHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PimIpv6JoinPruneRange is a range of IPv6 multicast membership that the router signals upstream in Join/Prune messages (RFC 7761 Section 4.5). It emulates the downstream routers and receivers behind this router. The choice selects the kind of state: a shared tree (*,G) join, a source tree (S,G) join, or a (*,G) join followed by a switchover to the source tree. The joins are sent to the upstream neighbor of the interface when the router starts, and are repeated every join_prune_interval of the interface. A range can be left and joined again at run time, see State.Protocol.Pim. Flow endpoint: the range can be named in rx_names of a flow. The name selects the port of the interface that carries the range, where the flow packets for the joined groups are received. Nothing is taken from the range into the packet headers: set the source and destination IP addresses and the Ethernet destination of the flow explicitly (33:33 followed by the low 32 bits of the group, RFC 2464 Section 7).
type PimIpv6JoinPruneRange interface {
	Validation
	// msg marshals PimIpv6JoinPruneRange to protobuf object *otg.PimIpv6JoinPruneRange
	// and doesn't set defaults
	msg() *otg.PimIpv6JoinPruneRange
	// setMsg unmarshals PimIpv6JoinPruneRange from protobuf object *otg.PimIpv6JoinPruneRange
	// and doesn't set defaults
	setMsg(*otg.PimIpv6JoinPruneRange) PimIpv6JoinPruneRange
	// provides marshal interface
	Marshal() marshalPimIpv6JoinPruneRange
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv6JoinPruneRange
	// validate validates PimIpv6JoinPruneRange
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv6JoinPruneRange, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in PimIpv6JoinPruneRange.
	Name() string
	// SetName assigns string provided by user to PimIpv6JoinPruneRange
	SetName(value string) PimIpv6JoinPruneRange
	// Choice returns PimIpv6JoinPruneRangeChoiceEnum, set in PimIpv6JoinPruneRange
	Choice() PimIpv6JoinPruneRangeChoiceEnum
	// setChoice assigns PimIpv6JoinPruneRangeChoiceEnum provided by user to PimIpv6JoinPruneRange
	setChoice(value PimIpv6JoinPruneRangeChoiceEnum) PimIpv6JoinPruneRange
	// StarG returns PimIpv6JoinPruneRangeStarG, set in PimIpv6JoinPruneRange.
	// PimIpv6JoinPruneRangeStarG is (*,G) membership for a range of IPv6 groups (RFC 7761 Section 4.5.4). The Join carries the RP address as the source with the WC and RPT flags (RFC 7761 Section 4.9.5.1).
	StarG() PimIpv6JoinPruneRangeStarG
	// SetStarG assigns PimIpv6JoinPruneRangeStarG provided by user to PimIpv6JoinPruneRange.
	// PimIpv6JoinPruneRangeStarG is (*,G) membership for a range of IPv6 groups (RFC 7761 Section 4.5.4). The Join carries the RP address as the source with the WC and RPT flags (RFC 7761 Section 4.9.5.1).
	SetStarG(value PimIpv6JoinPruneRangeStarG) PimIpv6JoinPruneRange
	// HasStarG checks if StarG has been set in PimIpv6JoinPruneRange
	HasStarG() bool
	// SourceGroup returns PimIpv6JoinPruneRangeSourceGroup, set in PimIpv6JoinPruneRange.
	// PimIpv6JoinPruneRangeSourceGroup is (S,G) membership for a range of IPv6 sources and groups (RFC 7761 Section 4.5.5). Joins in the SSM range, ff3x::/32 (RFC 4607), are sent the same way.
	SourceGroup() PimIpv6JoinPruneRangeSourceGroup
	// SetSourceGroup assigns PimIpv6JoinPruneRangeSourceGroup provided by user to PimIpv6JoinPruneRange.
	// PimIpv6JoinPruneRangeSourceGroup is (S,G) membership for a range of IPv6 sources and groups (RFC 7761 Section 4.5.5). Joins in the SSM range, ff3x::/32 (RFC 4607), are sent the same way.
	SetSourceGroup(value PimIpv6JoinPruneRangeSourceGroup) PimIpv6JoinPruneRange
	// HasSourceGroup checks if SourceGroup has been set in PimIpv6JoinPruneRange
	HasSourceGroup() bool
	// StarGToSourceGroup returns PimIpv6JoinPruneRangeStarGToSourceGroup, set in PimIpv6JoinPruneRange.
	// PimIpv6JoinPruneRangeStarGToSourceGroup is (*,G) membership that switches to (S,G) after switch_over_interval, the last-hop switchover to the shortest path tree (RFC 7761 Section 4.2.1).
	StarGToSourceGroup() PimIpv6JoinPruneRangeStarGToSourceGroup
	// SetStarGToSourceGroup assigns PimIpv6JoinPruneRangeStarGToSourceGroup provided by user to PimIpv6JoinPruneRange.
	// PimIpv6JoinPruneRangeStarGToSourceGroup is (*,G) membership that switches to (S,G) after switch_over_interval, the last-hop switchover to the shortest path tree (RFC 7761 Section 4.2.1).
	SetStarGToSourceGroup(value PimIpv6JoinPruneRangeStarGToSourceGroup) PimIpv6JoinPruneRange
	// HasStarGToSourceGroup checks if StarGToSourceGroup has been set in PimIpv6JoinPruneRange
	HasStarGToSourceGroup() bool
	// PackGroups returns bool, set in PimIpv6JoinPruneRange.
	PackGroups() bool
	// SetPackGroups assigns bool provided by user to PimIpv6JoinPruneRange
	SetPackGroups(value bool) PimIpv6JoinPruneRange
	// HasPackGroups checks if PackGroups has been set in PimIpv6JoinPruneRange
	HasPackGroups() bool
	// Flap returns PimJoinPruneRangeFlap, set in PimIpv6JoinPruneRange.
	// PimJoinPruneRangeFlap is periodic leave and join of a Join/Prune range.
	Flap() PimJoinPruneRangeFlap
	// SetFlap assigns PimJoinPruneRangeFlap provided by user to PimIpv6JoinPruneRange.
	// PimJoinPruneRangeFlap is periodic leave and join of a Join/Prune range.
	SetFlap(value PimJoinPruneRangeFlap) PimIpv6JoinPruneRange
	// HasFlap checks if Flap has been set in PimIpv6JoinPruneRange
	HasFlap() bool
	setNil()
}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// Name returns a string
func (obj *pimIpv6JoinPruneRange) Name() string {

	return *obj.obj.Name

}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// SetName sets the string value in the PimIpv6JoinPruneRange object
func (obj *pimIpv6JoinPruneRange) SetName(value string) PimIpv6JoinPruneRange {

	obj.obj.Name = &value
	return obj
}

type PimIpv6JoinPruneRangeChoiceEnum string

// Enum of Choice on PimIpv6JoinPruneRange
var PimIpv6JoinPruneRangeChoice = struct {
	STAR_G                 PimIpv6JoinPruneRangeChoiceEnum
	SOURCE_GROUP           PimIpv6JoinPruneRangeChoiceEnum
	STAR_G_TO_SOURCE_GROUP PimIpv6JoinPruneRangeChoiceEnum
}{
	STAR_G:                 PimIpv6JoinPruneRangeChoiceEnum("star_g"),
	SOURCE_GROUP:           PimIpv6JoinPruneRangeChoiceEnum("source_group"),
	STAR_G_TO_SOURCE_GROUP: PimIpv6JoinPruneRangeChoiceEnum("star_g_to_source_group"),
}

func (obj *pimIpv6JoinPruneRange) Choice() PimIpv6JoinPruneRangeChoiceEnum {
	return PimIpv6JoinPruneRangeChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *pimIpv6JoinPruneRange) setChoice(value PimIpv6JoinPruneRangeChoiceEnum) PimIpv6JoinPruneRange {
	intValue, ok := otg.PimIpv6JoinPruneRange_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PimIpv6JoinPruneRangeChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PimIpv6JoinPruneRange_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.StarGToSourceGroup = nil
	obj.starGToSourceGroupHolder = nil
	obj.obj.SourceGroup = nil
	obj.sourceGroupHolder = nil
	obj.obj.StarG = nil
	obj.starGHolder = nil

	if value == PimIpv6JoinPruneRangeChoice.STAR_G {
		obj.obj.StarG = NewPimIpv6JoinPruneRangeStarG().msg()
	}

	if value == PimIpv6JoinPruneRangeChoice.SOURCE_GROUP {
		obj.obj.SourceGroup = NewPimIpv6JoinPruneRangeSourceGroup().msg()
	}

	if value == PimIpv6JoinPruneRangeChoice.STAR_G_TO_SOURCE_GROUP {
		obj.obj.StarGToSourceGroup = NewPimIpv6JoinPruneRangeStarGToSourceGroup().msg()
	}

	return obj
}

// description is TBD
// StarG returns a PimIpv6JoinPruneRangeStarG
func (obj *pimIpv6JoinPruneRange) StarG() PimIpv6JoinPruneRangeStarG {
	if obj.obj.StarG == nil {
		obj.setChoice(PimIpv6JoinPruneRangeChoice.STAR_G)
	}
	if obj.starGHolder == nil {
		obj.starGHolder = &pimIpv6JoinPruneRangeStarG{obj: obj.obj.StarG}
	}
	return obj.starGHolder
}

// description is TBD
// StarG returns a PimIpv6JoinPruneRangeStarG
func (obj *pimIpv6JoinPruneRange) HasStarG() bool {
	return obj.obj.StarG != nil
}

// description is TBD
// SetStarG sets the PimIpv6JoinPruneRangeStarG value in the PimIpv6JoinPruneRange object
func (obj *pimIpv6JoinPruneRange) SetStarG(value PimIpv6JoinPruneRangeStarG) PimIpv6JoinPruneRange {
	obj.setChoice(PimIpv6JoinPruneRangeChoice.STAR_G)
	obj.starGHolder = nil
	obj.obj.StarG = value.msg()

	return obj
}

// description is TBD
// SourceGroup returns a PimIpv6JoinPruneRangeSourceGroup
func (obj *pimIpv6JoinPruneRange) SourceGroup() PimIpv6JoinPruneRangeSourceGroup {
	if obj.obj.SourceGroup == nil {
		obj.setChoice(PimIpv6JoinPruneRangeChoice.SOURCE_GROUP)
	}
	if obj.sourceGroupHolder == nil {
		obj.sourceGroupHolder = &pimIpv6JoinPruneRangeSourceGroup{obj: obj.obj.SourceGroup}
	}
	return obj.sourceGroupHolder
}

// description is TBD
// SourceGroup returns a PimIpv6JoinPruneRangeSourceGroup
func (obj *pimIpv6JoinPruneRange) HasSourceGroup() bool {
	return obj.obj.SourceGroup != nil
}

// description is TBD
// SetSourceGroup sets the PimIpv6JoinPruneRangeSourceGroup value in the PimIpv6JoinPruneRange object
func (obj *pimIpv6JoinPruneRange) SetSourceGroup(value PimIpv6JoinPruneRangeSourceGroup) PimIpv6JoinPruneRange {
	obj.setChoice(PimIpv6JoinPruneRangeChoice.SOURCE_GROUP)
	obj.sourceGroupHolder = nil
	obj.obj.SourceGroup = value.msg()

	return obj
}

// description is TBD
// StarGToSourceGroup returns a PimIpv6JoinPruneRangeStarGToSourceGroup
func (obj *pimIpv6JoinPruneRange) StarGToSourceGroup() PimIpv6JoinPruneRangeStarGToSourceGroup {
	if obj.obj.StarGToSourceGroup == nil {
		obj.setChoice(PimIpv6JoinPruneRangeChoice.STAR_G_TO_SOURCE_GROUP)
	}
	if obj.starGToSourceGroupHolder == nil {
		obj.starGToSourceGroupHolder = &pimIpv6JoinPruneRangeStarGToSourceGroup{obj: obj.obj.StarGToSourceGroup}
	}
	return obj.starGToSourceGroupHolder
}

// description is TBD
// StarGToSourceGroup returns a PimIpv6JoinPruneRangeStarGToSourceGroup
func (obj *pimIpv6JoinPruneRange) HasStarGToSourceGroup() bool {
	return obj.obj.StarGToSourceGroup != nil
}

// description is TBD
// SetStarGToSourceGroup sets the PimIpv6JoinPruneRangeStarGToSourceGroup value in the PimIpv6JoinPruneRange object
func (obj *pimIpv6JoinPruneRange) SetStarGToSourceGroup(value PimIpv6JoinPruneRangeStarGToSourceGroup) PimIpv6JoinPruneRange {
	obj.setChoice(PimIpv6JoinPruneRangeChoice.STAR_G_TO_SOURCE_GROUP)
	obj.starGToSourceGroupHolder = nil
	obj.obj.StarGToSourceGroup = value.msg()

	return obj
}

// When true, several group sets are put in one Join/Prune message as far as the message size allows (RFC 7761 Section 4.9.5.2). The Num Groups field is 8 bits, so at most 255 group sets fit in one message. When false each group has its own message.
// PackGroups returns a bool
func (obj *pimIpv6JoinPruneRange) PackGroups() bool {

	return *obj.obj.PackGroups

}

// When true, several group sets are put in one Join/Prune message as far as the message size allows (RFC 7761 Section 4.9.5.2). The Num Groups field is 8 bits, so at most 255 group sets fit in one message. When false each group has its own message.
// PackGroups returns a bool
func (obj *pimIpv6JoinPruneRange) HasPackGroups() bool {
	return obj.obj.PackGroups != nil
}

// When true, several group sets are put in one Join/Prune message as far as the message size allows (RFC 7761 Section 4.9.5.2). The Num Groups field is 8 bits, so at most 255 group sets fit in one message. When false each group has its own message.
// SetPackGroups sets the bool value in the PimIpv6JoinPruneRange object
func (obj *pimIpv6JoinPruneRange) SetPackGroups(value bool) PimIpv6JoinPruneRange {

	obj.obj.PackGroups = &value
	return obj
}

// When present, the router leaves and joins the range again at the given interval, to test how the upstream router handles state that comes and goes. Omit for a stable range.
// Flap returns a PimJoinPruneRangeFlap
func (obj *pimIpv6JoinPruneRange) Flap() PimJoinPruneRangeFlap {
	if obj.obj.Flap == nil {
		obj.obj.Flap = NewPimJoinPruneRangeFlap().msg()
	}
	if obj.flapHolder == nil {
		obj.flapHolder = &pimJoinPruneRangeFlap{obj: obj.obj.Flap}
	}
	return obj.flapHolder
}

// When present, the router leaves and joins the range again at the given interval, to test how the upstream router handles state that comes and goes. Omit for a stable range.
// Flap returns a PimJoinPruneRangeFlap
func (obj *pimIpv6JoinPruneRange) HasFlap() bool {
	return obj.obj.Flap != nil
}

// When present, the router leaves and joins the range again at the given interval, to test how the upstream router handles state that comes and goes. Omit for a stable range.
// SetFlap sets the PimJoinPruneRangeFlap value in the PimIpv6JoinPruneRange object
func (obj *pimIpv6JoinPruneRange) SetFlap(value PimJoinPruneRangeFlap) PimIpv6JoinPruneRange {

	obj.flapHolder = nil
	obj.obj.Flap = value.msg()

	return obj
}

func (obj *pimIpv6JoinPruneRange) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Name is required
	if obj.obj.Name == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Name is required field on interface PimIpv6JoinPruneRange")
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface PimIpv6JoinPruneRange")
	}

	if obj.obj.StarG != nil {

		obj.StarG().validateObj(vObj, set_default)
	}

	if obj.obj.SourceGroup != nil {

		obj.SourceGroup().validateObj(vObj, set_default)
	}

	if obj.obj.StarGToSourceGroup != nil {

		obj.StarGToSourceGroup().validateObj(vObj, set_default)
	}

	if obj.obj.Flap != nil {

		obj.Flap().validateObj(vObj, set_default)
	}

}

func (obj *pimIpv6JoinPruneRange) setDefault() {
	var choices_set int = 0
	var choice PimIpv6JoinPruneRangeChoiceEnum

	if obj.obj.StarG != nil {
		choices_set += 1
		choice = PimIpv6JoinPruneRangeChoice.STAR_G
	}

	if obj.obj.SourceGroup != nil {
		choices_set += 1
		choice = PimIpv6JoinPruneRangeChoice.SOURCE_GROUP
	}

	if obj.obj.StarGToSourceGroup != nil {
		choices_set += 1
		choice = PimIpv6JoinPruneRangeChoice.STAR_G_TO_SOURCE_GROUP
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PimIpv6JoinPruneRange")
			}
		} else {
			intVal := otg.PimIpv6JoinPruneRange_Choice_Enum_value[string(choice)]
			enumValue := otg.PimIpv6JoinPruneRange_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

	if obj.obj.PackGroups == nil {
		obj.SetPackGroups(true)
	}

}
