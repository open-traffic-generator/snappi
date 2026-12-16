package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** StateProtocolPim *****
type stateProtocolPim struct {
	validation
	obj                     *otg.StateProtocolPim
	marshaller              marshalStateProtocolPim
	unMarshaller            unMarshalStateProtocolPim
	routersHolder           StateProtocolPimRouters
	joinPruneRangesHolder   StateProtocolPimJoinPruneRanges
	candidateRpRangesHolder StateProtocolPimCandidateRpRanges
}

func NewStateProtocolPim() StateProtocolPim {
	obj := stateProtocolPim{obj: &otg.StateProtocolPim{}}
	obj.setDefault()
	return &obj
}

func (obj *stateProtocolPim) msg() *otg.StateProtocolPim {
	return obj.obj
}

func (obj *stateProtocolPim) setMsg(msg *otg.StateProtocolPim) StateProtocolPim {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalstateProtocolPim struct {
	obj *stateProtocolPim
}

type marshalStateProtocolPim interface {
	// ToProto marshals StateProtocolPim to protobuf object *otg.StateProtocolPim
	ToProto() (*otg.StateProtocolPim, error)
	// ToPbText marshals StateProtocolPim to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals StateProtocolPim to YAML text
	ToYaml() (string, error)
	// ToJson marshals StateProtocolPim to JSON text
	ToJson() (string, error)
}

type unMarshalstateProtocolPim struct {
	obj *stateProtocolPim
}

type unMarshalStateProtocolPim interface {
	// FromProto unmarshals StateProtocolPim from protobuf object *otg.StateProtocolPim
	FromProto(msg *otg.StateProtocolPim) (StateProtocolPim, error)
	// FromPbText unmarshals StateProtocolPim from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals StateProtocolPim from YAML text
	FromYaml(value string) error
	// FromJson unmarshals StateProtocolPim from JSON text
	FromJson(value string) error
}

func (obj *stateProtocolPim) Marshal() marshalStateProtocolPim {
	if obj.marshaller == nil {
		obj.marshaller = &marshalstateProtocolPim{obj: obj}
	}
	return obj.marshaller
}

func (obj *stateProtocolPim) Unmarshal() unMarshalStateProtocolPim {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalstateProtocolPim{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalstateProtocolPim) ToProto() (*otg.StateProtocolPim, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalstateProtocolPim) FromProto(msg *otg.StateProtocolPim) (StateProtocolPim, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalstateProtocolPim) ToPbText() (string, error) {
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

func (m *unMarshalstateProtocolPim) FromPbText(value string) error {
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

func (m *marshalstateProtocolPim) ToYaml() (string, error) {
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

func (m *unMarshalstateProtocolPim) FromYaml(value string) error {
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

func (m *marshalstateProtocolPim) ToJson() (string, error) {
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

func (m *unMarshalstateProtocolPim) FromJson(value string) error {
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

func (obj *stateProtocolPim) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *stateProtocolPim) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *stateProtocolPim) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *stateProtocolPim) Clone() (StateProtocolPim, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewStateProtocolPim()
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

func (obj *stateProtocolPim) setNil() {
	obj.routersHolder = nil
	obj.joinPruneRangesHolder = nil
	obj.candidateRpRangesHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// StateProtocolPim is sets state of configured PIM routers and of the ranges of their interfaces.
type StateProtocolPim interface {
	Validation
	// msg marshals StateProtocolPim to protobuf object *otg.StateProtocolPim
	// and doesn't set defaults
	msg() *otg.StateProtocolPim
	// setMsg unmarshals StateProtocolPim from protobuf object *otg.StateProtocolPim
	// and doesn't set defaults
	setMsg(*otg.StateProtocolPim) StateProtocolPim
	// provides marshal interface
	Marshal() marshalStateProtocolPim
	// provides unmarshal interface
	Unmarshal() unMarshalStateProtocolPim
	// validate validates StateProtocolPim
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (StateProtocolPim, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns StateProtocolPimChoiceEnum, set in StateProtocolPim
	Choice() StateProtocolPimChoiceEnum
	// setChoice assigns StateProtocolPimChoiceEnum provided by user to StateProtocolPim
	setChoice(value StateProtocolPimChoiceEnum) StateProtocolPim
	// Routers returns StateProtocolPimRouters, set in StateProtocolPim.
	// StateProtocolPimRouters is sets state of configured PIM routers.
	Routers() StateProtocolPimRouters
	// SetRouters assigns StateProtocolPimRouters provided by user to StateProtocolPim.
	// StateProtocolPimRouters is sets state of configured PIM routers.
	SetRouters(value StateProtocolPimRouters) StateProtocolPim
	// HasRouters checks if Routers has been set in StateProtocolPim
	HasRouters() bool
	// JoinPruneRanges returns StateProtocolPimJoinPruneRanges, set in StateProtocolPim.
	// StateProtocolPimJoinPruneRanges is sets state of Join/Prune ranges.
	JoinPruneRanges() StateProtocolPimJoinPruneRanges
	// SetJoinPruneRanges assigns StateProtocolPimJoinPruneRanges provided by user to StateProtocolPim.
	// StateProtocolPimJoinPruneRanges is sets state of Join/Prune ranges.
	SetJoinPruneRanges(value StateProtocolPimJoinPruneRanges) StateProtocolPim
	// HasJoinPruneRanges checks if JoinPruneRanges has been set in StateProtocolPim
	HasJoinPruneRanges() bool
	// CandidateRpRanges returns StateProtocolPimCandidateRpRanges, set in StateProtocolPim.
	// StateProtocolPimCandidateRpRanges is sets state of candidate RP ranges.
	CandidateRpRanges() StateProtocolPimCandidateRpRanges
	// SetCandidateRpRanges assigns StateProtocolPimCandidateRpRanges provided by user to StateProtocolPim.
	// StateProtocolPimCandidateRpRanges is sets state of candidate RP ranges.
	SetCandidateRpRanges(value StateProtocolPimCandidateRpRanges) StateProtocolPim
	// HasCandidateRpRanges checks if CandidateRpRanges has been set in StateProtocolPim
	HasCandidateRpRanges() bool
	setNil()
}

type StateProtocolPimChoiceEnum string

// Enum of Choice on StateProtocolPim
var StateProtocolPimChoice = struct {
	ROUTERS             StateProtocolPimChoiceEnum
	JOIN_PRUNE_RANGES   StateProtocolPimChoiceEnum
	CANDIDATE_RP_RANGES StateProtocolPimChoiceEnum
}{
	ROUTERS:             StateProtocolPimChoiceEnum("routers"),
	JOIN_PRUNE_RANGES:   StateProtocolPimChoiceEnum("join_prune_ranges"),
	CANDIDATE_RP_RANGES: StateProtocolPimChoiceEnum("candidate_rp_ranges"),
}

func (obj *stateProtocolPim) Choice() StateProtocolPimChoiceEnum {
	return StateProtocolPimChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *stateProtocolPim) setChoice(value StateProtocolPimChoiceEnum) StateProtocolPim {
	intValue, ok := otg.StateProtocolPim_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on StateProtocolPimChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.StateProtocolPim_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.CandidateRpRanges = nil
	obj.candidateRpRangesHolder = nil
	obj.obj.JoinPruneRanges = nil
	obj.joinPruneRangesHolder = nil
	obj.obj.Routers = nil
	obj.routersHolder = nil

	if value == StateProtocolPimChoice.ROUTERS {
		obj.obj.Routers = NewStateProtocolPimRouters().msg()
	}

	if value == StateProtocolPimChoice.JOIN_PRUNE_RANGES {
		obj.obj.JoinPruneRanges = NewStateProtocolPimJoinPruneRanges().msg()
	}

	if value == StateProtocolPimChoice.CANDIDATE_RP_RANGES {
		obj.obj.CandidateRpRanges = NewStateProtocolPimCandidateRpRanges().msg()
	}

	return obj
}

// Sets the state of PIM routers.
// Routers returns a StateProtocolPimRouters
func (obj *stateProtocolPim) Routers() StateProtocolPimRouters {
	if obj.obj.Routers == nil {
		obj.setChoice(StateProtocolPimChoice.ROUTERS)
	}
	if obj.routersHolder == nil {
		obj.routersHolder = &stateProtocolPimRouters{obj: obj.obj.Routers}
	}
	return obj.routersHolder
}

// Sets the state of PIM routers.
// Routers returns a StateProtocolPimRouters
func (obj *stateProtocolPim) HasRouters() bool {
	return obj.obj.Routers != nil
}

// Sets the state of PIM routers.
// SetRouters sets the StateProtocolPimRouters value in the StateProtocolPim object
func (obj *stateProtocolPim) SetRouters(value StateProtocolPimRouters) StateProtocolPim {
	obj.setChoice(StateProtocolPimChoice.ROUTERS)
	obj.routersHolder = nil
	obj.obj.Routers = value.msg()

	return obj
}

// Joins or leaves Join/Prune ranges.
// JoinPruneRanges returns a StateProtocolPimJoinPruneRanges
func (obj *stateProtocolPim) JoinPruneRanges() StateProtocolPimJoinPruneRanges {
	if obj.obj.JoinPruneRanges == nil {
		obj.setChoice(StateProtocolPimChoice.JOIN_PRUNE_RANGES)
	}
	if obj.joinPruneRangesHolder == nil {
		obj.joinPruneRangesHolder = &stateProtocolPimJoinPruneRanges{obj: obj.obj.JoinPruneRanges}
	}
	return obj.joinPruneRangesHolder
}

// Joins or leaves Join/Prune ranges.
// JoinPruneRanges returns a StateProtocolPimJoinPruneRanges
func (obj *stateProtocolPim) HasJoinPruneRanges() bool {
	return obj.obj.JoinPruneRanges != nil
}

// Joins or leaves Join/Prune ranges.
// SetJoinPruneRanges sets the StateProtocolPimJoinPruneRanges value in the StateProtocolPim object
func (obj *stateProtocolPim) SetJoinPruneRanges(value StateProtocolPimJoinPruneRanges) StateProtocolPim {
	obj.setChoice(StateProtocolPimChoice.JOIN_PRUNE_RANGES)
	obj.joinPruneRangesHolder = nil
	obj.obj.JoinPruneRanges = value.msg()

	return obj
}

// Advertises or withdraws candidate RP ranges.
// CandidateRpRanges returns a StateProtocolPimCandidateRpRanges
func (obj *stateProtocolPim) CandidateRpRanges() StateProtocolPimCandidateRpRanges {
	if obj.obj.CandidateRpRanges == nil {
		obj.setChoice(StateProtocolPimChoice.CANDIDATE_RP_RANGES)
	}
	if obj.candidateRpRangesHolder == nil {
		obj.candidateRpRangesHolder = &stateProtocolPimCandidateRpRanges{obj: obj.obj.CandidateRpRanges}
	}
	return obj.candidateRpRangesHolder
}

// Advertises or withdraws candidate RP ranges.
// CandidateRpRanges returns a StateProtocolPimCandidateRpRanges
func (obj *stateProtocolPim) HasCandidateRpRanges() bool {
	return obj.obj.CandidateRpRanges != nil
}

// Advertises or withdraws candidate RP ranges.
// SetCandidateRpRanges sets the StateProtocolPimCandidateRpRanges value in the StateProtocolPim object
func (obj *stateProtocolPim) SetCandidateRpRanges(value StateProtocolPimCandidateRpRanges) StateProtocolPim {
	obj.setChoice(StateProtocolPimChoice.CANDIDATE_RP_RANGES)
	obj.candidateRpRangesHolder = nil
	obj.obj.CandidateRpRanges = value.msg()

	return obj
}

func (obj *stateProtocolPim) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface StateProtocolPim")
	}

	if obj.obj.Routers != nil {

		obj.Routers().validateObj(vObj, set_default)
	}

	if obj.obj.JoinPruneRanges != nil {

		obj.JoinPruneRanges().validateObj(vObj, set_default)
	}

	if obj.obj.CandidateRpRanges != nil {

		obj.CandidateRpRanges().validateObj(vObj, set_default)
	}

}

func (obj *stateProtocolPim) setDefault() {
	var choices_set int = 0
	var choice StateProtocolPimChoiceEnum

	if obj.obj.Routers != nil {
		choices_set += 1
		choice = StateProtocolPimChoice.ROUTERS
	}

	if obj.obj.JoinPruneRanges != nil {
		choices_set += 1
		choice = StateProtocolPimChoice.JOIN_PRUNE_RANGES
	}

	if obj.obj.CandidateRpRanges != nil {
		choices_set += 1
		choice = StateProtocolPimChoice.CANDIDATE_RP_RANGES
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in StateProtocolPim")
			}
		} else {
			intVal := otg.StateProtocolPim_Choice_Enum_value[string(choice)]
			enumValue := otg.StateProtocolPim_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
