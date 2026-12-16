package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimGroupRpsStateRequest *****
type pimGroupRpsStateRequest struct {
	validation
	obj          *otg.PimGroupRpsStateRequest
	marshaller   marshalPimGroupRpsStateRequest
	unMarshaller unMarshalPimGroupRpsStateRequest
}

func NewPimGroupRpsStateRequest() PimGroupRpsStateRequest {
	obj := pimGroupRpsStateRequest{obj: &otg.PimGroupRpsStateRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *pimGroupRpsStateRequest) msg() *otg.PimGroupRpsStateRequest {
	return obj.obj
}

func (obj *pimGroupRpsStateRequest) setMsg(msg *otg.PimGroupRpsStateRequest) PimGroupRpsStateRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimGroupRpsStateRequest struct {
	obj *pimGroupRpsStateRequest
}

type marshalPimGroupRpsStateRequest interface {
	// ToProto marshals PimGroupRpsStateRequest to protobuf object *otg.PimGroupRpsStateRequest
	ToProto() (*otg.PimGroupRpsStateRequest, error)
	// ToPbText marshals PimGroupRpsStateRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimGroupRpsStateRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimGroupRpsStateRequest to JSON text
	ToJson() (string, error)
}

type unMarshalpimGroupRpsStateRequest struct {
	obj *pimGroupRpsStateRequest
}

type unMarshalPimGroupRpsStateRequest interface {
	// FromProto unmarshals PimGroupRpsStateRequest from protobuf object *otg.PimGroupRpsStateRequest
	FromProto(msg *otg.PimGroupRpsStateRequest) (PimGroupRpsStateRequest, error)
	// FromPbText unmarshals PimGroupRpsStateRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimGroupRpsStateRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimGroupRpsStateRequest from JSON text
	FromJson(value string) error
}

func (obj *pimGroupRpsStateRequest) Marshal() marshalPimGroupRpsStateRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimGroupRpsStateRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimGroupRpsStateRequest) Unmarshal() unMarshalPimGroupRpsStateRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimGroupRpsStateRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimGroupRpsStateRequest) ToProto() (*otg.PimGroupRpsStateRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimGroupRpsStateRequest) FromProto(msg *otg.PimGroupRpsStateRequest) (PimGroupRpsStateRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimGroupRpsStateRequest) ToPbText() (string, error) {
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

func (m *unMarshalpimGroupRpsStateRequest) FromPbText(value string) error {
	retObj := proto.Unmarshal([]byte(value), m.obj.msg())
	if retObj != nil {
		return retObj
	}

	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return retObj
}

func (m *marshalpimGroupRpsStateRequest) ToYaml() (string, error) {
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

func (m *unMarshalpimGroupRpsStateRequest) FromYaml(value string) error {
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

	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return nil
}

func (m *marshalpimGroupRpsStateRequest) ToJson() (string, error) {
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

func (m *unMarshalpimGroupRpsStateRequest) FromJson(value string) error {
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

	err := m.obj.validateToAndFrom()
	if err != nil {
		return err
	}
	return nil
}

func (obj *pimGroupRpsStateRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimGroupRpsStateRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimGroupRpsStateRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimGroupRpsStateRequest) Clone() (PimGroupRpsStateRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimGroupRpsStateRequest()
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

// PimGroupRpsStateRequest is the request to retrieve the group to RP mappings learned by PIM interfaces.
type PimGroupRpsStateRequest interface {
	Validation
	// msg marshals PimGroupRpsStateRequest to protobuf object *otg.PimGroupRpsStateRequest
	// and doesn't set defaults
	msg() *otg.PimGroupRpsStateRequest
	// setMsg unmarshals PimGroupRpsStateRequest from protobuf object *otg.PimGroupRpsStateRequest
	// and doesn't set defaults
	setMsg(*otg.PimGroupRpsStateRequest) PimGroupRpsStateRequest
	// provides marshal interface
	Marshal() marshalPimGroupRpsStateRequest
	// provides unmarshal interface
	Unmarshal() unMarshalPimGroupRpsStateRequest
	// validate validates PimGroupRpsStateRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimGroupRpsStateRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// InterfaceNames returns []string, set in PimGroupRpsStateRequest.
	InterfaceNames() []string
	// SetInterfaceNames assigns []string provided by user to PimGroupRpsStateRequest
	SetInterfaceNames(value []string) PimGroupRpsStateRequest
}

// The names of PIM interfaces for which results are requested. An empty list will return results for all PIM IPv4 and IPv6 interfaces.
//
// x-constraint:
// - /components/schemas/Pim.Ipv4Interface/properties/name
// - /components/schemas/Pim.Ipv6Interface/properties/name
//
// InterfaceNames returns a []string
func (obj *pimGroupRpsStateRequest) InterfaceNames() []string {
	if obj.obj.InterfaceNames == nil {
		obj.obj.InterfaceNames = make([]string, 0)
	}
	return obj.obj.InterfaceNames
}

// The names of PIM interfaces for which results are requested. An empty list will return results for all PIM IPv4 and IPv6 interfaces.
//
// x-constraint:
// - /components/schemas/Pim.Ipv4Interface/properties/name
// - /components/schemas/Pim.Ipv6Interface/properties/name
//
// SetInterfaceNames sets the []string value in the PimGroupRpsStateRequest object
func (obj *pimGroupRpsStateRequest) SetInterfaceNames(value []string) PimGroupRpsStateRequest {

	if obj.obj.InterfaceNames == nil {
		obj.obj.InterfaceNames = make([]string, 0)
	}
	obj.obj.InterfaceNames = value

	return obj
}

func (obj *pimGroupRpsStateRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *pimGroupRpsStateRequest) setDefault() {

}
