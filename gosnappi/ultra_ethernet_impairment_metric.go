package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetImpairmentMetric *****
type ultraEthernetImpairmentMetric struct {
	validation
	obj          *otg.UltraEthernetImpairmentMetric
	marshaller   marshalUltraEthernetImpairmentMetric
	unMarshaller unMarshalUltraEthernetImpairmentMetric
}

func NewUltraEthernetImpairmentMetric() UltraEthernetImpairmentMetric {
	obj := ultraEthernetImpairmentMetric{obj: &otg.UltraEthernetImpairmentMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetImpairmentMetric) msg() *otg.UltraEthernetImpairmentMetric {
	return obj.obj
}

func (obj *ultraEthernetImpairmentMetric) setMsg(msg *otg.UltraEthernetImpairmentMetric) UltraEthernetImpairmentMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetImpairmentMetric struct {
	obj *ultraEthernetImpairmentMetric
}

type marshalUltraEthernetImpairmentMetric interface {
	// ToProto marshals UltraEthernetImpairmentMetric to protobuf object *otg.UltraEthernetImpairmentMetric
	ToProto() (*otg.UltraEthernetImpairmentMetric, error)
	// ToPbText marshals UltraEthernetImpairmentMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetImpairmentMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetImpairmentMetric to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetImpairmentMetric struct {
	obj *ultraEthernetImpairmentMetric
}

type unMarshalUltraEthernetImpairmentMetric interface {
	// FromProto unmarshals UltraEthernetImpairmentMetric from protobuf object *otg.UltraEthernetImpairmentMetric
	FromProto(msg *otg.UltraEthernetImpairmentMetric) (UltraEthernetImpairmentMetric, error)
	// FromPbText unmarshals UltraEthernetImpairmentMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetImpairmentMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetImpairmentMetric from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetImpairmentMetric) Marshal() marshalUltraEthernetImpairmentMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetImpairmentMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetImpairmentMetric) Unmarshal() unMarshalUltraEthernetImpairmentMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetImpairmentMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetImpairmentMetric) ToProto() (*otg.UltraEthernetImpairmentMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetImpairmentMetric) FromProto(msg *otg.UltraEthernetImpairmentMetric) (UltraEthernetImpairmentMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetImpairmentMetric) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentMetric) FromPbText(value string) error {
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

func (m *marshalultraEthernetImpairmentMetric) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentMetric) FromYaml(value string) error {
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

func (m *marshalultraEthernetImpairmentMetric) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentMetric) FromJson(value string) error {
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

func (obj *ultraEthernetImpairmentMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetImpairmentMetric) Clone() (UltraEthernetImpairmentMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetImpairmentMetric()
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

// UltraEthernetImpairmentMetric is run state of one Ultra Ethernet impairment on one port. Each row is identified by port_name and impairment.
type UltraEthernetImpairmentMetric interface {
	Validation
	// msg marshals UltraEthernetImpairmentMetric to protobuf object *otg.UltraEthernetImpairmentMetric
	// and doesn't set defaults
	msg() *otg.UltraEthernetImpairmentMetric
	// setMsg unmarshals UltraEthernetImpairmentMetric from protobuf object *otg.UltraEthernetImpairmentMetric
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetImpairmentMetric) UltraEthernetImpairmentMetric
	// provides marshal interface
	Marshal() marshalUltraEthernetImpairmentMetric
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetImpairmentMetric
	// validate validates UltraEthernetImpairmentMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetImpairmentMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// PortName returns string, set in UltraEthernetImpairmentMetric.
	PortName() string
	// SetPortName assigns string provided by user to UltraEthernetImpairmentMetric
	SetPortName(value string) UltraEthernetImpairmentMetric
	// HasPortName checks if PortName has been set in UltraEthernetImpairmentMetric
	HasPortName() bool
	// Impairment returns UltraEthernetImpairmentMetricImpairmentEnum, set in UltraEthernetImpairmentMetric
	Impairment() UltraEthernetImpairmentMetricImpairmentEnum
	// SetImpairment assigns UltraEthernetImpairmentMetricImpairmentEnum provided by user to UltraEthernetImpairmentMetric
	SetImpairment(value UltraEthernetImpairmentMetricImpairmentEnum) UltraEthernetImpairmentMetric
	// HasImpairment checks if Impairment has been set in UltraEthernetImpairmentMetric
	HasImpairment() bool
	// State returns UltraEthernetImpairmentMetricStateEnum, set in UltraEthernetImpairmentMetric
	State() UltraEthernetImpairmentMetricStateEnum
	// SetState assigns UltraEthernetImpairmentMetricStateEnum provided by user to UltraEthernetImpairmentMetric
	SetState(value UltraEthernetImpairmentMetricStateEnum) UltraEthernetImpairmentMetric
	// HasState checks if State has been set in UltraEthernetImpairmentMetric
	HasState() bool
}

// The name of the port. Together with impairment, identifies the row.
// PortName returns a string
func (obj *ultraEthernetImpairmentMetric) PortName() string {

	return *obj.obj.PortName

}

// The name of the port. Together with impairment, identifies the row.
// PortName returns a string
func (obj *ultraEthernetImpairmentMetric) HasPortName() bool {
	return obj.obj.PortName != nil
}

// The name of the port. Together with impairment, identifies the row.
// SetPortName sets the string value in the UltraEthernetImpairmentMetric object
func (obj *ultraEthernetImpairmentMetric) SetPortName(value string) UltraEthernetImpairmentMetric {

	obj.obj.PortName = &value
	return obj
}

type UltraEthernetImpairmentMetricImpairmentEnum string

// Enum of Impairment on UltraEthernetImpairmentMetric
var UltraEthernetImpairmentMetricImpairment = struct {
	LLR_FRAME_SEQUENCE_JUMP                UltraEthernetImpairmentMetricImpairmentEnum
	LLR_FRAME_CRC_ERROR                    UltraEthernetImpairmentMetricImpairmentEnum
	LLR_POISONED_CRC_ERROR                 UltraEthernetImpairmentMetricImpairmentEnum
	LLR_INIT_ECHO_INCORRECT_CONTENT        UltraEthernetImpairmentMetricImpairmentEnum
	LLR_GENERATE_NACK                      UltraEthernetImpairmentMetricImpairmentEnum
	LLR_ACK_NACK_INCORRECT_SEQUENCE_NUMBER UltraEthernetImpairmentMetricImpairmentEnum
	LLR_ACK_SEQUENCE_FREEZE                UltraEthernetImpairmentMetricImpairmentEnum
	LLR_TX_FORCE_REPLAY                    UltraEthernetImpairmentMetricImpairmentEnum
	TX_CTL_OS_DROP                         UltraEthernetImpairmentMetricImpairmentEnum
	RX_CTL_OS_DROP                         UltraEthernetImpairmentMetricImpairmentEnum
	TX_CTL_OS_DELAY                        UltraEthernetImpairmentMetricImpairmentEnum
}{
	LLR_FRAME_SEQUENCE_JUMP:                UltraEthernetImpairmentMetricImpairmentEnum("llr_frame_sequence_jump"),
	LLR_FRAME_CRC_ERROR:                    UltraEthernetImpairmentMetricImpairmentEnum("llr_frame_crc_error"),
	LLR_POISONED_CRC_ERROR:                 UltraEthernetImpairmentMetricImpairmentEnum("llr_poisoned_crc_error"),
	LLR_INIT_ECHO_INCORRECT_CONTENT:        UltraEthernetImpairmentMetricImpairmentEnum("llr_init_echo_incorrect_content"),
	LLR_GENERATE_NACK:                      UltraEthernetImpairmentMetricImpairmentEnum("llr_generate_nack"),
	LLR_ACK_NACK_INCORRECT_SEQUENCE_NUMBER: UltraEthernetImpairmentMetricImpairmentEnum("llr_ack_nack_incorrect_sequence_number"),
	LLR_ACK_SEQUENCE_FREEZE:                UltraEthernetImpairmentMetricImpairmentEnum("llr_ack_sequence_freeze"),
	LLR_TX_FORCE_REPLAY:                    UltraEthernetImpairmentMetricImpairmentEnum("llr_tx_force_replay"),
	TX_CTL_OS_DROP:                         UltraEthernetImpairmentMetricImpairmentEnum("tx_ctl_os_drop"),
	RX_CTL_OS_DROP:                         UltraEthernetImpairmentMetricImpairmentEnum("rx_ctl_os_drop"),
	TX_CTL_OS_DELAY:                        UltraEthernetImpairmentMetricImpairmentEnum("tx_ctl_os_delay"),
}

func (obj *ultraEthernetImpairmentMetric) Impairment() UltraEthernetImpairmentMetricImpairmentEnum {
	return UltraEthernetImpairmentMetricImpairmentEnum(obj.obj.Impairment.Enum().String())
}

// The impairment this row reports on.
// Impairment returns a string
func (obj *ultraEthernetImpairmentMetric) HasImpairment() bool {
	return obj.obj.Impairment != nil
}

func (obj *ultraEthernetImpairmentMetric) SetImpairment(value UltraEthernetImpairmentMetricImpairmentEnum) UltraEthernetImpairmentMetric {
	intValue, ok := otg.UltraEthernetImpairmentMetric_Impairment_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetImpairmentMetricImpairmentEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetImpairmentMetric_Impairment_Enum(intValue)
	obj.obj.Impairment = &enumValue

	return obj
}

type UltraEthernetImpairmentMetricStateEnum string

// Enum of State on UltraEthernetImpairmentMetric
var UltraEthernetImpairmentMetricState = struct {
	NOT_RUNNING UltraEthernetImpairmentMetricStateEnum
	RUNNING     UltraEthernetImpairmentMetricStateEnum
	STOPPING    UltraEthernetImpairmentMetricStateEnum
	ERROR       UltraEthernetImpairmentMetricStateEnum
}{
	NOT_RUNNING: UltraEthernetImpairmentMetricStateEnum("not_running"),
	RUNNING:     UltraEthernetImpairmentMetricStateEnum("running"),
	STOPPING:    UltraEthernetImpairmentMetricStateEnum("stopping"),
	ERROR:       UltraEthernetImpairmentMetricStateEnum("error"),
}

func (obj *ultraEthernetImpairmentMetric) State() UltraEthernetImpairmentMetricStateEnum {
	return UltraEthernetImpairmentMetricStateEnum(obj.obj.State.Enum().String())
}

// The run state of the impairment.
// - not_running: the impairment is configured but not injecting. - running: the impairment is injecting. - stopping: a stop was requested and the impairment is finishing. - error: the impairment could not be started or failed while running.
// State returns a string
func (obj *ultraEthernetImpairmentMetric) HasState() bool {
	return obj.obj.State != nil
}

func (obj *ultraEthernetImpairmentMetric) SetState(value UltraEthernetImpairmentMetricStateEnum) UltraEthernetImpairmentMetric {
	intValue, ok := otg.UltraEthernetImpairmentMetric_State_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetImpairmentMetricStateEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetImpairmentMetric_State_Enum(intValue)
	obj.obj.State = &enumValue

	return obj
}

func (obj *ultraEthernetImpairmentMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *ultraEthernetImpairmentMetric) setDefault() {

}
