package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv4JoinPruneRange *****
type pimIpv4JoinPruneRange struct {
	validation
	obj                      *otg.PimIpv4JoinPruneRange
	marshaller               marshalPimIpv4JoinPruneRange
	unMarshaller             unMarshalPimIpv4JoinPruneRange
	starGHolder              PimIpv4JoinPruneRangeStarG
	sourceGroupHolder        PimIpv4JoinPruneRangeSourceGroup
	starGToSourceGroupHolder PimIpv4JoinPruneRangeStarGToSourceGroup
	flapHolder               PimJoinPruneRangeFlap
}

func NewPimIpv4JoinPruneRange() PimIpv4JoinPruneRange {
	obj := pimIpv4JoinPruneRange{obj: &otg.PimIpv4JoinPruneRange{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv4JoinPruneRange) msg() *otg.PimIpv4JoinPruneRange {
	return obj.obj
}

func (obj *pimIpv4JoinPruneRange) setMsg(msg *otg.PimIpv4JoinPruneRange) PimIpv4JoinPruneRange {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv4JoinPruneRange struct {
	obj *pimIpv4JoinPruneRange
}

type marshalPimIpv4JoinPruneRange interface {
	// ToProto marshals PimIpv4JoinPruneRange to protobuf object *otg.PimIpv4JoinPruneRange
	ToProto() (*otg.PimIpv4JoinPruneRange, error)
	// ToPbText marshals PimIpv4JoinPruneRange to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv4JoinPruneRange to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv4JoinPruneRange to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv4JoinPruneRange struct {
	obj *pimIpv4JoinPruneRange
}

type unMarshalPimIpv4JoinPruneRange interface {
	// FromProto unmarshals PimIpv4JoinPruneRange from protobuf object *otg.PimIpv4JoinPruneRange
	FromProto(msg *otg.PimIpv4JoinPruneRange) (PimIpv4JoinPruneRange, error)
	// FromPbText unmarshals PimIpv4JoinPruneRange from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv4JoinPruneRange from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv4JoinPruneRange from JSON text
	FromJson(value string) error
}

func (obj *pimIpv4JoinPruneRange) Marshal() marshalPimIpv4JoinPruneRange {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv4JoinPruneRange{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv4JoinPruneRange) Unmarshal() unMarshalPimIpv4JoinPruneRange {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv4JoinPruneRange{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv4JoinPruneRange) ToProto() (*otg.PimIpv4JoinPruneRange, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv4JoinPruneRange) FromProto(msg *otg.PimIpv4JoinPruneRange) (PimIpv4JoinPruneRange, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv4JoinPruneRange) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv4JoinPruneRange) FromPbText(value string) error {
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

func (m *marshalpimIpv4JoinPruneRange) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv4JoinPruneRange) FromYaml(value string) error {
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

func (m *marshalpimIpv4JoinPruneRange) ToJson() (string, error) {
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

func (m *unMarshalpimIpv4JoinPruneRange) FromJson(value string) error {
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

func (obj *pimIpv4JoinPruneRange) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv4JoinPruneRange) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv4JoinPruneRange) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv4JoinPruneRange) Clone() (PimIpv4JoinPruneRange, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv4JoinPruneRange()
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

func (obj *pimIpv4JoinPruneRange) setNil() {
	obj.starGHolder = nil
	obj.sourceGroupHolder = nil
	obj.starGToSourceGroupHolder = nil
	obj.flapHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PimIpv4JoinPruneRange is a range of IPv4 multicast membership that the router signals upstream in Join/Prune messages (RFC 7761 Section 4.5). It emulates the downstream routers and receivers behind this router. The choice selects the kind of state: a shared tree (*,G) join, a source tree (S,G) join, or a (*,G) join followed by a switchover to the source tree. The joins are sent to the upstream neighbor of the interface when the router starts, and are repeated every join_prune_interval of the interface. A range can be left and joined again at run time, see State.Protocol.Pim. Flow endpoint: the range can be named in rx_names of a flow. The name selects the port of the interface that carries the range, where the flow packets for the joined groups are received. Nothing is taken from the range into the packet headers: set the source and destination IP addresses and the Ethernet destination of the flow explicitly (01:00:5e followed by the low 23 bits of the group, RFC 1112 Section 6.4).
type PimIpv4JoinPruneRange interface {
	Validation
	// msg marshals PimIpv4JoinPruneRange to protobuf object *otg.PimIpv4JoinPruneRange
	// and doesn't set defaults
	msg() *otg.PimIpv4JoinPruneRange
	// setMsg unmarshals PimIpv4JoinPruneRange from protobuf object *otg.PimIpv4JoinPruneRange
	// and doesn't set defaults
	setMsg(*otg.PimIpv4JoinPruneRange) PimIpv4JoinPruneRange
	// provides marshal interface
	Marshal() marshalPimIpv4JoinPruneRange
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv4JoinPruneRange
	// validate validates PimIpv4JoinPruneRange
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv4JoinPruneRange, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in PimIpv4JoinPruneRange.
	Name() string
	// SetName assigns string provided by user to PimIpv4JoinPruneRange
	SetName(value string) PimIpv4JoinPruneRange
	// Choice returns PimIpv4JoinPruneRangeChoiceEnum, set in PimIpv4JoinPruneRange
	Choice() PimIpv4JoinPruneRangeChoiceEnum
	// setChoice assigns PimIpv4JoinPruneRangeChoiceEnum provided by user to PimIpv4JoinPruneRange
	setChoice(value PimIpv4JoinPruneRangeChoiceEnum) PimIpv4JoinPruneRange
	// StarG returns PimIpv4JoinPruneRangeStarG, set in PimIpv4JoinPruneRange.
	// PimIpv4JoinPruneRangeStarG is (*,G) membership for a range of IPv4 groups (RFC 7761 Section 4.5.4). The Join carries the RP address as the source with the WC and RPT flags (RFC 7761 Section 4.9.5.1).
	StarG() PimIpv4JoinPruneRangeStarG
	// SetStarG assigns PimIpv4JoinPruneRangeStarG provided by user to PimIpv4JoinPruneRange.
	// PimIpv4JoinPruneRangeStarG is (*,G) membership for a range of IPv4 groups (RFC 7761 Section 4.5.4). The Join carries the RP address as the source with the WC and RPT flags (RFC 7761 Section 4.9.5.1).
	SetStarG(value PimIpv4JoinPruneRangeStarG) PimIpv4JoinPruneRange
	// HasStarG checks if StarG has been set in PimIpv4JoinPruneRange
	HasStarG() bool
	// SourceGroup returns PimIpv4JoinPruneRangeSourceGroup, set in PimIpv4JoinPruneRange.
	// PimIpv4JoinPruneRangeSourceGroup is (S,G) membership for a range of IPv4 sources and groups (RFC 7761 Section 4.5.5). Joins in the SSM range, 232.0.0.0/8 (RFC 4607), are sent the same way.
	SourceGroup() PimIpv4JoinPruneRangeSourceGroup
	// SetSourceGroup assigns PimIpv4JoinPruneRangeSourceGroup provided by user to PimIpv4JoinPruneRange.
	// PimIpv4JoinPruneRangeSourceGroup is (S,G) membership for a range of IPv4 sources and groups (RFC 7761 Section 4.5.5). Joins in the SSM range, 232.0.0.0/8 (RFC 4607), are sent the same way.
	SetSourceGroup(value PimIpv4JoinPruneRangeSourceGroup) PimIpv4JoinPruneRange
	// HasSourceGroup checks if SourceGroup has been set in PimIpv4JoinPruneRange
	HasSourceGroup() bool
	// StarGToSourceGroup returns PimIpv4JoinPruneRangeStarGToSourceGroup, set in PimIpv4JoinPruneRange.
	// PimIpv4JoinPruneRangeStarGToSourceGroup is (*,G) membership that switches to (S,G) after switch_over_interval, the last-hop switchover to the shortest path tree (RFC 7761 Section 4.2.1).
	StarGToSourceGroup() PimIpv4JoinPruneRangeStarGToSourceGroup
	// SetStarGToSourceGroup assigns PimIpv4JoinPruneRangeStarGToSourceGroup provided by user to PimIpv4JoinPruneRange.
	// PimIpv4JoinPruneRangeStarGToSourceGroup is (*,G) membership that switches to (S,G) after switch_over_interval, the last-hop switchover to the shortest path tree (RFC 7761 Section 4.2.1).
	SetStarGToSourceGroup(value PimIpv4JoinPruneRangeStarGToSourceGroup) PimIpv4JoinPruneRange
	// HasStarGToSourceGroup checks if StarGToSourceGroup has been set in PimIpv4JoinPruneRange
	HasStarGToSourceGroup() bool
	// PackGroups returns bool, set in PimIpv4JoinPruneRange.
	PackGroups() bool
	// SetPackGroups assigns bool provided by user to PimIpv4JoinPruneRange
	SetPackGroups(value bool) PimIpv4JoinPruneRange
	// HasPackGroups checks if PackGroups has been set in PimIpv4JoinPruneRange
	HasPackGroups() bool
	// Flap returns PimJoinPruneRangeFlap, set in PimIpv4JoinPruneRange.
	// PimJoinPruneRangeFlap is periodic leave and join of a Join/Prune range.
	Flap() PimJoinPruneRangeFlap
	// SetFlap assigns PimJoinPruneRangeFlap provided by user to PimIpv4JoinPruneRange.
	// PimJoinPruneRangeFlap is periodic leave and join of a Join/Prune range.
	SetFlap(value PimJoinPruneRangeFlap) PimIpv4JoinPruneRange
	// HasFlap checks if Flap has been set in PimIpv4JoinPruneRange
	HasFlap() bool
	setNil()
}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// Name returns a string
func (obj *pimIpv4JoinPruneRange) Name() string {

	return *obj.obj.Name

}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// SetName sets the string value in the PimIpv4JoinPruneRange object
func (obj *pimIpv4JoinPruneRange) SetName(value string) PimIpv4JoinPruneRange {

	obj.obj.Name = &value
	return obj
}

type PimIpv4JoinPruneRangeChoiceEnum string

// Enum of Choice on PimIpv4JoinPruneRange
var PimIpv4JoinPruneRangeChoice = struct {
	STAR_G                 PimIpv4JoinPruneRangeChoiceEnum
	SOURCE_GROUP           PimIpv4JoinPruneRangeChoiceEnum
	STAR_G_TO_SOURCE_GROUP PimIpv4JoinPruneRangeChoiceEnum
}{
	STAR_G:                 PimIpv4JoinPruneRangeChoiceEnum("star_g"),
	SOURCE_GROUP:           PimIpv4JoinPruneRangeChoiceEnum("source_group"),
	STAR_G_TO_SOURCE_GROUP: PimIpv4JoinPruneRangeChoiceEnum("star_g_to_source_group"),
}

func (obj *pimIpv4JoinPruneRange) Choice() PimIpv4JoinPruneRangeChoiceEnum {
	return PimIpv4JoinPruneRangeChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *pimIpv4JoinPruneRange) setChoice(value PimIpv4JoinPruneRangeChoiceEnum) PimIpv4JoinPruneRange {
	intValue, ok := otg.PimIpv4JoinPruneRange_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PimIpv4JoinPruneRangeChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.PimIpv4JoinPruneRange_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.StarGToSourceGroup = nil
	obj.starGToSourceGroupHolder = nil
	obj.obj.SourceGroup = nil
	obj.sourceGroupHolder = nil
	obj.obj.StarG = nil
	obj.starGHolder = nil

	if value == PimIpv4JoinPruneRangeChoice.STAR_G {
		obj.obj.StarG = NewPimIpv4JoinPruneRangeStarG().msg()
	}

	if value == PimIpv4JoinPruneRangeChoice.SOURCE_GROUP {
		obj.obj.SourceGroup = NewPimIpv4JoinPruneRangeSourceGroup().msg()
	}

	if value == PimIpv4JoinPruneRangeChoice.STAR_G_TO_SOURCE_GROUP {
		obj.obj.StarGToSourceGroup = NewPimIpv4JoinPruneRangeStarGToSourceGroup().msg()
	}

	return obj
}

// description is TBD
// StarG returns a PimIpv4JoinPruneRangeStarG
func (obj *pimIpv4JoinPruneRange) StarG() PimIpv4JoinPruneRangeStarG {
	if obj.obj.StarG == nil {
		obj.setChoice(PimIpv4JoinPruneRangeChoice.STAR_G)
	}
	if obj.starGHolder == nil {
		obj.starGHolder = &pimIpv4JoinPruneRangeStarG{obj: obj.obj.StarG}
	}
	return obj.starGHolder
}

// description is TBD
// StarG returns a PimIpv4JoinPruneRangeStarG
func (obj *pimIpv4JoinPruneRange) HasStarG() bool {
	return obj.obj.StarG != nil
}

// description is TBD
// SetStarG sets the PimIpv4JoinPruneRangeStarG value in the PimIpv4JoinPruneRange object
func (obj *pimIpv4JoinPruneRange) SetStarG(value PimIpv4JoinPruneRangeStarG) PimIpv4JoinPruneRange {
	obj.setChoice(PimIpv4JoinPruneRangeChoice.STAR_G)
	obj.starGHolder = nil
	obj.obj.StarG = value.msg()

	return obj
}

// description is TBD
// SourceGroup returns a PimIpv4JoinPruneRangeSourceGroup
func (obj *pimIpv4JoinPruneRange) SourceGroup() PimIpv4JoinPruneRangeSourceGroup {
	if obj.obj.SourceGroup == nil {
		obj.setChoice(PimIpv4JoinPruneRangeChoice.SOURCE_GROUP)
	}
	if obj.sourceGroupHolder == nil {
		obj.sourceGroupHolder = &pimIpv4JoinPruneRangeSourceGroup{obj: obj.obj.SourceGroup}
	}
	return obj.sourceGroupHolder
}

// description is TBD
// SourceGroup returns a PimIpv4JoinPruneRangeSourceGroup
func (obj *pimIpv4JoinPruneRange) HasSourceGroup() bool {
	return obj.obj.SourceGroup != nil
}

// description is TBD
// SetSourceGroup sets the PimIpv4JoinPruneRangeSourceGroup value in the PimIpv4JoinPruneRange object
func (obj *pimIpv4JoinPruneRange) SetSourceGroup(value PimIpv4JoinPruneRangeSourceGroup) PimIpv4JoinPruneRange {
	obj.setChoice(PimIpv4JoinPruneRangeChoice.SOURCE_GROUP)
	obj.sourceGroupHolder = nil
	obj.obj.SourceGroup = value.msg()

	return obj
}

// description is TBD
// StarGToSourceGroup returns a PimIpv4JoinPruneRangeStarGToSourceGroup
func (obj *pimIpv4JoinPruneRange) StarGToSourceGroup() PimIpv4JoinPruneRangeStarGToSourceGroup {
	if obj.obj.StarGToSourceGroup == nil {
		obj.setChoice(PimIpv4JoinPruneRangeChoice.STAR_G_TO_SOURCE_GROUP)
	}
	if obj.starGToSourceGroupHolder == nil {
		obj.starGToSourceGroupHolder = &pimIpv4JoinPruneRangeStarGToSourceGroup{obj: obj.obj.StarGToSourceGroup}
	}
	return obj.starGToSourceGroupHolder
}

// description is TBD
// StarGToSourceGroup returns a PimIpv4JoinPruneRangeStarGToSourceGroup
func (obj *pimIpv4JoinPruneRange) HasStarGToSourceGroup() bool {
	return obj.obj.StarGToSourceGroup != nil
}

// description is TBD
// SetStarGToSourceGroup sets the PimIpv4JoinPruneRangeStarGToSourceGroup value in the PimIpv4JoinPruneRange object
func (obj *pimIpv4JoinPruneRange) SetStarGToSourceGroup(value PimIpv4JoinPruneRangeStarGToSourceGroup) PimIpv4JoinPruneRange {
	obj.setChoice(PimIpv4JoinPruneRangeChoice.STAR_G_TO_SOURCE_GROUP)
	obj.starGToSourceGroupHolder = nil
	obj.obj.StarGToSourceGroup = value.msg()

	return obj
}

// When true, several group sets are put in one Join/Prune message as far as the message size allows (RFC 7761 Section 4.9.5.2). The Num Groups field is 8 bits, so at most 255 group sets fit in one message. When false each group has its own message.
// PackGroups returns a bool
func (obj *pimIpv4JoinPruneRange) PackGroups() bool {

	return *obj.obj.PackGroups

}

// When true, several group sets are put in one Join/Prune message as far as the message size allows (RFC 7761 Section 4.9.5.2). The Num Groups field is 8 bits, so at most 255 group sets fit in one message. When false each group has its own message.
// PackGroups returns a bool
func (obj *pimIpv4JoinPruneRange) HasPackGroups() bool {
	return obj.obj.PackGroups != nil
}

// When true, several group sets are put in one Join/Prune message as far as the message size allows (RFC 7761 Section 4.9.5.2). The Num Groups field is 8 bits, so at most 255 group sets fit in one message. When false each group has its own message.
// SetPackGroups sets the bool value in the PimIpv4JoinPruneRange object
func (obj *pimIpv4JoinPruneRange) SetPackGroups(value bool) PimIpv4JoinPruneRange {

	obj.obj.PackGroups = &value
	return obj
}

// When present, the router leaves and joins the range again at the given interval, to test how the upstream router handles state that comes and goes. Omit for a stable range.
// Flap returns a PimJoinPruneRangeFlap
func (obj *pimIpv4JoinPruneRange) Flap() PimJoinPruneRangeFlap {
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
func (obj *pimIpv4JoinPruneRange) HasFlap() bool {
	return obj.obj.Flap != nil
}

// When present, the router leaves and joins the range again at the given interval, to test how the upstream router handles state that comes and goes. Omit for a stable range.
// SetFlap sets the PimJoinPruneRangeFlap value in the PimIpv4JoinPruneRange object
func (obj *pimIpv4JoinPruneRange) SetFlap(value PimJoinPruneRangeFlap) PimIpv4JoinPruneRange {

	obj.flapHolder = nil
	obj.obj.Flap = value.msg()

	return obj
}

func (obj *pimIpv4JoinPruneRange) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Name is required
	if obj.obj.Name == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Name is required field on interface PimIpv4JoinPruneRange")
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface PimIpv4JoinPruneRange")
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

func (obj *pimIpv4JoinPruneRange) setDefault() {
	var choices_set int = 0
	var choice PimIpv4JoinPruneRangeChoiceEnum

	if obj.obj.StarG != nil {
		choices_set += 1
		choice = PimIpv4JoinPruneRangeChoice.STAR_G
	}

	if obj.obj.SourceGroup != nil {
		choices_set += 1
		choice = PimIpv4JoinPruneRangeChoice.SOURCE_GROUP
	}

	if obj.obj.StarGToSourceGroup != nil {
		choices_set += 1
		choice = PimIpv4JoinPruneRangeChoice.STAR_G_TO_SOURCE_GROUP
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in PimIpv4JoinPruneRange")
			}
		} else {
			intVal := otg.PimIpv4JoinPruneRange_Choice_Enum_value[string(choice)]
			enumValue := otg.PimIpv4JoinPruneRange_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

	if obj.obj.PackGroups == nil {
		obj.SetPackGroups(true)
	}

}
