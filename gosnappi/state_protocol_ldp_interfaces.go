package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** StateProtocolLdpInterfaces *****
type stateProtocolLdpInterfaces struct {
	validation
	obj          *otg.StateProtocolLdpInterfaces
	marshaller   marshalStateProtocolLdpInterfaces
	unMarshaller unMarshalStateProtocolLdpInterfaces
}

func NewStateProtocolLdpInterfaces() StateProtocolLdpInterfaces {
	obj := stateProtocolLdpInterfaces{obj: &otg.StateProtocolLdpInterfaces{}}
	obj.setDefault()
	return &obj
}

func (obj *stateProtocolLdpInterfaces) msg() *otg.StateProtocolLdpInterfaces {
	return obj.obj
}

func (obj *stateProtocolLdpInterfaces) setMsg(msg *otg.StateProtocolLdpInterfaces) StateProtocolLdpInterfaces {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalstateProtocolLdpInterfaces struct {
	obj *stateProtocolLdpInterfaces
}

type marshalStateProtocolLdpInterfaces interface {
	// ToProto marshals StateProtocolLdpInterfaces to protobuf object *otg.StateProtocolLdpInterfaces
	ToProto() (*otg.StateProtocolLdpInterfaces, error)
	// ToPbText marshals StateProtocolLdpInterfaces to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals StateProtocolLdpInterfaces to YAML text
	ToYaml() (string, error)
	// ToJson marshals StateProtocolLdpInterfaces to JSON text
	ToJson() (string, error)
}

type unMarshalstateProtocolLdpInterfaces struct {
	obj *stateProtocolLdpInterfaces
}

type unMarshalStateProtocolLdpInterfaces interface {
	// FromProto unmarshals StateProtocolLdpInterfaces from protobuf object *otg.StateProtocolLdpInterfaces
	FromProto(msg *otg.StateProtocolLdpInterfaces) (StateProtocolLdpInterfaces, error)
	// FromPbText unmarshals StateProtocolLdpInterfaces from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals StateProtocolLdpInterfaces from YAML text
	FromYaml(value string) error
	// FromJson unmarshals StateProtocolLdpInterfaces from JSON text
	FromJson(value string) error
}

func (obj *stateProtocolLdpInterfaces) Marshal() marshalStateProtocolLdpInterfaces {
	if obj.marshaller == nil {
		obj.marshaller = &marshalstateProtocolLdpInterfaces{obj: obj}
	}
	return obj.marshaller
}

func (obj *stateProtocolLdpInterfaces) Unmarshal() unMarshalStateProtocolLdpInterfaces {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalstateProtocolLdpInterfaces{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalstateProtocolLdpInterfaces) ToProto() (*otg.StateProtocolLdpInterfaces, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalstateProtocolLdpInterfaces) FromProto(msg *otg.StateProtocolLdpInterfaces) (StateProtocolLdpInterfaces, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalstateProtocolLdpInterfaces) ToPbText() (string, error) {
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

func (m *unMarshalstateProtocolLdpInterfaces) FromPbText(value string) error {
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

func (m *marshalstateProtocolLdpInterfaces) ToYaml() (string, error) {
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

func (m *unMarshalstateProtocolLdpInterfaces) FromYaml(value string) error {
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

func (m *marshalstateProtocolLdpInterfaces) ToJson() (string, error) {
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

func (m *unMarshalstateProtocolLdpInterfaces) FromJson(value string) error {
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

func (obj *stateProtocolLdpInterfaces) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *stateProtocolLdpInterfaces) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *stateProtocolLdpInterfaces) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *stateProtocolLdpInterfaces) Clone() (StateProtocolLdpInterfaces, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewStateProtocolLdpInterfaces()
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

// StateProtocolLdpInterfaces is sets the state of LDP Basic (link) discovery (RFC 5036 Section 2.4.1) on configured LDP interfaces. The state of the router and of its other interfaces and targeted peers is not changed.
type StateProtocolLdpInterfaces interface {
	Validation
	// msg marshals StateProtocolLdpInterfaces to protobuf object *otg.StateProtocolLdpInterfaces
	// and doesn't set defaults
	msg() *otg.StateProtocolLdpInterfaces
	// setMsg unmarshals StateProtocolLdpInterfaces from protobuf object *otg.StateProtocolLdpInterfaces
	// and doesn't set defaults
	setMsg(*otg.StateProtocolLdpInterfaces) StateProtocolLdpInterfaces
	// provides marshal interface
	Marshal() marshalStateProtocolLdpInterfaces
	// provides unmarshal interface
	Unmarshal() unMarshalStateProtocolLdpInterfaces
	// validate validates StateProtocolLdpInterfaces
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (StateProtocolLdpInterfaces, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// InterfaceNames returns []string, set in StateProtocolLdpInterfaces.
	InterfaceNames() []string
	// SetInterfaceNames assigns []string provided by user to StateProtocolLdpInterfaces
	SetInterfaceNames(value []string) StateProtocolLdpInterfaces
	// State returns StateProtocolLdpInterfacesStateEnum, set in StateProtocolLdpInterfaces
	State() StateProtocolLdpInterfacesStateEnum
	// SetState assigns StateProtocolLdpInterfacesStateEnum provided by user to StateProtocolLdpInterfaces
	SetState(value StateProtocolLdpInterfacesStateEnum) StateProtocolLdpInterfaces
}

// The names of LDP interfaces for which the state has to be applied. An empty or null list will control all LDP interfaces.
//
// x-constraint:
// - /components/schemas/Ldp.Ipv4Interface/properties/name
//
// InterfaceNames returns a []string
func (obj *stateProtocolLdpInterfaces) InterfaceNames() []string {
	if obj.obj.InterfaceNames == nil {
		obj.obj.InterfaceNames = make([]string, 0)
	}
	return obj.obj.InterfaceNames
}

// The names of LDP interfaces for which the state has to be applied. An empty or null list will control all LDP interfaces.
//
// x-constraint:
// - /components/schemas/Ldp.Ipv4Interface/properties/name
//
// SetInterfaceNames sets the []string value in the StateProtocolLdpInterfaces object
func (obj *stateProtocolLdpInterfaces) SetInterfaceNames(value []string) StateProtocolLdpInterfaces {

	if obj.obj.InterfaceNames == nil {
		obj.obj.InterfaceNames = make([]string, 0)
	}
	obj.obj.InterfaceNames = value

	return obj
}

type StateProtocolLdpInterfacesStateEnum string

// Enum of State on StateProtocolLdpInterfaces
var StateProtocolLdpInterfacesState = struct {
	UP   StateProtocolLdpInterfacesStateEnum
	DOWN StateProtocolLdpInterfacesStateEnum
}{
	UP:   StateProtocolLdpInterfacesStateEnum("up"),
	DOWN: StateProtocolLdpInterfacesStateEnum("down"),
}

func (obj *stateProtocolLdpInterfaces) State() StateProtocolLdpInterfacesStateEnum {
	return StateProtocolLdpInterfacesStateEnum(obj.obj.State.Enum().String())
}

func (obj *stateProtocolLdpInterfaces) SetState(value StateProtocolLdpInterfacesStateEnum) StateProtocolLdpInterfaces {
	intValue, ok := otg.StateProtocolLdpInterfaces_State_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on StateProtocolLdpInterfacesStateEnum", string(value)))
		return obj
	}
	enumValue := otg.StateProtocolLdpInterfaces_State_Enum(intValue)
	obj.obj.State = &enumValue

	return obj
}

func (obj *stateProtocolLdpInterfaces) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// State is required
	if obj.obj.State == nil {
		vObj.validationErrors = append(vObj.validationErrors, "State is required field on interface StateProtocolLdpInterfaces")
	}
}

func (obj *stateProtocolLdpInterfaces) setDefault() {

}
