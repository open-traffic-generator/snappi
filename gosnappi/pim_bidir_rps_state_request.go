package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimBidirRpsStateRequest *****
type pimBidirRpsStateRequest struct {
	validation
	obj          *otg.PimBidirRpsStateRequest
	marshaller   marshalPimBidirRpsStateRequest
	unMarshaller unMarshalPimBidirRpsStateRequest
}

func NewPimBidirRpsStateRequest() PimBidirRpsStateRequest {
	obj := pimBidirRpsStateRequest{obj: &otg.PimBidirRpsStateRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *pimBidirRpsStateRequest) msg() *otg.PimBidirRpsStateRequest {
	return obj.obj
}

func (obj *pimBidirRpsStateRequest) setMsg(msg *otg.PimBidirRpsStateRequest) PimBidirRpsStateRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimBidirRpsStateRequest struct {
	obj *pimBidirRpsStateRequest
}

type marshalPimBidirRpsStateRequest interface {
	// ToProto marshals PimBidirRpsStateRequest to protobuf object *otg.PimBidirRpsStateRequest
	ToProto() (*otg.PimBidirRpsStateRequest, error)
	// ToPbText marshals PimBidirRpsStateRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimBidirRpsStateRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimBidirRpsStateRequest to JSON text
	ToJson() (string, error)
}

type unMarshalpimBidirRpsStateRequest struct {
	obj *pimBidirRpsStateRequest
}

type unMarshalPimBidirRpsStateRequest interface {
	// FromProto unmarshals PimBidirRpsStateRequest from protobuf object *otg.PimBidirRpsStateRequest
	FromProto(msg *otg.PimBidirRpsStateRequest) (PimBidirRpsStateRequest, error)
	// FromPbText unmarshals PimBidirRpsStateRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimBidirRpsStateRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimBidirRpsStateRequest from JSON text
	FromJson(value string) error
}

func (obj *pimBidirRpsStateRequest) Marshal() marshalPimBidirRpsStateRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimBidirRpsStateRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimBidirRpsStateRequest) Unmarshal() unMarshalPimBidirRpsStateRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimBidirRpsStateRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimBidirRpsStateRequest) ToProto() (*otg.PimBidirRpsStateRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimBidirRpsStateRequest) FromProto(msg *otg.PimBidirRpsStateRequest) (PimBidirRpsStateRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimBidirRpsStateRequest) ToPbText() (string, error) {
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

func (m *unMarshalpimBidirRpsStateRequest) FromPbText(value string) error {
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

func (m *marshalpimBidirRpsStateRequest) ToYaml() (string, error) {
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

func (m *unMarshalpimBidirRpsStateRequest) FromYaml(value string) error {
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

func (m *marshalpimBidirRpsStateRequest) ToJson() (string, error) {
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

func (m *unMarshalpimBidirRpsStateRequest) FromJson(value string) error {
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

func (obj *pimBidirRpsStateRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimBidirRpsStateRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimBidirRpsStateRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimBidirRpsStateRequest) Clone() (PimBidirRpsStateRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimBidirRpsStateRequest()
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

// PimBidirRpsStateRequest is the request to retrieve the bidirectional PIM Designated Forwarder state of PIM interfaces.
type PimBidirRpsStateRequest interface {
	Validation
	// msg marshals PimBidirRpsStateRequest to protobuf object *otg.PimBidirRpsStateRequest
	// and doesn't set defaults
	msg() *otg.PimBidirRpsStateRequest
	// setMsg unmarshals PimBidirRpsStateRequest from protobuf object *otg.PimBidirRpsStateRequest
	// and doesn't set defaults
	setMsg(*otg.PimBidirRpsStateRequest) PimBidirRpsStateRequest
	// provides marshal interface
	Marshal() marshalPimBidirRpsStateRequest
	// provides unmarshal interface
	Unmarshal() unMarshalPimBidirRpsStateRequest
	// validate validates PimBidirRpsStateRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimBidirRpsStateRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// InterfaceNames returns []string, set in PimBidirRpsStateRequest.
	InterfaceNames() []string
	// SetInterfaceNames assigns []string provided by user to PimBidirRpsStateRequest
	SetInterfaceNames(value []string) PimBidirRpsStateRequest
}

// The names of PIM interfaces for which results are requested. An empty list will return results for all PIM IPv4 and IPv6 interfaces.
//
// x-constraint:
// - /components/schemas/Pim.Ipv4Interface/properties/name
// - /components/schemas/Pim.Ipv6Interface/properties/name
//
// InterfaceNames returns a []string
func (obj *pimBidirRpsStateRequest) InterfaceNames() []string {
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
// SetInterfaceNames sets the []string value in the PimBidirRpsStateRequest object
func (obj *pimBidirRpsStateRequest) SetInterfaceNames(value []string) PimBidirRpsStateRequest {

	if obj.obj.InterfaceNames == nil {
		obj.obj.InterfaceNames = make([]string, 0)
	}
	obj.obj.InterfaceNames = value

	return obj
}

func (obj *pimBidirRpsStateRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *pimBidirRpsStateRequest) setDefault() {

}
