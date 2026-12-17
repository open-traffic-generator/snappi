package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** StateUltraEthernetImpairment *****
type stateUltraEthernetImpairment struct {
	validation
	obj          *otg.StateUltraEthernetImpairment
	marshaller   marshalStateUltraEthernetImpairment
	unMarshaller unMarshalStateUltraEthernetImpairment
}

func NewStateUltraEthernetImpairment() StateUltraEthernetImpairment {
	obj := stateUltraEthernetImpairment{obj: &otg.StateUltraEthernetImpairment{}}
	obj.setDefault()
	return &obj
}

func (obj *stateUltraEthernetImpairment) msg() *otg.StateUltraEthernetImpairment {
	return obj.obj
}

func (obj *stateUltraEthernetImpairment) setMsg(msg *otg.StateUltraEthernetImpairment) StateUltraEthernetImpairment {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalstateUltraEthernetImpairment struct {
	obj *stateUltraEthernetImpairment
}

type marshalStateUltraEthernetImpairment interface {
	// ToProto marshals StateUltraEthernetImpairment to protobuf object *otg.StateUltraEthernetImpairment
	ToProto() (*otg.StateUltraEthernetImpairment, error)
	// ToPbText marshals StateUltraEthernetImpairment to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals StateUltraEthernetImpairment to YAML text
	ToYaml() (string, error)
	// ToJson marshals StateUltraEthernetImpairment to JSON text
	ToJson() (string, error)
}

type unMarshalstateUltraEthernetImpairment struct {
	obj *stateUltraEthernetImpairment
}

type unMarshalStateUltraEthernetImpairment interface {
	// FromProto unmarshals StateUltraEthernetImpairment from protobuf object *otg.StateUltraEthernetImpairment
	FromProto(msg *otg.StateUltraEthernetImpairment) (StateUltraEthernetImpairment, error)
	// FromPbText unmarshals StateUltraEthernetImpairment from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals StateUltraEthernetImpairment from YAML text
	FromYaml(value string) error
	// FromJson unmarshals StateUltraEthernetImpairment from JSON text
	FromJson(value string) error
}

func (obj *stateUltraEthernetImpairment) Marshal() marshalStateUltraEthernetImpairment {
	if obj.marshaller == nil {
		obj.marshaller = &marshalstateUltraEthernetImpairment{obj: obj}
	}
	return obj.marshaller
}

func (obj *stateUltraEthernetImpairment) Unmarshal() unMarshalStateUltraEthernetImpairment {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalstateUltraEthernetImpairment{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalstateUltraEthernetImpairment) ToProto() (*otg.StateUltraEthernetImpairment, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalstateUltraEthernetImpairment) FromProto(msg *otg.StateUltraEthernetImpairment) (StateUltraEthernetImpairment, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalstateUltraEthernetImpairment) ToPbText() (string, error) {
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

func (m *unMarshalstateUltraEthernetImpairment) FromPbText(value string) error {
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

func (m *marshalstateUltraEthernetImpairment) ToYaml() (string, error) {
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

func (m *unMarshalstateUltraEthernetImpairment) FromYaml(value string) error {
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

func (m *marshalstateUltraEthernetImpairment) ToJson() (string, error) {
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

func (m *unMarshalstateUltraEthernetImpairment) FromJson(value string) error {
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

func (obj *stateUltraEthernetImpairment) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *stateUltraEthernetImpairment) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *stateUltraEthernetImpairment) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *stateUltraEthernetImpairment) Clone() (StateUltraEthernetImpairment, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewStateUltraEthernetImpairment()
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

// StateUltraEthernetImpairment is starts or stops an Ultra Ethernet impairment on the given ports. The impairment parameters are taken from the matching impairment configuration applied via set_config. Starting an impairment that is not configured returns an error.
type StateUltraEthernetImpairment interface {
	Validation
	// msg marshals StateUltraEthernetImpairment to protobuf object *otg.StateUltraEthernetImpairment
	// and doesn't set defaults
	msg() *otg.StateUltraEthernetImpairment
	// setMsg unmarshals StateUltraEthernetImpairment from protobuf object *otg.StateUltraEthernetImpairment
	// and doesn't set defaults
	setMsg(*otg.StateUltraEthernetImpairment) StateUltraEthernetImpairment
	// provides marshal interface
	Marshal() marshalStateUltraEthernetImpairment
	// provides unmarshal interface
	Unmarshal() unMarshalStateUltraEthernetImpairment
	// validate validates StateUltraEthernetImpairment
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (StateUltraEthernetImpairment, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// PortNames returns []string, set in StateUltraEthernetImpairment.
	PortNames() []string
	// SetPortNames assigns []string provided by user to StateUltraEthernetImpairment
	SetPortNames(value []string) StateUltraEthernetImpairment
	// Impairment returns StateUltraEthernetImpairmentImpairmentEnum, set in StateUltraEthernetImpairment
	Impairment() StateUltraEthernetImpairmentImpairmentEnum
	// SetImpairment assigns StateUltraEthernetImpairmentImpairmentEnum provided by user to StateUltraEthernetImpairment
	SetImpairment(value StateUltraEthernetImpairmentImpairmentEnum) StateUltraEthernetImpairment
	// State returns StateUltraEthernetImpairmentStateEnum, set in StateUltraEthernetImpairment
	State() StateUltraEthernetImpairmentStateEnum
	// SetState assigns StateUltraEthernetImpairmentStateEnum provided by user to StateUltraEthernetImpairment
	SetState(value StateUltraEthernetImpairmentStateEnum) StateUltraEthernetImpairment
}

// The names of the ports on which the impairment is started or stopped. Required for the start and stop states; not used for start_all and stop_all, which apply to all ports that have Ultra Ethernet configured.
//
// x-constraint:
// - /components/schemas/Port/properties/name
//
// PortNames returns a []string
func (obj *stateUltraEthernetImpairment) PortNames() []string {
	if obj.obj.PortNames == nil {
		obj.obj.PortNames = make([]string, 0)
	}
	return obj.obj.PortNames
}

// The names of the ports on which the impairment is started or stopped. Required for the start and stop states; not used for start_all and stop_all, which apply to all ports that have Ultra Ethernet configured.
//
// x-constraint:
// - /components/schemas/Port/properties/name
//
// SetPortNames sets the []string value in the StateUltraEthernetImpairment object
func (obj *stateUltraEthernetImpairment) SetPortNames(value []string) StateUltraEthernetImpairment {

	if obj.obj.PortNames == nil {
		obj.obj.PortNames = make([]string, 0)
	}
	obj.obj.PortNames = value

	return obj
}

type StateUltraEthernetImpairmentImpairmentEnum string

// Enum of Impairment on StateUltraEthernetImpairment
var StateUltraEthernetImpairmentImpairment = struct {
	LLR_FRAME_SEQUENCE_JUMP                StateUltraEthernetImpairmentImpairmentEnum
	LLR_FRAME_CRC_ERROR                    StateUltraEthernetImpairmentImpairmentEnum
	LLR_POISONED_CRC_ERROR                 StateUltraEthernetImpairmentImpairmentEnum
	LLR_INIT_ECHO_INCORRECT_CONTENT        StateUltraEthernetImpairmentImpairmentEnum
	LLR_GENERATE_NACK                      StateUltraEthernetImpairmentImpairmentEnum
	LLR_ACK_NACK_INCORRECT_SEQUENCE_NUMBER StateUltraEthernetImpairmentImpairmentEnum
	LLR_ACK_SEQUENCE_FREEZE                StateUltraEthernetImpairmentImpairmentEnum
	LLR_TX_FORCE_REPLAY                    StateUltraEthernetImpairmentImpairmentEnum
	TX_CTL_OS_DROP                         StateUltraEthernetImpairmentImpairmentEnum
	RX_CTL_OS_DROP                         StateUltraEthernetImpairmentImpairmentEnum
	TX_CTL_OS_DELAY                        StateUltraEthernetImpairmentImpairmentEnum
}{
	LLR_FRAME_SEQUENCE_JUMP:                StateUltraEthernetImpairmentImpairmentEnum("llr_frame_sequence_jump"),
	LLR_FRAME_CRC_ERROR:                    StateUltraEthernetImpairmentImpairmentEnum("llr_frame_crc_error"),
	LLR_POISONED_CRC_ERROR:                 StateUltraEthernetImpairmentImpairmentEnum("llr_poisoned_crc_error"),
	LLR_INIT_ECHO_INCORRECT_CONTENT:        StateUltraEthernetImpairmentImpairmentEnum("llr_init_echo_incorrect_content"),
	LLR_GENERATE_NACK:                      StateUltraEthernetImpairmentImpairmentEnum("llr_generate_nack"),
	LLR_ACK_NACK_INCORRECT_SEQUENCE_NUMBER: StateUltraEthernetImpairmentImpairmentEnum("llr_ack_nack_incorrect_sequence_number"),
	LLR_ACK_SEQUENCE_FREEZE:                StateUltraEthernetImpairmentImpairmentEnum("llr_ack_sequence_freeze"),
	LLR_TX_FORCE_REPLAY:                    StateUltraEthernetImpairmentImpairmentEnum("llr_tx_force_replay"),
	TX_CTL_OS_DROP:                         StateUltraEthernetImpairmentImpairmentEnum("tx_ctl_os_drop"),
	RX_CTL_OS_DROP:                         StateUltraEthernetImpairmentImpairmentEnum("rx_ctl_os_drop"),
	TX_CTL_OS_DELAY:                        StateUltraEthernetImpairmentImpairmentEnum("tx_ctl_os_delay"),
}

func (obj *stateUltraEthernetImpairment) Impairment() StateUltraEthernetImpairmentImpairmentEnum {
	return StateUltraEthernetImpairmentImpairmentEnum(obj.obj.Impairment.Enum().String())
}

func (obj *stateUltraEthernetImpairment) SetImpairment(value StateUltraEthernetImpairmentImpairmentEnum) StateUltraEthernetImpairment {
	intValue, ok := otg.StateUltraEthernetImpairment_Impairment_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on StateUltraEthernetImpairmentImpairmentEnum", string(value)))
		return obj
	}
	enumValue := otg.StateUltraEthernetImpairment_Impairment_Enum(intValue)
	obj.obj.Impairment = &enumValue

	return obj
}

type StateUltraEthernetImpairmentStateEnum string

// Enum of State on StateUltraEthernetImpairment
var StateUltraEthernetImpairmentState = struct {
	START     StateUltraEthernetImpairmentStateEnum
	STOP      StateUltraEthernetImpairmentStateEnum
	START_ALL StateUltraEthernetImpairmentStateEnum
	STOP_ALL  StateUltraEthernetImpairmentStateEnum
}{
	START:     StateUltraEthernetImpairmentStateEnum("start"),
	STOP:      StateUltraEthernetImpairmentStateEnum("stop"),
	START_ALL: StateUltraEthernetImpairmentStateEnum("start_all"),
	STOP_ALL:  StateUltraEthernetImpairmentStateEnum("stop_all"),
}

func (obj *stateUltraEthernetImpairment) State() StateUltraEthernetImpairmentStateEnum {
	return StateUltraEthernetImpairmentStateEnum(obj.obj.State.Enum().String())
}

func (obj *stateUltraEthernetImpairment) SetState(value StateUltraEthernetImpairmentStateEnum) StateUltraEthernetImpairment {
	intValue, ok := otg.StateUltraEthernetImpairment_State_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on StateUltraEthernetImpairmentStateEnum", string(value)))
		return obj
	}
	enumValue := otg.StateUltraEthernetImpairment_State_Enum(intValue)
	obj.obj.State = &enumValue

	return obj
}

func (obj *stateUltraEthernetImpairment) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Impairment is required
	if obj.obj.Impairment == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Impairment is required field on interface StateUltraEthernetImpairment")
	}

	// State is required
	if obj.obj.State == nil {
		vObj.validationErrors = append(vObj.validationErrors, "State is required field on interface StateUltraEthernetImpairment")
	}
}

func (obj *stateUltraEthernetImpairment) setDefault() {

}
