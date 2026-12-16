package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv6Interface *****
type pimIpv6Interface struct {
	validation
	obj                     *otg.PimIpv6Interface
	marshaller              marshalPimIpv6Interface
	unMarshaller            unMarshalPimIpv6Interface
	helloHolder             PimHello
	bidirHolder             PimIpv6Bidir
	bootstrapHolder         PimIpv6Bootstrap
	sourceRangesHolder      PimIpv6InterfacePimIpv6SourceRangeIter
	joinPruneRangesHolder   PimIpv6InterfacePimIpv6JoinPruneRangeIter
	candidateRpRangesHolder PimIpv6InterfacePimIpv6CandidateRpRangeIter
}

func NewPimIpv6Interface() PimIpv6Interface {
	obj := pimIpv6Interface{obj: &otg.PimIpv6Interface{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv6Interface) msg() *otg.PimIpv6Interface {
	return obj.obj
}

func (obj *pimIpv6Interface) setMsg(msg *otg.PimIpv6Interface) PimIpv6Interface {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv6Interface struct {
	obj *pimIpv6Interface
}

type marshalPimIpv6Interface interface {
	// ToProto marshals PimIpv6Interface to protobuf object *otg.PimIpv6Interface
	ToProto() (*otg.PimIpv6Interface, error)
	// ToPbText marshals PimIpv6Interface to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv6Interface to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv6Interface to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv6Interface struct {
	obj *pimIpv6Interface
}

type unMarshalPimIpv6Interface interface {
	// FromProto unmarshals PimIpv6Interface from protobuf object *otg.PimIpv6Interface
	FromProto(msg *otg.PimIpv6Interface) (PimIpv6Interface, error)
	// FromPbText unmarshals PimIpv6Interface from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv6Interface from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv6Interface from JSON text
	FromJson(value string) error
}

func (obj *pimIpv6Interface) Marshal() marshalPimIpv6Interface {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv6Interface{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv6Interface) Unmarshal() unMarshalPimIpv6Interface {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv6Interface{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv6Interface) ToProto() (*otg.PimIpv6Interface, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv6Interface) FromProto(msg *otg.PimIpv6Interface) (PimIpv6Interface, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv6Interface) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv6Interface) FromPbText(value string) error {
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

func (m *marshalpimIpv6Interface) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv6Interface) FromYaml(value string) error {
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

func (m *marshalpimIpv6Interface) ToJson() (string, error) {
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

func (m *unMarshalpimIpv6Interface) FromJson(value string) error {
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

func (obj *pimIpv6Interface) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv6Interface) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv6Interface) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv6Interface) Clone() (PimIpv6Interface, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv6Interface()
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

func (obj *pimIpv6Interface) setNil() {
	obj.helloHolder = nil
	obj.bidirHolder = nil
	obj.bootstrapHolder = nil
	obj.sourceRangesHolder = nil
	obj.joinPruneRangesHolder = nil
	obj.candidateRpRangesHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PimIpv6Interface is pIM on one IPv6 interface. The router sends PIM Hello messages (IP protocol 103, RFC 7761 Section 4.9; destination ff02::d, Section 4.3.1) from the link-local address and forms a neighbor adjacency with each PIM router found on the link.
type PimIpv6Interface interface {
	Validation
	// msg marshals PimIpv6Interface to protobuf object *otg.PimIpv6Interface
	// and doesn't set defaults
	msg() *otg.PimIpv6Interface
	// setMsg unmarshals PimIpv6Interface from protobuf object *otg.PimIpv6Interface
	// and doesn't set defaults
	setMsg(*otg.PimIpv6Interface) PimIpv6Interface
	// provides marshal interface
	Marshal() marshalPimIpv6Interface
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv6Interface
	// validate validates PimIpv6Interface
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv6Interface, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in PimIpv6Interface.
	Name() string
	// SetName assigns string provided by user to PimIpv6Interface
	SetName(value string) PimIpv6Interface
	// Ipv6Name returns string, set in PimIpv6Interface.
	Ipv6Name() string
	// SetIpv6Name assigns string provided by user to PimIpv6Interface
	SetIpv6Name(value string) PimIpv6Interface
	// Hello returns PimHello, set in PimIpv6Interface.
	// PimHello is the parameters of the PIM Hello messages sent on an interface (RFC 7761 Sections 4.3.1 and 4.9.2).
	Hello() PimHello
	// SetHello assigns PimHello provided by user to PimIpv6Interface.
	// PimHello is the parameters of the PIM Hello messages sent on an interface (RFC 7761 Sections 4.3.1 and 4.9.2).
	SetHello(value PimHello) PimIpv6Interface
	// HasHello checks if Hello has been set in PimIpv6Interface
	HasHello() bool
	// UpstreamNeighbor returns string, set in PimIpv6Interface.
	UpstreamNeighbor() string
	// SetUpstreamNeighbor assigns string provided by user to PimIpv6Interface
	SetUpstreamNeighbor(value string) PimIpv6Interface
	// HasUpstreamNeighbor checks if UpstreamNeighbor has been set in PimIpv6Interface
	HasUpstreamNeighbor() bool
	// Bidir returns PimIpv6Bidir, set in PimIpv6Interface.
	// PimIpv6Bidir is bidirectional PIM (RFC 5015) on an IPv6 interface.
	Bidir() PimIpv6Bidir
	// SetBidir assigns PimIpv6Bidir provided by user to PimIpv6Interface.
	// PimIpv6Bidir is bidirectional PIM (RFC 5015) on an IPv6 interface.
	SetBidir(value PimIpv6Bidir) PimIpv6Interface
	// HasBidir checks if Bidir has been set in PimIpv6Interface
	HasBidir() bool
	// Bootstrap returns PimIpv6Bootstrap, set in PimIpv6Interface.
	// PimIpv6Bootstrap is a candidate Bootstrap Router (C-BSR, RFC 5059 Section 3.1) on an IPv6 interface. The BSR is elected by the highest priority and then the highest address, and the BSR sends Bootstrap messages to ff02::d (RFC 5059 Section 4). The BSR address is a global address of the interface.
	Bootstrap() PimIpv6Bootstrap
	// SetBootstrap assigns PimIpv6Bootstrap provided by user to PimIpv6Interface.
	// PimIpv6Bootstrap is a candidate Bootstrap Router (C-BSR, RFC 5059 Section 3.1) on an IPv6 interface. The BSR is elected by the highest priority and then the highest address, and the BSR sends Bootstrap messages to ff02::d (RFC 5059 Section 4). The BSR address is a global address of the interface.
	SetBootstrap(value PimIpv6Bootstrap) PimIpv6Interface
	// HasBootstrap checks if Bootstrap has been set in PimIpv6Interface
	HasBootstrap() bool
	// SourceRanges returns PimIpv6InterfacePimIpv6SourceRangeIterIter, set in PimIpv6Interface
	SourceRanges() PimIpv6InterfacePimIpv6SourceRangeIter
	// JoinPruneRanges returns PimIpv6InterfacePimIpv6JoinPruneRangeIterIter, set in PimIpv6Interface
	JoinPruneRanges() PimIpv6InterfacePimIpv6JoinPruneRangeIter
	// CandidateRpRanges returns PimIpv6InterfacePimIpv6CandidateRpRangeIterIter, set in PimIpv6Interface
	CandidateRpRanges() PimIpv6InterfacePimIpv6CandidateRpRangeIter
	// DrPriority returns uint32, set in PimIpv6Interface.
	DrPriority() uint32
	// SetDrPriority assigns uint32 provided by user to PimIpv6Interface
	SetDrPriority(value uint32) PimIpv6Interface
	// HasDrPriority checks if DrPriority has been set in PimIpv6Interface
	HasDrPriority() bool
	// JoinPruneInterval returns uint32, set in PimIpv6Interface.
	JoinPruneInterval() uint32
	// SetJoinPruneInterval assigns uint32 provided by user to PimIpv6Interface
	SetJoinPruneInterval(value uint32) PimIpv6Interface
	// HasJoinPruneInterval checks if JoinPruneInterval has been set in PimIpv6Interface
	HasJoinPruneInterval() bool
	// JoinPruneHoldTime returns uint32, set in PimIpv6Interface.
	JoinPruneHoldTime() uint32
	// SetJoinPruneHoldTime assigns uint32 provided by user to PimIpv6Interface
	SetJoinPruneHoldTime(value uint32) PimIpv6Interface
	// HasJoinPruneHoldTime checks if JoinPruneHoldTime has been set in PimIpv6Interface
	HasJoinPruneHoldTime() bool
	setNil()
}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// Name returns a string
func (obj *pimIpv6Interface) Name() string {

	return *obj.obj.Name

}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// SetName sets the string value in the PimIpv6Interface object
func (obj *pimIpv6Interface) SetName(value string) PimIpv6Interface {

	obj.obj.Name = &value
	return obj
}

// The globally unique name of the IPv6 interface that runs PIM. It must match the "name" field of an entry in "ipv6_addresses".
//
// x-constraint:
// - /components/schemas/Device.Ipv6/properties/name
//
// Ipv6Name returns a string
func (obj *pimIpv6Interface) Ipv6Name() string {

	return *obj.obj.Ipv6Name

}

// The globally unique name of the IPv6 interface that runs PIM. It must match the "name" field of an entry in "ipv6_addresses".
//
// x-constraint:
// - /components/schemas/Device.Ipv6/properties/name
//
// SetIpv6Name sets the string value in the PimIpv6Interface object
func (obj *pimIpv6Interface) SetIpv6Name(value string) PimIpv6Interface {

	obj.obj.Ipv6Name = &value
	return obj
}

// The Hello message parameters. Omit to use the defaults of every field.
// Hello returns a PimHello
func (obj *pimIpv6Interface) Hello() PimHello {
	if obj.obj.Hello == nil {
		obj.obj.Hello = NewPimHello().msg()
	}
	if obj.helloHolder == nil {
		obj.helloHolder = &pimHello{obj: obj.obj.Hello}
	}
	return obj.helloHolder
}

// The Hello message parameters. Omit to use the defaults of every field.
// Hello returns a PimHello
func (obj *pimIpv6Interface) HasHello() bool {
	return obj.obj.Hello != nil
}

// The Hello message parameters. Omit to use the defaults of every field.
// SetHello sets the PimHello value in the PimIpv6Interface object
func (obj *pimIpv6Interface) SetHello(value PimHello) PimIpv6Interface {

	obj.helloHolder = nil
	obj.obj.Hello = value.msg()

	return obj
}

// The Upstream Neighbor Address placed in Join/Prune messages sent on this interface (RFC 7761 Section 4.9.5), a link-local address. Omit to use the address of the first PIM neighbor learned from a Hello on this link.
// UpstreamNeighbor returns a string
func (obj *pimIpv6Interface) UpstreamNeighbor() string {

	return *obj.obj.UpstreamNeighbor

}

// The Upstream Neighbor Address placed in Join/Prune messages sent on this interface (RFC 7761 Section 4.9.5), a link-local address. Omit to use the address of the first PIM neighbor learned from a Hello on this link.
// UpstreamNeighbor returns a string
func (obj *pimIpv6Interface) HasUpstreamNeighbor() bool {
	return obj.obj.UpstreamNeighbor != nil
}

// The Upstream Neighbor Address placed in Join/Prune messages sent on this interface (RFC 7761 Section 4.9.5), a link-local address. Omit to use the address of the first PIM neighbor learned from a Hello on this link.
// SetUpstreamNeighbor sets the string value in the PimIpv6Interface object
func (obj *pimIpv6Interface) SetUpstreamNeighbor(value string) PimIpv6Interface {

	obj.obj.UpstreamNeighbor = &value
	return obj
}

// When present, the interface sets the Bidirectional Capable Hello option (option type 22, RFC 5015 Section 3.7.4) and takes part in the Designated Forwarder election (RFC 5015 Section 3.5). Omit for PIM sparse mode only.
// Bidir returns a PimIpv6Bidir
func (obj *pimIpv6Interface) Bidir() PimIpv6Bidir {
	if obj.obj.Bidir == nil {
		obj.obj.Bidir = NewPimIpv6Bidir().msg()
	}
	if obj.bidirHolder == nil {
		obj.bidirHolder = &pimIpv6Bidir{obj: obj.obj.Bidir}
	}
	return obj.bidirHolder
}

// When present, the interface sets the Bidirectional Capable Hello option (option type 22, RFC 5015 Section 3.7.4) and takes part in the Designated Forwarder election (RFC 5015 Section 3.5). Omit for PIM sparse mode only.
// Bidir returns a PimIpv6Bidir
func (obj *pimIpv6Interface) HasBidir() bool {
	return obj.obj.Bidir != nil
}

// When present, the interface sets the Bidirectional Capable Hello option (option type 22, RFC 5015 Section 3.7.4) and takes part in the Designated Forwarder election (RFC 5015 Section 3.5). Omit for PIM sparse mode only.
// SetBidir sets the PimIpv6Bidir value in the PimIpv6Interface object
func (obj *pimIpv6Interface) SetBidir(value PimIpv6Bidir) PimIpv6Interface {

	obj.bidirHolder = nil
	obj.obj.Bidir = value.msg()

	return obj
}

// When present, the interface takes part in the Bootstrap Router election as a candidate BSR (RFC 5059 Section 3.1). Omit to forward and learn Bootstrap messages only.
// Bootstrap returns a PimIpv6Bootstrap
func (obj *pimIpv6Interface) Bootstrap() PimIpv6Bootstrap {
	if obj.obj.Bootstrap == nil {
		obj.obj.Bootstrap = NewPimIpv6Bootstrap().msg()
	}
	if obj.bootstrapHolder == nil {
		obj.bootstrapHolder = &pimIpv6Bootstrap{obj: obj.obj.Bootstrap}
	}
	return obj.bootstrapHolder
}

// When present, the interface takes part in the Bootstrap Router election as a candidate BSR (RFC 5059 Section 3.1). Omit to forward and learn Bootstrap messages only.
// Bootstrap returns a PimIpv6Bootstrap
func (obj *pimIpv6Interface) HasBootstrap() bool {
	return obj.obj.Bootstrap != nil
}

// When present, the interface takes part in the Bootstrap Router election as a candidate BSR (RFC 5059 Section 3.1). Omit to forward and learn Bootstrap messages only.
// SetBootstrap sets the PimIpv6Bootstrap value in the PimIpv6Interface object
func (obj *pimIpv6Interface) SetBootstrap(value PimIpv6Bootstrap) PimIpv6Interface {

	obj.bootstrapHolder = nil
	obj.obj.Bootstrap = value.msg()

	return obj
}

// Multicast sources behind this router, which it announces to the RP in PIM Register messages (RFC 7761 Section 4.4.1).
// SourceRanges returns a []PimIpv6SourceRange
func (obj *pimIpv6Interface) SourceRanges() PimIpv6InterfacePimIpv6SourceRangeIter {
	if len(obj.obj.SourceRanges) == 0 {
		obj.obj.SourceRanges = []*otg.PimIpv6SourceRange{}
	}
	if obj.sourceRangesHolder == nil {
		obj.sourceRangesHolder = newPimIpv6InterfacePimIpv6SourceRangeIter(&obj.obj.SourceRanges).setMsg(obj)
	}
	return obj.sourceRangesHolder
}

type pimIpv6InterfacePimIpv6SourceRangeIter struct {
	obj                     *pimIpv6Interface
	pimIpv6SourceRangeSlice []PimIpv6SourceRange
	fieldPtr                *[]*otg.PimIpv6SourceRange
}

func newPimIpv6InterfacePimIpv6SourceRangeIter(ptr *[]*otg.PimIpv6SourceRange) PimIpv6InterfacePimIpv6SourceRangeIter {
	return &pimIpv6InterfacePimIpv6SourceRangeIter{fieldPtr: ptr}
}

type PimIpv6InterfacePimIpv6SourceRangeIter interface {
	setMsg(*pimIpv6Interface) PimIpv6InterfacePimIpv6SourceRangeIter
	Items() []PimIpv6SourceRange
	Add() PimIpv6SourceRange
	Append(items ...PimIpv6SourceRange) PimIpv6InterfacePimIpv6SourceRangeIter
	Set(index int, newObj PimIpv6SourceRange) PimIpv6InterfacePimIpv6SourceRangeIter
	Clear() PimIpv6InterfacePimIpv6SourceRangeIter
	clearHolderSlice() PimIpv6InterfacePimIpv6SourceRangeIter
	appendHolderSlice(item PimIpv6SourceRange) PimIpv6InterfacePimIpv6SourceRangeIter
}

func (obj *pimIpv6InterfacePimIpv6SourceRangeIter) setMsg(msg *pimIpv6Interface) PimIpv6InterfacePimIpv6SourceRangeIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&pimIpv6SourceRange{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *pimIpv6InterfacePimIpv6SourceRangeIter) Items() []PimIpv6SourceRange {
	return obj.pimIpv6SourceRangeSlice
}

func (obj *pimIpv6InterfacePimIpv6SourceRangeIter) Add() PimIpv6SourceRange {
	newObj := &otg.PimIpv6SourceRange{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &pimIpv6SourceRange{obj: newObj}
	newLibObj.setDefault()
	obj.pimIpv6SourceRangeSlice = append(obj.pimIpv6SourceRangeSlice, newLibObj)
	return newLibObj
}

func (obj *pimIpv6InterfacePimIpv6SourceRangeIter) Append(items ...PimIpv6SourceRange) PimIpv6InterfacePimIpv6SourceRangeIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.pimIpv6SourceRangeSlice = append(obj.pimIpv6SourceRangeSlice, item)
	}
	return obj
}

func (obj *pimIpv6InterfacePimIpv6SourceRangeIter) Set(index int, newObj PimIpv6SourceRange) PimIpv6InterfacePimIpv6SourceRangeIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.pimIpv6SourceRangeSlice[index] = newObj
	return obj
}
func (obj *pimIpv6InterfacePimIpv6SourceRangeIter) Clear() PimIpv6InterfacePimIpv6SourceRangeIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.PimIpv6SourceRange{}
		obj.pimIpv6SourceRangeSlice = []PimIpv6SourceRange{}
	}
	return obj
}
func (obj *pimIpv6InterfacePimIpv6SourceRangeIter) clearHolderSlice() PimIpv6InterfacePimIpv6SourceRangeIter {
	if len(obj.pimIpv6SourceRangeSlice) > 0 {
		obj.pimIpv6SourceRangeSlice = []PimIpv6SourceRange{}
	}
	return obj
}
func (obj *pimIpv6InterfacePimIpv6SourceRangeIter) appendHolderSlice(item PimIpv6SourceRange) PimIpv6InterfacePimIpv6SourceRangeIter {
	obj.pimIpv6SourceRangeSlice = append(obj.pimIpv6SourceRangeSlice, item)
	return obj
}

// Multicast group membership that this router signals toward its upstream neighbor in Join/Prune messages (RFC 7761 Section 4.5).
// JoinPruneRanges returns a []PimIpv6JoinPruneRange
func (obj *pimIpv6Interface) JoinPruneRanges() PimIpv6InterfacePimIpv6JoinPruneRangeIter {
	if len(obj.obj.JoinPruneRanges) == 0 {
		obj.obj.JoinPruneRanges = []*otg.PimIpv6JoinPruneRange{}
	}
	if obj.joinPruneRangesHolder == nil {
		obj.joinPruneRangesHolder = newPimIpv6InterfacePimIpv6JoinPruneRangeIter(&obj.obj.JoinPruneRanges).setMsg(obj)
	}
	return obj.joinPruneRangesHolder
}

type pimIpv6InterfacePimIpv6JoinPruneRangeIter struct {
	obj                        *pimIpv6Interface
	pimIpv6JoinPruneRangeSlice []PimIpv6JoinPruneRange
	fieldPtr                   *[]*otg.PimIpv6JoinPruneRange
}

func newPimIpv6InterfacePimIpv6JoinPruneRangeIter(ptr *[]*otg.PimIpv6JoinPruneRange) PimIpv6InterfacePimIpv6JoinPruneRangeIter {
	return &pimIpv6InterfacePimIpv6JoinPruneRangeIter{fieldPtr: ptr}
}

type PimIpv6InterfacePimIpv6JoinPruneRangeIter interface {
	setMsg(*pimIpv6Interface) PimIpv6InterfacePimIpv6JoinPruneRangeIter
	Items() []PimIpv6JoinPruneRange
	Add() PimIpv6JoinPruneRange
	Append(items ...PimIpv6JoinPruneRange) PimIpv6InterfacePimIpv6JoinPruneRangeIter
	Set(index int, newObj PimIpv6JoinPruneRange) PimIpv6InterfacePimIpv6JoinPruneRangeIter
	Clear() PimIpv6InterfacePimIpv6JoinPruneRangeIter
	clearHolderSlice() PimIpv6InterfacePimIpv6JoinPruneRangeIter
	appendHolderSlice(item PimIpv6JoinPruneRange) PimIpv6InterfacePimIpv6JoinPruneRangeIter
}

func (obj *pimIpv6InterfacePimIpv6JoinPruneRangeIter) setMsg(msg *pimIpv6Interface) PimIpv6InterfacePimIpv6JoinPruneRangeIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&pimIpv6JoinPruneRange{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *pimIpv6InterfacePimIpv6JoinPruneRangeIter) Items() []PimIpv6JoinPruneRange {
	return obj.pimIpv6JoinPruneRangeSlice
}

func (obj *pimIpv6InterfacePimIpv6JoinPruneRangeIter) Add() PimIpv6JoinPruneRange {
	newObj := &otg.PimIpv6JoinPruneRange{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &pimIpv6JoinPruneRange{obj: newObj}
	newLibObj.setDefault()
	obj.pimIpv6JoinPruneRangeSlice = append(obj.pimIpv6JoinPruneRangeSlice, newLibObj)
	return newLibObj
}

func (obj *pimIpv6InterfacePimIpv6JoinPruneRangeIter) Append(items ...PimIpv6JoinPruneRange) PimIpv6InterfacePimIpv6JoinPruneRangeIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.pimIpv6JoinPruneRangeSlice = append(obj.pimIpv6JoinPruneRangeSlice, item)
	}
	return obj
}

func (obj *pimIpv6InterfacePimIpv6JoinPruneRangeIter) Set(index int, newObj PimIpv6JoinPruneRange) PimIpv6InterfacePimIpv6JoinPruneRangeIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.pimIpv6JoinPruneRangeSlice[index] = newObj
	return obj
}
func (obj *pimIpv6InterfacePimIpv6JoinPruneRangeIter) Clear() PimIpv6InterfacePimIpv6JoinPruneRangeIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.PimIpv6JoinPruneRange{}
		obj.pimIpv6JoinPruneRangeSlice = []PimIpv6JoinPruneRange{}
	}
	return obj
}
func (obj *pimIpv6InterfacePimIpv6JoinPruneRangeIter) clearHolderSlice() PimIpv6InterfacePimIpv6JoinPruneRangeIter {
	if len(obj.pimIpv6JoinPruneRangeSlice) > 0 {
		obj.pimIpv6JoinPruneRangeSlice = []PimIpv6JoinPruneRange{}
	}
	return obj
}
func (obj *pimIpv6InterfacePimIpv6JoinPruneRangeIter) appendHolderSlice(item PimIpv6JoinPruneRange) PimIpv6InterfacePimIpv6JoinPruneRangeIter {
	obj.pimIpv6JoinPruneRangeSlice = append(obj.pimIpv6JoinPruneRangeSlice, item)
	return obj
}

// Groups for which this router advertises itself as a candidate RP to the elected BSR in Candidate-RP-Advertisement messages (RFC 5059 Section 3.2).
// CandidateRpRanges returns a []PimIpv6CandidateRpRange
func (obj *pimIpv6Interface) CandidateRpRanges() PimIpv6InterfacePimIpv6CandidateRpRangeIter {
	if len(obj.obj.CandidateRpRanges) == 0 {
		obj.obj.CandidateRpRanges = []*otg.PimIpv6CandidateRpRange{}
	}
	if obj.candidateRpRangesHolder == nil {
		obj.candidateRpRangesHolder = newPimIpv6InterfacePimIpv6CandidateRpRangeIter(&obj.obj.CandidateRpRanges).setMsg(obj)
	}
	return obj.candidateRpRangesHolder
}

type pimIpv6InterfacePimIpv6CandidateRpRangeIter struct {
	obj                          *pimIpv6Interface
	pimIpv6CandidateRpRangeSlice []PimIpv6CandidateRpRange
	fieldPtr                     *[]*otg.PimIpv6CandidateRpRange
}

func newPimIpv6InterfacePimIpv6CandidateRpRangeIter(ptr *[]*otg.PimIpv6CandidateRpRange) PimIpv6InterfacePimIpv6CandidateRpRangeIter {
	return &pimIpv6InterfacePimIpv6CandidateRpRangeIter{fieldPtr: ptr}
}

type PimIpv6InterfacePimIpv6CandidateRpRangeIter interface {
	setMsg(*pimIpv6Interface) PimIpv6InterfacePimIpv6CandidateRpRangeIter
	Items() []PimIpv6CandidateRpRange
	Add() PimIpv6CandidateRpRange
	Append(items ...PimIpv6CandidateRpRange) PimIpv6InterfacePimIpv6CandidateRpRangeIter
	Set(index int, newObj PimIpv6CandidateRpRange) PimIpv6InterfacePimIpv6CandidateRpRangeIter
	Clear() PimIpv6InterfacePimIpv6CandidateRpRangeIter
	clearHolderSlice() PimIpv6InterfacePimIpv6CandidateRpRangeIter
	appendHolderSlice(item PimIpv6CandidateRpRange) PimIpv6InterfacePimIpv6CandidateRpRangeIter
}

func (obj *pimIpv6InterfacePimIpv6CandidateRpRangeIter) setMsg(msg *pimIpv6Interface) PimIpv6InterfacePimIpv6CandidateRpRangeIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&pimIpv6CandidateRpRange{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *pimIpv6InterfacePimIpv6CandidateRpRangeIter) Items() []PimIpv6CandidateRpRange {
	return obj.pimIpv6CandidateRpRangeSlice
}

func (obj *pimIpv6InterfacePimIpv6CandidateRpRangeIter) Add() PimIpv6CandidateRpRange {
	newObj := &otg.PimIpv6CandidateRpRange{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &pimIpv6CandidateRpRange{obj: newObj}
	newLibObj.setDefault()
	obj.pimIpv6CandidateRpRangeSlice = append(obj.pimIpv6CandidateRpRangeSlice, newLibObj)
	return newLibObj
}

func (obj *pimIpv6InterfacePimIpv6CandidateRpRangeIter) Append(items ...PimIpv6CandidateRpRange) PimIpv6InterfacePimIpv6CandidateRpRangeIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.pimIpv6CandidateRpRangeSlice = append(obj.pimIpv6CandidateRpRangeSlice, item)
	}
	return obj
}

func (obj *pimIpv6InterfacePimIpv6CandidateRpRangeIter) Set(index int, newObj PimIpv6CandidateRpRange) PimIpv6InterfacePimIpv6CandidateRpRangeIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.pimIpv6CandidateRpRangeSlice[index] = newObj
	return obj
}
func (obj *pimIpv6InterfacePimIpv6CandidateRpRangeIter) Clear() PimIpv6InterfacePimIpv6CandidateRpRangeIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.PimIpv6CandidateRpRange{}
		obj.pimIpv6CandidateRpRangeSlice = []PimIpv6CandidateRpRange{}
	}
	return obj
}
func (obj *pimIpv6InterfacePimIpv6CandidateRpRangeIter) clearHolderSlice() PimIpv6InterfacePimIpv6CandidateRpRangeIter {
	if len(obj.pimIpv6CandidateRpRangeSlice) > 0 {
		obj.pimIpv6CandidateRpRangeSlice = []PimIpv6CandidateRpRange{}
	}
	return obj
}
func (obj *pimIpv6InterfacePimIpv6CandidateRpRangeIter) appendHolderSlice(item PimIpv6CandidateRpRange) PimIpv6InterfacePimIpv6CandidateRpRangeIter {
	obj.pimIpv6CandidateRpRangeSlice = append(obj.pimIpv6CandidateRpRangeSlice, item)
	return obj
}

// The DR Priority advertised in the DR Priority Hello option (option type 19, RFC 7761 Section 4.9.2) on this interface. A larger value wins the Designated Router election on the link (RFC 7761 Section 4.3.2). RFC 7761 Section 4.3.1 defines the default as 1. An implementation that holds one value per router may require all interfaces of a router to use the same value, as RFC 9128 Section 2.5 allows for IPv4 and IPv6.
// DrPriority returns a uint32
func (obj *pimIpv6Interface) DrPriority() uint32 {

	return *obj.obj.DrPriority

}

// The DR Priority advertised in the DR Priority Hello option (option type 19, RFC 7761 Section 4.9.2) on this interface. A larger value wins the Designated Router election on the link (RFC 7761 Section 4.3.2). RFC 7761 Section 4.3.1 defines the default as 1. An implementation that holds one value per router may require all interfaces of a router to use the same value, as RFC 9128 Section 2.5 allows for IPv4 and IPv6.
// DrPriority returns a uint32
func (obj *pimIpv6Interface) HasDrPriority() bool {
	return obj.obj.DrPriority != nil
}

// The DR Priority advertised in the DR Priority Hello option (option type 19, RFC 7761 Section 4.9.2) on this interface. A larger value wins the Designated Router election on the link (RFC 7761 Section 4.3.2). RFC 7761 Section 4.3.1 defines the default as 1. An implementation that holds one value per router may require all interfaces of a router to use the same value, as RFC 9128 Section 2.5 allows for IPv4 and IPv6.
// SetDrPriority sets the uint32 value in the PimIpv6Interface object
func (obj *pimIpv6Interface) SetDrPriority(value uint32) PimIpv6Interface {

	obj.obj.DrPriority = &value
	return obj
}

// The interval in seconds between periodic Join/Prune messages sent on this interface, t_periodic (RFC 7761 Section 4.11), 60 seconds by default. RFC 7761 Section 4.11 uses the timer value of the interface in context. An implementation that holds one value per router may require all interfaces of a router to use the same value.
// JoinPruneInterval returns a uint32
func (obj *pimIpv6Interface) JoinPruneInterval() uint32 {

	return *obj.obj.JoinPruneInterval

}

// The interval in seconds between periodic Join/Prune messages sent on this interface, t_periodic (RFC 7761 Section 4.11), 60 seconds by default. RFC 7761 Section 4.11 uses the timer value of the interface in context. An implementation that holds one value per router may require all interfaces of a router to use the same value.
// JoinPruneInterval returns a uint32
func (obj *pimIpv6Interface) HasJoinPruneInterval() bool {
	return obj.obj.JoinPruneInterval != nil
}

// The interval in seconds between periodic Join/Prune messages sent on this interface, t_periodic (RFC 7761 Section 4.11), 60 seconds by default. RFC 7761 Section 4.11 uses the timer value of the interface in context. An implementation that holds one value per router may require all interfaces of a router to use the same value.
// SetJoinPruneInterval sets the uint32 value in the PimIpv6Interface object
func (obj *pimIpv6Interface) SetJoinPruneInterval(value uint32) PimIpv6Interface {

	obj.obj.JoinPruneInterval = &value
	return obj
}

// The Holdtime in seconds sent in Join/Prune messages on this interface (RFC 7761 Section 4.9.5), that is how long the receiver keeps the Join state. RFC 7761 Section 4.11 sets it to 3.5 times join_prune_interval, 210 seconds by default. With 65535 (0xffff) the receiver should hold the state until a canceling Join/Prune arrives or local policy times it out. RFC 7761 Section 4.9.5 requires the Holdtime to be larger than the J/P_Override_Interval of the receiving interface. An implementation that holds one value per router may require all interfaces of a router to use the same value.
// JoinPruneHoldTime returns a uint32
func (obj *pimIpv6Interface) JoinPruneHoldTime() uint32 {

	return *obj.obj.JoinPruneHoldTime

}

// The Holdtime in seconds sent in Join/Prune messages on this interface (RFC 7761 Section 4.9.5), that is how long the receiver keeps the Join state. RFC 7761 Section 4.11 sets it to 3.5 times join_prune_interval, 210 seconds by default. With 65535 (0xffff) the receiver should hold the state until a canceling Join/Prune arrives or local policy times it out. RFC 7761 Section 4.9.5 requires the Holdtime to be larger than the J/P_Override_Interval of the receiving interface. An implementation that holds one value per router may require all interfaces of a router to use the same value.
// JoinPruneHoldTime returns a uint32
func (obj *pimIpv6Interface) HasJoinPruneHoldTime() bool {
	return obj.obj.JoinPruneHoldTime != nil
}

// The Holdtime in seconds sent in Join/Prune messages on this interface (RFC 7761 Section 4.9.5), that is how long the receiver keeps the Join state. RFC 7761 Section 4.11 sets it to 3.5 times join_prune_interval, 210 seconds by default. With 65535 (0xffff) the receiver should hold the state until a canceling Join/Prune arrives or local policy times it out. RFC 7761 Section 4.9.5 requires the Holdtime to be larger than the J/P_Override_Interval of the receiving interface. An implementation that holds one value per router may require all interfaces of a router to use the same value.
// SetJoinPruneHoldTime sets the uint32 value in the PimIpv6Interface object
func (obj *pimIpv6Interface) SetJoinPruneHoldTime(value uint32) PimIpv6Interface {

	obj.obj.JoinPruneHoldTime = &value
	return obj
}

func (obj *pimIpv6Interface) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Name is required
	if obj.obj.Name == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Name is required field on interface PimIpv6Interface")
	}

	// Ipv6Name is required
	if obj.obj.Ipv6Name == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Ipv6Name is required field on interface PimIpv6Interface")
	}

	if obj.obj.Hello != nil {

		obj.Hello().validateObj(vObj, set_default)
	}

	if obj.obj.UpstreamNeighbor != nil {

		err := obj.validateIpv6(obj.UpstreamNeighbor())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv6Interface.UpstreamNeighbor"))
		}

	}

	if obj.obj.Bidir != nil {

		obj.Bidir().validateObj(vObj, set_default)
	}

	if obj.obj.Bootstrap != nil {

		obj.Bootstrap().validateObj(vObj, set_default)
	}

	if len(obj.obj.SourceRanges) != 0 {

		if set_default {
			obj.SourceRanges().clearHolderSlice()
			for _, item := range obj.obj.SourceRanges {
				obj.SourceRanges().appendHolderSlice(&pimIpv6SourceRange{obj: item})
			}
		}
		for _, item := range obj.SourceRanges().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.JoinPruneRanges) != 0 {

		if set_default {
			obj.JoinPruneRanges().clearHolderSlice()
			for _, item := range obj.obj.JoinPruneRanges {
				obj.JoinPruneRanges().appendHolderSlice(&pimIpv6JoinPruneRange{obj: item})
			}
		}
		for _, item := range obj.JoinPruneRanges().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.CandidateRpRanges) != 0 {

		if set_default {
			obj.CandidateRpRanges().clearHolderSlice()
			for _, item := range obj.obj.CandidateRpRanges {
				obj.CandidateRpRanges().appendHolderSlice(&pimIpv6CandidateRpRange{obj: item})
			}
		}
		for _, item := range obj.CandidateRpRanges().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if obj.obj.JoinPruneInterval != nil {

		if *obj.obj.JoinPruneInterval < 1 || *obj.obj.JoinPruneInterval > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6Interface.JoinPruneInterval <= 65535 but Got %d", *obj.obj.JoinPruneInterval))
		}

	}

	if obj.obj.JoinPruneHoldTime != nil {

		if *obj.obj.JoinPruneHoldTime < 1 || *obj.obj.JoinPruneHoldTime > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6Interface.JoinPruneHoldTime <= 65535 but Got %d", *obj.obj.JoinPruneHoldTime))
		}

	}

}

func (obj *pimIpv6Interface) setDefault() {
	if obj.obj.DrPriority == nil {
		obj.SetDrPriority(1)
	}
	if obj.obj.JoinPruneInterval == nil {
		obj.SetJoinPruneInterval(60)
	}
	if obj.obj.JoinPruneHoldTime == nil {
		obj.SetJoinPruneHoldTime(210)
	}

}
