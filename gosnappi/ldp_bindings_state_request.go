package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** LdpBindingsStateRequest *****
type ldpBindingsStateRequest struct {
	validation
	obj               *otg.LdpBindingsStateRequest
	marshaller        marshalLdpBindingsStateRequest
	unMarshaller      unMarshalLdpBindingsStateRequest
	ipv4FiltersHolder LdpBindingsStateRequestLdpBindingsIpv4FilterIter
}

func NewLdpBindingsStateRequest() LdpBindingsStateRequest {
	obj := ldpBindingsStateRequest{obj: &otg.LdpBindingsStateRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *ldpBindingsStateRequest) msg() *otg.LdpBindingsStateRequest {
	return obj.obj
}

func (obj *ldpBindingsStateRequest) setMsg(msg *otg.LdpBindingsStateRequest) LdpBindingsStateRequest {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalldpBindingsStateRequest struct {
	obj *ldpBindingsStateRequest
}

type marshalLdpBindingsStateRequest interface {
	// ToProto marshals LdpBindingsStateRequest to protobuf object *otg.LdpBindingsStateRequest
	ToProto() (*otg.LdpBindingsStateRequest, error)
	// ToPbText marshals LdpBindingsStateRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals LdpBindingsStateRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals LdpBindingsStateRequest to JSON text
	ToJson() (string, error)
}

type unMarshalldpBindingsStateRequest struct {
	obj *ldpBindingsStateRequest
}

type unMarshalLdpBindingsStateRequest interface {
	// FromProto unmarshals LdpBindingsStateRequest from protobuf object *otg.LdpBindingsStateRequest
	FromProto(msg *otg.LdpBindingsStateRequest) (LdpBindingsStateRequest, error)
	// FromPbText unmarshals LdpBindingsStateRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals LdpBindingsStateRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals LdpBindingsStateRequest from JSON text
	FromJson(value string) error
}

func (obj *ldpBindingsStateRequest) Marshal() marshalLdpBindingsStateRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalldpBindingsStateRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *ldpBindingsStateRequest) Unmarshal() unMarshalLdpBindingsStateRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalldpBindingsStateRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalldpBindingsStateRequest) ToProto() (*otg.LdpBindingsStateRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalldpBindingsStateRequest) FromProto(msg *otg.LdpBindingsStateRequest) (LdpBindingsStateRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalldpBindingsStateRequest) ToPbText() (string, error) {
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

func (m *unMarshalldpBindingsStateRequest) FromPbText(value string) error {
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

func (m *marshalldpBindingsStateRequest) ToYaml() (string, error) {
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

func (m *unMarshalldpBindingsStateRequest) FromYaml(value string) error {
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

func (m *marshalldpBindingsStateRequest) ToJson() (string, error) {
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

func (m *unMarshalldpBindingsStateRequest) FromJson(value string) error {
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

func (obj *ldpBindingsStateRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ldpBindingsStateRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ldpBindingsStateRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ldpBindingsStateRequest) Clone() (LdpBindingsStateRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewLdpBindingsStateRequest()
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

func (obj *ldpBindingsStateRequest) setNil() {
	obj.ipv4FiltersHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// LdpBindingsStateRequest is the request to retrieve the FEC-label bindings received by LDP routers.
type LdpBindingsStateRequest interface {
	Validation
	// msg marshals LdpBindingsStateRequest to protobuf object *otg.LdpBindingsStateRequest
	// and doesn't set defaults
	msg() *otg.LdpBindingsStateRequest
	// setMsg unmarshals LdpBindingsStateRequest from protobuf object *otg.LdpBindingsStateRequest
	// and doesn't set defaults
	setMsg(*otg.LdpBindingsStateRequest) LdpBindingsStateRequest
	// provides marshal interface
	Marshal() marshalLdpBindingsStateRequest
	// provides unmarshal interface
	Unmarshal() unMarshalLdpBindingsStateRequest
	// validate validates LdpBindingsStateRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (LdpBindingsStateRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// LdpRouterNames returns []string, set in LdpBindingsStateRequest.
	LdpRouterNames() []string
	// SetLdpRouterNames assigns []string provided by user to LdpBindingsStateRequest
	SetLdpRouterNames(value []string) LdpBindingsStateRequest
	// Ipv4Filters returns LdpBindingsStateRequestLdpBindingsIpv4FilterIterIter, set in LdpBindingsStateRequest
	Ipv4Filters() LdpBindingsStateRequestLdpBindingsIpv4FilterIter
	setNil()
}

// The names of LDP routers for which received label bindings are requested. An empty list will return results for all LDP routers.
//
// x-constraint:
// - /components/schemas/Device.LdpRouter/properties/name
//
// LdpRouterNames returns a []string
func (obj *ldpBindingsStateRequest) LdpRouterNames() []string {
	if obj.obj.LdpRouterNames == nil {
		obj.obj.LdpRouterNames = make([]string, 0)
	}
	return obj.obj.LdpRouterNames
}

// The names of LDP routers for which received label bindings are requested. An empty list will return results for all LDP routers.
//
// x-constraint:
// - /components/schemas/Device.LdpRouter/properties/name
//
// SetLdpRouterNames sets the []string value in the LdpBindingsStateRequest object
func (obj *ldpBindingsStateRequest) SetLdpRouterNames(value []string) LdpBindingsStateRequest {

	if obj.obj.LdpRouterNames == nil {
		obj.obj.LdpRouterNames = make([]string, 0)
	}
	obj.obj.LdpRouterNames = value

	return obj
}

// Only bindings whose FEC matches one of these entries are returned. If ipv4_filters is missing or empty, all bindings are returned.
// Ipv4Filters returns a []LdpBindingsIpv4Filter
func (obj *ldpBindingsStateRequest) Ipv4Filters() LdpBindingsStateRequestLdpBindingsIpv4FilterIter {
	if len(obj.obj.Ipv4Filters) == 0 {
		obj.obj.Ipv4Filters = []*otg.LdpBindingsIpv4Filter{}
	}
	if obj.ipv4FiltersHolder == nil {
		obj.ipv4FiltersHolder = newLdpBindingsStateRequestLdpBindingsIpv4FilterIter(&obj.obj.Ipv4Filters).setMsg(obj)
	}
	return obj.ipv4FiltersHolder
}

type ldpBindingsStateRequestLdpBindingsIpv4FilterIter struct {
	obj                        *ldpBindingsStateRequest
	ldpBindingsIpv4FilterSlice []LdpBindingsIpv4Filter
	fieldPtr                   *[]*otg.LdpBindingsIpv4Filter
}

func newLdpBindingsStateRequestLdpBindingsIpv4FilterIter(ptr *[]*otg.LdpBindingsIpv4Filter) LdpBindingsStateRequestLdpBindingsIpv4FilterIter {
	return &ldpBindingsStateRequestLdpBindingsIpv4FilterIter{fieldPtr: ptr}
}

type LdpBindingsStateRequestLdpBindingsIpv4FilterIter interface {
	setMsg(*ldpBindingsStateRequest) LdpBindingsStateRequestLdpBindingsIpv4FilterIter
	Items() []LdpBindingsIpv4Filter
	Add() LdpBindingsIpv4Filter
	Append(items ...LdpBindingsIpv4Filter) LdpBindingsStateRequestLdpBindingsIpv4FilterIter
	Set(index int, newObj LdpBindingsIpv4Filter) LdpBindingsStateRequestLdpBindingsIpv4FilterIter
	Clear() LdpBindingsStateRequestLdpBindingsIpv4FilterIter
	clearHolderSlice() LdpBindingsStateRequestLdpBindingsIpv4FilterIter
	appendHolderSlice(item LdpBindingsIpv4Filter) LdpBindingsStateRequestLdpBindingsIpv4FilterIter
}

func (obj *ldpBindingsStateRequestLdpBindingsIpv4FilterIter) setMsg(msg *ldpBindingsStateRequest) LdpBindingsStateRequestLdpBindingsIpv4FilterIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&ldpBindingsIpv4Filter{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *ldpBindingsStateRequestLdpBindingsIpv4FilterIter) Items() []LdpBindingsIpv4Filter {
	return obj.ldpBindingsIpv4FilterSlice
}

func (obj *ldpBindingsStateRequestLdpBindingsIpv4FilterIter) Add() LdpBindingsIpv4Filter {
	newObj := &otg.LdpBindingsIpv4Filter{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &ldpBindingsIpv4Filter{obj: newObj}
	newLibObj.setDefault()
	obj.ldpBindingsIpv4FilterSlice = append(obj.ldpBindingsIpv4FilterSlice, newLibObj)
	return newLibObj
}

func (obj *ldpBindingsStateRequestLdpBindingsIpv4FilterIter) Append(items ...LdpBindingsIpv4Filter) LdpBindingsStateRequestLdpBindingsIpv4FilterIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.ldpBindingsIpv4FilterSlice = append(obj.ldpBindingsIpv4FilterSlice, item)
	}
	return obj
}

func (obj *ldpBindingsStateRequestLdpBindingsIpv4FilterIter) Set(index int, newObj LdpBindingsIpv4Filter) LdpBindingsStateRequestLdpBindingsIpv4FilterIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.ldpBindingsIpv4FilterSlice[index] = newObj
	return obj
}
func (obj *ldpBindingsStateRequestLdpBindingsIpv4FilterIter) Clear() LdpBindingsStateRequestLdpBindingsIpv4FilterIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.LdpBindingsIpv4Filter{}
		obj.ldpBindingsIpv4FilterSlice = []LdpBindingsIpv4Filter{}
	}
	return obj
}
func (obj *ldpBindingsStateRequestLdpBindingsIpv4FilterIter) clearHolderSlice() LdpBindingsStateRequestLdpBindingsIpv4FilterIter {
	if len(obj.ldpBindingsIpv4FilterSlice) > 0 {
		obj.ldpBindingsIpv4FilterSlice = []LdpBindingsIpv4Filter{}
	}
	return obj
}
func (obj *ldpBindingsStateRequestLdpBindingsIpv4FilterIter) appendHolderSlice(item LdpBindingsIpv4Filter) LdpBindingsStateRequestLdpBindingsIpv4FilterIter {
	obj.ldpBindingsIpv4FilterSlice = append(obj.ldpBindingsIpv4FilterSlice, item)
	return obj
}

func (obj *ldpBindingsStateRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if len(obj.obj.Ipv4Filters) != 0 {

		if set_default {
			obj.Ipv4Filters().clearHolderSlice()
			for _, item := range obj.obj.Ipv4Filters {
				obj.Ipv4Filters().appendHolderSlice(&ldpBindingsIpv4Filter{obj: item})
			}
		}
		for _, item := range obj.Ipv4Filters().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *ldpBindingsStateRequest) setDefault() {

}
