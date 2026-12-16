package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** StateProtocolPimCandidateRpRanges *****
type stateProtocolPimCandidateRpRanges struct {
	validation
	obj          *otg.StateProtocolPimCandidateRpRanges
	marshaller   marshalStateProtocolPimCandidateRpRanges
	unMarshaller unMarshalStateProtocolPimCandidateRpRanges
}

func NewStateProtocolPimCandidateRpRanges() StateProtocolPimCandidateRpRanges {
	obj := stateProtocolPimCandidateRpRanges{obj: &otg.StateProtocolPimCandidateRpRanges{}}
	obj.setDefault()
	return &obj
}

func (obj *stateProtocolPimCandidateRpRanges) msg() *otg.StateProtocolPimCandidateRpRanges {
	return obj.obj
}

func (obj *stateProtocolPimCandidateRpRanges) setMsg(msg *otg.StateProtocolPimCandidateRpRanges) StateProtocolPimCandidateRpRanges {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalstateProtocolPimCandidateRpRanges struct {
	obj *stateProtocolPimCandidateRpRanges
}

type marshalStateProtocolPimCandidateRpRanges interface {
	// ToProto marshals StateProtocolPimCandidateRpRanges to protobuf object *otg.StateProtocolPimCandidateRpRanges
	ToProto() (*otg.StateProtocolPimCandidateRpRanges, error)
	// ToPbText marshals StateProtocolPimCandidateRpRanges to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals StateProtocolPimCandidateRpRanges to YAML text
	ToYaml() (string, error)
	// ToJson marshals StateProtocolPimCandidateRpRanges to JSON text
	ToJson() (string, error)
}

type unMarshalstateProtocolPimCandidateRpRanges struct {
	obj *stateProtocolPimCandidateRpRanges
}

type unMarshalStateProtocolPimCandidateRpRanges interface {
	// FromProto unmarshals StateProtocolPimCandidateRpRanges from protobuf object *otg.StateProtocolPimCandidateRpRanges
	FromProto(msg *otg.StateProtocolPimCandidateRpRanges) (StateProtocolPimCandidateRpRanges, error)
	// FromPbText unmarshals StateProtocolPimCandidateRpRanges from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals StateProtocolPimCandidateRpRanges from YAML text
	FromYaml(value string) error
	// FromJson unmarshals StateProtocolPimCandidateRpRanges from JSON text
	FromJson(value string) error
}

func (obj *stateProtocolPimCandidateRpRanges) Marshal() marshalStateProtocolPimCandidateRpRanges {
	if obj.marshaller == nil {
		obj.marshaller = &marshalstateProtocolPimCandidateRpRanges{obj: obj}
	}
	return obj.marshaller
}

func (obj *stateProtocolPimCandidateRpRanges) Unmarshal() unMarshalStateProtocolPimCandidateRpRanges {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalstateProtocolPimCandidateRpRanges{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalstateProtocolPimCandidateRpRanges) ToProto() (*otg.StateProtocolPimCandidateRpRanges, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalstateProtocolPimCandidateRpRanges) FromProto(msg *otg.StateProtocolPimCandidateRpRanges) (StateProtocolPimCandidateRpRanges, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalstateProtocolPimCandidateRpRanges) ToPbText() (string, error) {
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

func (m *unMarshalstateProtocolPimCandidateRpRanges) FromPbText(value string) error {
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

func (m *marshalstateProtocolPimCandidateRpRanges) ToYaml() (string, error) {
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

func (m *unMarshalstateProtocolPimCandidateRpRanges) FromYaml(value string) error {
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

func (m *marshalstateProtocolPimCandidateRpRanges) ToJson() (string, error) {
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

func (m *unMarshalstateProtocolPimCandidateRpRanges) FromJson(value string) error {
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

func (obj *stateProtocolPimCandidateRpRanges) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *stateProtocolPimCandidateRpRanges) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *stateProtocolPimCandidateRpRanges) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *stateProtocolPimCandidateRpRanges) Clone() (StateProtocolPimCandidateRpRanges, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewStateProtocolPimCandidateRpRanges()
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

// StateProtocolPimCandidateRpRanges is sets state of candidate RP ranges.
type StateProtocolPimCandidateRpRanges interface {
	Validation
	// msg marshals StateProtocolPimCandidateRpRanges to protobuf object *otg.StateProtocolPimCandidateRpRanges
	// and doesn't set defaults
	msg() *otg.StateProtocolPimCandidateRpRanges
	// setMsg unmarshals StateProtocolPimCandidateRpRanges from protobuf object *otg.StateProtocolPimCandidateRpRanges
	// and doesn't set defaults
	setMsg(*otg.StateProtocolPimCandidateRpRanges) StateProtocolPimCandidateRpRanges
	// provides marshal interface
	Marshal() marshalStateProtocolPimCandidateRpRanges
	// provides unmarshal interface
	Unmarshal() unMarshalStateProtocolPimCandidateRpRanges
	// validate validates StateProtocolPimCandidateRpRanges
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (StateProtocolPimCandidateRpRanges, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// RangeNames returns []string, set in StateProtocolPimCandidateRpRanges.
	RangeNames() []string
	// SetRangeNames assigns []string provided by user to StateProtocolPimCandidateRpRanges
	SetRangeNames(value []string) StateProtocolPimCandidateRpRanges
	// State returns StateProtocolPimCandidateRpRangesStateEnum, set in StateProtocolPimCandidateRpRanges
	State() StateProtocolPimCandidateRpRangesStateEnum
	// SetState assigns StateProtocolPimCandidateRpRangesStateEnum provided by user to StateProtocolPimCandidateRpRanges
	SetState(value StateProtocolPimCandidateRpRangesStateEnum) StateProtocolPimCandidateRpRanges
}

// The names of candidate RP ranges for which the state has to be applied. An empty or null list will control all candidate RP ranges.
//
// x-constraint:
// - /components/schemas/Pim.Ipv4CandidateRpRange/properties/name
// - /components/schemas/Pim.Ipv6CandidateRpRange/properties/name
//
// RangeNames returns a []string
func (obj *stateProtocolPimCandidateRpRanges) RangeNames() []string {
	if obj.obj.RangeNames == nil {
		obj.obj.RangeNames = make([]string, 0)
	}
	return obj.obj.RangeNames
}

// The names of candidate RP ranges for which the state has to be applied. An empty or null list will control all candidate RP ranges.
//
// x-constraint:
// - /components/schemas/Pim.Ipv4CandidateRpRange/properties/name
// - /components/schemas/Pim.Ipv6CandidateRpRange/properties/name
//
// SetRangeNames sets the []string value in the StateProtocolPimCandidateRpRanges object
func (obj *stateProtocolPimCandidateRpRanges) SetRangeNames(value []string) StateProtocolPimCandidateRpRanges {

	if obj.obj.RangeNames == nil {
		obj.obj.RangeNames = make([]string, 0)
	}
	obj.obj.RangeNames = value

	return obj
}

type StateProtocolPimCandidateRpRangesStateEnum string

// Enum of State on StateProtocolPimCandidateRpRanges
var StateProtocolPimCandidateRpRangesState = struct {
	ADVERTISED StateProtocolPimCandidateRpRangesStateEnum
	WITHDRAWN  StateProtocolPimCandidateRpRangesStateEnum
}{
	ADVERTISED: StateProtocolPimCandidateRpRangesStateEnum("advertised"),
	WITHDRAWN:  StateProtocolPimCandidateRpRangesStateEnum("withdrawn"),
}

func (obj *stateProtocolPimCandidateRpRanges) State() StateProtocolPimCandidateRpRangesStateEnum {
	return StateProtocolPimCandidateRpRangesStateEnum(obj.obj.State.Enum().String())
}

func (obj *stateProtocolPimCandidateRpRanges) SetState(value StateProtocolPimCandidateRpRangesStateEnum) StateProtocolPimCandidateRpRanges {
	intValue, ok := otg.StateProtocolPimCandidateRpRanges_State_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on StateProtocolPimCandidateRpRangesStateEnum", string(value)))
		return obj
	}
	enumValue := otg.StateProtocolPimCandidateRpRanges_State_Enum(intValue)
	obj.obj.State = &enumValue

	return obj
}

func (obj *stateProtocolPimCandidateRpRanges) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// State is required
	if obj.obj.State == nil {
		vObj.validationErrors = append(vObj.validationErrors, "State is required field on interface StateProtocolPimCandidateRpRanges")
	}
}

func (obj *stateProtocolPimCandidateRpRanges) setDefault() {

}
