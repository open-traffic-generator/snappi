package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** StateProtocolLdpTargetedPeers *****
type stateProtocolLdpTargetedPeers struct {
	validation
	obj          *otg.StateProtocolLdpTargetedPeers
	marshaller   marshalStateProtocolLdpTargetedPeers
	unMarshaller unMarshalStateProtocolLdpTargetedPeers
}

func NewStateProtocolLdpTargetedPeers() StateProtocolLdpTargetedPeers {
	obj := stateProtocolLdpTargetedPeers{obj: &otg.StateProtocolLdpTargetedPeers{}}
	obj.setDefault()
	return &obj
}

func (obj *stateProtocolLdpTargetedPeers) msg() *otg.StateProtocolLdpTargetedPeers {
	return obj.obj
}

func (obj *stateProtocolLdpTargetedPeers) setMsg(msg *otg.StateProtocolLdpTargetedPeers) StateProtocolLdpTargetedPeers {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalstateProtocolLdpTargetedPeers struct {
	obj *stateProtocolLdpTargetedPeers
}

type marshalStateProtocolLdpTargetedPeers interface {
	// ToProto marshals StateProtocolLdpTargetedPeers to protobuf object *otg.StateProtocolLdpTargetedPeers
	ToProto() (*otg.StateProtocolLdpTargetedPeers, error)
	// ToPbText marshals StateProtocolLdpTargetedPeers to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals StateProtocolLdpTargetedPeers to YAML text
	ToYaml() (string, error)
	// ToJson marshals StateProtocolLdpTargetedPeers to JSON text
	ToJson() (string, error)
}

type unMarshalstateProtocolLdpTargetedPeers struct {
	obj *stateProtocolLdpTargetedPeers
}

type unMarshalStateProtocolLdpTargetedPeers interface {
	// FromProto unmarshals StateProtocolLdpTargetedPeers from protobuf object *otg.StateProtocolLdpTargetedPeers
	FromProto(msg *otg.StateProtocolLdpTargetedPeers) (StateProtocolLdpTargetedPeers, error)
	// FromPbText unmarshals StateProtocolLdpTargetedPeers from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals StateProtocolLdpTargetedPeers from YAML text
	FromYaml(value string) error
	// FromJson unmarshals StateProtocolLdpTargetedPeers from JSON text
	FromJson(value string) error
}

func (obj *stateProtocolLdpTargetedPeers) Marshal() marshalStateProtocolLdpTargetedPeers {
	if obj.marshaller == nil {
		obj.marshaller = &marshalstateProtocolLdpTargetedPeers{obj: obj}
	}
	return obj.marshaller
}

func (obj *stateProtocolLdpTargetedPeers) Unmarshal() unMarshalStateProtocolLdpTargetedPeers {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalstateProtocolLdpTargetedPeers{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalstateProtocolLdpTargetedPeers) ToProto() (*otg.StateProtocolLdpTargetedPeers, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalstateProtocolLdpTargetedPeers) FromProto(msg *otg.StateProtocolLdpTargetedPeers) (StateProtocolLdpTargetedPeers, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalstateProtocolLdpTargetedPeers) ToPbText() (string, error) {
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

func (m *unMarshalstateProtocolLdpTargetedPeers) FromPbText(value string) error {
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

func (m *marshalstateProtocolLdpTargetedPeers) ToYaml() (string, error) {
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

func (m *unMarshalstateProtocolLdpTargetedPeers) FromYaml(value string) error {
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

func (m *marshalstateProtocolLdpTargetedPeers) ToJson() (string, error) {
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

func (m *unMarshalstateProtocolLdpTargetedPeers) FromJson(value string) error {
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

func (obj *stateProtocolLdpTargetedPeers) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *stateProtocolLdpTargetedPeers) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *stateProtocolLdpTargetedPeers) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *stateProtocolLdpTargetedPeers) Clone() (StateProtocolLdpTargetedPeers, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewStateProtocolLdpTargetedPeers()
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

// StateProtocolLdpTargetedPeers is sets the state of LDP Extended (targeted) discovery (RFC 5036 Section 2.4.2) towards configured LDP targeted peers. The state of the router and of its other targeted peers and interfaces is not changed. An implementation that can set this state only for all targeted peers of a router together may reject a request that names only some of them.
type StateProtocolLdpTargetedPeers interface {
	Validation
	// msg marshals StateProtocolLdpTargetedPeers to protobuf object *otg.StateProtocolLdpTargetedPeers
	// and doesn't set defaults
	msg() *otg.StateProtocolLdpTargetedPeers
	// setMsg unmarshals StateProtocolLdpTargetedPeers from protobuf object *otg.StateProtocolLdpTargetedPeers
	// and doesn't set defaults
	setMsg(*otg.StateProtocolLdpTargetedPeers) StateProtocolLdpTargetedPeers
	// provides marshal interface
	Marshal() marshalStateProtocolLdpTargetedPeers
	// provides unmarshal interface
	Unmarshal() unMarshalStateProtocolLdpTargetedPeers
	// validate validates StateProtocolLdpTargetedPeers
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (StateProtocolLdpTargetedPeers, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// TargetedPeerNames returns []string, set in StateProtocolLdpTargetedPeers.
	TargetedPeerNames() []string
	// SetTargetedPeerNames assigns []string provided by user to StateProtocolLdpTargetedPeers
	SetTargetedPeerNames(value []string) StateProtocolLdpTargetedPeers
	// State returns StateProtocolLdpTargetedPeersStateEnum, set in StateProtocolLdpTargetedPeers
	State() StateProtocolLdpTargetedPeersStateEnum
	// SetState assigns StateProtocolLdpTargetedPeersStateEnum provided by user to StateProtocolLdpTargetedPeers
	SetState(value StateProtocolLdpTargetedPeersStateEnum) StateProtocolLdpTargetedPeers
}

// The names of LDP targeted peers for which the state has to be applied. An empty or null list will control all LDP targeted peers.
//
// x-constraint:
// - /components/schemas/Ldp.Ipv4TargetedPeer/properties/name
//
// TargetedPeerNames returns a []string
func (obj *stateProtocolLdpTargetedPeers) TargetedPeerNames() []string {
	if obj.obj.TargetedPeerNames == nil {
		obj.obj.TargetedPeerNames = make([]string, 0)
	}
	return obj.obj.TargetedPeerNames
}

// The names of LDP targeted peers for which the state has to be applied. An empty or null list will control all LDP targeted peers.
//
// x-constraint:
// - /components/schemas/Ldp.Ipv4TargetedPeer/properties/name
//
// SetTargetedPeerNames sets the []string value in the StateProtocolLdpTargetedPeers object
func (obj *stateProtocolLdpTargetedPeers) SetTargetedPeerNames(value []string) StateProtocolLdpTargetedPeers {

	if obj.obj.TargetedPeerNames == nil {
		obj.obj.TargetedPeerNames = make([]string, 0)
	}
	obj.obj.TargetedPeerNames = value

	return obj
}

type StateProtocolLdpTargetedPeersStateEnum string

// Enum of State on StateProtocolLdpTargetedPeers
var StateProtocolLdpTargetedPeersState = struct {
	UP   StateProtocolLdpTargetedPeersStateEnum
	DOWN StateProtocolLdpTargetedPeersStateEnum
}{
	UP:   StateProtocolLdpTargetedPeersStateEnum("up"),
	DOWN: StateProtocolLdpTargetedPeersStateEnum("down"),
}

func (obj *stateProtocolLdpTargetedPeers) State() StateProtocolLdpTargetedPeersStateEnum {
	return StateProtocolLdpTargetedPeersStateEnum(obj.obj.State.Enum().String())
}

func (obj *stateProtocolLdpTargetedPeers) SetState(value StateProtocolLdpTargetedPeersStateEnum) StateProtocolLdpTargetedPeers {
	intValue, ok := otg.StateProtocolLdpTargetedPeers_State_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on StateProtocolLdpTargetedPeersStateEnum", string(value)))
		return obj
	}
	enumValue := otg.StateProtocolLdpTargetedPeers_State_Enum(intValue)
	obj.obj.State = &enumValue

	return obj
}

func (obj *stateProtocolLdpTargetedPeers) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// State is required
	if obj.obj.State == nil {
		vObj.validationErrors = append(vObj.validationErrors, "State is required field on interface StateProtocolLdpTargetedPeers")
	}
}

func (obj *stateProtocolLdpTargetedPeers) setDefault() {

}
