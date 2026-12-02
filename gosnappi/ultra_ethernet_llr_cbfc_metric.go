package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetLlrCbfcMetric *****
type ultraEthernetLlrCbfcMetric struct {
	validation
	obj          *otg.UltraEthernetLlrCbfcMetric
	marshaller   marshalUltraEthernetLlrCbfcMetric
	unMarshaller unMarshalUltraEthernetLlrCbfcMetric
}

func NewUltraEthernetLlrCbfcMetric() UltraEthernetLlrCbfcMetric {
	obj := ultraEthernetLlrCbfcMetric{obj: &otg.UltraEthernetLlrCbfcMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetLlrCbfcMetric) msg() *otg.UltraEthernetLlrCbfcMetric {
	return obj.obj
}

func (obj *ultraEthernetLlrCbfcMetric) setMsg(msg *otg.UltraEthernetLlrCbfcMetric) UltraEthernetLlrCbfcMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetLlrCbfcMetric struct {
	obj *ultraEthernetLlrCbfcMetric
}

type marshalUltraEthernetLlrCbfcMetric interface {
	// ToProto marshals UltraEthernetLlrCbfcMetric to protobuf object *otg.UltraEthernetLlrCbfcMetric
	ToProto() (*otg.UltraEthernetLlrCbfcMetric, error)
	// ToPbText marshals UltraEthernetLlrCbfcMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetLlrCbfcMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetLlrCbfcMetric to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetLlrCbfcMetric struct {
	obj *ultraEthernetLlrCbfcMetric
}

type unMarshalUltraEthernetLlrCbfcMetric interface {
	// FromProto unmarshals UltraEthernetLlrCbfcMetric from protobuf object *otg.UltraEthernetLlrCbfcMetric
	FromProto(msg *otg.UltraEthernetLlrCbfcMetric) (UltraEthernetLlrCbfcMetric, error)
	// FromPbText unmarshals UltraEthernetLlrCbfcMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetLlrCbfcMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetLlrCbfcMetric from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetLlrCbfcMetric) Marshal() marshalUltraEthernetLlrCbfcMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetLlrCbfcMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetLlrCbfcMetric) Unmarshal() unMarshalUltraEthernetLlrCbfcMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetLlrCbfcMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetLlrCbfcMetric) ToProto() (*otg.UltraEthernetLlrCbfcMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetLlrCbfcMetric) FromProto(msg *otg.UltraEthernetLlrCbfcMetric) (UltraEthernetLlrCbfcMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetLlrCbfcMetric) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetLlrCbfcMetric) FromPbText(value string) error {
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

func (m *marshalultraEthernetLlrCbfcMetric) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetLlrCbfcMetric) FromYaml(value string) error {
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

func (m *marshalultraEthernetLlrCbfcMetric) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetLlrCbfcMetric) FromJson(value string) error {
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

func (obj *ultraEthernetLlrCbfcMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetLlrCbfcMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetLlrCbfcMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetLlrCbfcMetric) Clone() (UltraEthernetLlrCbfcMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetLlrCbfcMetric()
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

// UltraEthernetLlrCbfcMetric is ultra Ethernet per port LLR, CBFC and PHY/CtlOS statistics.
type UltraEthernetLlrCbfcMetric interface {
	Validation
	// msg marshals UltraEthernetLlrCbfcMetric to protobuf object *otg.UltraEthernetLlrCbfcMetric
	// and doesn't set defaults
	msg() *otg.UltraEthernetLlrCbfcMetric
	// setMsg unmarshals UltraEthernetLlrCbfcMetric from protobuf object *otg.UltraEthernetLlrCbfcMetric
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetLlrCbfcMetric) UltraEthernetLlrCbfcMetric
	// provides marshal interface
	Marshal() marshalUltraEthernetLlrCbfcMetric
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetLlrCbfcMetric
	// validate validates UltraEthernetLlrCbfcMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetLlrCbfcMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// PortName returns string, set in UltraEthernetLlrCbfcMetric.
	PortName() string
	// SetPortName assigns string provided by user to UltraEthernetLlrCbfcMetric
	SetPortName(value string) UltraEthernetLlrCbfcMetric
	// HasPortName checks if PortName has been set in UltraEthernetLlrCbfcMetric
	HasPortName() bool
	// LlrModeLocal returns UltraEthernetLlrCbfcMetricLlrModeLocalEnum, set in UltraEthernetLlrCbfcMetric
	LlrModeLocal() UltraEthernetLlrCbfcMetricLlrModeLocalEnum
	// SetLlrModeLocal assigns UltraEthernetLlrCbfcMetricLlrModeLocalEnum provided by user to UltraEthernetLlrCbfcMetric
	SetLlrModeLocal(value UltraEthernetLlrCbfcMetricLlrModeLocalEnum) UltraEthernetLlrCbfcMetric
	// HasLlrModeLocal checks if LlrModeLocal has been set in UltraEthernetLlrCbfcMetric
	HasLlrModeLocal() bool
	// LlrModeRemote returns UltraEthernetLlrCbfcMetricLlrModeRemoteEnum, set in UltraEthernetLlrCbfcMetric
	LlrModeRemote() UltraEthernetLlrCbfcMetricLlrModeRemoteEnum
	// SetLlrModeRemote assigns UltraEthernetLlrCbfcMetricLlrModeRemoteEnum provided by user to UltraEthernetLlrCbfcMetric
	SetLlrModeRemote(value UltraEthernetLlrCbfcMetricLlrModeRemoteEnum) UltraEthernetLlrCbfcMetric
	// HasLlrModeRemote checks if LlrModeRemote has been set in UltraEthernetLlrCbfcMetric
	HasLlrModeRemote() bool
	// LlrTransmitState returns UltraEthernetLlrCbfcMetricLlrTransmitStateEnum, set in UltraEthernetLlrCbfcMetric
	LlrTransmitState() UltraEthernetLlrCbfcMetricLlrTransmitStateEnum
	// SetLlrTransmitState assigns UltraEthernetLlrCbfcMetricLlrTransmitStateEnum provided by user to UltraEthernetLlrCbfcMetric
	SetLlrTransmitState(value UltraEthernetLlrCbfcMetricLlrTransmitStateEnum) UltraEthernetLlrCbfcMetric
	// HasLlrTransmitState checks if LlrTransmitState has been set in UltraEthernetLlrCbfcMetric
	HasLlrTransmitState() bool
	// LlrAckNackTransmitState returns UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum, set in UltraEthernetLlrCbfcMetric
	LlrAckNackTransmitState() UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum
	// SetLlrAckNackTransmitState assigns UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum provided by user to UltraEthernetLlrCbfcMetric
	SetLlrAckNackTransmitState(value UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum) UltraEthernetLlrCbfcMetric
	// HasLlrAckNackTransmitState checks if LlrAckNackTransmitState has been set in UltraEthernetLlrCbfcMetric
	HasLlrAckNackTransmitState() bool
	// RoundTripTimeNs returns float64, set in UltraEthernetLlrCbfcMetric.
	RoundTripTimeNs() float64
	// SetRoundTripTimeNs assigns float64 provided by user to UltraEthernetLlrCbfcMetric
	SetRoundTripTimeNs(value float64) UltraEthernetLlrCbfcMetric
	// HasRoundTripTimeNs checks if RoundTripTimeNs has been set in UltraEthernetLlrCbfcMetric
	HasRoundTripTimeNs() bool
	// RoundTripTimeValid returns bool, set in UltraEthernetLlrCbfcMetric.
	RoundTripTimeValid() bool
	// SetRoundTripTimeValid assigns bool provided by user to UltraEthernetLlrCbfcMetric
	SetRoundTripTimeValid(value bool) UltraEthernetLlrCbfcMetric
	// HasRoundTripTimeValid checks if RoundTripTimeValid has been set in UltraEthernetLlrCbfcMetric
	HasRoundTripTimeValid() bool
	// MeanTimeBetweenPhyErrors returns float64, set in UltraEthernetLlrCbfcMetric.
	MeanTimeBetweenPhyErrors() float64
	// SetMeanTimeBetweenPhyErrors assigns float64 provided by user to UltraEthernetLlrCbfcMetric
	SetMeanTimeBetweenPhyErrors(value float64) UltraEthernetLlrCbfcMetric
	// HasMeanTimeBetweenPhyErrors checks if MeanTimeBetweenPhyErrors has been set in UltraEthernetLlrCbfcMetric
	HasMeanTimeBetweenPhyErrors() bool
	// TxInitCtlOs returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxInitCtlOs() uint64
	// SetTxInitCtlOs assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxInitCtlOs(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxInitCtlOs checks if TxInitCtlOs has been set in UltraEthernetLlrCbfcMetric
	HasTxInitCtlOs() bool
	// TxInitEchoCtlOs returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxInitEchoCtlOs() uint64
	// SetTxInitEchoCtlOs assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxInitEchoCtlOs(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxInitEchoCtlOs checks if TxInitEchoCtlOs has been set in UltraEthernetLlrCbfcMetric
	HasTxInitEchoCtlOs() bool
	// TxAckCtlOs returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxAckCtlOs() uint64
	// SetTxAckCtlOs assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxAckCtlOs(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxAckCtlOs checks if TxAckCtlOs has been set in UltraEthernetLlrCbfcMetric
	HasTxAckCtlOs() bool
	// TxNackCtlOs returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxNackCtlOs() uint64
	// SetTxNackCtlOs assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxNackCtlOs(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxNackCtlOs checks if TxNackCtlOs has been set in UltraEthernetLlrCbfcMetric
	HasTxNackCtlOs() bool
	// TxDiscard returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxDiscard() uint64
	// SetTxDiscard assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxDiscard(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxDiscard checks if TxDiscard has been set in UltraEthernetLlrCbfcMetric
	HasTxDiscard() bool
	// TxOk returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxOk() uint64
	// SetTxOk assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxOk(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxOk checks if TxOk has been set in UltraEthernetLlrCbfcMetric
	HasTxOk() bool
	// TxPoisoned returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxPoisoned() uint64
	// SetTxPoisoned assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxPoisoned(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxPoisoned checks if TxPoisoned has been set in UltraEthernetLlrCbfcMetric
	HasTxPoisoned() bool
	// TxReplayEvent returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxReplayEvent() uint64
	// SetTxReplayEvent assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxReplayEvent(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxReplayEvent checks if TxReplayEvent has been set in UltraEthernetLlrCbfcMetric
	HasTxReplayEvent() bool
	// ReplayedPacket returns uint64, set in UltraEthernetLlrCbfcMetric.
	ReplayedPacket() uint64
	// SetReplayedPacket assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetReplayedPacket(value uint64) UltraEthernetLlrCbfcMetric
	// HasReplayedPacket checks if ReplayedPacket has been set in UltraEthernetLlrCbfcMetric
	HasReplayedPacket() bool
	// ReplayedByte returns uint64, set in UltraEthernetLlrCbfcMetric.
	ReplayedByte() uint64
	// SetReplayedByte assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetReplayedByte(value uint64) UltraEthernetLlrCbfcMetric
	// HasReplayedByte checks if ReplayedByte has been set in UltraEthernetLlrCbfcMetric
	HasReplayedByte() bool
	// TxSeq returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxSeq() uint64
	// SetTxSeq assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxSeq(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxSeq checks if TxSeq has been set in UltraEthernetLlrCbfcMetric
	HasTxSeq() bool
	// TxOutstandingSeq returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxOutstandingSeq() uint64
	// SetTxOutstandingSeq assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxOutstandingSeq(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxOutstandingSeq checks if TxOutstandingSeq has been set in UltraEthernetLlrCbfcMetric
	HasTxOutstandingSeq() bool
	// RxInitCtlOs returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxInitCtlOs() uint64
	// SetRxInitCtlOs assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxInitCtlOs(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxInitCtlOs checks if RxInitCtlOs has been set in UltraEthernetLlrCbfcMetric
	HasRxInitCtlOs() bool
	// RxInitEchoCtlOs returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxInitEchoCtlOs() uint64
	// SetRxInitEchoCtlOs assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxInitEchoCtlOs(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxInitEchoCtlOs checks if RxInitEchoCtlOs has been set in UltraEthernetLlrCbfcMetric
	HasRxInitEchoCtlOs() bool
	// RxAckCtlOs returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxAckCtlOs() uint64
	// SetRxAckCtlOs assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxAckCtlOs(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxAckCtlOs checks if RxAckCtlOs has been set in UltraEthernetLlrCbfcMetric
	HasRxAckCtlOs() bool
	// RxNackCtlOs returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxNackCtlOs() uint64
	// SetRxNackCtlOs assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxNackCtlOs(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxNackCtlOs checks if RxNackCtlOs has been set in UltraEthernetLlrCbfcMetric
	HasRxNackCtlOs() bool
	// RxAckNackSeqError returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxAckNackSeqError() uint64
	// SetRxAckNackSeqError assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxAckNackSeqError(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxAckNackSeqError checks if RxAckNackSeqError has been set in UltraEthernetLlrCbfcMetric
	HasRxAckNackSeqError() bool
	// RxOk returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxOk() uint64
	// SetRxOk assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxOk(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxOk checks if RxOk has been set in UltraEthernetLlrCbfcMetric
	HasRxOk() bool
	// RxPoisoned returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxPoisoned() uint64
	// SetRxPoisoned assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxPoisoned(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxPoisoned checks if RxPoisoned has been set in UltraEthernetLlrCbfcMetric
	HasRxPoisoned() bool
	// RxBad returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxBad() uint64
	// SetRxBad assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxBad(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxBad checks if RxBad has been set in UltraEthernetLlrCbfcMetric
	HasRxBad() bool
	// RxExpectedSeqGood returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxExpectedSeqGood() uint64
	// SetRxExpectedSeqGood assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxExpectedSeqGood(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxExpectedSeqGood checks if RxExpectedSeqGood has been set in UltraEthernetLlrCbfcMetric
	HasRxExpectedSeqGood() bool
	// RxExpectedSeqPoisoned returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxExpectedSeqPoisoned() uint64
	// SetRxExpectedSeqPoisoned assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxExpectedSeqPoisoned(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxExpectedSeqPoisoned checks if RxExpectedSeqPoisoned has been set in UltraEthernetLlrCbfcMetric
	HasRxExpectedSeqPoisoned() bool
	// RxExpectedSeqBad returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxExpectedSeqBad() uint64
	// SetRxExpectedSeqBad assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxExpectedSeqBad(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxExpectedSeqBad checks if RxExpectedSeqBad has been set in UltraEthernetLlrCbfcMetric
	HasRxExpectedSeqBad() bool
	// RxMissingSeq returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxMissingSeq() uint64
	// SetRxMissingSeq assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxMissingSeq(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxMissingSeq checks if RxMissingSeq has been set in UltraEthernetLlrCbfcMetric
	HasRxMissingSeq() bool
	// RxDuplicateSeq returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxDuplicateSeq() uint64
	// SetRxDuplicateSeq assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxDuplicateSeq(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxDuplicateSeq checks if RxDuplicateSeq has been set in UltraEthernetLlrCbfcMetric
	HasRxDuplicateSeq() bool
	// RxReplay returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxReplay() uint64
	// SetRxReplay assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxReplay(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxReplay checks if RxReplay has been set in UltraEthernetLlrCbfcMetric
	HasRxReplay() bool
	// RxNextSeq returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxNextSeq() uint64
	// SetRxNextSeq assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxNextSeq(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxNextSeq checks if RxNextSeq has been set in UltraEthernetLlrCbfcMetric
	HasRxNextSeq() bool
	// LlrInitCtlOsSpacingMin returns uint64, set in UltraEthernetLlrCbfcMetric.
	LlrInitCtlOsSpacingMin() uint64
	// SetLlrInitCtlOsSpacingMin assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetLlrInitCtlOsSpacingMin(value uint64) UltraEthernetLlrCbfcMetric
	// HasLlrInitCtlOsSpacingMin checks if LlrInitCtlOsSpacingMin has been set in UltraEthernetLlrCbfcMetric
	HasLlrInitCtlOsSpacingMin() bool
	// LlrInitCtlOsSpacingError returns uint64, set in UltraEthernetLlrCbfcMetric.
	LlrInitCtlOsSpacingError() uint64
	// SetLlrInitCtlOsSpacingError assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetLlrInitCtlOsSpacingError(value uint64) UltraEthernetLlrCbfcMetric
	// HasLlrInitCtlOsSpacingError checks if LlrInitCtlOsSpacingError has been set in UltraEthernetLlrCbfcMetric
	HasLlrInitCtlOsSpacingError() bool
	// LlrAckNackCtlOsSpacingMin returns uint64, set in UltraEthernetLlrCbfcMetric.
	LlrAckNackCtlOsSpacingMin() uint64
	// SetLlrAckNackCtlOsSpacingMin assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetLlrAckNackCtlOsSpacingMin(value uint64) UltraEthernetLlrCbfcMetric
	// HasLlrAckNackCtlOsSpacingMin checks if LlrAckNackCtlOsSpacingMin has been set in UltraEthernetLlrCbfcMetric
	HasLlrAckNackCtlOsSpacingMin() bool
	// LlrAckNackCtlOsSpacingError returns uint64, set in UltraEthernetLlrCbfcMetric.
	LlrAckNackCtlOsSpacingError() uint64
	// SetLlrAckNackCtlOsSpacingError assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetLlrAckNackCtlOsSpacingError(value uint64) UltraEthernetLlrCbfcMetric
	// HasLlrAckNackCtlOsSpacingError checks if LlrAckNackCtlOsSpacingError has been set in UltraEthernetLlrCbfcMetric
	HasLlrAckNackCtlOsSpacingError() bool
	// LlrInitEchoInitSeqMismatch returns uint64, set in UltraEthernetLlrCbfcMetric.
	LlrInitEchoInitSeqMismatch() uint64
	// SetLlrInitEchoInitSeqMismatch assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetLlrInitEchoInitSeqMismatch(value uint64) UltraEthernetLlrCbfcMetric
	// HasLlrInitEchoInitSeqMismatch checks if LlrInitEchoInitSeqMismatch has been set in UltraEthernetLlrCbfcMetric
	HasLlrInitEchoInitSeqMismatch() bool
	// RxAckCtlOsDropped returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxAckCtlOsDropped() uint64
	// SetRxAckCtlOsDropped assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxAckCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxAckCtlOsDropped checks if RxAckCtlOsDropped has been set in UltraEthernetLlrCbfcMetric
	HasRxAckCtlOsDropped() bool
	// RxNackCtlOsDropped returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxNackCtlOsDropped() uint64
	// SetRxNackCtlOsDropped assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxNackCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxNackCtlOsDropped checks if RxNackCtlOsDropped has been set in UltraEthernetLlrCbfcMetric
	HasRxNackCtlOsDropped() bool
	// RxInitCtlOsDropped returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxInitCtlOsDropped() uint64
	// SetRxInitCtlOsDropped assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxInitCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxInitCtlOsDropped checks if RxInitCtlOsDropped has been set in UltraEthernetLlrCbfcMetric
	HasRxInitCtlOsDropped() bool
	// RxInitEchoCtlOsDropped returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxInitEchoCtlOsDropped() uint64
	// SetRxInitEchoCtlOsDropped assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxInitEchoCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxInitEchoCtlOsDropped checks if RxInitEchoCtlOsDropped has been set in UltraEthernetLlrCbfcMetric
	HasRxInitEchoCtlOsDropped() bool
	// UeRxCtlOsFrameHeaderError returns uint64, set in UltraEthernetLlrCbfcMetric.
	UeRxCtlOsFrameHeaderError() uint64
	// SetUeRxCtlOsFrameHeaderError assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetUeRxCtlOsFrameHeaderError(value uint64) UltraEthernetLlrCbfcMetric
	// HasUeRxCtlOsFrameHeaderError checks if UeRxCtlOsFrameHeaderError has been set in UltraEthernetLlrCbfcMetric
	HasUeRxCtlOsFrameHeaderError() bool
	// UeRxCtlOsIntraFrameSpacingError returns uint64, set in UltraEthernetLlrCbfcMetric.
	UeRxCtlOsIntraFrameSpacingError() uint64
	// SetUeRxCtlOsIntraFrameSpacingError assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetUeRxCtlOsIntraFrameSpacingError(value uint64) UltraEthernetLlrCbfcMetric
	// HasUeRxCtlOsIntraFrameSpacingError checks if UeRxCtlOsIntraFrameSpacingError has been set in UltraEthernetLlrCbfcMetric
	HasUeRxCtlOsIntraFrameSpacingError() bool
	// UeCtlOsSpacingMin returns uint64, set in UltraEthernetLlrCbfcMetric.
	UeCtlOsSpacingMin() uint64
	// SetUeCtlOsSpacingMin assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetUeCtlOsSpacingMin(value uint64) UltraEthernetLlrCbfcMetric
	// HasUeCtlOsSpacingMin checks if UeCtlOsSpacingMin has been set in UltraEthernetLlrCbfcMetric
	HasUeCtlOsSpacingMin() bool
	// UeCtlOsSpacingError returns uint64, set in UltraEthernetLlrCbfcMetric.
	UeCtlOsSpacingError() uint64
	// SetUeCtlOsSpacingError assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetUeCtlOsSpacingError(value uint64) UltraEthernetLlrCbfcMetric
	// HasUeCtlOsSpacingError checks if UeCtlOsSpacingError has been set in UltraEthernetLlrCbfcMetric
	HasUeCtlOsSpacingError() bool
	// CbfcTxCfUpdateCtlOs returns uint64, set in UltraEthernetLlrCbfcMetric.
	CbfcTxCfUpdateCtlOs() uint64
	// SetCbfcTxCfUpdateCtlOs assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetCbfcTxCfUpdateCtlOs(value uint64) UltraEthernetLlrCbfcMetric
	// HasCbfcTxCfUpdateCtlOs checks if CbfcTxCfUpdateCtlOs has been set in UltraEthernetLlrCbfcMetric
	HasCbfcTxCfUpdateCtlOs() bool
	// CbfcTxCfUpdateDropped returns uint64, set in UltraEthernetLlrCbfcMetric.
	CbfcTxCfUpdateDropped() uint64
	// SetCbfcTxCfUpdateDropped assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetCbfcTxCfUpdateDropped(value uint64) UltraEthernetLlrCbfcMetric
	// HasCbfcTxCfUpdateDropped checks if CbfcTxCfUpdateDropped has been set in UltraEthernetLlrCbfcMetric
	HasCbfcTxCfUpdateDropped() bool
	// CbfcTxCcUpdateType1 returns uint64, set in UltraEthernetLlrCbfcMetric.
	CbfcTxCcUpdateType1() uint64
	// SetCbfcTxCcUpdateType1 assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetCbfcTxCcUpdateType1(value uint64) UltraEthernetLlrCbfcMetric
	// HasCbfcTxCcUpdateType1 checks if CbfcTxCcUpdateType1 has been set in UltraEthernetLlrCbfcMetric
	HasCbfcTxCcUpdateType1() bool
	// CbfcTxCcUpdateType2 returns uint64, set in UltraEthernetLlrCbfcMetric.
	CbfcTxCcUpdateType2() uint64
	// SetCbfcTxCcUpdateType2 assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetCbfcTxCcUpdateType2(value uint64) UltraEthernetLlrCbfcMetric
	// HasCbfcTxCcUpdateType2 checks if CbfcTxCcUpdateType2 has been set in UltraEthernetLlrCbfcMetric
	HasCbfcTxCcUpdateType2() bool
	// CbfcRxCfUpdateCtlOs returns uint64, set in UltraEthernetLlrCbfcMetric.
	CbfcRxCfUpdateCtlOs() uint64
	// SetCbfcRxCfUpdateCtlOs assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetCbfcRxCfUpdateCtlOs(value uint64) UltraEthernetLlrCbfcMetric
	// HasCbfcRxCfUpdateCtlOs checks if CbfcRxCfUpdateCtlOs has been set in UltraEthernetLlrCbfcMetric
	HasCbfcRxCfUpdateCtlOs() bool
	// CbfcRxCfUpdateDropped returns uint64, set in UltraEthernetLlrCbfcMetric.
	CbfcRxCfUpdateDropped() uint64
	// SetCbfcRxCfUpdateDropped assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetCbfcRxCfUpdateDropped(value uint64) UltraEthernetLlrCbfcMetric
	// HasCbfcRxCfUpdateDropped checks if CbfcRxCfUpdateDropped has been set in UltraEthernetLlrCbfcMetric
	HasCbfcRxCfUpdateDropped() bool
	// CbfcRxCfUpdateCtlOsSpacingMin returns uint64, set in UltraEthernetLlrCbfcMetric.
	CbfcRxCfUpdateCtlOsSpacingMin() uint64
	// SetCbfcRxCfUpdateCtlOsSpacingMin assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetCbfcRxCfUpdateCtlOsSpacingMin(value uint64) UltraEthernetLlrCbfcMetric
	// HasCbfcRxCfUpdateCtlOsSpacingMin checks if CbfcRxCfUpdateCtlOsSpacingMin has been set in UltraEthernetLlrCbfcMetric
	HasCbfcRxCfUpdateCtlOsSpacingMin() bool
	// CbfcRxCfUpdateCtlOsSpacingError returns uint64, set in UltraEthernetLlrCbfcMetric.
	CbfcRxCfUpdateCtlOsSpacingError() uint64
	// SetCbfcRxCfUpdateCtlOsSpacingError assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetCbfcRxCfUpdateCtlOsSpacingError(value uint64) UltraEthernetLlrCbfcMetric
	// HasCbfcRxCfUpdateCtlOsSpacingError checks if CbfcRxCfUpdateCtlOsSpacingError has been set in UltraEthernetLlrCbfcMetric
	HasCbfcRxCfUpdateCtlOsSpacingError() bool
	// CbfcRxCcUpdateType1 returns uint64, set in UltraEthernetLlrCbfcMetric.
	CbfcRxCcUpdateType1() uint64
	// SetCbfcRxCcUpdateType1 assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetCbfcRxCcUpdateType1(value uint64) UltraEthernetLlrCbfcMetric
	// HasCbfcRxCcUpdateType1 checks if CbfcRxCcUpdateType1 has been set in UltraEthernetLlrCbfcMetric
	HasCbfcRxCcUpdateType1() bool
	// CbfcRxCcUpdateType2 returns uint64, set in UltraEthernetLlrCbfcMetric.
	CbfcRxCcUpdateType2() uint64
	// SetCbfcRxCcUpdateType2 assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetCbfcRxCcUpdateType2(value uint64) UltraEthernetLlrCbfcMetric
	// HasCbfcRxCcUpdateType2 checks if CbfcRxCcUpdateType2 has been set in UltraEthernetLlrCbfcMetric
	HasCbfcRxCcUpdateType2() bool
	// CbfcRxCcUpdateSpacingMin returns uint64, set in UltraEthernetLlrCbfcMetric.
	CbfcRxCcUpdateSpacingMin() uint64
	// SetCbfcRxCcUpdateSpacingMin assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetCbfcRxCcUpdateSpacingMin(value uint64) UltraEthernetLlrCbfcMetric
	// HasCbfcRxCcUpdateSpacingMin checks if CbfcRxCcUpdateSpacingMin has been set in UltraEthernetLlrCbfcMetric
	HasCbfcRxCcUpdateSpacingMin() bool
	// CbfcRxCcUpdateSpacingMinError returns uint64, set in UltraEthernetLlrCbfcMetric.
	CbfcRxCcUpdateSpacingMinError() uint64
	// SetCbfcRxCcUpdateSpacingMinError assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetCbfcRxCcUpdateSpacingMinError(value uint64) UltraEthernetLlrCbfcMetric
	// HasCbfcRxCcUpdateSpacingMinError checks if CbfcRxCcUpdateSpacingMinError has been set in UltraEthernetLlrCbfcMetric
	HasCbfcRxCcUpdateSpacingMinError() bool
	// CbfcRxCcUpdateSpacingMax returns uint64, set in UltraEthernetLlrCbfcMetric.
	CbfcRxCcUpdateSpacingMax() uint64
	// SetCbfcRxCcUpdateSpacingMax assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetCbfcRxCcUpdateSpacingMax(value uint64) UltraEthernetLlrCbfcMetric
	// HasCbfcRxCcUpdateSpacingMax checks if CbfcRxCcUpdateSpacingMax has been set in UltraEthernetLlrCbfcMetric
	HasCbfcRxCcUpdateSpacingMax() bool
	// CbfcRxCcUpdateSpacingMaxError returns uint64, set in UltraEthernetLlrCbfcMetric.
	CbfcRxCcUpdateSpacingMaxError() uint64
	// SetCbfcRxCcUpdateSpacingMaxError assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetCbfcRxCcUpdateSpacingMaxError(value uint64) UltraEthernetLlrCbfcMetric
	// HasCbfcRxCcUpdateSpacingMaxError checks if CbfcRxCcUpdateSpacingMaxError has been set in UltraEthernetLlrCbfcMetric
	HasCbfcRxCcUpdateSpacingMaxError() bool
	// TxAckCtlOsDropped returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxAckCtlOsDropped() uint64
	// SetTxAckCtlOsDropped assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxAckCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxAckCtlOsDropped checks if TxAckCtlOsDropped has been set in UltraEthernetLlrCbfcMetric
	HasTxAckCtlOsDropped() bool
	// TxNackCtlOsDropped returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxNackCtlOsDropped() uint64
	// SetTxNackCtlOsDropped assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxNackCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxNackCtlOsDropped checks if TxNackCtlOsDropped has been set in UltraEthernetLlrCbfcMetric
	HasTxNackCtlOsDropped() bool
	// TxInitCtlOsDropped returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxInitCtlOsDropped() uint64
	// SetTxInitCtlOsDropped assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxInitCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxInitCtlOsDropped checks if TxInitCtlOsDropped has been set in UltraEthernetLlrCbfcMetric
	HasTxInitCtlOsDropped() bool
	// TxInitEchoCtlOsDropped returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxInitEchoCtlOsDropped() uint64
	// SetTxInitEchoCtlOsDropped assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxInitEchoCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxInitEchoCtlOsDropped checks if TxInitEchoCtlOsDropped has been set in UltraEthernetLlrCbfcMetric
	HasTxInitEchoCtlOsDropped() bool
	// TxAckLastSeq returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxAckLastSeq() uint64
	// SetTxAckLastSeq assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxAckLastSeq(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxAckLastSeq checks if TxAckLastSeq has been set in UltraEthernetLlrCbfcMetric
	HasTxAckLastSeq() bool
	// TxNackLastSeq returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxNackLastSeq() uint64
	// SetTxNackLastSeq assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxNackLastSeq(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxNackLastSeq checks if TxNackLastSeq has been set in UltraEthernetLlrCbfcMetric
	HasTxNackLastSeq() bool
	// TxInitLastSeq returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxInitLastSeq() uint64
	// SetTxInitLastSeq assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxInitLastSeq(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxInitLastSeq checks if TxInitLastSeq has been set in UltraEthernetLlrCbfcMetric
	HasTxInitLastSeq() bool
	// TxInitEchoLastSeq returns uint64, set in UltraEthernetLlrCbfcMetric.
	TxInitEchoLastSeq() uint64
	// SetTxInitEchoLastSeq assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetTxInitEchoLastSeq(value uint64) UltraEthernetLlrCbfcMetric
	// HasTxInitEchoLastSeq checks if TxInitEchoLastSeq has been set in UltraEthernetLlrCbfcMetric
	HasTxInitEchoLastSeq() bool
	// RxAckSeq returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxAckSeq() uint64
	// SetRxAckSeq assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxAckSeq(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxAckSeq checks if RxAckSeq has been set in UltraEthernetLlrCbfcMetric
	HasRxAckSeq() bool
	// RxNackSeq returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxNackSeq() uint64
	// SetRxNackSeq assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxNackSeq(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxNackSeq checks if RxNackSeq has been set in UltraEthernetLlrCbfcMetric
	HasRxNackSeq() bool
	// RxInitSeq returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxInitSeq() uint64
	// SetRxInitSeq assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxInitSeq(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxInitSeq checks if RxInitSeq has been set in UltraEthernetLlrCbfcMetric
	HasRxInitSeq() bool
	// RxInitEchoSeq returns uint64, set in UltraEthernetLlrCbfcMetric.
	RxInitEchoSeq() uint64
	// SetRxInitEchoSeq assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetRxInitEchoSeq(value uint64) UltraEthernetLlrCbfcMetric
	// HasRxInitEchoSeq checks if RxInitEchoSeq has been set in UltraEthernetLlrCbfcMetric
	HasRxInitEchoSeq() bool
	// InitComplete returns uint64, set in UltraEthernetLlrCbfcMetric.
	InitComplete() uint64
	// SetInitComplete assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetInitComplete(value uint64) UltraEthernetLlrCbfcMetric
	// HasInitComplete checks if InitComplete has been set in UltraEthernetLlrCbfcMetric
	HasInitComplete() bool
	// ReplayedNack returns uint64, set in UltraEthernetLlrCbfcMetric.
	ReplayedNack() uint64
	// SetReplayedNack assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetReplayedNack(value uint64) UltraEthernetLlrCbfcMetric
	// HasReplayedNack checks if ReplayedNack has been set in UltraEthernetLlrCbfcMetric
	HasReplayedNack() bool
	// ReplayTimerExpired returns uint64, set in UltraEthernetLlrCbfcMetric.
	ReplayTimerExpired() uint64
	// SetReplayTimerExpired assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetReplayTimerExpired(value uint64) UltraEthernetLlrCbfcMetric
	// HasReplayTimerExpired checks if ReplayTimerExpired has been set in UltraEthernetLlrCbfcMetric
	HasReplayTimerExpired() bool
	// FlushPcsLostStatusTimerExpired returns uint64, set in UltraEthernetLlrCbfcMetric.
	FlushPcsLostStatusTimerExpired() uint64
	// SetFlushPcsLostStatusTimerExpired assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetFlushPcsLostStatusTimerExpired(value uint64) UltraEthernetLlrCbfcMetric
	// HasFlushPcsLostStatusTimerExpired checks if FlushPcsLostStatusTimerExpired has been set in UltraEthernetLlrCbfcMetric
	HasFlushPcsLostStatusTimerExpired() bool
	// FlushDataAgeTimerExpired returns uint64, set in UltraEthernetLlrCbfcMetric.
	FlushDataAgeTimerExpired() uint64
	// SetFlushDataAgeTimerExpired assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetFlushDataAgeTimerExpired(value uint64) UltraEthernetLlrCbfcMetric
	// HasFlushDataAgeTimerExpired checks if FlushDataAgeTimerExpired has been set in UltraEthernetLlrCbfcMetric
	HasFlushDataAgeTimerExpired() bool
	// FlushReplayCountMaxReached returns uint64, set in UltraEthernetLlrCbfcMetric.
	FlushReplayCountMaxReached() uint64
	// SetFlushReplayCountMaxReached assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetFlushReplayCountMaxReached(value uint64) UltraEthernetLlrCbfcMetric
	// HasFlushReplayCountMaxReached checks if FlushReplayCountMaxReached has been set in UltraEthernetLlrCbfcMetric
	HasFlushReplayCountMaxReached() bool
	// ReInitFromFlush returns uint64, set in UltraEthernetLlrCbfcMetric.
	ReInitFromFlush() uint64
	// SetReInitFromFlush assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetReInitFromFlush(value uint64) UltraEthernetLlrCbfcMetric
	// HasReInitFromFlush checks if ReInitFromFlush has been set in UltraEthernetLlrCbfcMetric
	HasReInitFromFlush() bool
	// WindowError returns uint64, set in UltraEthernetLlrCbfcMetric.
	WindowError() uint64
	// SetWindowError assigns uint64 provided by user to UltraEthernetLlrCbfcMetric
	SetWindowError(value uint64) UltraEthernetLlrCbfcMetric
	// HasWindowError checks if WindowError has been set in UltraEthernetLlrCbfcMetric
	HasWindowError() bool
}

// The name of the port.
// PortName returns a string
func (obj *ultraEthernetLlrCbfcMetric) PortName() string {

	return *obj.obj.PortName

}

// The name of the port.
// PortName returns a string
func (obj *ultraEthernetLlrCbfcMetric) HasPortName() bool {
	return obj.obj.PortName != nil
}

// The name of the port.
// SetPortName sets the string value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetPortName(value string) UltraEthernetLlrCbfcMetric {

	obj.obj.PortName = &value
	return obj
}

type UltraEthernetLlrCbfcMetricLlrModeLocalEnum string

// Enum of LlrModeLocal on UltraEthernetLlrCbfcMetric
var UltraEthernetLlrCbfcMetricLlrModeLocal = struct {
	OFF UltraEthernetLlrCbfcMetricLlrModeLocalEnum
	ON  UltraEthernetLlrCbfcMetricLlrModeLocalEnum
}{
	OFF: UltraEthernetLlrCbfcMetricLlrModeLocalEnum("off"),
	ON:  UltraEthernetLlrCbfcMetricLlrModeLocalEnum("on"),
}

func (obj *ultraEthernetLlrCbfcMetric) LlrModeLocal() UltraEthernetLlrCbfcMetricLlrModeLocalEnum {
	return UltraEthernetLlrCbfcMetricLlrModeLocalEnum(obj.obj.LlrModeLocal.Enum().String())
}

// The current LLR local mode (receive) reported by the device.
// LlrModeLocal returns a string
func (obj *ultraEthernetLlrCbfcMetric) HasLlrModeLocal() bool {
	return obj.obj.LlrModeLocal != nil
}

func (obj *ultraEthernetLlrCbfcMetric) SetLlrModeLocal(value UltraEthernetLlrCbfcMetricLlrModeLocalEnum) UltraEthernetLlrCbfcMetric {
	intValue, ok := otg.UltraEthernetLlrCbfcMetric_LlrModeLocal_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetLlrCbfcMetricLlrModeLocalEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetLlrCbfcMetric_LlrModeLocal_Enum(intValue)
	obj.obj.LlrModeLocal = &enumValue

	return obj
}

type UltraEthernetLlrCbfcMetricLlrModeRemoteEnum string

// Enum of LlrModeRemote on UltraEthernetLlrCbfcMetric
var UltraEthernetLlrCbfcMetricLlrModeRemote = struct {
	OFF UltraEthernetLlrCbfcMetricLlrModeRemoteEnum
	ON  UltraEthernetLlrCbfcMetricLlrModeRemoteEnum
}{
	OFF: UltraEthernetLlrCbfcMetricLlrModeRemoteEnum("off"),
	ON:  UltraEthernetLlrCbfcMetricLlrModeRemoteEnum("on"),
}

func (obj *ultraEthernetLlrCbfcMetric) LlrModeRemote() UltraEthernetLlrCbfcMetricLlrModeRemoteEnum {
	return UltraEthernetLlrCbfcMetricLlrModeRemoteEnum(obj.obj.LlrModeRemote.Enum().String())
}

// The current LLR remote mode (transmit) reported by the device.
// LlrModeRemote returns a string
func (obj *ultraEthernetLlrCbfcMetric) HasLlrModeRemote() bool {
	return obj.obj.LlrModeRemote != nil
}

func (obj *ultraEthernetLlrCbfcMetric) SetLlrModeRemote(value UltraEthernetLlrCbfcMetricLlrModeRemoteEnum) UltraEthernetLlrCbfcMetric {
	intValue, ok := otg.UltraEthernetLlrCbfcMetric_LlrModeRemote_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetLlrCbfcMetricLlrModeRemoteEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetLlrCbfcMetric_LlrModeRemote_Enum(intValue)
	obj.obj.LlrModeRemote = &enumValue

	return obj
}

type UltraEthernetLlrCbfcMetricLlrTransmitStateEnum string

// Enum of LlrTransmitState on UltraEthernetLlrCbfcMetric
var UltraEthernetLlrCbfcMetricLlrTransmitState = struct {
	OFF     UltraEthernetLlrCbfcMetricLlrTransmitStateEnum
	INIT    UltraEthernetLlrCbfcMetricLlrTransmitStateEnum
	ADVANCE UltraEthernetLlrCbfcMetricLlrTransmitStateEnum
	REPLAY  UltraEthernetLlrCbfcMetricLlrTransmitStateEnum
	FLUSH   UltraEthernetLlrCbfcMetricLlrTransmitStateEnum
}{
	OFF:     UltraEthernetLlrCbfcMetricLlrTransmitStateEnum("off"),
	INIT:    UltraEthernetLlrCbfcMetricLlrTransmitStateEnum("init"),
	ADVANCE: UltraEthernetLlrCbfcMetricLlrTransmitStateEnum("advance"),
	REPLAY:  UltraEthernetLlrCbfcMetricLlrTransmitStateEnum("replay"),
	FLUSH:   UltraEthernetLlrCbfcMetricLlrTransmitStateEnum("flush"),
}

func (obj *ultraEthernetLlrCbfcMetric) LlrTransmitState() UltraEthernetLlrCbfcMetricLlrTransmitStateEnum {
	return UltraEthernetLlrCbfcMetricLlrTransmitStateEnum(obj.obj.LlrTransmitState.Enum().String())
}

// The current LLR remote transmit state machine value.
// LlrTransmitState returns a string
func (obj *ultraEthernetLlrCbfcMetric) HasLlrTransmitState() bool {
	return obj.obj.LlrTransmitState != nil
}

func (obj *ultraEthernetLlrCbfcMetric) SetLlrTransmitState(value UltraEthernetLlrCbfcMetricLlrTransmitStateEnum) UltraEthernetLlrCbfcMetric {
	intValue, ok := otg.UltraEthernetLlrCbfcMetric_LlrTransmitState_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetLlrCbfcMetricLlrTransmitStateEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetLlrCbfcMetric_LlrTransmitState_Enum(intValue)
	obj.obj.LlrTransmitState = &enumValue

	return obj
}

type UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum string

// Enum of LlrAckNackTransmitState on UltraEthernetLlrCbfcMetric
var UltraEthernetLlrCbfcMetricLlrAckNackTransmitState = struct {
	OFF       UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum
	SEND_ACKS UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum
	SEND_NACK UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum
	NACK_SENT UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum
}{
	OFF:       UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum("off"),
	SEND_ACKS: UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum("send_acks"),
	SEND_NACK: UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum("send_nack"),
	NACK_SENT: UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum("nack_sent"),
}

func (obj *ultraEthernetLlrCbfcMetric) LlrAckNackTransmitState() UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum {
	return UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum(obj.obj.LlrAckNackTransmitState.Enum().String())
}

// The current LLR ACK/NACK transmit state machine value.
// LlrAckNackTransmitState returns a string
func (obj *ultraEthernetLlrCbfcMetric) HasLlrAckNackTransmitState() bool {
	return obj.obj.LlrAckNackTransmitState != nil
}

func (obj *ultraEthernetLlrCbfcMetric) SetLlrAckNackTransmitState(value UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum) UltraEthernetLlrCbfcMetric {
	intValue, ok := otg.UltraEthernetLlrCbfcMetric_LlrAckNackTransmitState_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetLlrCbfcMetricLlrAckNackTransmitStateEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetLlrCbfcMetric_LlrAckNackTransmitState_Enum(intValue)
	obj.obj.LlrAckNackTransmitState = &enumValue

	return obj
}

// The measured round trip time, in nanoseconds, of the LLR_INIT control ordered set handshake. Measured only when the LLR init_data choice is timestamp.
// RoundTripTimeNs returns a float64
func (obj *ultraEthernetLlrCbfcMetric) RoundTripTimeNs() float64 {

	return *obj.obj.RoundTripTimeNs

}

// The measured round trip time, in nanoseconds, of the LLR_INIT control ordered set handshake. Measured only when the LLR init_data choice is timestamp.
// RoundTripTimeNs returns a float64
func (obj *ultraEthernetLlrCbfcMetric) HasRoundTripTimeNs() bool {
	return obj.obj.RoundTripTimeNs != nil
}

// The measured round trip time, in nanoseconds, of the LLR_INIT control ordered set handshake. Measured only when the LLR init_data choice is timestamp.
// SetRoundTripTimeNs sets the float64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRoundTripTimeNs(value float64) UltraEthernetLlrCbfcMetric {

	obj.obj.RoundTripTimeNs = &value
	return obj
}

// Indicates whether the round_trip_time_ns measurement is currently valid.
// RoundTripTimeValid returns a bool
func (obj *ultraEthernetLlrCbfcMetric) RoundTripTimeValid() bool {

	return *obj.obj.RoundTripTimeValid

}

// Indicates whether the round_trip_time_ns measurement is currently valid.
// RoundTripTimeValid returns a bool
func (obj *ultraEthernetLlrCbfcMetric) HasRoundTripTimeValid() bool {
	return obj.obj.RoundTripTimeValid != nil
}

// Indicates whether the round_trip_time_ns measurement is currently valid.
// SetRoundTripTimeValid sets the bool value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRoundTripTimeValid(value bool) UltraEthernetLlrCbfcMetric {

	obj.obj.RoundTripTimeValid = &value
	return obj
}

// The mean time, in seconds, between PHY errors.
// MeanTimeBetweenPhyErrors returns a float64
func (obj *ultraEthernetLlrCbfcMetric) MeanTimeBetweenPhyErrors() float64 {

	return *obj.obj.MeanTimeBetweenPhyErrors

}

// The mean time, in seconds, between PHY errors.
// MeanTimeBetweenPhyErrors returns a float64
func (obj *ultraEthernetLlrCbfcMetric) HasMeanTimeBetweenPhyErrors() bool {
	return obj.obj.MeanTimeBetweenPhyErrors != nil
}

// The mean time, in seconds, between PHY errors.
// SetMeanTimeBetweenPhyErrors sets the float64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetMeanTimeBetweenPhyErrors(value float64) UltraEthernetLlrCbfcMetric {

	obj.obj.MeanTimeBetweenPhyErrors = &value
	return obj
}

// Number of LLR_INIT control ordered sets transmitted.
// TxInitCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxInitCtlOs() uint64 {

	return *obj.obj.TxInitCtlOs

}

// Number of LLR_INIT control ordered sets transmitted.
// TxInitCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxInitCtlOs() bool {
	return obj.obj.TxInitCtlOs != nil
}

// Number of LLR_INIT control ordered sets transmitted.
// SetTxInitCtlOs sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxInitCtlOs(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxInitCtlOs = &value
	return obj
}

// Number of LLR_INIT_ECHO control ordered sets transmitted.
// TxInitEchoCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxInitEchoCtlOs() uint64 {

	return *obj.obj.TxInitEchoCtlOs

}

// Number of LLR_INIT_ECHO control ordered sets transmitted.
// TxInitEchoCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxInitEchoCtlOs() bool {
	return obj.obj.TxInitEchoCtlOs != nil
}

// Number of LLR_INIT_ECHO control ordered sets transmitted.
// SetTxInitEchoCtlOs sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxInitEchoCtlOs(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxInitEchoCtlOs = &value
	return obj
}

// Number of LLR_ACK control ordered sets transmitted.
// TxAckCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxAckCtlOs() uint64 {

	return *obj.obj.TxAckCtlOs

}

// Number of LLR_ACK control ordered sets transmitted.
// TxAckCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxAckCtlOs() bool {
	return obj.obj.TxAckCtlOs != nil
}

// Number of LLR_ACK control ordered sets transmitted.
// SetTxAckCtlOs sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxAckCtlOs(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxAckCtlOs = &value
	return obj
}

// Number of LLR_NACK control ordered sets transmitted.
// TxNackCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxNackCtlOs() uint64 {

	return *obj.obj.TxNackCtlOs

}

// Number of LLR_NACK control ordered sets transmitted.
// TxNackCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxNackCtlOs() bool {
	return obj.obj.TxNackCtlOs != nil
}

// Number of LLR_NACK control ordered sets transmitted.
// SetTxNackCtlOs sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxNackCtlOs(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxNackCtlOs = &value
	return obj
}

// Number of LLR-eligible frames discarded by the LLR transmitter while in the INIT or FLUSH state with a discard behavior.
// TxDiscard returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxDiscard() uint64 {

	return *obj.obj.TxDiscard

}

// Number of LLR-eligible frames discarded by the LLR transmitter while in the INIT or FLUSH state with a discard behavior.
// TxDiscard returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxDiscard() bool {
	return obj.obj.TxDiscard != nil
}

// Number of LLR-eligible frames discarded by the LLR transmitter while in the INIT or FLUSH state with a discard behavior.
// SetTxDiscard sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxDiscard(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxDiscard = &value
	return obj
}

// Number of LLR-eligible frames transmitted with a good FCS.
// TxOk returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxOk() uint64 {

	return *obj.obj.TxOk

}

// Number of LLR-eligible frames transmitted with a good FCS.
// TxOk returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxOk() bool {
	return obj.obj.TxOk != nil
}

// Number of LLR-eligible frames transmitted with a good FCS.
// SetTxOk sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxOk(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxOk = &value
	return obj
}

// Number of LLR-eligible frames transmitted with a poisoned FCS.
// TxPoisoned returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxPoisoned() uint64 {

	return *obj.obj.TxPoisoned

}

// Number of LLR-eligible frames transmitted with a poisoned FCS.
// TxPoisoned returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxPoisoned() bool {
	return obj.obj.TxPoisoned != nil
}

// Number of LLR-eligible frames transmitted with a poisoned FCS.
// SetTxPoisoned sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxPoisoned(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxPoisoned = &value
	return obj
}

// Number of times the transmitter completed a replay operation (exited the REPLAY state).
// TxReplayEvent returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxReplayEvent() uint64 {

	return *obj.obj.TxReplayEvent

}

// Number of times the transmitter completed a replay operation (exited the REPLAY state).
// TxReplayEvent returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxReplayEvent() bool {
	return obj.obj.TxReplayEvent != nil
}

// Number of times the transmitter completed a replay operation (exited the REPLAY state).
// SetTxReplayEvent sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxReplayEvent(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxReplayEvent = &value
	return obj
}

// Number of LLR-eligible frames replayed.
// ReplayedPacket returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) ReplayedPacket() uint64 {

	return *obj.obj.ReplayedPacket

}

// Number of LLR-eligible frames replayed.
// ReplayedPacket returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasReplayedPacket() bool {
	return obj.obj.ReplayedPacket != nil
}

// Number of LLR-eligible frames replayed.
// SetReplayedPacket sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetReplayedPacket(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.ReplayedPacket = &value
	return obj
}

// Number of bytes replayed.
// ReplayedByte returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) ReplayedByte() uint64 {

	return *obj.obj.ReplayedByte

}

// Number of bytes replayed.
// ReplayedByte returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasReplayedByte() bool {
	return obj.obj.ReplayedByte != nil
}

// Number of bytes replayed.
// SetReplayedByte sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetReplayedByte(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.ReplayedByte = &value
	return obj
}

// The current LLR transmit sequence number.
// TxSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxSeq() uint64 {

	return *obj.obj.TxSeq

}

// The current LLR transmit sequence number.
// TxSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxSeq() bool {
	return obj.obj.TxSeq != nil
}

// The current LLR transmit sequence number.
// SetTxSeq sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxSeq(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxSeq = &value
	return obj
}

// The current number of unacknowledged transmitted frames.
// TxOutstandingSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxOutstandingSeq() uint64 {

	return *obj.obj.TxOutstandingSeq

}

// The current number of unacknowledged transmitted frames.
// TxOutstandingSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxOutstandingSeq() bool {
	return obj.obj.TxOutstandingSeq != nil
}

// The current number of unacknowledged transmitted frames.
// SetTxOutstandingSeq sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxOutstandingSeq(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxOutstandingSeq = &value
	return obj
}

// Number of LLR_INIT control ordered sets received.
// RxInitCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxInitCtlOs() uint64 {

	return *obj.obj.RxInitCtlOs

}

// Number of LLR_INIT control ordered sets received.
// RxInitCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxInitCtlOs() bool {
	return obj.obj.RxInitCtlOs != nil
}

// Number of LLR_INIT control ordered sets received.
// SetRxInitCtlOs sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxInitCtlOs(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxInitCtlOs = &value
	return obj
}

// Number of LLR_INIT_ECHO control ordered sets received.
// RxInitEchoCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxInitEchoCtlOs() uint64 {

	return *obj.obj.RxInitEchoCtlOs

}

// Number of LLR_INIT_ECHO control ordered sets received.
// RxInitEchoCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxInitEchoCtlOs() bool {
	return obj.obj.RxInitEchoCtlOs != nil
}

// Number of LLR_INIT_ECHO control ordered sets received.
// SetRxInitEchoCtlOs sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxInitEchoCtlOs(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxInitEchoCtlOs = &value
	return obj
}

// Number of LLR_ACK control ordered sets received.
// RxAckCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxAckCtlOs() uint64 {

	return *obj.obj.RxAckCtlOs

}

// Number of LLR_ACK control ordered sets received.
// RxAckCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxAckCtlOs() bool {
	return obj.obj.RxAckCtlOs != nil
}

// Number of LLR_ACK control ordered sets received.
// SetRxAckCtlOs sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxAckCtlOs(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxAckCtlOs = &value
	return obj
}

// Number of LLR_NACK control ordered sets received.
// RxNackCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxNackCtlOs() uint64 {

	return *obj.obj.RxNackCtlOs

}

// Number of LLR_NACK control ordered sets received.
// RxNackCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxNackCtlOs() bool {
	return obj.obj.RxNackCtlOs != nil
}

// Number of LLR_NACK control ordered sets received.
// SetRxNackCtlOs sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxNackCtlOs(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxNackCtlOs = &value
	return obj
}

// Number of LLR_ACK/LLR_NACK control ordered sets received with a sequence number error.
// RxAckNackSeqError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxAckNackSeqError() uint64 {

	return *obj.obj.RxAckNackSeqError

}

// Number of LLR_ACK/LLR_NACK control ordered sets received with a sequence number error.
// RxAckNackSeqError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxAckNackSeqError() bool {
	return obj.obj.RxAckNackSeqError != nil
}

// Number of LLR_ACK/LLR_NACK control ordered sets received with a sequence number error.
// SetRxAckNackSeqError sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxAckNackSeqError(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxAckNackSeqError = &value
	return obj
}

// Number of LLR-eligible frames received with a good FCS.
// RxOk returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxOk() uint64 {

	return *obj.obj.RxOk

}

// Number of LLR-eligible frames received with a good FCS.
// RxOk returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxOk() bool {
	return obj.obj.RxOk != nil
}

// Number of LLR-eligible frames received with a good FCS.
// SetRxOk sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxOk(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxOk = &value
	return obj
}

// Number of LLR-eligible frames received with a poisoned FCS.
// RxPoisoned returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxPoisoned() uint64 {

	return *obj.obj.RxPoisoned

}

// Number of LLR-eligible frames received with a poisoned FCS.
// RxPoisoned returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxPoisoned() bool {
	return obj.obj.RxPoisoned != nil
}

// Number of LLR-eligible frames received with a poisoned FCS.
// SetRxPoisoned sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxPoisoned(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxPoisoned = &value
	return obj
}

// Number of LLR-eligible frames received with a bad FCS.
// RxBad returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxBad() uint64 {

	return *obj.obj.RxBad

}

// Number of LLR-eligible frames received with a bad FCS.
// RxBad returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxBad() bool {
	return obj.obj.RxBad != nil
}

// Number of LLR-eligible frames received with a bad FCS.
// SetRxBad sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxBad(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxBad = &value
	return obj
}

// Number of LLR-eligible frames received with a good FCS that had the expected sequence number.
// RxExpectedSeqGood returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxExpectedSeqGood() uint64 {

	return *obj.obj.RxExpectedSeqGood

}

// Number of LLR-eligible frames received with a good FCS that had the expected sequence number.
// RxExpectedSeqGood returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxExpectedSeqGood() bool {
	return obj.obj.RxExpectedSeqGood != nil
}

// Number of LLR-eligible frames received with a good FCS that had the expected sequence number.
// SetRxExpectedSeqGood sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxExpectedSeqGood(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxExpectedSeqGood = &value
	return obj
}

// Number of LLR-eligible frames received with a poisoned FCS that had the expected sequence number.
// RxExpectedSeqPoisoned returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxExpectedSeqPoisoned() uint64 {

	return *obj.obj.RxExpectedSeqPoisoned

}

// Number of LLR-eligible frames received with a poisoned FCS that had the expected sequence number.
// RxExpectedSeqPoisoned returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxExpectedSeqPoisoned() bool {
	return obj.obj.RxExpectedSeqPoisoned != nil
}

// Number of LLR-eligible frames received with a poisoned FCS that had the expected sequence number.
// SetRxExpectedSeqPoisoned sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxExpectedSeqPoisoned(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxExpectedSeqPoisoned = &value
	return obj
}

// Number of LLR-eligible frames received with a bad FCS that had the expected sequence number.
// RxExpectedSeqBad returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxExpectedSeqBad() uint64 {

	return *obj.obj.RxExpectedSeqBad

}

// Number of LLR-eligible frames received with a bad FCS that had the expected sequence number.
// RxExpectedSeqBad returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxExpectedSeqBad() bool {
	return obj.obj.RxExpectedSeqBad != nil
}

// Number of LLR-eligible frames received with a bad FCS that had the expected sequence number.
// SetRxExpectedSeqBad sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxExpectedSeqBad(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxExpectedSeqBad = &value
	return obj
}

// Number of LLR-eligible frames received that indicated a missing frame in the sequence.
// RxMissingSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxMissingSeq() uint64 {

	return *obj.obj.RxMissingSeq

}

// Number of LLR-eligible frames received that indicated a missing frame in the sequence.
// RxMissingSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxMissingSeq() bool {
	return obj.obj.RxMissingSeq != nil
}

// Number of LLR-eligible frames received that indicated a missing frame in the sequence.
// SetRxMissingSeq sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxMissingSeq(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxMissingSeq = &value
	return obj
}

// Number of LLR-eligible frames received that had a duplicate sequence number.
// RxDuplicateSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxDuplicateSeq() uint64 {

	return *obj.obj.RxDuplicateSeq

}

// Number of LLR-eligible frames received that had a duplicate sequence number.
// RxDuplicateSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxDuplicateSeq() bool {
	return obj.obj.RxDuplicateSeq != nil
}

// Number of LLR-eligible frames received that had a duplicate sequence number.
// SetRxDuplicateSeq sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxDuplicateSeq(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxDuplicateSeq = &value
	return obj
}

// Number of times the receiver has detected the start of a replay.
// RxReplay returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxReplay() uint64 {

	return *obj.obj.RxReplay

}

// Number of times the receiver has detected the start of a replay.
// RxReplay returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxReplay() bool {
	return obj.obj.RxReplay != nil
}

// Number of times the receiver has detected the start of a replay.
// SetRxReplay sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxReplay(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxReplay = &value
	return obj
}

// The current expected LLR receive sequence number.
// RxNextSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxNextSeq() uint64 {

	return *obj.obj.RxNextSeq

}

// The current expected LLR receive sequence number.
// RxNextSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxNextSeq() bool {
	return obj.obj.RxNextSeq != nil
}

// The current expected LLR receive sequence number.
// SetRxNextSeq sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxNextSeq(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxNextSeq = &value
	return obj
}

// The minimum observed spacing between received LLR_INIT control ordered sets.
// LlrInitCtlOsSpacingMin returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) LlrInitCtlOsSpacingMin() uint64 {

	return *obj.obj.LlrInitCtlOsSpacingMin

}

// The minimum observed spacing between received LLR_INIT control ordered sets.
// LlrInitCtlOsSpacingMin returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasLlrInitCtlOsSpacingMin() bool {
	return obj.obj.LlrInitCtlOsSpacingMin != nil
}

// The minimum observed spacing between received LLR_INIT control ordered sets.
// SetLlrInitCtlOsSpacingMin sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetLlrInitCtlOsSpacingMin(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.LlrInitCtlOsSpacingMin = &value
	return obj
}

// Number of received LLR_INIT control ordered set minimum spacing violations.
// LlrInitCtlOsSpacingError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) LlrInitCtlOsSpacingError() uint64 {

	return *obj.obj.LlrInitCtlOsSpacingError

}

// Number of received LLR_INIT control ordered set minimum spacing violations.
// LlrInitCtlOsSpacingError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasLlrInitCtlOsSpacingError() bool {
	return obj.obj.LlrInitCtlOsSpacingError != nil
}

// Number of received LLR_INIT control ordered set minimum spacing violations.
// SetLlrInitCtlOsSpacingError sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetLlrInitCtlOsSpacingError(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.LlrInitCtlOsSpacingError = &value
	return obj
}

// The minimum observed spacing between received LLR_ACK/LLR_NACK control ordered sets.
// LlrAckNackCtlOsSpacingMin returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) LlrAckNackCtlOsSpacingMin() uint64 {

	return *obj.obj.LlrAckNackCtlOsSpacingMin

}

// The minimum observed spacing between received LLR_ACK/LLR_NACK control ordered sets.
// LlrAckNackCtlOsSpacingMin returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasLlrAckNackCtlOsSpacingMin() bool {
	return obj.obj.LlrAckNackCtlOsSpacingMin != nil
}

// The minimum observed spacing between received LLR_ACK/LLR_NACK control ordered sets.
// SetLlrAckNackCtlOsSpacingMin sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetLlrAckNackCtlOsSpacingMin(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.LlrAckNackCtlOsSpacingMin = &value
	return obj
}

// Number of received LLR_ACK/LLR_NACK control ordered set minimum spacing violations.
// LlrAckNackCtlOsSpacingError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) LlrAckNackCtlOsSpacingError() uint64 {

	return *obj.obj.LlrAckNackCtlOsSpacingError

}

// Number of received LLR_ACK/LLR_NACK control ordered set minimum spacing violations.
// LlrAckNackCtlOsSpacingError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasLlrAckNackCtlOsSpacingError() bool {
	return obj.obj.LlrAckNackCtlOsSpacingError != nil
}

// Number of received LLR_ACK/LLR_NACK control ordered set minimum spacing violations.
// SetLlrAckNackCtlOsSpacingError sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetLlrAckNackCtlOsSpacingError(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.LlrAckNackCtlOsSpacingError = &value
	return obj
}

// Number of received LLR_INIT_ECHO control ordered sets whose init sequence did not match the transmit sequence.
// LlrInitEchoInitSeqMismatch returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) LlrInitEchoInitSeqMismatch() uint64 {

	return *obj.obj.LlrInitEchoInitSeqMismatch

}

// Number of received LLR_INIT_ECHO control ordered sets whose init sequence did not match the transmit sequence.
// LlrInitEchoInitSeqMismatch returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasLlrInitEchoInitSeqMismatch() bool {
	return obj.obj.LlrInitEchoInitSeqMismatch != nil
}

// Number of received LLR_INIT_ECHO control ordered sets whose init sequence did not match the transmit sequence.
// SetLlrInitEchoInitSeqMismatch sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetLlrInitEchoInitSeqMismatch(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.LlrInitEchoInitSeqMismatch = &value
	return obj
}

// Number of received LLR_ACK control ordered sets dropped.
// RxAckCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxAckCtlOsDropped() uint64 {

	return *obj.obj.RxAckCtlOsDropped

}

// Number of received LLR_ACK control ordered sets dropped.
// RxAckCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxAckCtlOsDropped() bool {
	return obj.obj.RxAckCtlOsDropped != nil
}

// Number of received LLR_ACK control ordered sets dropped.
// SetRxAckCtlOsDropped sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxAckCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxAckCtlOsDropped = &value
	return obj
}

// Number of received LLR_NACK control ordered sets dropped.
// RxNackCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxNackCtlOsDropped() uint64 {

	return *obj.obj.RxNackCtlOsDropped

}

// Number of received LLR_NACK control ordered sets dropped.
// RxNackCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxNackCtlOsDropped() bool {
	return obj.obj.RxNackCtlOsDropped != nil
}

// Number of received LLR_NACK control ordered sets dropped.
// SetRxNackCtlOsDropped sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxNackCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxNackCtlOsDropped = &value
	return obj
}

// Number of received LLR_INIT control ordered sets dropped.
// RxInitCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxInitCtlOsDropped() uint64 {

	return *obj.obj.RxInitCtlOsDropped

}

// Number of received LLR_INIT control ordered sets dropped.
// RxInitCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxInitCtlOsDropped() bool {
	return obj.obj.RxInitCtlOsDropped != nil
}

// Number of received LLR_INIT control ordered sets dropped.
// SetRxInitCtlOsDropped sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxInitCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxInitCtlOsDropped = &value
	return obj
}

// Number of received LLR_INIT_ECHO control ordered sets dropped.
// RxInitEchoCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxInitEchoCtlOsDropped() uint64 {

	return *obj.obj.RxInitEchoCtlOsDropped

}

// Number of received LLR_INIT_ECHO control ordered sets dropped.
// RxInitEchoCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxInitEchoCtlOsDropped() bool {
	return obj.obj.RxInitEchoCtlOsDropped != nil
}

// Number of received LLR_INIT_ECHO control ordered sets dropped.
// SetRxInitEchoCtlOsDropped sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxInitEchoCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxInitEchoCtlOsDropped = &value
	return obj
}

// Number of received UE control ordered sets with a frame header error.
// UeRxCtlOsFrameHeaderError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) UeRxCtlOsFrameHeaderError() uint64 {

	return *obj.obj.UeRxCtlOsFrameHeaderError

}

// Number of received UE control ordered sets with a frame header error.
// UeRxCtlOsFrameHeaderError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasUeRxCtlOsFrameHeaderError() bool {
	return obj.obj.UeRxCtlOsFrameHeaderError != nil
}

// Number of received UE control ordered sets with a frame header error.
// SetUeRxCtlOsFrameHeaderError sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetUeRxCtlOsFrameHeaderError(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.UeRxCtlOsFrameHeaderError = &value
	return obj
}

// Number of received UE control ordered set intra-frame spacing violations.
// UeRxCtlOsIntraFrameSpacingError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) UeRxCtlOsIntraFrameSpacingError() uint64 {

	return *obj.obj.UeRxCtlOsIntraFrameSpacingError

}

// Number of received UE control ordered set intra-frame spacing violations.
// UeRxCtlOsIntraFrameSpacingError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasUeRxCtlOsIntraFrameSpacingError() bool {
	return obj.obj.UeRxCtlOsIntraFrameSpacingError != nil
}

// Number of received UE control ordered set intra-frame spacing violations.
// SetUeRxCtlOsIntraFrameSpacingError sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetUeRxCtlOsIntraFrameSpacingError(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.UeRxCtlOsIntraFrameSpacingError = &value
	return obj
}

// The minimum observed spacing between received UE control ordered sets.
// UeCtlOsSpacingMin returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) UeCtlOsSpacingMin() uint64 {

	return *obj.obj.UeCtlOsSpacingMin

}

// The minimum observed spacing between received UE control ordered sets.
// UeCtlOsSpacingMin returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasUeCtlOsSpacingMin() bool {
	return obj.obj.UeCtlOsSpacingMin != nil
}

// The minimum observed spacing between received UE control ordered sets.
// SetUeCtlOsSpacingMin sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetUeCtlOsSpacingMin(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.UeCtlOsSpacingMin = &value
	return obj
}

// Number of received UE control ordered set minimum spacing violations.
// UeCtlOsSpacingError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) UeCtlOsSpacingError() uint64 {

	return *obj.obj.UeCtlOsSpacingError

}

// Number of received UE control ordered set minimum spacing violations.
// UeCtlOsSpacingError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasUeCtlOsSpacingError() bool {
	return obj.obj.UeCtlOsSpacingError != nil
}

// Number of received UE control ordered set minimum spacing violations.
// SetUeCtlOsSpacingError sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetUeCtlOsSpacingError(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.UeCtlOsSpacingError = &value
	return obj
}

// Number of CBFC CF_Update control ordered sets transmitted.
// CbfcTxCfUpdateCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) CbfcTxCfUpdateCtlOs() uint64 {

	return *obj.obj.CbfcTxCfUpdateCtlOs

}

// Number of CBFC CF_Update control ordered sets transmitted.
// CbfcTxCfUpdateCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasCbfcTxCfUpdateCtlOs() bool {
	return obj.obj.CbfcTxCfUpdateCtlOs != nil
}

// Number of CBFC CF_Update control ordered sets transmitted.
// SetCbfcTxCfUpdateCtlOs sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetCbfcTxCfUpdateCtlOs(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.CbfcTxCfUpdateCtlOs = &value
	return obj
}

// Number of CBFC CF_Update control ordered sets dropped on transmit.
// CbfcTxCfUpdateDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) CbfcTxCfUpdateDropped() uint64 {

	return *obj.obj.CbfcTxCfUpdateDropped

}

// Number of CBFC CF_Update control ordered sets dropped on transmit.
// CbfcTxCfUpdateDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasCbfcTxCfUpdateDropped() bool {
	return obj.obj.CbfcTxCfUpdateDropped != nil
}

// Number of CBFC CF_Update control ordered sets dropped on transmit.
// SetCbfcTxCfUpdateDropped sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetCbfcTxCfUpdateDropped(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.CbfcTxCfUpdateDropped = &value
	return obj
}

// Number of CBFC CC_Update packets of message type 0x01 (VC 0 to 15) transmitted.
// CbfcTxCcUpdateType1 returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) CbfcTxCcUpdateType1() uint64 {

	return *obj.obj.CbfcTxCcUpdateType_1

}

// Number of CBFC CC_Update packets of message type 0x01 (VC 0 to 15) transmitted.
// CbfcTxCcUpdateType1 returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasCbfcTxCcUpdateType1() bool {
	return obj.obj.CbfcTxCcUpdateType_1 != nil
}

// Number of CBFC CC_Update packets of message type 0x01 (VC 0 to 15) transmitted.
// SetCbfcTxCcUpdateType1 sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetCbfcTxCcUpdateType1(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.CbfcTxCcUpdateType_1 = &value
	return obj
}

// Number of CBFC CC_Update packets of message type 0x02 (VC 16 to 31) transmitted.
// CbfcTxCcUpdateType2 returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) CbfcTxCcUpdateType2() uint64 {

	return *obj.obj.CbfcTxCcUpdateType_2

}

// Number of CBFC CC_Update packets of message type 0x02 (VC 16 to 31) transmitted.
// CbfcTxCcUpdateType2 returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasCbfcTxCcUpdateType2() bool {
	return obj.obj.CbfcTxCcUpdateType_2 != nil
}

// Number of CBFC CC_Update packets of message type 0x02 (VC 16 to 31) transmitted.
// SetCbfcTxCcUpdateType2 sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetCbfcTxCcUpdateType2(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.CbfcTxCcUpdateType_2 = &value
	return obj
}

// Number of CBFC CF_Update control ordered sets received.
// CbfcRxCfUpdateCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) CbfcRxCfUpdateCtlOs() uint64 {

	return *obj.obj.CbfcRxCfUpdateCtlOs

}

// Number of CBFC CF_Update control ordered sets received.
// CbfcRxCfUpdateCtlOs returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasCbfcRxCfUpdateCtlOs() bool {
	return obj.obj.CbfcRxCfUpdateCtlOs != nil
}

// Number of CBFC CF_Update control ordered sets received.
// SetCbfcRxCfUpdateCtlOs sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetCbfcRxCfUpdateCtlOs(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.CbfcRxCfUpdateCtlOs = &value
	return obj
}

// Number of received CBFC CF_Update control ordered sets dropped.
// CbfcRxCfUpdateDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) CbfcRxCfUpdateDropped() uint64 {

	return *obj.obj.CbfcRxCfUpdateDropped

}

// Number of received CBFC CF_Update control ordered sets dropped.
// CbfcRxCfUpdateDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasCbfcRxCfUpdateDropped() bool {
	return obj.obj.CbfcRxCfUpdateDropped != nil
}

// Number of received CBFC CF_Update control ordered sets dropped.
// SetCbfcRxCfUpdateDropped sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetCbfcRxCfUpdateDropped(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.CbfcRxCfUpdateDropped = &value
	return obj
}

// The minimum observed spacing, in bytes, between received CBFC CF_Update control ordered sets.
// CbfcRxCfUpdateCtlOsSpacingMin returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) CbfcRxCfUpdateCtlOsSpacingMin() uint64 {

	return *obj.obj.CbfcRxCfUpdateCtlOsSpacingMin

}

// The minimum observed spacing, in bytes, between received CBFC CF_Update control ordered sets.
// CbfcRxCfUpdateCtlOsSpacingMin returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasCbfcRxCfUpdateCtlOsSpacingMin() bool {
	return obj.obj.CbfcRxCfUpdateCtlOsSpacingMin != nil
}

// The minimum observed spacing, in bytes, between received CBFC CF_Update control ordered sets.
// SetCbfcRxCfUpdateCtlOsSpacingMin sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetCbfcRxCfUpdateCtlOsSpacingMin(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.CbfcRxCfUpdateCtlOsSpacingMin = &value
	return obj
}

// Number of received CBFC CF_Update control ordered set minimum spacing violations (see phy rx_control_ordered_set cf_min_spacing).
// CbfcRxCfUpdateCtlOsSpacingError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) CbfcRxCfUpdateCtlOsSpacingError() uint64 {

	return *obj.obj.CbfcRxCfUpdateCtlOsSpacingError

}

// Number of received CBFC CF_Update control ordered set minimum spacing violations (see phy rx_control_ordered_set cf_min_spacing).
// CbfcRxCfUpdateCtlOsSpacingError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasCbfcRxCfUpdateCtlOsSpacingError() bool {
	return obj.obj.CbfcRxCfUpdateCtlOsSpacingError != nil
}

// Number of received CBFC CF_Update control ordered set minimum spacing violations (see phy rx_control_ordered_set cf_min_spacing).
// SetCbfcRxCfUpdateCtlOsSpacingError sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetCbfcRxCfUpdateCtlOsSpacingError(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.CbfcRxCfUpdateCtlOsSpacingError = &value
	return obj
}

// Number of CBFC CC_Update packets of message type 0x01 (VC 0 to 15) received.
// CbfcRxCcUpdateType1 returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) CbfcRxCcUpdateType1() uint64 {

	return *obj.obj.CbfcRxCcUpdateType_1

}

// Number of CBFC CC_Update packets of message type 0x01 (VC 0 to 15) received.
// CbfcRxCcUpdateType1 returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasCbfcRxCcUpdateType1() bool {
	return obj.obj.CbfcRxCcUpdateType_1 != nil
}

// Number of CBFC CC_Update packets of message type 0x01 (VC 0 to 15) received.
// SetCbfcRxCcUpdateType1 sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetCbfcRxCcUpdateType1(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.CbfcRxCcUpdateType_1 = &value
	return obj
}

// Number of CBFC CC_Update packets of message type 0x02 (VC 16 to 31) received.
// CbfcRxCcUpdateType2 returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) CbfcRxCcUpdateType2() uint64 {

	return *obj.obj.CbfcRxCcUpdateType_2

}

// Number of CBFC CC_Update packets of message type 0x02 (VC 16 to 31) received.
// CbfcRxCcUpdateType2 returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasCbfcRxCcUpdateType2() bool {
	return obj.obj.CbfcRxCcUpdateType_2 != nil
}

// Number of CBFC CC_Update packets of message type 0x02 (VC 16 to 31) received.
// SetCbfcRxCcUpdateType2 sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetCbfcRxCcUpdateType2(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.CbfcRxCcUpdateType_2 = &value
	return obj
}

// The minimum observed interval, in microseconds, between received CBFC CC_Update packets.
// CbfcRxCcUpdateSpacingMin returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) CbfcRxCcUpdateSpacingMin() uint64 {

	return *obj.obj.CbfcRxCcUpdateSpacingMin

}

// The minimum observed interval, in microseconds, between received CBFC CC_Update packets.
// CbfcRxCcUpdateSpacingMin returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasCbfcRxCcUpdateSpacingMin() bool {
	return obj.obj.CbfcRxCcUpdateSpacingMin != nil
}

// The minimum observed interval, in microseconds, between received CBFC CC_Update packets.
// SetCbfcRxCcUpdateSpacingMin sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetCbfcRxCcUpdateSpacingMin(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.CbfcRxCcUpdateSpacingMin = &value
	return obj
}

// Number of received CBFC CC_Update minimum spacing violations (see receiver cc_message cc_min_spacing).
// CbfcRxCcUpdateSpacingMinError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) CbfcRxCcUpdateSpacingMinError() uint64 {

	return *obj.obj.CbfcRxCcUpdateSpacingMinError

}

// Number of received CBFC CC_Update minimum spacing violations (see receiver cc_message cc_min_spacing).
// CbfcRxCcUpdateSpacingMinError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasCbfcRxCcUpdateSpacingMinError() bool {
	return obj.obj.CbfcRxCcUpdateSpacingMinError != nil
}

// Number of received CBFC CC_Update minimum spacing violations (see receiver cc_message cc_min_spacing).
// SetCbfcRxCcUpdateSpacingMinError sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetCbfcRxCcUpdateSpacingMinError(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.CbfcRxCcUpdateSpacingMinError = &value
	return obj
}

// The maximum observed interval, in microseconds, between received CBFC CC_Update packets.
// CbfcRxCcUpdateSpacingMax returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) CbfcRxCcUpdateSpacingMax() uint64 {

	return *obj.obj.CbfcRxCcUpdateSpacingMax

}

// The maximum observed interval, in microseconds, between received CBFC CC_Update packets.
// CbfcRxCcUpdateSpacingMax returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasCbfcRxCcUpdateSpacingMax() bool {
	return obj.obj.CbfcRxCcUpdateSpacingMax != nil
}

// The maximum observed interval, in microseconds, between received CBFC CC_Update packets.
// SetCbfcRxCcUpdateSpacingMax sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetCbfcRxCcUpdateSpacingMax(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.CbfcRxCcUpdateSpacingMax = &value
	return obj
}

// Number of received CBFC CC_Update maximum spacing violations (see receiver cc_message cc_max_spacing).
// CbfcRxCcUpdateSpacingMaxError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) CbfcRxCcUpdateSpacingMaxError() uint64 {

	return *obj.obj.CbfcRxCcUpdateSpacingMaxError

}

// Number of received CBFC CC_Update maximum spacing violations (see receiver cc_message cc_max_spacing).
// CbfcRxCcUpdateSpacingMaxError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasCbfcRxCcUpdateSpacingMaxError() bool {
	return obj.obj.CbfcRxCcUpdateSpacingMaxError != nil
}

// Number of received CBFC CC_Update maximum spacing violations (see receiver cc_message cc_max_spacing).
// SetCbfcRxCcUpdateSpacingMaxError sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetCbfcRxCcUpdateSpacingMaxError(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.CbfcRxCcUpdateSpacingMaxError = &value
	return obj
}

// Number of LLR_ACK control ordered sets dropped on transmit.
// TxAckCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxAckCtlOsDropped() uint64 {

	return *obj.obj.TxAckCtlOsDropped

}

// Number of LLR_ACK control ordered sets dropped on transmit.
// TxAckCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxAckCtlOsDropped() bool {
	return obj.obj.TxAckCtlOsDropped != nil
}

// Number of LLR_ACK control ordered sets dropped on transmit.
// SetTxAckCtlOsDropped sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxAckCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxAckCtlOsDropped = &value
	return obj
}

// Number of LLR_NACK control ordered sets dropped on transmit.
// TxNackCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxNackCtlOsDropped() uint64 {

	return *obj.obj.TxNackCtlOsDropped

}

// Number of LLR_NACK control ordered sets dropped on transmit.
// TxNackCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxNackCtlOsDropped() bool {
	return obj.obj.TxNackCtlOsDropped != nil
}

// Number of LLR_NACK control ordered sets dropped on transmit.
// SetTxNackCtlOsDropped sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxNackCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxNackCtlOsDropped = &value
	return obj
}

// Number of LLR_INIT control ordered sets dropped on transmit.
// TxInitCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxInitCtlOsDropped() uint64 {

	return *obj.obj.TxInitCtlOsDropped

}

// Number of LLR_INIT control ordered sets dropped on transmit.
// TxInitCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxInitCtlOsDropped() bool {
	return obj.obj.TxInitCtlOsDropped != nil
}

// Number of LLR_INIT control ordered sets dropped on transmit.
// SetTxInitCtlOsDropped sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxInitCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxInitCtlOsDropped = &value
	return obj
}

// Number of LLR_INIT_ECHO control ordered sets dropped on transmit.
// TxInitEchoCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxInitEchoCtlOsDropped() uint64 {

	return *obj.obj.TxInitEchoCtlOsDropped

}

// Number of LLR_INIT_ECHO control ordered sets dropped on transmit.
// TxInitEchoCtlOsDropped returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxInitEchoCtlOsDropped() bool {
	return obj.obj.TxInitEchoCtlOsDropped != nil
}

// Number of LLR_INIT_ECHO control ordered sets dropped on transmit.
// SetTxInitEchoCtlOsDropped sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxInitEchoCtlOsDropped(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxInitEchoCtlOsDropped = &value
	return obj
}

// The sequence number carried in the last transmitted LLR_ACK.
// TxAckLastSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxAckLastSeq() uint64 {

	return *obj.obj.TxAckLastSeq

}

// The sequence number carried in the last transmitted LLR_ACK.
// TxAckLastSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxAckLastSeq() bool {
	return obj.obj.TxAckLastSeq != nil
}

// The sequence number carried in the last transmitted LLR_ACK.
// SetTxAckLastSeq sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxAckLastSeq(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxAckLastSeq = &value
	return obj
}

// The sequence number carried in the last transmitted LLR_NACK.
// TxNackLastSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxNackLastSeq() uint64 {

	return *obj.obj.TxNackLastSeq

}

// The sequence number carried in the last transmitted LLR_NACK.
// TxNackLastSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxNackLastSeq() bool {
	return obj.obj.TxNackLastSeq != nil
}

// The sequence number carried in the last transmitted LLR_NACK.
// SetTxNackLastSeq sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxNackLastSeq(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxNackLastSeq = &value
	return obj
}

// The init_seq carried in the last transmitted LLR_INIT.
// TxInitLastSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxInitLastSeq() uint64 {

	return *obj.obj.TxInitLastSeq

}

// The init_seq carried in the last transmitted LLR_INIT.
// TxInitLastSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxInitLastSeq() bool {
	return obj.obj.TxInitLastSeq != nil
}

// The init_seq carried in the last transmitted LLR_INIT.
// SetTxInitLastSeq sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxInitLastSeq(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxInitLastSeq = &value
	return obj
}

// The init_seq carried in the last transmitted LLR_INIT_ECHO.
// TxInitEchoLastSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) TxInitEchoLastSeq() uint64 {

	return *obj.obj.TxInitEchoLastSeq

}

// The init_seq carried in the last transmitted LLR_INIT_ECHO.
// TxInitEchoLastSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasTxInitEchoLastSeq() bool {
	return obj.obj.TxInitEchoLastSeq != nil
}

// The init_seq carried in the last transmitted LLR_INIT_ECHO.
// SetTxInitEchoLastSeq sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetTxInitEchoLastSeq(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.TxInitEchoLastSeq = &value
	return obj
}

// The sequence number carried in the last received LLR_ACK.
// RxAckSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxAckSeq() uint64 {

	return *obj.obj.RxAckSeq

}

// The sequence number carried in the last received LLR_ACK.
// RxAckSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxAckSeq() bool {
	return obj.obj.RxAckSeq != nil
}

// The sequence number carried in the last received LLR_ACK.
// SetRxAckSeq sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxAckSeq(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxAckSeq = &value
	return obj
}

// The sequence number carried in the last received LLR_NACK.
// RxNackSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxNackSeq() uint64 {

	return *obj.obj.RxNackSeq

}

// The sequence number carried in the last received LLR_NACK.
// RxNackSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxNackSeq() bool {
	return obj.obj.RxNackSeq != nil
}

// The sequence number carried in the last received LLR_NACK.
// SetRxNackSeq sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxNackSeq(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxNackSeq = &value
	return obj
}

// The init_seq carried in the last received LLR_INIT.
// RxInitSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxInitSeq() uint64 {

	return *obj.obj.RxInitSeq

}

// The init_seq carried in the last received LLR_INIT.
// RxInitSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxInitSeq() bool {
	return obj.obj.RxInitSeq != nil
}

// The init_seq carried in the last received LLR_INIT.
// SetRxInitSeq sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxInitSeq(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxInitSeq = &value
	return obj
}

// The init_seq carried in the last received LLR_INIT_ECHO.
// RxInitEchoSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) RxInitEchoSeq() uint64 {

	return *obj.obj.RxInitEchoSeq

}

// The init_seq carried in the last received LLR_INIT_ECHO.
// RxInitEchoSeq returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasRxInitEchoSeq() bool {
	return obj.obj.RxInitEchoSeq != nil
}

// The init_seq carried in the last received LLR_INIT_ECHO.
// SetRxInitEchoSeq sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetRxInitEchoSeq(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.RxInitEchoSeq = &value
	return obj
}

// Number of times LLR initialization completed (the transmit state machine left INIT after a matching LLR_INIT_ECHO).
// InitComplete returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) InitComplete() uint64 {

	return *obj.obj.InitComplete

}

// Number of times LLR initialization completed (the transmit state machine left INIT after a matching LLR_INIT_ECHO).
// InitComplete returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasInitComplete() bool {
	return obj.obj.InitComplete != nil
}

// Number of times LLR initialization completed (the transmit state machine left INIT after a matching LLR_INIT_ECHO).
// SetInitComplete sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetInitComplete(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.InitComplete = &value
	return obj
}

// Number of replays started by a received LLR_NACK.
// ReplayedNack returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) ReplayedNack() uint64 {

	return *obj.obj.ReplayedNack

}

// Number of replays started by a received LLR_NACK.
// ReplayedNack returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasReplayedNack() bool {
	return obj.obj.ReplayedNack != nil
}

// Number of replays started by a received LLR_NACK.
// SetReplayedNack sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetReplayedNack(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.ReplayedNack = &value
	return obj
}

// Number of replays started because the replay timer (replay_timer_max) expired.
// ReplayTimerExpired returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) ReplayTimerExpired() uint64 {

	return *obj.obj.ReplayTimerExpired

}

// Number of replays started because the replay timer (replay_timer_max) expired.
// ReplayTimerExpired returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasReplayTimerExpired() bool {
	return obj.obj.ReplayTimerExpired != nil
}

// Number of replays started because the replay timer (replay_timer_max) expired.
// SetReplayTimerExpired sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetReplayTimerExpired(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.ReplayTimerExpired = &value
	return obj
}

// Number of transitions to FLUSH because the PCS lost status timer (pcs_lost_status_timer_max) expired.
// FlushPcsLostStatusTimerExpired returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) FlushPcsLostStatusTimerExpired() uint64 {

	return *obj.obj.FlushPcsLostStatusTimerExpired

}

// Number of transitions to FLUSH because the PCS lost status timer (pcs_lost_status_timer_max) expired.
// FlushPcsLostStatusTimerExpired returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasFlushPcsLostStatusTimerExpired() bool {
	return obj.obj.FlushPcsLostStatusTimerExpired != nil
}

// Number of transitions to FLUSH because the PCS lost status timer (pcs_lost_status_timer_max) expired.
// SetFlushPcsLostStatusTimerExpired sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetFlushPcsLostStatusTimerExpired(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.FlushPcsLostStatusTimerExpired = &value
	return obj
}

// Number of transitions to FLUSH because the data age timer (data_age_timer_max) expired.
// FlushDataAgeTimerExpired returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) FlushDataAgeTimerExpired() uint64 {

	return *obj.obj.FlushDataAgeTimerExpired

}

// Number of transitions to FLUSH because the data age timer (data_age_timer_max) expired.
// FlushDataAgeTimerExpired returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasFlushDataAgeTimerExpired() bool {
	return obj.obj.FlushDataAgeTimerExpired != nil
}

// Number of transitions to FLUSH because the data age timer (data_age_timer_max) expired.
// SetFlushDataAgeTimerExpired sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetFlushDataAgeTimerExpired(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.FlushDataAgeTimerExpired = &value
	return obj
}

// Number of transitions to FLUSH because the replay count reached replay_count_max.
// FlushReplayCountMaxReached returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) FlushReplayCountMaxReached() uint64 {

	return *obj.obj.FlushReplayCountMaxReached

}

// Number of transitions to FLUSH because the replay count reached replay_count_max.
// FlushReplayCountMaxReached returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasFlushReplayCountMaxReached() bool {
	return obj.obj.FlushReplayCountMaxReached != nil
}

// Number of transitions to FLUSH because the replay count reached replay_count_max.
// SetFlushReplayCountMaxReached sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetFlushReplayCountMaxReached(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.FlushReplayCountMaxReached = &value
	return obj
}

// Number of re-initializations from the FLUSH state.
// ReInitFromFlush returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) ReInitFromFlush() uint64 {

	return *obj.obj.ReInitFromFlush

}

// Number of re-initializations from the FLUSH state.
// ReInitFromFlush returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasReInitFromFlush() bool {
	return obj.obj.ReInitFromFlush != nil
}

// Number of re-initializations from the FLUSH state.
// SetReInitFromFlush sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetReInitFromFlush(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.ReInitFromFlush = &value
	return obj
}

// Number of received frames or acknowledgements whose sequence number was outside the valid LLR sequence window.
// WindowError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) WindowError() uint64 {

	return *obj.obj.WindowError

}

// Number of received frames or acknowledgements whose sequence number was outside the valid LLR sequence window.
// WindowError returns a uint64
func (obj *ultraEthernetLlrCbfcMetric) HasWindowError() bool {
	return obj.obj.WindowError != nil
}

// Number of received frames or acknowledgements whose sequence number was outside the valid LLR sequence window.
// SetWindowError sets the uint64 value in the UltraEthernetLlrCbfcMetric object
func (obj *ultraEthernetLlrCbfcMetric) SetWindowError(value uint64) UltraEthernetLlrCbfcMetric {

	obj.obj.WindowError = &value
	return obj
}

func (obj *ultraEthernetLlrCbfcMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *ultraEthernetLlrCbfcMetric) setDefault() {

}
