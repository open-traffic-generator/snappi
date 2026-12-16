package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** DevicePimRouter *****
type devicePimRouter struct {
	validation
	obj                  *otg.DevicePimRouter
	marshaller           marshalDevicePimRouter
	unMarshaller         unMarshalDevicePimRouter
	ipv4InterfacesHolder DevicePimRouterPimIpv4InterfaceIter
	ipv6InterfacesHolder DevicePimRouterPimIpv6InterfaceIter
}

func NewDevicePimRouter() DevicePimRouter {
	obj := devicePimRouter{obj: &otg.DevicePimRouter{}}
	obj.setDefault()
	return &obj
}

func (obj *devicePimRouter) msg() *otg.DevicePimRouter {
	return obj.obj
}

func (obj *devicePimRouter) setMsg(msg *otg.DevicePimRouter) DevicePimRouter {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshaldevicePimRouter struct {
	obj *devicePimRouter
}

type marshalDevicePimRouter interface {
	// ToProto marshals DevicePimRouter to protobuf object *otg.DevicePimRouter
	ToProto() (*otg.DevicePimRouter, error)
	// ToPbText marshals DevicePimRouter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals DevicePimRouter to YAML text
	ToYaml() (string, error)
	// ToJson marshals DevicePimRouter to JSON text
	ToJson() (string, error)
}

type unMarshaldevicePimRouter struct {
	obj *devicePimRouter
}

type unMarshalDevicePimRouter interface {
	// FromProto unmarshals DevicePimRouter from protobuf object *otg.DevicePimRouter
	FromProto(msg *otg.DevicePimRouter) (DevicePimRouter, error)
	// FromPbText unmarshals DevicePimRouter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals DevicePimRouter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals DevicePimRouter from JSON text
	FromJson(value string) error
}

func (obj *devicePimRouter) Marshal() marshalDevicePimRouter {
	if obj.marshaller == nil {
		obj.marshaller = &marshaldevicePimRouter{obj: obj}
	}
	return obj.marshaller
}

func (obj *devicePimRouter) Unmarshal() unMarshalDevicePimRouter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshaldevicePimRouter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshaldevicePimRouter) ToProto() (*otg.DevicePimRouter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshaldevicePimRouter) FromProto(msg *otg.DevicePimRouter) (DevicePimRouter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshaldevicePimRouter) ToPbText() (string, error) {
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

func (m *unMarshaldevicePimRouter) FromPbText(value string) error {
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

func (m *marshaldevicePimRouter) ToYaml() (string, error) {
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

func (m *unMarshaldevicePimRouter) FromYaml(value string) error {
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

func (m *marshaldevicePimRouter) ToJson() (string, error) {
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

func (m *unMarshaldevicePimRouter) FromJson(value string) error {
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

func (obj *devicePimRouter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *devicePimRouter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *devicePimRouter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *devicePimRouter) Clone() (DevicePimRouter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewDevicePimRouter()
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

func (obj *devicePimRouter) setNil() {
	obj.ipv4InterfacesHolder = nil
	obj.ipv6InterfacesHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// DevicePimRouter is an emulated PIM sparse mode router (RFC 7761) with optional bidirectional PIM (RFC 5015) and bootstrap router / candidate RP mechanism (RFC 5059). The router needs at least one entry in ipv4_interfaces or ipv6_interfaces. Each entry runs PIM Hello adjacencies on the referenced IP interface, and carries the multicast ranges (sources, joins, candidate RPs) that are signalled on it. PIM dense mode (RFC 3973) and PIM-SSM specific configuration are not modeled. (S,G) joins to a source specific range are sent with a join_prune_range of choice source_group.
type DevicePimRouter interface {
	Validation
	// msg marshals DevicePimRouter to protobuf object *otg.DevicePimRouter
	// and doesn't set defaults
	msg() *otg.DevicePimRouter
	// setMsg unmarshals DevicePimRouter from protobuf object *otg.DevicePimRouter
	// and doesn't set defaults
	setMsg(*otg.DevicePimRouter) DevicePimRouter
	// provides marshal interface
	Marshal() marshalDevicePimRouter
	// provides unmarshal interface
	Unmarshal() unMarshalDevicePimRouter
	// validate validates DevicePimRouter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (DevicePimRouter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in DevicePimRouter.
	Name() string
	// SetName assigns string provided by user to DevicePimRouter
	SetName(value string) DevicePimRouter
	// Ipv4Interfaces returns DevicePimRouterPimIpv4InterfaceIterIter, set in DevicePimRouter
	Ipv4Interfaces() DevicePimRouterPimIpv4InterfaceIter
	// Ipv6Interfaces returns DevicePimRouterPimIpv6InterfaceIterIter, set in DevicePimRouter
	Ipv6Interfaces() DevicePimRouterPimIpv6InterfaceIter
	setNil()
}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// Name returns a string
func (obj *devicePimRouter) Name() string {

	return *obj.obj.Name

}

// Globally unique name of an object. It also serves as the primary key for arrays of objects.
// SetName sets the string value in the DevicePimRouter object
func (obj *devicePimRouter) SetName(value string) DevicePimRouter {

	obj.obj.Name = &value
	return obj
}

// IPv4 interfaces on which PIM runs (PIM over IPv4).
// Ipv4Interfaces returns a []PimIpv4Interface
func (obj *devicePimRouter) Ipv4Interfaces() DevicePimRouterPimIpv4InterfaceIter {
	if len(obj.obj.Ipv4Interfaces) == 0 {
		obj.obj.Ipv4Interfaces = []*otg.PimIpv4Interface{}
	}
	if obj.ipv4InterfacesHolder == nil {
		obj.ipv4InterfacesHolder = newDevicePimRouterPimIpv4InterfaceIter(&obj.obj.Ipv4Interfaces).setMsg(obj)
	}
	return obj.ipv4InterfacesHolder
}

type devicePimRouterPimIpv4InterfaceIter struct {
	obj                   *devicePimRouter
	pimIpv4InterfaceSlice []PimIpv4Interface
	fieldPtr              *[]*otg.PimIpv4Interface
}

func newDevicePimRouterPimIpv4InterfaceIter(ptr *[]*otg.PimIpv4Interface) DevicePimRouterPimIpv4InterfaceIter {
	return &devicePimRouterPimIpv4InterfaceIter{fieldPtr: ptr}
}

type DevicePimRouterPimIpv4InterfaceIter interface {
	setMsg(*devicePimRouter) DevicePimRouterPimIpv4InterfaceIter
	Items() []PimIpv4Interface
	Add() PimIpv4Interface
	Append(items ...PimIpv4Interface) DevicePimRouterPimIpv4InterfaceIter
	Set(index int, newObj PimIpv4Interface) DevicePimRouterPimIpv4InterfaceIter
	Clear() DevicePimRouterPimIpv4InterfaceIter
	clearHolderSlice() DevicePimRouterPimIpv4InterfaceIter
	appendHolderSlice(item PimIpv4Interface) DevicePimRouterPimIpv4InterfaceIter
}

func (obj *devicePimRouterPimIpv4InterfaceIter) setMsg(msg *devicePimRouter) DevicePimRouterPimIpv4InterfaceIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&pimIpv4Interface{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *devicePimRouterPimIpv4InterfaceIter) Items() []PimIpv4Interface {
	return obj.pimIpv4InterfaceSlice
}

func (obj *devicePimRouterPimIpv4InterfaceIter) Add() PimIpv4Interface {
	newObj := &otg.PimIpv4Interface{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &pimIpv4Interface{obj: newObj}
	newLibObj.setDefault()
	obj.pimIpv4InterfaceSlice = append(obj.pimIpv4InterfaceSlice, newLibObj)
	return newLibObj
}

func (obj *devicePimRouterPimIpv4InterfaceIter) Append(items ...PimIpv4Interface) DevicePimRouterPimIpv4InterfaceIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.pimIpv4InterfaceSlice = append(obj.pimIpv4InterfaceSlice, item)
	}
	return obj
}

func (obj *devicePimRouterPimIpv4InterfaceIter) Set(index int, newObj PimIpv4Interface) DevicePimRouterPimIpv4InterfaceIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.pimIpv4InterfaceSlice[index] = newObj
	return obj
}
func (obj *devicePimRouterPimIpv4InterfaceIter) Clear() DevicePimRouterPimIpv4InterfaceIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.PimIpv4Interface{}
		obj.pimIpv4InterfaceSlice = []PimIpv4Interface{}
	}
	return obj
}
func (obj *devicePimRouterPimIpv4InterfaceIter) clearHolderSlice() DevicePimRouterPimIpv4InterfaceIter {
	if len(obj.pimIpv4InterfaceSlice) > 0 {
		obj.pimIpv4InterfaceSlice = []PimIpv4Interface{}
	}
	return obj
}
func (obj *devicePimRouterPimIpv4InterfaceIter) appendHolderSlice(item PimIpv4Interface) DevicePimRouterPimIpv4InterfaceIter {
	obj.pimIpv4InterfaceSlice = append(obj.pimIpv4InterfaceSlice, item)
	return obj
}

// IPv6 interfaces on which PIM runs (PIM over IPv6). PIM messages are sent from the link-local address of the interface (RFC 7761 Section 4.3.1).
// Ipv6Interfaces returns a []PimIpv6Interface
func (obj *devicePimRouter) Ipv6Interfaces() DevicePimRouterPimIpv6InterfaceIter {
	if len(obj.obj.Ipv6Interfaces) == 0 {
		obj.obj.Ipv6Interfaces = []*otg.PimIpv6Interface{}
	}
	if obj.ipv6InterfacesHolder == nil {
		obj.ipv6InterfacesHolder = newDevicePimRouterPimIpv6InterfaceIter(&obj.obj.Ipv6Interfaces).setMsg(obj)
	}
	return obj.ipv6InterfacesHolder
}

type devicePimRouterPimIpv6InterfaceIter struct {
	obj                   *devicePimRouter
	pimIpv6InterfaceSlice []PimIpv6Interface
	fieldPtr              *[]*otg.PimIpv6Interface
}

func newDevicePimRouterPimIpv6InterfaceIter(ptr *[]*otg.PimIpv6Interface) DevicePimRouterPimIpv6InterfaceIter {
	return &devicePimRouterPimIpv6InterfaceIter{fieldPtr: ptr}
}

type DevicePimRouterPimIpv6InterfaceIter interface {
	setMsg(*devicePimRouter) DevicePimRouterPimIpv6InterfaceIter
	Items() []PimIpv6Interface
	Add() PimIpv6Interface
	Append(items ...PimIpv6Interface) DevicePimRouterPimIpv6InterfaceIter
	Set(index int, newObj PimIpv6Interface) DevicePimRouterPimIpv6InterfaceIter
	Clear() DevicePimRouterPimIpv6InterfaceIter
	clearHolderSlice() DevicePimRouterPimIpv6InterfaceIter
	appendHolderSlice(item PimIpv6Interface) DevicePimRouterPimIpv6InterfaceIter
}

func (obj *devicePimRouterPimIpv6InterfaceIter) setMsg(msg *devicePimRouter) DevicePimRouterPimIpv6InterfaceIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&pimIpv6Interface{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *devicePimRouterPimIpv6InterfaceIter) Items() []PimIpv6Interface {
	return obj.pimIpv6InterfaceSlice
}

func (obj *devicePimRouterPimIpv6InterfaceIter) Add() PimIpv6Interface {
	newObj := &otg.PimIpv6Interface{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &pimIpv6Interface{obj: newObj}
	newLibObj.setDefault()
	obj.pimIpv6InterfaceSlice = append(obj.pimIpv6InterfaceSlice, newLibObj)
	return newLibObj
}

func (obj *devicePimRouterPimIpv6InterfaceIter) Append(items ...PimIpv6Interface) DevicePimRouterPimIpv6InterfaceIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.pimIpv6InterfaceSlice = append(obj.pimIpv6InterfaceSlice, item)
	}
	return obj
}

func (obj *devicePimRouterPimIpv6InterfaceIter) Set(index int, newObj PimIpv6Interface) DevicePimRouterPimIpv6InterfaceIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.pimIpv6InterfaceSlice[index] = newObj
	return obj
}
func (obj *devicePimRouterPimIpv6InterfaceIter) Clear() DevicePimRouterPimIpv6InterfaceIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.PimIpv6Interface{}
		obj.pimIpv6InterfaceSlice = []PimIpv6Interface{}
	}
	return obj
}
func (obj *devicePimRouterPimIpv6InterfaceIter) clearHolderSlice() DevicePimRouterPimIpv6InterfaceIter {
	if len(obj.pimIpv6InterfaceSlice) > 0 {
		obj.pimIpv6InterfaceSlice = []PimIpv6Interface{}
	}
	return obj
}
func (obj *devicePimRouterPimIpv6InterfaceIter) appendHolderSlice(item PimIpv6Interface) DevicePimRouterPimIpv6InterfaceIter {
	obj.pimIpv6InterfaceSlice = append(obj.pimIpv6InterfaceSlice, item)
	return obj
}

func (obj *devicePimRouter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Name is required
	if obj.obj.Name == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Name is required field on interface DevicePimRouter")
	}

	if len(obj.obj.Ipv4Interfaces) != 0 {

		if set_default {
			obj.Ipv4Interfaces().clearHolderSlice()
			for _, item := range obj.obj.Ipv4Interfaces {
				obj.Ipv4Interfaces().appendHolderSlice(&pimIpv4Interface{obj: item})
			}
		}
		for _, item := range obj.Ipv4Interfaces().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.Ipv6Interfaces) != 0 {

		if set_default {
			obj.Ipv6Interfaces().clearHolderSlice()
			for _, item := range obj.obj.Ipv6Interfaces {
				obj.Ipv6Interfaces().appendHolderSlice(&pimIpv6Interface{obj: item})
			}
		}
		for _, item := range obj.Ipv6Interfaces().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *devicePimRouter) setDefault() {

}
