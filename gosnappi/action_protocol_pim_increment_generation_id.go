package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** ActionProtocolPimIncrementGenerationId *****
type actionProtocolPimIncrementGenerationId struct {
	validation
	obj          *otg.ActionProtocolPimIncrementGenerationId
	marshaller   marshalActionProtocolPimIncrementGenerationId
	unMarshaller unMarshalActionProtocolPimIncrementGenerationId
}

func NewActionProtocolPimIncrementGenerationId() ActionProtocolPimIncrementGenerationId {
	obj := actionProtocolPimIncrementGenerationId{obj: &otg.ActionProtocolPimIncrementGenerationId{}}
	obj.setDefault()
	return &obj
}

func (obj *actionProtocolPimIncrementGenerationId) msg() *otg.ActionProtocolPimIncrementGenerationId {
	return obj.obj
}

func (obj *actionProtocolPimIncrementGenerationId) setMsg(msg *otg.ActionProtocolPimIncrementGenerationId) ActionProtocolPimIncrementGenerationId {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalactionProtocolPimIncrementGenerationId struct {
	obj *actionProtocolPimIncrementGenerationId
}

type marshalActionProtocolPimIncrementGenerationId interface {
	// ToProto marshals ActionProtocolPimIncrementGenerationId to protobuf object *otg.ActionProtocolPimIncrementGenerationId
	ToProto() (*otg.ActionProtocolPimIncrementGenerationId, error)
	// ToPbText marshals ActionProtocolPimIncrementGenerationId to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals ActionProtocolPimIncrementGenerationId to YAML text
	ToYaml() (string, error)
	// ToJson marshals ActionProtocolPimIncrementGenerationId to JSON text
	ToJson() (string, error)
}

type unMarshalactionProtocolPimIncrementGenerationId struct {
	obj *actionProtocolPimIncrementGenerationId
}

type unMarshalActionProtocolPimIncrementGenerationId interface {
	// FromProto unmarshals ActionProtocolPimIncrementGenerationId from protobuf object *otg.ActionProtocolPimIncrementGenerationId
	FromProto(msg *otg.ActionProtocolPimIncrementGenerationId) (ActionProtocolPimIncrementGenerationId, error)
	// FromPbText unmarshals ActionProtocolPimIncrementGenerationId from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals ActionProtocolPimIncrementGenerationId from YAML text
	FromYaml(value string) error
	// FromJson unmarshals ActionProtocolPimIncrementGenerationId from JSON text
	FromJson(value string) error
}

func (obj *actionProtocolPimIncrementGenerationId) Marshal() marshalActionProtocolPimIncrementGenerationId {
	if obj.marshaller == nil {
		obj.marshaller = &marshalactionProtocolPimIncrementGenerationId{obj: obj}
	}
	return obj.marshaller
}

func (obj *actionProtocolPimIncrementGenerationId) Unmarshal() unMarshalActionProtocolPimIncrementGenerationId {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalactionProtocolPimIncrementGenerationId{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalactionProtocolPimIncrementGenerationId) ToProto() (*otg.ActionProtocolPimIncrementGenerationId, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalactionProtocolPimIncrementGenerationId) FromProto(msg *otg.ActionProtocolPimIncrementGenerationId) (ActionProtocolPimIncrementGenerationId, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalactionProtocolPimIncrementGenerationId) ToPbText() (string, error) {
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

func (m *unMarshalactionProtocolPimIncrementGenerationId) FromPbText(value string) error {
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

func (m *marshalactionProtocolPimIncrementGenerationId) ToYaml() (string, error) {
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

func (m *unMarshalactionProtocolPimIncrementGenerationId) FromYaml(value string) error {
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

func (m *marshalactionProtocolPimIncrementGenerationId) ToJson() (string, error) {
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

func (m *unMarshalactionProtocolPimIncrementGenerationId) FromJson(value string) error {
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

func (obj *actionProtocolPimIncrementGenerationId) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *actionProtocolPimIncrementGenerationId) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *actionProtocolPimIncrementGenerationId) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *actionProtocolPimIncrementGenerationId) Clone() (ActionProtocolPimIncrementGenerationId, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewActionProtocolPimIncrementGenerationId()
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

// ActionProtocolPimIncrementGenerationId is simulates a PIM restart on the selected interfaces. Each interface picks a new value for the Generation ID option of its Hello messages and sends a triggered Hello (RFC 7761 Sections 4.3.1 and 4.9.2). A neighbour that sees the Generation ID change treats this router as having restarted: it should remove the state it held for this router, send a triggered Hello back, and re-send its Join/Prune state so that the restarted router can rebuild it. The interface keeps its adjacency and its configuration; only the Generation ID changes. An interface whose hello.generation_id is disabled sends no Generation ID option, and an interface that is not sending Hellos, for example because its router is stopped, cannot send the new value. The action has no effect on either, and the implementation should report that. The action must not be carried out as a stop and start of the router, which would take the adjacency down.
type ActionProtocolPimIncrementGenerationId interface {
	Validation
	// msg marshals ActionProtocolPimIncrementGenerationId to protobuf object *otg.ActionProtocolPimIncrementGenerationId
	// and doesn't set defaults
	msg() *otg.ActionProtocolPimIncrementGenerationId
	// setMsg unmarshals ActionProtocolPimIncrementGenerationId from protobuf object *otg.ActionProtocolPimIncrementGenerationId
	// and doesn't set defaults
	setMsg(*otg.ActionProtocolPimIncrementGenerationId) ActionProtocolPimIncrementGenerationId
	// provides marshal interface
	Marshal() marshalActionProtocolPimIncrementGenerationId
	// provides unmarshal interface
	Unmarshal() unMarshalActionProtocolPimIncrementGenerationId
	// validate validates ActionProtocolPimIncrementGenerationId
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (ActionProtocolPimIncrementGenerationId, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// InterfaceNames returns []string, set in ActionProtocolPimIncrementGenerationId.
	InterfaceNames() []string
	// SetInterfaceNames assigns []string provided by user to ActionProtocolPimIncrementGenerationId
	SetInterfaceNames(value []string) ActionProtocolPimIncrementGenerationId
}

// The names of PIM interfaces whose Generation ID is incremented. An empty or null list will act on all PIM IPv4 and IPv6 interfaces.
//
// x-constraint:
// - /components/schemas/Pim.Ipv4Interface/properties/name
// - /components/schemas/Pim.Ipv6Interface/properties/name
//
// InterfaceNames returns a []string
func (obj *actionProtocolPimIncrementGenerationId) InterfaceNames() []string {
	if obj.obj.InterfaceNames == nil {
		obj.obj.InterfaceNames = make([]string, 0)
	}
	return obj.obj.InterfaceNames
}

// The names of PIM interfaces whose Generation ID is incremented. An empty or null list will act on all PIM IPv4 and IPv6 interfaces.
//
// x-constraint:
// - /components/schemas/Pim.Ipv4Interface/properties/name
// - /components/schemas/Pim.Ipv6Interface/properties/name
//
// SetInterfaceNames sets the []string value in the ActionProtocolPimIncrementGenerationId object
func (obj *actionProtocolPimIncrementGenerationId) SetInterfaceNames(value []string) ActionProtocolPimIncrementGenerationId {

	if obj.obj.InterfaceNames == nil {
		obj.obj.InterfaceNames = make([]string, 0)
	}
	obj.obj.InterfaceNames = value

	return obj
}

func (obj *actionProtocolPimIncrementGenerationId) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *actionProtocolPimIncrementGenerationId) setDefault() {

}
