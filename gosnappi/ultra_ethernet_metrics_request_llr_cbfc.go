package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetMetricsRequestLlrCbfc *****
type ultraEthernetMetricsRequestLlrCbfc struct {
	validation
	obj          *otg.UltraEthernetMetricsRequestLlrCbfc
	marshaller   marshalUltraEthernetMetricsRequestLlrCbfc
	unMarshaller unMarshalUltraEthernetMetricsRequestLlrCbfc
}

func NewUltraEthernetMetricsRequestLlrCbfc() UltraEthernetMetricsRequestLlrCbfc {
	obj := ultraEthernetMetricsRequestLlrCbfc{obj: &otg.UltraEthernetMetricsRequestLlrCbfc{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetMetricsRequestLlrCbfc) msg() *otg.UltraEthernetMetricsRequestLlrCbfc {
	return obj.obj
}

func (obj *ultraEthernetMetricsRequestLlrCbfc) setMsg(msg *otg.UltraEthernetMetricsRequestLlrCbfc) UltraEthernetMetricsRequestLlrCbfc {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetMetricsRequestLlrCbfc struct {
	obj *ultraEthernetMetricsRequestLlrCbfc
}

type marshalUltraEthernetMetricsRequestLlrCbfc interface {
	// ToProto marshals UltraEthernetMetricsRequestLlrCbfc to protobuf object *otg.UltraEthernetMetricsRequestLlrCbfc
	ToProto() (*otg.UltraEthernetMetricsRequestLlrCbfc, error)
	// ToPbText marshals UltraEthernetMetricsRequestLlrCbfc to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetMetricsRequestLlrCbfc to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetMetricsRequestLlrCbfc to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetMetricsRequestLlrCbfc struct {
	obj *ultraEthernetMetricsRequestLlrCbfc
}

type unMarshalUltraEthernetMetricsRequestLlrCbfc interface {
	// FromProto unmarshals UltraEthernetMetricsRequestLlrCbfc from protobuf object *otg.UltraEthernetMetricsRequestLlrCbfc
	FromProto(msg *otg.UltraEthernetMetricsRequestLlrCbfc) (UltraEthernetMetricsRequestLlrCbfc, error)
	// FromPbText unmarshals UltraEthernetMetricsRequestLlrCbfc from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetMetricsRequestLlrCbfc from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetMetricsRequestLlrCbfc from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetMetricsRequestLlrCbfc) Marshal() marshalUltraEthernetMetricsRequestLlrCbfc {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetMetricsRequestLlrCbfc{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetMetricsRequestLlrCbfc) Unmarshal() unMarshalUltraEthernetMetricsRequestLlrCbfc {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetMetricsRequestLlrCbfc{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetMetricsRequestLlrCbfc) ToProto() (*otg.UltraEthernetMetricsRequestLlrCbfc, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetMetricsRequestLlrCbfc) FromProto(msg *otg.UltraEthernetMetricsRequestLlrCbfc) (UltraEthernetMetricsRequestLlrCbfc, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetMetricsRequestLlrCbfc) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestLlrCbfc) FromPbText(value string) error {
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

func (m *marshalultraEthernetMetricsRequestLlrCbfc) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestLlrCbfc) FromYaml(value string) error {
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

func (m *marshalultraEthernetMetricsRequestLlrCbfc) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestLlrCbfc) FromJson(value string) error {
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

func (obj *ultraEthernetMetricsRequestLlrCbfc) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestLlrCbfc) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestLlrCbfc) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetMetricsRequestLlrCbfc) Clone() (UltraEthernetMetricsRequestLlrCbfc, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetMetricsRequestLlrCbfc()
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

// UltraEthernetMetricsRequestLlrCbfc is request for the port level LLR, CBFC and PHY/CtlOS counters.
type UltraEthernetMetricsRequestLlrCbfc interface {
	Validation
	// msg marshals UltraEthernetMetricsRequestLlrCbfc to protobuf object *otg.UltraEthernetMetricsRequestLlrCbfc
	// and doesn't set defaults
	msg() *otg.UltraEthernetMetricsRequestLlrCbfc
	// setMsg unmarshals UltraEthernetMetricsRequestLlrCbfc from protobuf object *otg.UltraEthernetMetricsRequestLlrCbfc
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetMetricsRequestLlrCbfc) UltraEthernetMetricsRequestLlrCbfc
	// provides marshal interface
	Marshal() marshalUltraEthernetMetricsRequestLlrCbfc
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetMetricsRequestLlrCbfc
	// validate validates UltraEthernetMetricsRequestLlrCbfc
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetMetricsRequestLlrCbfc, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum, set in UltraEthernetMetricsRequestLlrCbfc
	ColumnNames() []UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	// SetColumnNames assigns []UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum provided by user to UltraEthernetMetricsRequestLlrCbfc
	SetColumnNames(value []UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum) UltraEthernetMetricsRequestLlrCbfc
}

type UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum string

// Enum of ColumnNames on UltraEthernetMetricsRequestLlrCbfc
var UltraEthernetMetricsRequestLlrCbfcColumnNames = struct {
	TX_INIT_CTL_OS                         UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_INIT_ECHO_CTL_OS                    UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_ACK_CTL_OS                          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_NACK_CTL_OS                         UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_DISCARD                             UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_OK                                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_POISONED                            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_REPLAY_EVENT                        UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	REPLAYED_PACKET                        UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	REPLAYED_BYTE                          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_SEQ                                 UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_OUTSTANDING_SEQ                     UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_INIT_CTL_OS                         UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_INIT_ECHO_CTL_OS                    UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_ACK_CTL_OS                          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_NACK_CTL_OS                         UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_ACK_NACK_SEQ_ERROR                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_OK                                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_POISONED                            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_BAD                                 UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_EXPECTED_SEQ_GOOD                   UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_EXPECTED_SEQ_POISONED               UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_EXPECTED_SEQ_BAD                    UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_MISSING_SEQ                         UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_DUPLICATE_SEQ                       UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_REPLAY                              UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_NEXT_SEQ                            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	LLR_INIT_CTL_OS_SPACING_MIN            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	LLR_INIT_CTL_OS_SPACING_ERROR          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	LLR_ACK_NACK_CTL_OS_SPACING_MIN        UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	LLR_ACK_NACK_CTL_OS_SPACING_ERROR      UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	LLR_INIT_ECHO_INIT_SEQ_MISMATCH        UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_ACK_CTL_OS_DROPPED                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_NACK_CTL_OS_DROPPED                 UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_INIT_CTL_OS_DROPPED                 UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_INIT_ECHO_CTL_OS_DROPPED            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	UE_RX_CTL_OS_FRAME_HEADER_ERROR        UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	UE_RX_CTL_OS_INTRA_FRAME_SPACING_ERROR UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	UE_CTL_OS_SPACING_MIN                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	UE_CTL_OS_SPACING_ERROR                UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	LLR_MODE_LOCAL                         UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	LLR_MODE_REMOTE                        UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	LLR_TRANSMIT_STATE                     UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	LLR_ACK_NACK_TRANSMIT_STATE            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	ROUND_TRIP_TIME_NS                     UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	ROUND_TRIP_TIME_VALID                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	MEAN_TIME_BETWEEN_PHY_ERRORS           UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	CBFC_TX_CF_UPDATE_CTL_OS               UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	CBFC_TX_CF_UPDATE_DROPPED              UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	CBFC_TX_CC_UPDATE_TYPE_1               UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	CBFC_TX_CC_UPDATE_TYPE_2               UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	CBFC_RX_CF_UPDATE_CTL_OS               UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	CBFC_RX_CF_UPDATE_DROPPED              UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	CBFC_RX_CF_UPDATE_CTL_OS_SPACING_MIN   UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	CBFC_RX_CF_UPDATE_CTL_OS_SPACING_ERROR UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	CBFC_RX_CC_UPDATE_TYPE_1               UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	CBFC_RX_CC_UPDATE_TYPE_2               UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	CBFC_RX_CC_UPDATE_SPACING_MIN          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	CBFC_RX_CC_UPDATE_SPACING_MIN_ERROR    UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	CBFC_RX_CC_UPDATE_SPACING_MAX          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	CBFC_RX_CC_UPDATE_SPACING_MAX_ERROR    UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_ACK_CTL_OS_DROPPED                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_NACK_CTL_OS_DROPPED                 UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_INIT_CTL_OS_DROPPED                 UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_INIT_ECHO_CTL_OS_DROPPED            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_ACK_LAST_SEQ                        UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_NACK_LAST_SEQ                       UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_INIT_LAST_SEQ                       UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	TX_INIT_ECHO_LAST_SEQ                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_ACK_SEQ                             UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_NACK_SEQ                            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_INIT_SEQ                            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RX_INIT_ECHO_SEQ                       UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	INIT_COMPLETE                          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	REPLAYED_NACK                          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	REPLAY_TIMER_EXPIRED                   UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	FLUSH_PCS_LOST_STATUS_TIMER_EXPIRED    UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	FLUSH_DATA_AGE_TIMER_EXPIRED           UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	FLUSH_REPLAY_COUNT_MAX_REACHED         UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	RE_INIT_FROM_FLUSH                     UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
	WINDOW_ERROR                           UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum
}{
	TX_INIT_CTL_OS:                         UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_init_ctl_os"),
	TX_INIT_ECHO_CTL_OS:                    UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_init_echo_ctl_os"),
	TX_ACK_CTL_OS:                          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_ack_ctl_os"),
	TX_NACK_CTL_OS:                         UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_nack_ctl_os"),
	TX_DISCARD:                             UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_discard"),
	TX_OK:                                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_ok"),
	TX_POISONED:                            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_poisoned"),
	TX_REPLAY_EVENT:                        UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_replay_event"),
	REPLAYED_PACKET:                        UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("replayed_packet"),
	REPLAYED_BYTE:                          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("replayed_byte"),
	TX_SEQ:                                 UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_seq"),
	TX_OUTSTANDING_SEQ:                     UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_outstanding_seq"),
	RX_INIT_CTL_OS:                         UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_init_ctl_os"),
	RX_INIT_ECHO_CTL_OS:                    UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_init_echo_ctl_os"),
	RX_ACK_CTL_OS:                          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_ack_ctl_os"),
	RX_NACK_CTL_OS:                         UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_nack_ctl_os"),
	RX_ACK_NACK_SEQ_ERROR:                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_ack_nack_seq_error"),
	RX_OK:                                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_ok"),
	RX_POISONED:                            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_poisoned"),
	RX_BAD:                                 UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_bad"),
	RX_EXPECTED_SEQ_GOOD:                   UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_expected_seq_good"),
	RX_EXPECTED_SEQ_POISONED:               UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_expected_seq_poisoned"),
	RX_EXPECTED_SEQ_BAD:                    UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_expected_seq_bad"),
	RX_MISSING_SEQ:                         UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_missing_seq"),
	RX_DUPLICATE_SEQ:                       UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_duplicate_seq"),
	RX_REPLAY:                              UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_replay"),
	RX_NEXT_SEQ:                            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_next_seq"),
	LLR_INIT_CTL_OS_SPACING_MIN:            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("llr_init_ctl_os_spacing_min"),
	LLR_INIT_CTL_OS_SPACING_ERROR:          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("llr_init_ctl_os_spacing_error"),
	LLR_ACK_NACK_CTL_OS_SPACING_MIN:        UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("llr_ack_nack_ctl_os_spacing_min"),
	LLR_ACK_NACK_CTL_OS_SPACING_ERROR:      UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("llr_ack_nack_ctl_os_spacing_error"),
	LLR_INIT_ECHO_INIT_SEQ_MISMATCH:        UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("llr_init_echo_init_seq_mismatch"),
	RX_ACK_CTL_OS_DROPPED:                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_ack_ctl_os_dropped"),
	RX_NACK_CTL_OS_DROPPED:                 UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_nack_ctl_os_dropped"),
	RX_INIT_CTL_OS_DROPPED:                 UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_init_ctl_os_dropped"),
	RX_INIT_ECHO_CTL_OS_DROPPED:            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_init_echo_ctl_os_dropped"),
	UE_RX_CTL_OS_FRAME_HEADER_ERROR:        UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("ue_rx_ctl_os_frame_header_error"),
	UE_RX_CTL_OS_INTRA_FRAME_SPACING_ERROR: UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("ue_rx_ctl_os_intra_frame_spacing_error"),
	UE_CTL_OS_SPACING_MIN:                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("ue_ctl_os_spacing_min"),
	UE_CTL_OS_SPACING_ERROR:                UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("ue_ctl_os_spacing_error"),
	LLR_MODE_LOCAL:                         UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("llr_mode_local"),
	LLR_MODE_REMOTE:                        UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("llr_mode_remote"),
	LLR_TRANSMIT_STATE:                     UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("llr_transmit_state"),
	LLR_ACK_NACK_TRANSMIT_STATE:            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("llr_ack_nack_transmit_state"),
	ROUND_TRIP_TIME_NS:                     UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("round_trip_time_ns"),
	ROUND_TRIP_TIME_VALID:                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("round_trip_time_valid"),
	MEAN_TIME_BETWEEN_PHY_ERRORS:           UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("mean_time_between_phy_errors"),
	CBFC_TX_CF_UPDATE_CTL_OS:               UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("cbfc_tx_cf_update_ctl_os"),
	CBFC_TX_CF_UPDATE_DROPPED:              UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("cbfc_tx_cf_update_dropped"),
	CBFC_TX_CC_UPDATE_TYPE_1:               UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("cbfc_tx_cc_update_type_1"),
	CBFC_TX_CC_UPDATE_TYPE_2:               UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("cbfc_tx_cc_update_type_2"),
	CBFC_RX_CF_UPDATE_CTL_OS:               UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("cbfc_rx_cf_update_ctl_os"),
	CBFC_RX_CF_UPDATE_DROPPED:              UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("cbfc_rx_cf_update_dropped"),
	CBFC_RX_CF_UPDATE_CTL_OS_SPACING_MIN:   UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("cbfc_rx_cf_update_ctl_os_spacing_min"),
	CBFC_RX_CF_UPDATE_CTL_OS_SPACING_ERROR: UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("cbfc_rx_cf_update_ctl_os_spacing_error"),
	CBFC_RX_CC_UPDATE_TYPE_1:               UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("cbfc_rx_cc_update_type_1"),
	CBFC_RX_CC_UPDATE_TYPE_2:               UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("cbfc_rx_cc_update_type_2"),
	CBFC_RX_CC_UPDATE_SPACING_MIN:          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("cbfc_rx_cc_update_spacing_min"),
	CBFC_RX_CC_UPDATE_SPACING_MIN_ERROR:    UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("cbfc_rx_cc_update_spacing_min_error"),
	CBFC_RX_CC_UPDATE_SPACING_MAX:          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("cbfc_rx_cc_update_spacing_max"),
	CBFC_RX_CC_UPDATE_SPACING_MAX_ERROR:    UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("cbfc_rx_cc_update_spacing_max_error"),
	TX_ACK_CTL_OS_DROPPED:                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_ack_ctl_os_dropped"),
	TX_NACK_CTL_OS_DROPPED:                 UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_nack_ctl_os_dropped"),
	TX_INIT_CTL_OS_DROPPED:                 UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_init_ctl_os_dropped"),
	TX_INIT_ECHO_CTL_OS_DROPPED:            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_init_echo_ctl_os_dropped"),
	TX_ACK_LAST_SEQ:                        UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_ack_last_seq"),
	TX_NACK_LAST_SEQ:                       UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_nack_last_seq"),
	TX_INIT_LAST_SEQ:                       UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_init_last_seq"),
	TX_INIT_ECHO_LAST_SEQ:                  UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("tx_init_echo_last_seq"),
	RX_ACK_SEQ:                             UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_ack_seq"),
	RX_NACK_SEQ:                            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_nack_seq"),
	RX_INIT_SEQ:                            UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_init_seq"),
	RX_INIT_ECHO_SEQ:                       UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("rx_init_echo_seq"),
	INIT_COMPLETE:                          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("init_complete"),
	REPLAYED_NACK:                          UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("replayed_nack"),
	REPLAY_TIMER_EXPIRED:                   UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("replay_timer_expired"),
	FLUSH_PCS_LOST_STATUS_TIMER_EXPIRED:    UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("flush_pcs_lost_status_timer_expired"),
	FLUSH_DATA_AGE_TIMER_EXPIRED:           UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("flush_data_age_timer_expired"),
	FLUSH_REPLAY_COUNT_MAX_REACHED:         UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("flush_replay_count_max_reached"),
	RE_INIT_FROM_FLUSH:                     UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("re_init_from_flush"),
	WINDOW_ERROR:                           UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum("window_error"),
}

func (obj *ultraEthernetMetricsRequestLlrCbfc) ColumnNames() []UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum {
	items := []UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum(item.String()))
	}
	return items
}

// The requested list of column names for the result set. If the list is empty then metrics for all columns will be returned. The port_name identity column can not be excluded.
// SetColumnNames sets the []string value in the UltraEthernetMetricsRequestLlrCbfc object
func (obj *ultraEthernetMetricsRequestLlrCbfc) SetColumnNames(value []UltraEthernetMetricsRequestLlrCbfcColumnNamesEnum) UltraEthernetMetricsRequestLlrCbfc {

	items := []otg.UltraEthernetMetricsRequestLlrCbfc_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.UltraEthernetMetricsRequestLlrCbfc_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.UltraEthernetMetricsRequestLlrCbfc_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *ultraEthernetMetricsRequestLlrCbfc) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *ultraEthernetMetricsRequestLlrCbfc) setDefault() {

}
