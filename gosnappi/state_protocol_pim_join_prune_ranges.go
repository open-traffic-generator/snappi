package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** StateProtocolPimJoinPruneRanges *****
type stateProtocolPimJoinPruneRanges struct {
	validation
	obj          *otg.StateProtocolPimJoinPruneRanges
	marshaller   marshalStateProtocolPimJoinPruneRanges
	unMarshaller unMarshalStateProtocolPimJoinPruneRanges
}

func NewStateProtocolPimJoinPruneRanges() StateProtocolPimJoinPruneRanges {
	obj := stateProtocolPimJoinPruneRanges{obj: &otg.StateProtocolPimJoinPruneRanges{}}
	obj.setDefault()
	return &obj
}

func (obj *stateProtocolPimJoinPruneRanges) msg() *otg.StateProtocolPimJoinPruneRanges {
	return obj.obj
}

func (obj *stateProtocolPimJoinPruneRanges) setMsg(msg *otg.StateProtocolPimJoinPruneRanges) StateProtocolPimJoinPruneRanges {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalstateProtocolPimJoinPruneRanges struct {
	obj *stateProtocolPimJoinPruneRanges
}

type marshalStateProtocolPimJoinPruneRanges interface {
	// ToProto marshals StateProtocolPimJoinPruneRanges to protobuf object *otg.StateProtocolPimJoinPruneRanges
	ToProto() (*otg.StateProtocolPimJoinPruneRanges, error)
	// ToPbText marshals StateProtocolPimJoinPruneRanges to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals StateProtocolPimJoinPruneRanges to YAML text
	ToYaml() (string, error)
	// ToJson marshals StateProtocolPimJoinPruneRanges to JSON text
	ToJson() (string, error)
}

type unMarshalstateProtocolPimJoinPruneRanges struct {
	obj *stateProtocolPimJoinPruneRanges
}

type unMarshalStateProtocolPimJoinPruneRanges interface {
	// FromProto unmarshals StateProtocolPimJoinPruneRanges from protobuf object *otg.StateProtocolPimJoinPruneRanges
	FromProto(msg *otg.StateProtocolPimJoinPruneRanges) (StateProtocolPimJoinPruneRanges, error)
	// FromPbText unmarshals StateProtocolPimJoinPruneRanges from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals StateProtocolPimJoinPruneRanges from YAML text
	FromYaml(value string) error
	// FromJson unmarshals StateProtocolPimJoinPruneRanges from JSON text
	FromJson(value string) error
}

func (obj *stateProtocolPimJoinPruneRanges) Marshal() marshalStateProtocolPimJoinPruneRanges {
	if obj.marshaller == nil {
		obj.marshaller = &marshalstateProtocolPimJoinPruneRanges{obj: obj}
	}
	return obj.marshaller
}

func (obj *stateProtocolPimJoinPruneRanges) Unmarshal() unMarshalStateProtocolPimJoinPruneRanges {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalstateProtocolPimJoinPruneRanges{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalstateProtocolPimJoinPruneRanges) ToProto() (*otg.StateProtocolPimJoinPruneRanges, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalstateProtocolPimJoinPruneRanges) FromProto(msg *otg.StateProtocolPimJoinPruneRanges) (StateProtocolPimJoinPruneRanges, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalstateProtocolPimJoinPruneRanges) ToPbText() (string, error) {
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

func (m *unMarshalstateProtocolPimJoinPruneRanges) FromPbText(value string) error {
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

func (m *marshalstateProtocolPimJoinPruneRanges) ToYaml() (string, error) {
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

func (m *unMarshalstateProtocolPimJoinPruneRanges) FromYaml(value string) error {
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

func (m *marshalstateProtocolPimJoinPruneRanges) ToJson() (string, error) {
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

func (m *unMarshalstateProtocolPimJoinPruneRanges) FromJson(value string) error {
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

func (obj *stateProtocolPimJoinPruneRanges) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *stateProtocolPimJoinPruneRanges) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *stateProtocolPimJoinPruneRanges) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *stateProtocolPimJoinPruneRanges) Clone() (StateProtocolPimJoinPruneRanges, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewStateProtocolPimJoinPruneRanges()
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

// StateProtocolPimJoinPruneRanges is sets state of Join/Prune ranges.
type StateProtocolPimJoinPruneRanges interface {
	Validation
	// msg marshals StateProtocolPimJoinPruneRanges to protobuf object *otg.StateProtocolPimJoinPruneRanges
	// and doesn't set defaults
	msg() *otg.StateProtocolPimJoinPruneRanges
	// setMsg unmarshals StateProtocolPimJoinPruneRanges from protobuf object *otg.StateProtocolPimJoinPruneRanges
	// and doesn't set defaults
	setMsg(*otg.StateProtocolPimJoinPruneRanges) StateProtocolPimJoinPruneRanges
	// provides marshal interface
	Marshal() marshalStateProtocolPimJoinPruneRanges
	// provides unmarshal interface
	Unmarshal() unMarshalStateProtocolPimJoinPruneRanges
	// validate validates StateProtocolPimJoinPruneRanges
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (StateProtocolPimJoinPruneRanges, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// RangeNames returns []string, set in StateProtocolPimJoinPruneRanges.
	RangeNames() []string
	// SetRangeNames assigns []string provided by user to StateProtocolPimJoinPruneRanges
	SetRangeNames(value []string) StateProtocolPimJoinPruneRanges
	// State returns StateProtocolPimJoinPruneRangesStateEnum, set in StateProtocolPimJoinPruneRanges
	State() StateProtocolPimJoinPruneRangesStateEnum
	// SetState assigns StateProtocolPimJoinPruneRangesStateEnum provided by user to StateProtocolPimJoinPruneRanges
	SetState(value StateProtocolPimJoinPruneRangesStateEnum) StateProtocolPimJoinPruneRanges
}

// The names of Join/Prune ranges for which the state has to be applied. An empty or null list will control all Join/Prune ranges.
//
// x-constraint:
// - /components/schemas/Pim.Ipv4JoinPruneRange/properties/name
// - /components/schemas/Pim.Ipv6JoinPruneRange/properties/name
//
// RangeNames returns a []string
func (obj *stateProtocolPimJoinPruneRanges) RangeNames() []string {
	if obj.obj.RangeNames == nil {
		obj.obj.RangeNames = make([]string, 0)
	}
	return obj.obj.RangeNames
}

// The names of Join/Prune ranges for which the state has to be applied. An empty or null list will control all Join/Prune ranges.
//
// x-constraint:
// - /components/schemas/Pim.Ipv4JoinPruneRange/properties/name
// - /components/schemas/Pim.Ipv6JoinPruneRange/properties/name
//
// SetRangeNames sets the []string value in the StateProtocolPimJoinPruneRanges object
func (obj *stateProtocolPimJoinPruneRanges) SetRangeNames(value []string) StateProtocolPimJoinPruneRanges {

	if obj.obj.RangeNames == nil {
		obj.obj.RangeNames = make([]string, 0)
	}
	obj.obj.RangeNames = value

	return obj
}

type StateProtocolPimJoinPruneRangesStateEnum string

// Enum of State on StateProtocolPimJoinPruneRanges
var StateProtocolPimJoinPruneRangesState = struct {
	JOIN  StateProtocolPimJoinPruneRangesStateEnum
	LEAVE StateProtocolPimJoinPruneRangesStateEnum
}{
	JOIN:  StateProtocolPimJoinPruneRangesStateEnum("join"),
	LEAVE: StateProtocolPimJoinPruneRangesStateEnum("leave"),
}

func (obj *stateProtocolPimJoinPruneRanges) State() StateProtocolPimJoinPruneRangesStateEnum {
	return StateProtocolPimJoinPruneRangesStateEnum(obj.obj.State.Enum().String())
}

func (obj *stateProtocolPimJoinPruneRanges) SetState(value StateProtocolPimJoinPruneRangesStateEnum) StateProtocolPimJoinPruneRanges {
	intValue, ok := otg.StateProtocolPimJoinPruneRanges_State_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on StateProtocolPimJoinPruneRangesStateEnum", string(value)))
		return obj
	}
	enumValue := otg.StateProtocolPimJoinPruneRanges_State_Enum(intValue)
	obj.obj.State = &enumValue

	return obj
}

func (obj *stateProtocolPimJoinPruneRanges) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// State is required
	if obj.obj.State == nil {
		vObj.validationErrors = append(vObj.validationErrors, "State is required field on interface StateProtocolPimJoinPruneRanges")
	}
}

func (obj *stateProtocolPimJoinPruneRanges) setDefault() {

}
