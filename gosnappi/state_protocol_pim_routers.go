package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** StateProtocolPimRouters *****
type stateProtocolPimRouters struct {
	validation
	obj          *otg.StateProtocolPimRouters
	marshaller   marshalStateProtocolPimRouters
	unMarshaller unMarshalStateProtocolPimRouters
}

func NewStateProtocolPimRouters() StateProtocolPimRouters {
	obj := stateProtocolPimRouters{obj: &otg.StateProtocolPimRouters{}}
	obj.setDefault()
	return &obj
}

func (obj *stateProtocolPimRouters) msg() *otg.StateProtocolPimRouters {
	return obj.obj
}

func (obj *stateProtocolPimRouters) setMsg(msg *otg.StateProtocolPimRouters) StateProtocolPimRouters {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalstateProtocolPimRouters struct {
	obj *stateProtocolPimRouters
}

type marshalStateProtocolPimRouters interface {
	// ToProto marshals StateProtocolPimRouters to protobuf object *otg.StateProtocolPimRouters
	ToProto() (*otg.StateProtocolPimRouters, error)
	// ToPbText marshals StateProtocolPimRouters to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals StateProtocolPimRouters to YAML text
	ToYaml() (string, error)
	// ToJson marshals StateProtocolPimRouters to JSON text
	ToJson() (string, error)
}

type unMarshalstateProtocolPimRouters struct {
	obj *stateProtocolPimRouters
}

type unMarshalStateProtocolPimRouters interface {
	// FromProto unmarshals StateProtocolPimRouters from protobuf object *otg.StateProtocolPimRouters
	FromProto(msg *otg.StateProtocolPimRouters) (StateProtocolPimRouters, error)
	// FromPbText unmarshals StateProtocolPimRouters from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals StateProtocolPimRouters from YAML text
	FromYaml(value string) error
	// FromJson unmarshals StateProtocolPimRouters from JSON text
	FromJson(value string) error
}

func (obj *stateProtocolPimRouters) Marshal() marshalStateProtocolPimRouters {
	if obj.marshaller == nil {
		obj.marshaller = &marshalstateProtocolPimRouters{obj: obj}
	}
	return obj.marshaller
}

func (obj *stateProtocolPimRouters) Unmarshal() unMarshalStateProtocolPimRouters {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalstateProtocolPimRouters{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalstateProtocolPimRouters) ToProto() (*otg.StateProtocolPimRouters, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalstateProtocolPimRouters) FromProto(msg *otg.StateProtocolPimRouters) (StateProtocolPimRouters, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalstateProtocolPimRouters) ToPbText() (string, error) {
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

func (m *unMarshalstateProtocolPimRouters) FromPbText(value string) error {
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

func (m *marshalstateProtocolPimRouters) ToYaml() (string, error) {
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

func (m *unMarshalstateProtocolPimRouters) FromYaml(value string) error {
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

func (m *marshalstateProtocolPimRouters) ToJson() (string, error) {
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

func (m *unMarshalstateProtocolPimRouters) FromJson(value string) error {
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

func (obj *stateProtocolPimRouters) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *stateProtocolPimRouters) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *stateProtocolPimRouters) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *stateProtocolPimRouters) Clone() (StateProtocolPimRouters, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewStateProtocolPimRouters()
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

// StateProtocolPimRouters is sets state of configured PIM routers.
type StateProtocolPimRouters interface {
	Validation
	// msg marshals StateProtocolPimRouters to protobuf object *otg.StateProtocolPimRouters
	// and doesn't set defaults
	msg() *otg.StateProtocolPimRouters
	// setMsg unmarshals StateProtocolPimRouters from protobuf object *otg.StateProtocolPimRouters
	// and doesn't set defaults
	setMsg(*otg.StateProtocolPimRouters) StateProtocolPimRouters
	// provides marshal interface
	Marshal() marshalStateProtocolPimRouters
	// provides unmarshal interface
	Unmarshal() unMarshalStateProtocolPimRouters
	// validate validates StateProtocolPimRouters
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (StateProtocolPimRouters, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// RouterNames returns []string, set in StateProtocolPimRouters.
	RouterNames() []string
	// SetRouterNames assigns []string provided by user to StateProtocolPimRouters
	SetRouterNames(value []string) StateProtocolPimRouters
	// State returns StateProtocolPimRoutersStateEnum, set in StateProtocolPimRouters
	State() StateProtocolPimRoutersStateEnum
	// SetState assigns StateProtocolPimRoutersStateEnum provided by user to StateProtocolPimRouters
	SetState(value StateProtocolPimRoutersStateEnum) StateProtocolPimRouters
}

// The names of PIM routers for which the state has to be applied. An empty or null list will control all PIM routers.
//
// x-constraint:
// - /components/schemas/Device.PimRouter/properties/name
//
// RouterNames returns a []string
func (obj *stateProtocolPimRouters) RouterNames() []string {
	if obj.obj.RouterNames == nil {
		obj.obj.RouterNames = make([]string, 0)
	}
	return obj.obj.RouterNames
}

// The names of PIM routers for which the state has to be applied. An empty or null list will control all PIM routers.
//
// x-constraint:
// - /components/schemas/Device.PimRouter/properties/name
//
// SetRouterNames sets the []string value in the StateProtocolPimRouters object
func (obj *stateProtocolPimRouters) SetRouterNames(value []string) StateProtocolPimRouters {

	if obj.obj.RouterNames == nil {
		obj.obj.RouterNames = make([]string, 0)
	}
	obj.obj.RouterNames = value

	return obj
}

type StateProtocolPimRoutersStateEnum string

// Enum of State on StateProtocolPimRouters
var StateProtocolPimRoutersState = struct {
	UP   StateProtocolPimRoutersStateEnum
	DOWN StateProtocolPimRoutersStateEnum
}{
	UP:   StateProtocolPimRoutersStateEnum("up"),
	DOWN: StateProtocolPimRoutersStateEnum("down"),
}

func (obj *stateProtocolPimRouters) State() StateProtocolPimRoutersStateEnum {
	return StateProtocolPimRoutersStateEnum(obj.obj.State.Enum().String())
}

func (obj *stateProtocolPimRouters) SetState(value StateProtocolPimRoutersStateEnum) StateProtocolPimRouters {
	intValue, ok := otg.StateProtocolPimRouters_State_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on StateProtocolPimRoutersStateEnum", string(value)))
		return obj
	}
	enumValue := otg.StateProtocolPimRouters_State_Enum(intValue)
	obj.obj.State = &enumValue

	return obj
}

func (obj *stateProtocolPimRouters) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// State is required
	if obj.obj.State == nil {
		vObj.validationErrors = append(vObj.validationErrors, "State is required field on interface StateProtocolPimRouters")
	}
}

func (obj *stateProtocolPimRouters) setDefault() {

}
