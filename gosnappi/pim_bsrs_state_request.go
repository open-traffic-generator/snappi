package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimBsrsStateRequest *****
type pimBsrsStateRequest struct {
	validation
	obj          *otg.PimBsrsStateRequest
	marshaller   marshalPimBsrsStateRequest
	unMarshaller unMarshalPimBsrsStateRequest
}

func NewPimBsrsStateRequest() PimBsrsStateRequest {
	obj := pimBsrsStateRequest{obj: &otg.PimBsrsStateRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *pimBsrsStateRequest) msg() *otg.PimBsrsStateRequest {
	return obj.obj
}

func (obj *pimBsrsStateRequest) setMsg(msg *otg.PimBsrsStateRequest) PimBsrsStateRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimBsrsStateRequest struct {
	obj *pimBsrsStateRequest
}

type marshalPimBsrsStateRequest interface {
	// ToProto marshals PimBsrsStateRequest to protobuf object *otg.PimBsrsStateRequest
	ToProto() (*otg.PimBsrsStateRequest, error)
	// ToPbText marshals PimBsrsStateRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimBsrsStateRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimBsrsStateRequest to JSON text
	ToJson() (string, error)
}

type unMarshalpimBsrsStateRequest struct {
	obj *pimBsrsStateRequest
}

type unMarshalPimBsrsStateRequest interface {
	// FromProto unmarshals PimBsrsStateRequest from protobuf object *otg.PimBsrsStateRequest
	FromProto(msg *otg.PimBsrsStateRequest) (PimBsrsStateRequest, error)
	// FromPbText unmarshals PimBsrsStateRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimBsrsStateRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimBsrsStateRequest from JSON text
	FromJson(value string) error
}

func (obj *pimBsrsStateRequest) Marshal() marshalPimBsrsStateRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimBsrsStateRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimBsrsStateRequest) Unmarshal() unMarshalPimBsrsStateRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimBsrsStateRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimBsrsStateRequest) ToProto() (*otg.PimBsrsStateRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimBsrsStateRequest) FromProto(msg *otg.PimBsrsStateRequest) (PimBsrsStateRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimBsrsStateRequest) ToPbText() (string, error) {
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

func (m *unMarshalpimBsrsStateRequest) FromPbText(value string) error {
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

func (m *marshalpimBsrsStateRequest) ToYaml() (string, error) {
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

func (m *unMarshalpimBsrsStateRequest) FromYaml(value string) error {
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

func (m *marshalpimBsrsStateRequest) ToJson() (string, error) {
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

func (m *unMarshalpimBsrsStateRequest) FromJson(value string) error {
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

func (obj *pimBsrsStateRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimBsrsStateRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimBsrsStateRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimBsrsStateRequest) Clone() (PimBsrsStateRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimBsrsStateRequest()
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

// PimBsrsStateRequest is the request to retrieve the bootstrap router state of PIM interfaces.
type PimBsrsStateRequest interface {
	Validation
	// msg marshals PimBsrsStateRequest to protobuf object *otg.PimBsrsStateRequest
	// and doesn't set defaults
	msg() *otg.PimBsrsStateRequest
	// setMsg unmarshals PimBsrsStateRequest from protobuf object *otg.PimBsrsStateRequest
	// and doesn't set defaults
	setMsg(*otg.PimBsrsStateRequest) PimBsrsStateRequest
	// provides marshal interface
	Marshal() marshalPimBsrsStateRequest
	// provides unmarshal interface
	Unmarshal() unMarshalPimBsrsStateRequest
	// validate validates PimBsrsStateRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimBsrsStateRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// InterfaceNames returns []string, set in PimBsrsStateRequest.
	InterfaceNames() []string
	// SetInterfaceNames assigns []string provided by user to PimBsrsStateRequest
	SetInterfaceNames(value []string) PimBsrsStateRequest
}

// The names of PIM interfaces for which results are requested. An empty list will return results for all PIM IPv4 and IPv6 interfaces.
//
// x-constraint:
// - /components/schemas/Pim.Ipv4Interface/properties/name
// - /components/schemas/Pim.Ipv6Interface/properties/name
//
// InterfaceNames returns a []string
func (obj *pimBsrsStateRequest) InterfaceNames() []string {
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
// SetInterfaceNames sets the []string value in the PimBsrsStateRequest object
func (obj *pimBsrsStateRequest) SetInterfaceNames(value []string) PimBsrsStateRequest {

	if obj.obj.InterfaceNames == nil {
		obj.obj.InterfaceNames = make([]string, 0)
	}
	obj.obj.InterfaceNames = value

	return obj
}

func (obj *pimBsrsStateRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *pimBsrsStateRequest) setDefault() {

}
