package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv4Interface *****
type pimIpv4Interface struct {
	validation
	obj                     *otg.PimIpv4Interface
	marshaller              marshalPimIpv4Interface
	unMarshaller            unMarshalPimIpv4Interface
	helloHolder             PimHello
	bidirHolder             PimIpv4Bidir
	bootstrapHolder         PimIpv4Bootstrap
	sourceRangesHolder      PimIpv4InterfacePimIpv4SourceRangeIter
	joinPruneRangesHolder   PimIpv4InterfacePimIpv4JoinPruneRangeIter
	candidateRpRangesHolder PimIpv4InterfacePimIpv4CandidateRpRangeIter
}

func NewPimIpv4Interface() PimIpv4Interface {
	obj := pimIpv4Interface{obj: &otg.PimIpv4Interface{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv4Interface) msg() *otg.PimIpv4Interface {
	return obj.obj
}

func (obj *pimIpv4Interface) setMsg(msg *otg.PimIpv4Interface) PimIpv4Interface {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv4Interface struct {
	obj *pimIpv4Interface
}

type marshalPimIpv4Interface interface {
	// ToProto marshals PimIpv4Interface to protobuf object *otg.PimIpv4Interface
	ToProto() (*otg.PimIpv4Interface, error)
	// ToPbText marshals PimIpv4Interface to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv4Interface to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv4Interface to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv4Interface struct {
	obj *pimIpv4Interface
}

type unMarshalPimIpv4Interface interface {
	// FromProto unmarshals PimIpv4Interface from protobuf object *otg.PimIpv4Interface
	FromProto(msg *otg.PimIpv4Interface) (PimIpv4Interface, error)
	// FromPbText unmarshals PimIpv4Interface from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv4Interface from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv4Interface from JSON text
	FromJson(value string) error
}

func (obj *pimIpv4Interface) Marshal() marshalPimIpv4Interface {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv4Interface{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv4Interface) Unmarshal() unMarshalPimIpv4Interface {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv4Interface{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv4Interface) ToProto() (*otg.PimIpv4Interface, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv4Interface) FromProto(msg *otg.PimIpv4Interface) (PimIpv4Interface, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv4Interface) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv4Interface) FromPbText(value string) error {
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

func (m *marshalpimIpv4Interface) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv4Interface) FromYaml(value string) error {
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

func (m *marshalpimIpv4Interface) ToJson() (string, error) {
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

func (m *unMarshalpimIpv4Interface) FromJson(value string) error {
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

func (obj *pimIpv4Interface) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv4Interface) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv4Interface) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv4Interface) Clone() (PimIpv4Interface, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv4Interface()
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

func (obj *pimIpv4Interface) setNil() {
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

// PimIpv4Interface is pIM on one IPv4 interface. The router sends PIM Hello messages (IP protocol 103, RFC 7761 Section 4.9; destination 224.0.0.13, Section 4.3.1) and forms a neighbor adjacency with each PIM router found on the link.
type PimIpv4Interface interface {
	Validation
	// msg marshals PimIpv4Interface to protobuf object *otg.PimIpv4Interface
	// and doesn't set defaults
	msg() *otg.PimIpv4Interface
	// setMsg unmarshals PimIpv4Interface from protobuf object *otg.PimIpv4Interface
	// and doesn't set defaults
	setMsg(*otg.PimIpv4Interface) PimIpv4Interface
	// provides marshal interface
	Marshal() marshalPimIpv4Interface
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv4Interface
	// validate validates PimIpv4Interface
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv4Interface, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in PimIpv4Interface.
	Name() string
	// SetName assigns string provided by user to PimIpv4Interface
	SetName(value string) PimIpv4Interface
	// Ipv4Name returns string, set in PimIpv4Interface.
	Ipv4Name() string
	// SetIpv4Name assigns string provided by user to PimIpv4Interface
	SetIpv4Name(value string) PimIpv4Interface
	// Hello returns PimHello, set in PimIpv4Interface.
	// PimHello is the parameters of the PIM Hello messages sent on an interface (RFC 7761 Sections 4.3.1 and 4.9.2).
	Hello() PimHello
	// SetHello assigns PimHello provided by user to PimIpv4Interface.
	// PimHello is the parameters of the PIM Hello messages sent on an interface (RFC 7761 Sections 4.3.1 and 4.9.2).
	SetHello(value PimHello) PimIpv4Interface
	// HasHello checks if Hello has been set in PimIpv4Interface
	HasHello() bool
	// UpstreamNeighbor returns string, set in PimIpv4Interface.
	UpstreamNeighbor() string
	// SetUpstreamNeighbor assigns string provided by user to PimIpv4Interface
	SetUpstreamNeighbor(value string) PimIpv4Interface
	// HasUpstreamNeighbor checks if UpstreamNeighbor has been set in PimIpv4Interface
	HasUpstreamNeighbor() bool
	// Bidir returns PimIpv4Bidir, set in PimIpv4Interface.
	// PimIpv4Bidir is bidirectional PIM (RFC 5015) on an IPv4 interface.
	Bidir() PimIpv4Bidir
	// SetBidir assigns PimIpv4Bidir provided by user to PimIpv4Interface.
	// PimIpv4Bidir is bidirectional PIM (RFC 5015) on an IPv4 interface.
	SetBidir(value PimIpv4Bidir) PimIpv4Interface
	// HasBidir checks if Bidir has been set in PimIpv4Interface
	HasBidir() bool
	// Bootstrap returns PimIpv4Bootstrap, set in PimIpv4Interface.
	// PimIpv4Bootstrap is a candidate Bootstrap Router (C-BSR, RFC 5059 Section 3.1) on an IPv4 interface. The BSR is elected by the highest priority and then the highest address, and the BSR sends Bootstrap messages to 224.0.0.13 (RFC 5059 Section 4). The BSR address is the address of the interface.
	Bootstrap() PimIpv4Bootstrap
	// SetBootstrap assigns PimIpv4Bootstrap provided by user to PimIpv4Interface.
	// PimIpv4Bootstrap is a candidate Bootstrap Router (C-BSR, RFC 5059 Section 3.1) on an IPv4 interface. The BSR is elected by the highest priority and then the highest address, and the BSR sends Bootstrap messages to 224.0.0.13 (RFC 5059 Section 4). The BSR address is the address of the interface.
	SetBootstrap(value PimIpv4Bootstrap) PimIpv4Interface
	// HasBootstrap checks if Bootstrap has been set in PimIpv4Interface
	HasBootstrap() bool
	// SourceRanges returns PimIpv4InterfacePimIpv4SourceRangeIterIter, set in PimIpv4Interface
	SourceRanges() PimIpv4InterfacePimIpv4SourceRangeIter
	// JoinPruneRanges returns PimIpv4InterfacePimIpv4JoinPruneRangeIterIter, set in PimIpv4Interface
	JoinPruneRanges() PimIpv4InterfacePimIpv4JoinPruneRangeIter
	// CandidateRpRanges returns PimIpv4InterfacePimIpv4CandidateRpRangeIterIter, set in PimIpv4Interface
	CandidateRpRanges() PimIpv4InterfacePimIpv4CandidateRpRangeIter
	// DrPriority returns uint32, set in PimIpv4Interface.
	DrPriority() uint32
	// SetDrPriority assigns uint32 provided by user to PimIpv4Interface
	SetDrPriority(value uint32) PimIpv4Interface
	// HasDrPriority checks if DrPriority has been set in PimIpv4Interface
	HasDrPriority() bool
	// JoinPruneInterval returns uint32, set in PimIpv4Interface.
	JoinPruneInterval() uint32
	// SetJoinPruneInterval assigns uint32 provided by user to PimIpv4Interface
	SetJoinPruneInterval(value uint32) PimIpv4Interface
	// HasJoinPruneInterval checks if JoinPruneInterval has been set in PimIpv4Interface
	HasJoinPruneInterval() bool
	// JoinPruneHoldTime returns uint32, set in PimIpv4Interface.
	JoinPruneHoldTime() uint32
	// SetJoinPruneHoldTime assigns uint32 provided by user to PimIpv4Interface
	SetJoinPruneHoldTime(value uint32) PimIpv4Interface
	// HasJoinPruneHoldTime checks if JoinPruneHoldTime has been set in PimIpv4Interface
	HasJoinPruneHoldTime() bool
	setNil()
}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// Name returns a string
func (obj *pimIpv4Interface) Name() string {

	return *obj.obj.Name

}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// SetName sets the string value in the PimIpv4Interface object
func (obj *pimIpv4Interface) SetName(value string) PimIpv4Interface {

	obj.obj.Name = &value
	return obj
}

// The globally unique name of the IPv4 interface that runs PIM. It must match the "name" field of an entry in "ipv4_addresses".
//
// x-constraint:
// - /components/schemas/Device.Ipv4/properties/name
//
// Ipv4Name returns a string
func (obj *pimIpv4Interface) Ipv4Name() string {

	return *obj.obj.Ipv4Name

}

// The globally unique name of the IPv4 interface that runs PIM. It must match the "name" field of an entry in "ipv4_addresses".
//
// x-constraint:
// - /components/schemas/Device.Ipv4/properties/name
//
// SetIpv4Name sets the string value in the PimIpv4Interface object
func (obj *pimIpv4Interface) SetIpv4Name(value string) PimIpv4Interface {

	obj.obj.Ipv4Name = &value
	return obj
}

// The Hello message parameters. Omit to use the defaults of every field.
// Hello returns a PimHello
func (obj *pimIpv4Interface) Hello() PimHello {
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
func (obj *pimIpv4Interface) HasHello() bool {
	return obj.obj.Hello != nil
}

// The Hello message parameters. Omit to use the defaults of every field.
// SetHello sets the PimHello value in the PimIpv4Interface object
func (obj *pimIpv4Interface) SetHello(value PimHello) PimIpv4Interface {

	obj.helloHolder = nil
	obj.obj.Hello = value.msg()

	return obj
}

// The Upstream Neighbor Address placed in Join/Prune messages sent on this interface (RFC 7761 Section 4.9.5). Omit to use the address of the first PIM neighbor learned from a Hello on this link.
// UpstreamNeighbor returns a string
func (obj *pimIpv4Interface) UpstreamNeighbor() string {

	return *obj.obj.UpstreamNeighbor

}

// The Upstream Neighbor Address placed in Join/Prune messages sent on this interface (RFC 7761 Section 4.9.5). Omit to use the address of the first PIM neighbor learned from a Hello on this link.
// UpstreamNeighbor returns a string
func (obj *pimIpv4Interface) HasUpstreamNeighbor() bool {
	return obj.obj.UpstreamNeighbor != nil
}

// The Upstream Neighbor Address placed in Join/Prune messages sent on this interface (RFC 7761 Section 4.9.5). Omit to use the address of the first PIM neighbor learned from a Hello on this link.
// SetUpstreamNeighbor sets the string value in the PimIpv4Interface object
func (obj *pimIpv4Interface) SetUpstreamNeighbor(value string) PimIpv4Interface {

	obj.obj.UpstreamNeighbor = &value
	return obj
}

// When present, the interface sets the Bidirectional Capable Hello option (option type 22, RFC 5015 Section 3.7.4) and takes part in the Designated Forwarder election (RFC 5015 Section 3.5). Omit for PIM sparse mode only.
// Bidir returns a PimIpv4Bidir
func (obj *pimIpv4Interface) Bidir() PimIpv4Bidir {
	if obj.obj.Bidir == nil {
		obj.obj.Bidir = NewPimIpv4Bidir().msg()
	}
	if obj.bidirHolder == nil {
		obj.bidirHolder = &pimIpv4Bidir{obj: obj.obj.Bidir}
	}
	return obj.bidirHolder
}

// When present, the interface sets the Bidirectional Capable Hello option (option type 22, RFC 5015 Section 3.7.4) and takes part in the Designated Forwarder election (RFC 5015 Section 3.5). Omit for PIM sparse mode only.
// Bidir returns a PimIpv4Bidir
func (obj *pimIpv4Interface) HasBidir() bool {
	return obj.obj.Bidir != nil
}

// When present, the interface sets the Bidirectional Capable Hello option (option type 22, RFC 5015 Section 3.7.4) and takes part in the Designated Forwarder election (RFC 5015 Section 3.5). Omit for PIM sparse mode only.
// SetBidir sets the PimIpv4Bidir value in the PimIpv4Interface object
func (obj *pimIpv4Interface) SetBidir(value PimIpv4Bidir) PimIpv4Interface {

	obj.bidirHolder = nil
	obj.obj.Bidir = value.msg()

	return obj
}

// When present, the interface takes part in the Bootstrap Router election as a candidate BSR (RFC 5059 Section 3.1). Omit to forward and learn Bootstrap messages only.
// Bootstrap returns a PimIpv4Bootstrap
func (obj *pimIpv4Interface) Bootstrap() PimIpv4Bootstrap {
	if obj.obj.Bootstrap == nil {
		obj.obj.Bootstrap = NewPimIpv4Bootstrap().msg()
	}
	if obj.bootstrapHolder == nil {
		obj.bootstrapHolder = &pimIpv4Bootstrap{obj: obj.obj.Bootstrap}
	}
	return obj.bootstrapHolder
}

// When present, the interface takes part in the Bootstrap Router election as a candidate BSR (RFC 5059 Section 3.1). Omit to forward and learn Bootstrap messages only.
// Bootstrap returns a PimIpv4Bootstrap
func (obj *pimIpv4Interface) HasBootstrap() bool {
	return obj.obj.Bootstrap != nil
}

// When present, the interface takes part in the Bootstrap Router election as a candidate BSR (RFC 5059 Section 3.1). Omit to forward and learn Bootstrap messages only.
// SetBootstrap sets the PimIpv4Bootstrap value in the PimIpv4Interface object
func (obj *pimIpv4Interface) SetBootstrap(value PimIpv4Bootstrap) PimIpv4Interface {

	obj.bootstrapHolder = nil
	obj.obj.Bootstrap = value.msg()

	return obj
}

// Multicast sources behind this router, which it announces to the RP in PIM Register messages (RFC 7761 Section 4.4.1).
// SourceRanges returns a []PimIpv4SourceRange
func (obj *pimIpv4Interface) SourceRanges() PimIpv4InterfacePimIpv4SourceRangeIter {
	if len(obj.obj.SourceRanges) == 0 {
		obj.obj.SourceRanges = []*otg.PimIpv4SourceRange{}
	}
	if obj.sourceRangesHolder == nil {
		obj.sourceRangesHolder = newPimIpv4InterfacePimIpv4SourceRangeIter(&obj.obj.SourceRanges).setMsg(obj)
	}
	return obj.sourceRangesHolder
}

type pimIpv4InterfacePimIpv4SourceRangeIter struct {
	obj                     *pimIpv4Interface
	pimIpv4SourceRangeSlice []PimIpv4SourceRange
	fieldPtr                *[]*otg.PimIpv4SourceRange
}

func newPimIpv4InterfacePimIpv4SourceRangeIter(ptr *[]*otg.PimIpv4SourceRange) PimIpv4InterfacePimIpv4SourceRangeIter {
	return &pimIpv4InterfacePimIpv4SourceRangeIter{fieldPtr: ptr}
}

type PimIpv4InterfacePimIpv4SourceRangeIter interface {
	setMsg(*pimIpv4Interface) PimIpv4InterfacePimIpv4SourceRangeIter
	Items() []PimIpv4SourceRange
	Add() PimIpv4SourceRange
	Append(items ...PimIpv4SourceRange) PimIpv4InterfacePimIpv4SourceRangeIter
	Set(index int, newObj PimIpv4SourceRange) PimIpv4InterfacePimIpv4SourceRangeIter
	Clear() PimIpv4InterfacePimIpv4SourceRangeIter
	clearHolderSlice() PimIpv4InterfacePimIpv4SourceRangeIter
	appendHolderSlice(item PimIpv4SourceRange) PimIpv4InterfacePimIpv4SourceRangeIter
}

func (obj *pimIpv4InterfacePimIpv4SourceRangeIter) setMsg(msg *pimIpv4Interface) PimIpv4InterfacePimIpv4SourceRangeIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&pimIpv4SourceRange{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *pimIpv4InterfacePimIpv4SourceRangeIter) Items() []PimIpv4SourceRange {
	return obj.pimIpv4SourceRangeSlice
}

func (obj *pimIpv4InterfacePimIpv4SourceRangeIter) Add() PimIpv4SourceRange {
	newObj := &otg.PimIpv4SourceRange{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &pimIpv4SourceRange{obj: newObj}
	newLibObj.setDefault()
	obj.pimIpv4SourceRangeSlice = append(obj.pimIpv4SourceRangeSlice, newLibObj)
	return newLibObj
}

func (obj *pimIpv4InterfacePimIpv4SourceRangeIter) Append(items ...PimIpv4SourceRange) PimIpv4InterfacePimIpv4SourceRangeIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.pimIpv4SourceRangeSlice = append(obj.pimIpv4SourceRangeSlice, item)
	}
	return obj
}

func (obj *pimIpv4InterfacePimIpv4SourceRangeIter) Set(index int, newObj PimIpv4SourceRange) PimIpv4InterfacePimIpv4SourceRangeIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.pimIpv4SourceRangeSlice[index] = newObj
	return obj
}
func (obj *pimIpv4InterfacePimIpv4SourceRangeIter) Clear() PimIpv4InterfacePimIpv4SourceRangeIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.PimIpv4SourceRange{}
		obj.pimIpv4SourceRangeSlice = []PimIpv4SourceRange{}
	}
	return obj
}
func (obj *pimIpv4InterfacePimIpv4SourceRangeIter) clearHolderSlice() PimIpv4InterfacePimIpv4SourceRangeIter {
	if len(obj.pimIpv4SourceRangeSlice) > 0 {
		obj.pimIpv4SourceRangeSlice = []PimIpv4SourceRange{}
	}
	return obj
}
func (obj *pimIpv4InterfacePimIpv4SourceRangeIter) appendHolderSlice(item PimIpv4SourceRange) PimIpv4InterfacePimIpv4SourceRangeIter {
	obj.pimIpv4SourceRangeSlice = append(obj.pimIpv4SourceRangeSlice, item)
	return obj
}

// Multicast group membership that this router signals toward its upstream neighbor in Join/Prune messages (RFC 7761 Section 4.5).
// JoinPruneRanges returns a []PimIpv4JoinPruneRange
func (obj *pimIpv4Interface) JoinPruneRanges() PimIpv4InterfacePimIpv4JoinPruneRangeIter {
	if len(obj.obj.JoinPruneRanges) == 0 {
		obj.obj.JoinPruneRanges = []*otg.PimIpv4JoinPruneRange{}
	}
	if obj.joinPruneRangesHolder == nil {
		obj.joinPruneRangesHolder = newPimIpv4InterfacePimIpv4JoinPruneRangeIter(&obj.obj.JoinPruneRanges).setMsg(obj)
	}
	return obj.joinPruneRangesHolder
}

type pimIpv4InterfacePimIpv4JoinPruneRangeIter struct {
	obj                        *pimIpv4Interface
	pimIpv4JoinPruneRangeSlice []PimIpv4JoinPruneRange
	fieldPtr                   *[]*otg.PimIpv4JoinPruneRange
}

func newPimIpv4InterfacePimIpv4JoinPruneRangeIter(ptr *[]*otg.PimIpv4JoinPruneRange) PimIpv4InterfacePimIpv4JoinPruneRangeIter {
	return &pimIpv4InterfacePimIpv4JoinPruneRangeIter{fieldPtr: ptr}
}

type PimIpv4InterfacePimIpv4JoinPruneRangeIter interface {
	setMsg(*pimIpv4Interface) PimIpv4InterfacePimIpv4JoinPruneRangeIter
	Items() []PimIpv4JoinPruneRange
	Add() PimIpv4JoinPruneRange
	Append(items ...PimIpv4JoinPruneRange) PimIpv4InterfacePimIpv4JoinPruneRangeIter
	Set(index int, newObj PimIpv4JoinPruneRange) PimIpv4InterfacePimIpv4JoinPruneRangeIter
	Clear() PimIpv4InterfacePimIpv4JoinPruneRangeIter
	clearHolderSlice() PimIpv4InterfacePimIpv4JoinPruneRangeIter
	appendHolderSlice(item PimIpv4JoinPruneRange) PimIpv4InterfacePimIpv4JoinPruneRangeIter
}

func (obj *pimIpv4InterfacePimIpv4JoinPruneRangeIter) setMsg(msg *pimIpv4Interface) PimIpv4InterfacePimIpv4JoinPruneRangeIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&pimIpv4JoinPruneRange{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *pimIpv4InterfacePimIpv4JoinPruneRangeIter) Items() []PimIpv4JoinPruneRange {
	return obj.pimIpv4JoinPruneRangeSlice
}

func (obj *pimIpv4InterfacePimIpv4JoinPruneRangeIter) Add() PimIpv4JoinPruneRange {
	newObj := &otg.PimIpv4JoinPruneRange{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &pimIpv4JoinPruneRange{obj: newObj}
	newLibObj.setDefault()
	obj.pimIpv4JoinPruneRangeSlice = append(obj.pimIpv4JoinPruneRangeSlice, newLibObj)
	return newLibObj
}

func (obj *pimIpv4InterfacePimIpv4JoinPruneRangeIter) Append(items ...PimIpv4JoinPruneRange) PimIpv4InterfacePimIpv4JoinPruneRangeIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.pimIpv4JoinPruneRangeSlice = append(obj.pimIpv4JoinPruneRangeSlice, item)
	}
	return obj
}

func (obj *pimIpv4InterfacePimIpv4JoinPruneRangeIter) Set(index int, newObj PimIpv4JoinPruneRange) PimIpv4InterfacePimIpv4JoinPruneRangeIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.pimIpv4JoinPruneRangeSlice[index] = newObj
	return obj
}
func (obj *pimIpv4InterfacePimIpv4JoinPruneRangeIter) Clear() PimIpv4InterfacePimIpv4JoinPruneRangeIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.PimIpv4JoinPruneRange{}
		obj.pimIpv4JoinPruneRangeSlice = []PimIpv4JoinPruneRange{}
	}
	return obj
}
func (obj *pimIpv4InterfacePimIpv4JoinPruneRangeIter) clearHolderSlice() PimIpv4InterfacePimIpv4JoinPruneRangeIter {
	if len(obj.pimIpv4JoinPruneRangeSlice) > 0 {
		obj.pimIpv4JoinPruneRangeSlice = []PimIpv4JoinPruneRange{}
	}
	return obj
}
func (obj *pimIpv4InterfacePimIpv4JoinPruneRangeIter) appendHolderSlice(item PimIpv4JoinPruneRange) PimIpv4InterfacePimIpv4JoinPruneRangeIter {
	obj.pimIpv4JoinPruneRangeSlice = append(obj.pimIpv4JoinPruneRangeSlice, item)
	return obj
}

// Groups for which this router advertises itself as a candidate RP to the elected BSR in Candidate-RP-Advertisement messages (RFC 5059 Section 3.2).
// CandidateRpRanges returns a []PimIpv4CandidateRpRange
func (obj *pimIpv4Interface) CandidateRpRanges() PimIpv4InterfacePimIpv4CandidateRpRangeIter {
	if len(obj.obj.CandidateRpRanges) == 0 {
		obj.obj.CandidateRpRanges = []*otg.PimIpv4CandidateRpRange{}
	}
	if obj.candidateRpRangesHolder == nil {
		obj.candidateRpRangesHolder = newPimIpv4InterfacePimIpv4CandidateRpRangeIter(&obj.obj.CandidateRpRanges).setMsg(obj)
	}
	return obj.candidateRpRangesHolder
}

type pimIpv4InterfacePimIpv4CandidateRpRangeIter struct {
	obj                          *pimIpv4Interface
	pimIpv4CandidateRpRangeSlice []PimIpv4CandidateRpRange
	fieldPtr                     *[]*otg.PimIpv4CandidateRpRange
}

func newPimIpv4InterfacePimIpv4CandidateRpRangeIter(ptr *[]*otg.PimIpv4CandidateRpRange) PimIpv4InterfacePimIpv4CandidateRpRangeIter {
	return &pimIpv4InterfacePimIpv4CandidateRpRangeIter{fieldPtr: ptr}
}

type PimIpv4InterfacePimIpv4CandidateRpRangeIter interface {
	setMsg(*pimIpv4Interface) PimIpv4InterfacePimIpv4CandidateRpRangeIter
	Items() []PimIpv4CandidateRpRange
	Add() PimIpv4CandidateRpRange
	Append(items ...PimIpv4CandidateRpRange) PimIpv4InterfacePimIpv4CandidateRpRangeIter
	Set(index int, newObj PimIpv4CandidateRpRange) PimIpv4InterfacePimIpv4CandidateRpRangeIter
	Clear() PimIpv4InterfacePimIpv4CandidateRpRangeIter
	clearHolderSlice() PimIpv4InterfacePimIpv4CandidateRpRangeIter
	appendHolderSlice(item PimIpv4CandidateRpRange) PimIpv4InterfacePimIpv4CandidateRpRangeIter
}

func (obj *pimIpv4InterfacePimIpv4CandidateRpRangeIter) setMsg(msg *pimIpv4Interface) PimIpv4InterfacePimIpv4CandidateRpRangeIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&pimIpv4CandidateRpRange{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *pimIpv4InterfacePimIpv4CandidateRpRangeIter) Items() []PimIpv4CandidateRpRange {
	return obj.pimIpv4CandidateRpRangeSlice
}

func (obj *pimIpv4InterfacePimIpv4CandidateRpRangeIter) Add() PimIpv4CandidateRpRange {
	newObj := &otg.PimIpv4CandidateRpRange{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &pimIpv4CandidateRpRange{obj: newObj}
	newLibObj.setDefault()
	obj.pimIpv4CandidateRpRangeSlice = append(obj.pimIpv4CandidateRpRangeSlice, newLibObj)
	return newLibObj
}

func (obj *pimIpv4InterfacePimIpv4CandidateRpRangeIter) Append(items ...PimIpv4CandidateRpRange) PimIpv4InterfacePimIpv4CandidateRpRangeIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.pimIpv4CandidateRpRangeSlice = append(obj.pimIpv4CandidateRpRangeSlice, item)
	}
	return obj
}

func (obj *pimIpv4InterfacePimIpv4CandidateRpRangeIter) Set(index int, newObj PimIpv4CandidateRpRange) PimIpv4InterfacePimIpv4CandidateRpRangeIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.pimIpv4CandidateRpRangeSlice[index] = newObj
	return obj
}
func (obj *pimIpv4InterfacePimIpv4CandidateRpRangeIter) Clear() PimIpv4InterfacePimIpv4CandidateRpRangeIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.PimIpv4CandidateRpRange{}
		obj.pimIpv4CandidateRpRangeSlice = []PimIpv4CandidateRpRange{}
	}
	return obj
}
func (obj *pimIpv4InterfacePimIpv4CandidateRpRangeIter) clearHolderSlice() PimIpv4InterfacePimIpv4CandidateRpRangeIter {
	if len(obj.pimIpv4CandidateRpRangeSlice) > 0 {
		obj.pimIpv4CandidateRpRangeSlice = []PimIpv4CandidateRpRange{}
	}
	return obj
}
func (obj *pimIpv4InterfacePimIpv4CandidateRpRangeIter) appendHolderSlice(item PimIpv4CandidateRpRange) PimIpv4InterfacePimIpv4CandidateRpRangeIter {
	obj.pimIpv4CandidateRpRangeSlice = append(obj.pimIpv4CandidateRpRangeSlice, item)
	return obj
}

// The DR Priority advertised in the DR Priority Hello option (option type 19, RFC 7761 Section 4.9.2) on this interface. A larger value wins the Designated Router election on the link (RFC 7761 Section 4.3.2). RFC 7761 Section 4.3.1 defines the default as 1. An implementation that holds one value per router may require all interfaces of a router to use the same value, as RFC 9128 Section 2.5 allows for IPv4 and IPv6.
// DrPriority returns a uint32
func (obj *pimIpv4Interface) DrPriority() uint32 {

	return *obj.obj.DrPriority

}

// The DR Priority advertised in the DR Priority Hello option (option type 19, RFC 7761 Section 4.9.2) on this interface. A larger value wins the Designated Router election on the link (RFC 7761 Section 4.3.2). RFC 7761 Section 4.3.1 defines the default as 1. An implementation that holds one value per router may require all interfaces of a router to use the same value, as RFC 9128 Section 2.5 allows for IPv4 and IPv6.
// DrPriority returns a uint32
func (obj *pimIpv4Interface) HasDrPriority() bool {
	return obj.obj.DrPriority != nil
}

// The DR Priority advertised in the DR Priority Hello option (option type 19, RFC 7761 Section 4.9.2) on this interface. A larger value wins the Designated Router election on the link (RFC 7761 Section 4.3.2). RFC 7761 Section 4.3.1 defines the default as 1. An implementation that holds one value per router may require all interfaces of a router to use the same value, as RFC 9128 Section 2.5 allows for IPv4 and IPv6.
// SetDrPriority sets the uint32 value in the PimIpv4Interface object
func (obj *pimIpv4Interface) SetDrPriority(value uint32) PimIpv4Interface {

	obj.obj.DrPriority = &value
	return obj
}

// The interval in seconds between periodic Join/Prune messages sent on this interface, t_periodic (RFC 7761 Section 4.11), 60 seconds by default. RFC 7761 Section 4.11 uses the timer value of the interface in context. An implementation that holds one value per router may require all interfaces of a router to use the same value.
// JoinPruneInterval returns a uint32
func (obj *pimIpv4Interface) JoinPruneInterval() uint32 {

	return *obj.obj.JoinPruneInterval

}

// The interval in seconds between periodic Join/Prune messages sent on this interface, t_periodic (RFC 7761 Section 4.11), 60 seconds by default. RFC 7761 Section 4.11 uses the timer value of the interface in context. An implementation that holds one value per router may require all interfaces of a router to use the same value.
// JoinPruneInterval returns a uint32
func (obj *pimIpv4Interface) HasJoinPruneInterval() bool {
	return obj.obj.JoinPruneInterval != nil
}

// The interval in seconds between periodic Join/Prune messages sent on this interface, t_periodic (RFC 7761 Section 4.11), 60 seconds by default. RFC 7761 Section 4.11 uses the timer value of the interface in context. An implementation that holds one value per router may require all interfaces of a router to use the same value.
// SetJoinPruneInterval sets the uint32 value in the PimIpv4Interface object
func (obj *pimIpv4Interface) SetJoinPruneInterval(value uint32) PimIpv4Interface {

	obj.obj.JoinPruneInterval = &value
	return obj
}

// The Holdtime in seconds sent in Join/Prune messages on this interface (RFC 7761 Section 4.9.5), that is how long the receiver keeps the Join state. RFC 7761 Section 4.11 sets it to 3.5 times join_prune_interval, 210 seconds by default. With 65535 (0xffff) the receiver should hold the state until a canceling Join/Prune arrives or local policy times it out. RFC 7761 Section 4.9.5 requires the Holdtime to be larger than the J/P_Override_Interval of the receiving interface. An implementation that holds one value per router may require all interfaces of a router to use the same value.
// JoinPruneHoldTime returns a uint32
func (obj *pimIpv4Interface) JoinPruneHoldTime() uint32 {

	return *obj.obj.JoinPruneHoldTime

}

// The Holdtime in seconds sent in Join/Prune messages on this interface (RFC 7761 Section 4.9.5), that is how long the receiver keeps the Join state. RFC 7761 Section 4.11 sets it to 3.5 times join_prune_interval, 210 seconds by default. With 65535 (0xffff) the receiver should hold the state until a canceling Join/Prune arrives or local policy times it out. RFC 7761 Section 4.9.5 requires the Holdtime to be larger than the J/P_Override_Interval of the receiving interface. An implementation that holds one value per router may require all interfaces of a router to use the same value.
// JoinPruneHoldTime returns a uint32
func (obj *pimIpv4Interface) HasJoinPruneHoldTime() bool {
	return obj.obj.JoinPruneHoldTime != nil
}

// The Holdtime in seconds sent in Join/Prune messages on this interface (RFC 7761 Section 4.9.5), that is how long the receiver keeps the Join state. RFC 7761 Section 4.11 sets it to 3.5 times join_prune_interval, 210 seconds by default. With 65535 (0xffff) the receiver should hold the state until a canceling Join/Prune arrives or local policy times it out. RFC 7761 Section 4.9.5 requires the Holdtime to be larger than the J/P_Override_Interval of the receiving interface. An implementation that holds one value per router may require all interfaces of a router to use the same value.
// SetJoinPruneHoldTime sets the uint32 value in the PimIpv4Interface object
func (obj *pimIpv4Interface) SetJoinPruneHoldTime(value uint32) PimIpv4Interface {

	obj.obj.JoinPruneHoldTime = &value
	return obj
}

func (obj *pimIpv4Interface) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Name is required
	if obj.obj.Name == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Name is required field on interface PimIpv4Interface")
	}

	// Ipv4Name is required
	if obj.obj.Ipv4Name == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Ipv4Name is required field on interface PimIpv4Interface")
	}

	if obj.obj.Hello != nil {

		obj.Hello().validateObj(vObj, set_default)
	}

	if obj.obj.UpstreamNeighbor != nil {

		err := obj.validateIpv4(obj.UpstreamNeighbor())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv4Interface.UpstreamNeighbor"))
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
				obj.SourceRanges().appendHolderSlice(&pimIpv4SourceRange{obj: item})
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
				obj.JoinPruneRanges().appendHolderSlice(&pimIpv4JoinPruneRange{obj: item})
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
				obj.CandidateRpRanges().appendHolderSlice(&pimIpv4CandidateRpRange{obj: item})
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
				fmt.Sprintf("1 <= PimIpv4Interface.JoinPruneInterval <= 65535 but Got %d", *obj.obj.JoinPruneInterval))
		}

	}

	if obj.obj.JoinPruneHoldTime != nil {

		if *obj.obj.JoinPruneHoldTime < 1 || *obj.obj.JoinPruneHoldTime > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4Interface.JoinPruneHoldTime <= 65535 but Got %d", *obj.obj.JoinPruneHoldTime))
		}

	}

}

func (obj *pimIpv4Interface) setDefault() {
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
