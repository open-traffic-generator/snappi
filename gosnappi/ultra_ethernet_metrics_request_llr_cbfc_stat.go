package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetMetricsRequestLlrCbfcStat *****
type ultraEthernetMetricsRequestLlrCbfcStat struct {
	validation
	obj          *otg.UltraEthernetMetricsRequestLlrCbfcStat
	marshaller   marshalUltraEthernetMetricsRequestLlrCbfcStat
	unMarshaller unMarshalUltraEthernetMetricsRequestLlrCbfcStat
}

func NewUltraEthernetMetricsRequestLlrCbfcStat() UltraEthernetMetricsRequestLlrCbfcStat {
	obj := ultraEthernetMetricsRequestLlrCbfcStat{obj: &otg.UltraEthernetMetricsRequestLlrCbfcStat{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetMetricsRequestLlrCbfcStat) msg() *otg.UltraEthernetMetricsRequestLlrCbfcStat {
	return obj.obj
}

func (obj *ultraEthernetMetricsRequestLlrCbfcStat) setMsg(msg *otg.UltraEthernetMetricsRequestLlrCbfcStat) UltraEthernetMetricsRequestLlrCbfcStat {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetMetricsRequestLlrCbfcStat struct {
	obj *ultraEthernetMetricsRequestLlrCbfcStat
}

type marshalUltraEthernetMetricsRequestLlrCbfcStat interface {
	// ToProto marshals UltraEthernetMetricsRequestLlrCbfcStat to protobuf object *otg.UltraEthernetMetricsRequestLlrCbfcStat
	ToProto() (*otg.UltraEthernetMetricsRequestLlrCbfcStat, error)
	// ToPbText marshals UltraEthernetMetricsRequestLlrCbfcStat to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetMetricsRequestLlrCbfcStat to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetMetricsRequestLlrCbfcStat to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetMetricsRequestLlrCbfcStat struct {
	obj *ultraEthernetMetricsRequestLlrCbfcStat
}

type unMarshalUltraEthernetMetricsRequestLlrCbfcStat interface {
	// FromProto unmarshals UltraEthernetMetricsRequestLlrCbfcStat from protobuf object *otg.UltraEthernetMetricsRequestLlrCbfcStat
	FromProto(msg *otg.UltraEthernetMetricsRequestLlrCbfcStat) (UltraEthernetMetricsRequestLlrCbfcStat, error)
	// FromPbText unmarshals UltraEthernetMetricsRequestLlrCbfcStat from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetMetricsRequestLlrCbfcStat from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetMetricsRequestLlrCbfcStat from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetMetricsRequestLlrCbfcStat) Marshal() marshalUltraEthernetMetricsRequestLlrCbfcStat {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetMetricsRequestLlrCbfcStat{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetMetricsRequestLlrCbfcStat) Unmarshal() unMarshalUltraEthernetMetricsRequestLlrCbfcStat {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetMetricsRequestLlrCbfcStat{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetMetricsRequestLlrCbfcStat) ToProto() (*otg.UltraEthernetMetricsRequestLlrCbfcStat, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetMetricsRequestLlrCbfcStat) FromProto(msg *otg.UltraEthernetMetricsRequestLlrCbfcStat) (UltraEthernetMetricsRequestLlrCbfcStat, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetMetricsRequestLlrCbfcStat) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestLlrCbfcStat) FromPbText(value string) error {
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

func (m *marshalultraEthernetMetricsRequestLlrCbfcStat) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestLlrCbfcStat) FromYaml(value string) error {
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

func (m *marshalultraEthernetMetricsRequestLlrCbfcStat) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestLlrCbfcStat) FromJson(value string) error {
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

func (obj *ultraEthernetMetricsRequestLlrCbfcStat) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestLlrCbfcStat) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestLlrCbfcStat) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetMetricsRequestLlrCbfcStat) Clone() (UltraEthernetMetricsRequestLlrCbfcStat, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetMetricsRequestLlrCbfcStat()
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

// UltraEthernetMetricsRequestLlrCbfcStat is request for the port level LLR, CBFC and PHY/CtlOS counters.
type UltraEthernetMetricsRequestLlrCbfcStat interface {
	Validation
	// msg marshals UltraEthernetMetricsRequestLlrCbfcStat to protobuf object *otg.UltraEthernetMetricsRequestLlrCbfcStat
	// and doesn't set defaults
	msg() *otg.UltraEthernetMetricsRequestLlrCbfcStat
	// setMsg unmarshals UltraEthernetMetricsRequestLlrCbfcStat from protobuf object *otg.UltraEthernetMetricsRequestLlrCbfcStat
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetMetricsRequestLlrCbfcStat) UltraEthernetMetricsRequestLlrCbfcStat
	// provides marshal interface
	Marshal() marshalUltraEthernetMetricsRequestLlrCbfcStat
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetMetricsRequestLlrCbfcStat
	// validate validates UltraEthernetMetricsRequestLlrCbfcStat
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetMetricsRequestLlrCbfcStat, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum, set in UltraEthernetMetricsRequestLlrCbfcStat
	ColumnNames() []UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	// SetColumnNames assigns []UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum provided by user to UltraEthernetMetricsRequestLlrCbfcStat
	SetColumnNames(value []UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum) UltraEthernetMetricsRequestLlrCbfcStat
}

type UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum string

// Enum of ColumnNames on UltraEthernetMetricsRequestLlrCbfcStat
var UltraEthernetMetricsRequestLlrCbfcStatColumnNames = struct {
	TX_INIT_CTL_OS                         UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_INIT_ECHO_CTL_OS                    UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_ACK_CTL_OS                          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_NACK_CTL_OS                         UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_DISCARD                             UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_OK                                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_POISONED                            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_REPLAY_EVENT                        UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	REPLAYED_PACKET                        UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	REPLAYED_BYTE                          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_SEQ                                 UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_OUTSTANDING_SEQ                     UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_INIT_CTL_OS                         UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_INIT_ECHO_CTL_OS                    UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_ACK_CTL_OS                          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_NACK_CTL_OS                         UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_ACK_NACK_SEQ_ERROR                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_OK                                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_POISONED                            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_BAD                                 UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_EXPECTED_SEQ_GOOD                   UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_EXPECTED_SEQ_POISONED               UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_EXPECTED_SEQ_BAD                    UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_MISSING_SEQ                         UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_DUPLICATE_SEQ                       UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_REPLAY                              UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_NEXT_SEQ                            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	LLR_INIT_CTL_OS_SPACING_MIN            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	LLR_INIT_CTL_OS_SPACING_ERROR          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	LLR_ACK_NACK_CTL_OS_SPACING_MIN        UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	LLR_ACK_NACK_CTL_OS_SPACING_ERROR      UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	LLR_INIT_ECHO_INIT_SEQ_MISMATCH        UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_ACK_CTL_OS_DROPPED                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_NACK_CTL_OS_DROPPED                 UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_INIT_CTL_OS_DROPPED                 UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_INIT_ECHO_CTL_OS_DROPPED            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	UE_RX_CTL_OS_FRAME_HEADER_ERROR        UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	UE_RX_CTL_OS_INTRA_FRAME_SPACING_ERROR UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	UE_CTL_OS_SPACING_MIN                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	UE_CTL_OS_SPACING_ERROR                UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	LLR_MODE_LOCAL                         UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	LLR_MODE_REMOTE                        UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	LLR_TRANSMIT_STATE                     UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	LLR_ACK_NACK_TRANSMIT_STATE            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	ROUND_TRIP_TIME_NS                     UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	ROUND_TRIP_TIME_VALID                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	MEAN_TIME_BETWEEN_PHY_ERRORS           UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	CBFC_TX_CF_UPDATE_CTL_OS               UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	CBFC_TX_CF_UPDATE_DROPPED              UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	CBFC_TX_CC_UPDATE_TYPE_1               UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	CBFC_TX_CC_UPDATE_TYPE_2               UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	CBFC_RX_CF_UPDATE_CTL_OS               UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	CBFC_RX_CF_UPDATE_DROPPED              UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	CBFC_RX_CF_UPDATE_CTL_OS_SPACING_MIN   UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	CBFC_RX_CF_UPDATE_CTL_OS_SPACING_ERROR UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	CBFC_RX_CC_UPDATE_TYPE_1               UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	CBFC_RX_CC_UPDATE_TYPE_2               UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	CBFC_RX_CC_UPDATE_SPACING_MIN          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	CBFC_RX_CC_UPDATE_SPACING_MIN_ERROR    UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	CBFC_RX_CC_UPDATE_SPACING_MAX          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	CBFC_RX_CC_UPDATE_SPACING_MAX_ERROR    UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_ACK_CTL_OS_DROPPED                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_NACK_CTL_OS_DROPPED                 UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_INIT_CTL_OS_DROPPED                 UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_INIT_ECHO_CTL_OS_DROPPED            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_ACK_LAST_SEQ                        UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_NACK_LAST_SEQ                       UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_INIT_LAST_SEQ                       UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	TX_INIT_ECHO_LAST_SEQ                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_ACK_SEQ                             UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_NACK_SEQ                            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_INIT_SEQ                            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RX_INIT_ECHO_SEQ                       UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	INIT_COMPLETE                          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	REPLAYED_NACK                          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	REPLAY_TIMER_EXPIRED                   UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	FLUSH_PCS_LOST_STATUS_TIMER_EXPIRED    UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	FLUSH_DATA_AGE_TIMER_EXPIRED           UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	FLUSH_REPLAY_COUNT_MAX_REACHED         UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	RE_INIT_FROM_FLUSH                     UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
	WINDOW_ERROR                           UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum
}{
	TX_INIT_CTL_OS:                         UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_init_ctl_os"),
	TX_INIT_ECHO_CTL_OS:                    UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_init_echo_ctl_os"),
	TX_ACK_CTL_OS:                          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_ack_ctl_os"),
	TX_NACK_CTL_OS:                         UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_nack_ctl_os"),
	TX_DISCARD:                             UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_discard"),
	TX_OK:                                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_ok"),
	TX_POISONED:                            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_poisoned"),
	TX_REPLAY_EVENT:                        UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_replay_event"),
	REPLAYED_PACKET:                        UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("replayed_packet"),
	REPLAYED_BYTE:                          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("replayed_byte"),
	TX_SEQ:                                 UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_seq"),
	TX_OUTSTANDING_SEQ:                     UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_outstanding_seq"),
	RX_INIT_CTL_OS:                         UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_init_ctl_os"),
	RX_INIT_ECHO_CTL_OS:                    UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_init_echo_ctl_os"),
	RX_ACK_CTL_OS:                          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_ack_ctl_os"),
	RX_NACK_CTL_OS:                         UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_nack_ctl_os"),
	RX_ACK_NACK_SEQ_ERROR:                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_ack_nack_seq_error"),
	RX_OK:                                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_ok"),
	RX_POISONED:                            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_poisoned"),
	RX_BAD:                                 UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_bad"),
	RX_EXPECTED_SEQ_GOOD:                   UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_expected_seq_good"),
	RX_EXPECTED_SEQ_POISONED:               UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_expected_seq_poisoned"),
	RX_EXPECTED_SEQ_BAD:                    UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_expected_seq_bad"),
	RX_MISSING_SEQ:                         UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_missing_seq"),
	RX_DUPLICATE_SEQ:                       UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_duplicate_seq"),
	RX_REPLAY:                              UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_replay"),
	RX_NEXT_SEQ:                            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_next_seq"),
	LLR_INIT_CTL_OS_SPACING_MIN:            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("llr_init_ctl_os_spacing_min"),
	LLR_INIT_CTL_OS_SPACING_ERROR:          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("llr_init_ctl_os_spacing_error"),
	LLR_ACK_NACK_CTL_OS_SPACING_MIN:        UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("llr_ack_nack_ctl_os_spacing_min"),
	LLR_ACK_NACK_CTL_OS_SPACING_ERROR:      UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("llr_ack_nack_ctl_os_spacing_error"),
	LLR_INIT_ECHO_INIT_SEQ_MISMATCH:        UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("llr_init_echo_init_seq_mismatch"),
	RX_ACK_CTL_OS_DROPPED:                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_ack_ctl_os_dropped"),
	RX_NACK_CTL_OS_DROPPED:                 UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_nack_ctl_os_dropped"),
	RX_INIT_CTL_OS_DROPPED:                 UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_init_ctl_os_dropped"),
	RX_INIT_ECHO_CTL_OS_DROPPED:            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_init_echo_ctl_os_dropped"),
	UE_RX_CTL_OS_FRAME_HEADER_ERROR:        UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("ue_rx_ctl_os_frame_header_error"),
	UE_RX_CTL_OS_INTRA_FRAME_SPACING_ERROR: UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("ue_rx_ctl_os_intra_frame_spacing_error"),
	UE_CTL_OS_SPACING_MIN:                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("ue_ctl_os_spacing_min"),
	UE_CTL_OS_SPACING_ERROR:                UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("ue_ctl_os_spacing_error"),
	LLR_MODE_LOCAL:                         UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("llr_mode_local"),
	LLR_MODE_REMOTE:                        UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("llr_mode_remote"),
	LLR_TRANSMIT_STATE:                     UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("llr_transmit_state"),
	LLR_ACK_NACK_TRANSMIT_STATE:            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("llr_ack_nack_transmit_state"),
	ROUND_TRIP_TIME_NS:                     UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("round_trip_time_ns"),
	ROUND_TRIP_TIME_VALID:                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("round_trip_time_valid"),
	MEAN_TIME_BETWEEN_PHY_ERRORS:           UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("mean_time_between_phy_errors"),
	CBFC_TX_CF_UPDATE_CTL_OS:               UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("cbfc_tx_cf_update_ctl_os"),
	CBFC_TX_CF_UPDATE_DROPPED:              UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("cbfc_tx_cf_update_dropped"),
	CBFC_TX_CC_UPDATE_TYPE_1:               UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("cbfc_tx_cc_update_type_1"),
	CBFC_TX_CC_UPDATE_TYPE_2:               UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("cbfc_tx_cc_update_type_2"),
	CBFC_RX_CF_UPDATE_CTL_OS:               UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("cbfc_rx_cf_update_ctl_os"),
	CBFC_RX_CF_UPDATE_DROPPED:              UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("cbfc_rx_cf_update_dropped"),
	CBFC_RX_CF_UPDATE_CTL_OS_SPACING_MIN:   UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("cbfc_rx_cf_update_ctl_os_spacing_min"),
	CBFC_RX_CF_UPDATE_CTL_OS_SPACING_ERROR: UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("cbfc_rx_cf_update_ctl_os_spacing_error"),
	CBFC_RX_CC_UPDATE_TYPE_1:               UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("cbfc_rx_cc_update_type_1"),
	CBFC_RX_CC_UPDATE_TYPE_2:               UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("cbfc_rx_cc_update_type_2"),
	CBFC_RX_CC_UPDATE_SPACING_MIN:          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("cbfc_rx_cc_update_spacing_min"),
	CBFC_RX_CC_UPDATE_SPACING_MIN_ERROR:    UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("cbfc_rx_cc_update_spacing_min_error"),
	CBFC_RX_CC_UPDATE_SPACING_MAX:          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("cbfc_rx_cc_update_spacing_max"),
	CBFC_RX_CC_UPDATE_SPACING_MAX_ERROR:    UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("cbfc_rx_cc_update_spacing_max_error"),
	TX_ACK_CTL_OS_DROPPED:                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_ack_ctl_os_dropped"),
	TX_NACK_CTL_OS_DROPPED:                 UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_nack_ctl_os_dropped"),
	TX_INIT_CTL_OS_DROPPED:                 UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_init_ctl_os_dropped"),
	TX_INIT_ECHO_CTL_OS_DROPPED:            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_init_echo_ctl_os_dropped"),
	TX_ACK_LAST_SEQ:                        UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_ack_last_seq"),
	TX_NACK_LAST_SEQ:                       UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_nack_last_seq"),
	TX_INIT_LAST_SEQ:                       UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_init_last_seq"),
	TX_INIT_ECHO_LAST_SEQ:                  UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("tx_init_echo_last_seq"),
	RX_ACK_SEQ:                             UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_ack_seq"),
	RX_NACK_SEQ:                            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_nack_seq"),
	RX_INIT_SEQ:                            UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_init_seq"),
	RX_INIT_ECHO_SEQ:                       UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("rx_init_echo_seq"),
	INIT_COMPLETE:                          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("init_complete"),
	REPLAYED_NACK:                          UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("replayed_nack"),
	REPLAY_TIMER_EXPIRED:                   UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("replay_timer_expired"),
	FLUSH_PCS_LOST_STATUS_TIMER_EXPIRED:    UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("flush_pcs_lost_status_timer_expired"),
	FLUSH_DATA_AGE_TIMER_EXPIRED:           UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("flush_data_age_timer_expired"),
	FLUSH_REPLAY_COUNT_MAX_REACHED:         UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("flush_replay_count_max_reached"),
	RE_INIT_FROM_FLUSH:                     UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("re_init_from_flush"),
	WINDOW_ERROR:                           UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum("window_error"),
}

func (obj *ultraEthernetMetricsRequestLlrCbfcStat) ColumnNames() []UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum {
	items := []UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum(item.String()))
	}
	return items
}

// The requested list of column names for the result set. If the list is empty then metrics for all columns will be returned. The port_name identity column can not be excluded.
// SetColumnNames sets the []string value in the UltraEthernetMetricsRequestLlrCbfcStat object
func (obj *ultraEthernetMetricsRequestLlrCbfcStat) SetColumnNames(value []UltraEthernetMetricsRequestLlrCbfcStatColumnNamesEnum) UltraEthernetMetricsRequestLlrCbfcStat {

	items := []otg.UltraEthernetMetricsRequestLlrCbfcStat_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.UltraEthernetMetricsRequestLlrCbfcStat_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.UltraEthernetMetricsRequestLlrCbfcStat_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *ultraEthernetMetricsRequestLlrCbfcStat) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *ultraEthernetMetricsRequestLlrCbfcStat) setDefault() {

}
