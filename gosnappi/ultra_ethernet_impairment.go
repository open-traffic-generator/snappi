package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetImpairment *****
type ultraEthernetImpairment struct {
	validation
	obj                                     *otg.UltraEthernetImpairment
	marshaller                              marshalUltraEthernetImpairment
	unMarshaller                            unMarshalUltraEthernetImpairment
	llrFrameSequenceJumpHolder              UltraEthernetImpairmentLlrFrameSequenceJump
	llrFrameCrcErrorHolder                  UltraEthernetImpairmentLlrFrameCrcError
	llrPoisonedCrcErrorHolder               UltraEthernetImpairmentLlrPoisonedCrcError
	llrInitEchoIncorrectContentHolder       UltraEthernetImpairmentLlrInitEchoIncorrectContent
	llrGenerateNackHolder                   UltraEthernetImpairmentLlrGenerateNack
	llrAckNackIncorrectSequenceNumberHolder UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	llrAckSequenceFreezeHolder              UltraEthernetImpairmentLlrAckSequenceFreeze
	llrTxForceReplayHolder                  UltraEthernetImpairmentLlrTxForceReplay
	txCtlOsDropHolder                       UltraEthernetImpairmentCtlOsDrop
	rxCtlOsDropHolder                       UltraEthernetImpairmentCtlOsDrop
	txCtlOsDelayHolder                      UltraEthernetImpairmentTxCtlOsDelay
}

func NewUltraEthernetImpairment() UltraEthernetImpairment {
	obj := ultraEthernetImpairment{obj: &otg.UltraEthernetImpairment{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetImpairment) msg() *otg.UltraEthernetImpairment {
	return obj.obj
}

func (obj *ultraEthernetImpairment) setMsg(msg *otg.UltraEthernetImpairment) UltraEthernetImpairment {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetImpairment struct {
	obj *ultraEthernetImpairment
}

type marshalUltraEthernetImpairment interface {
	// ToProto marshals UltraEthernetImpairment to protobuf object *otg.UltraEthernetImpairment
	ToProto() (*otg.UltraEthernetImpairment, error)
	// ToPbText marshals UltraEthernetImpairment to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetImpairment to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetImpairment to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetImpairment struct {
	obj *ultraEthernetImpairment
}

type unMarshalUltraEthernetImpairment interface {
	// FromProto unmarshals UltraEthernetImpairment from protobuf object *otg.UltraEthernetImpairment
	FromProto(msg *otg.UltraEthernetImpairment) (UltraEthernetImpairment, error)
	// FromPbText unmarshals UltraEthernetImpairment from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetImpairment from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetImpairment from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetImpairment) Marshal() marshalUltraEthernetImpairment {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetImpairment{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetImpairment) Unmarshal() unMarshalUltraEthernetImpairment {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetImpairment{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetImpairment) ToProto() (*otg.UltraEthernetImpairment, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetImpairment) FromProto(msg *otg.UltraEthernetImpairment) (UltraEthernetImpairment, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetImpairment) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetImpairment) FromPbText(value string) error {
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

func (m *marshalultraEthernetImpairment) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetImpairment) FromYaml(value string) error {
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

func (m *marshalultraEthernetImpairment) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetImpairment) FromJson(value string) error {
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

func (obj *ultraEthernetImpairment) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairment) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairment) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetImpairment) Clone() (UltraEthernetImpairment, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetImpairment()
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

func (obj *ultraEthernetImpairment) setNil() {
	obj.llrFrameSequenceJumpHolder = nil
	obj.llrFrameCrcErrorHolder = nil
	obj.llrPoisonedCrcErrorHolder = nil
	obj.llrInitEchoIncorrectContentHolder = nil
	obj.llrGenerateNackHolder = nil
	obj.llrAckNackIncorrectSequenceNumberHolder = nil
	obj.llrAckSequenceFreezeHolder = nil
	obj.llrTxForceReplayHolder = nil
	obj.txCtlOsDropHolder = nil
	obj.rxCtlOsDropHolder = nil
	obj.txCtlOsDelayHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// UltraEthernetImpairment is ultra Ethernet impairment configuration. Each nested object holds the
// parameters for one impairment. The parameters are applied as part of the
// configuration (set_config), while each impairment is started or stopped at
// runtime using the control API (set_control_state) with the matching
// impairment choice. Starting an impairment that is not configured here returns
// an error.
//
// The LLR impairments inject errors into the Link Layer Retry protocol and the CtlOS impairments
// drop or delay the Control Ordered Sets that carry the LLR and CBFC messages.
type UltraEthernetImpairment interface {
	Validation
	// msg marshals UltraEthernetImpairment to protobuf object *otg.UltraEthernetImpairment
	// and doesn't set defaults
	msg() *otg.UltraEthernetImpairment
	// setMsg unmarshals UltraEthernetImpairment from protobuf object *otg.UltraEthernetImpairment
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetImpairment) UltraEthernetImpairment
	// provides marshal interface
	Marshal() marshalUltraEthernetImpairment
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetImpairment
	// validate validates UltraEthernetImpairment
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetImpairment, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// LlrFrameSequenceJump returns UltraEthernetImpairmentLlrFrameSequenceJump, set in UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrFrameSequenceJump is parameters for the LLR Frame Sequence Jump impairment. After skipping
	// skip_count LLR-eligible frames, the sequence number of the next transmitted
	// frame is offset by delta_error.
	LlrFrameSequenceJump() UltraEthernetImpairmentLlrFrameSequenceJump
	// SetLlrFrameSequenceJump assigns UltraEthernetImpairmentLlrFrameSequenceJump provided by user to UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrFrameSequenceJump is parameters for the LLR Frame Sequence Jump impairment. After skipping
	// skip_count LLR-eligible frames, the sequence number of the next transmitted
	// frame is offset by delta_error.
	SetLlrFrameSequenceJump(value UltraEthernetImpairmentLlrFrameSequenceJump) UltraEthernetImpairment
	// HasLlrFrameSequenceJump checks if LlrFrameSequenceJump has been set in UltraEthernetImpairment
	HasLlrFrameSequenceJump() bool
	// LlrFrameCrcError returns UltraEthernetImpairmentLlrFrameCrcError, set in UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrFrameCrcError is parameters for the LLR Frame CRC Error impairment. After skipping skip_count
	// LLR-eligible frames, a CRC error is injected into the next transmitted frame.
	LlrFrameCrcError() UltraEthernetImpairmentLlrFrameCrcError
	// SetLlrFrameCrcError assigns UltraEthernetImpairmentLlrFrameCrcError provided by user to UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrFrameCrcError is parameters for the LLR Frame CRC Error impairment. After skipping skip_count
	// LLR-eligible frames, a CRC error is injected into the next transmitted frame.
	SetLlrFrameCrcError(value UltraEthernetImpairmentLlrFrameCrcError) UltraEthernetImpairment
	// HasLlrFrameCrcError checks if LlrFrameCrcError has been set in UltraEthernetImpairment
	HasLlrFrameCrcError() bool
	// LlrPoisonedCrcError returns UltraEthernetImpairmentLlrPoisonedCrcError, set in UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrPoisonedCrcError is parameters for the LLR Poisoned CRC Error impairment. After skipping
	// skip_count LLR-eligible frames, a poisoned (stomped) CRC is injected into the
	// next transmitted frame.
	LlrPoisonedCrcError() UltraEthernetImpairmentLlrPoisonedCrcError
	// SetLlrPoisonedCrcError assigns UltraEthernetImpairmentLlrPoisonedCrcError provided by user to UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrPoisonedCrcError is parameters for the LLR Poisoned CRC Error impairment. After skipping
	// skip_count LLR-eligible frames, a poisoned (stomped) CRC is injected into the
	// next transmitted frame.
	SetLlrPoisonedCrcError(value UltraEthernetImpairmentLlrPoisonedCrcError) UltraEthernetImpairment
	// HasLlrPoisonedCrcError checks if LlrPoisonedCrcError has been set in UltraEthernetImpairment
	HasLlrPoisonedCrcError() bool
	// LlrInitEchoIncorrectContent returns UltraEthernetImpairmentLlrInitEchoIncorrectContent, set in UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrInitEchoIncorrectContent is parameters for the LLR INIT_ECHO Incorrect Content impairment. Selects which
	// field(s) of the transmitted LLR_INIT_ECHO Control Ordered Set carry incorrect
	// content.
	LlrInitEchoIncorrectContent() UltraEthernetImpairmentLlrInitEchoIncorrectContent
	// SetLlrInitEchoIncorrectContent assigns UltraEthernetImpairmentLlrInitEchoIncorrectContent provided by user to UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrInitEchoIncorrectContent is parameters for the LLR INIT_ECHO Incorrect Content impairment. Selects which
	// field(s) of the transmitted LLR_INIT_ECHO Control Ordered Set carry incorrect
	// content.
	SetLlrInitEchoIncorrectContent(value UltraEthernetImpairmentLlrInitEchoIncorrectContent) UltraEthernetImpairment
	// HasLlrInitEchoIncorrectContent checks if LlrInitEchoIncorrectContent has been set in UltraEthernetImpairment
	HasLlrInitEchoIncorrectContent() bool
	// LlrGenerateNack returns UltraEthernetImpairmentLlrGenerateNack, set in UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrGenerateNack is parameters for the LLR Generate NACK (Rx Frame Drop) impairment. After
	// skipping skip_count received LLR-eligible frames, simulated_frame_loss_count
	// frames are dropped so that the receiver generates an LLR_NACK.
	LlrGenerateNack() UltraEthernetImpairmentLlrGenerateNack
	// SetLlrGenerateNack assigns UltraEthernetImpairmentLlrGenerateNack provided by user to UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrGenerateNack is parameters for the LLR Generate NACK (Rx Frame Drop) impairment. After
	// skipping skip_count received LLR-eligible frames, simulated_frame_loss_count
	// frames are dropped so that the receiver generates an LLR_NACK.
	SetLlrGenerateNack(value UltraEthernetImpairmentLlrGenerateNack) UltraEthernetImpairment
	// HasLlrGenerateNack checks if LlrGenerateNack has been set in UltraEthernetImpairment
	HasLlrGenerateNack() bool
	// LlrAckNackIncorrectSequenceNumber returns UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber, set in UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber is parameters for the LLR ACK/NACK Incorrect Sequence Number impairment. After
	// skipping skip_count transmitted LLR_ACK / LLR_NACK Control Ordered Sets, the
	// sequence number of the next one of the selected type is offset by
	// delta_sequence_number.
	LlrAckNackIncorrectSequenceNumber() UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	// SetLlrAckNackIncorrectSequenceNumber assigns UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber provided by user to UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber is parameters for the LLR ACK/NACK Incorrect Sequence Number impairment. After
	// skipping skip_count transmitted LLR_ACK / LLR_NACK Control Ordered Sets, the
	// sequence number of the next one of the selected type is offset by
	// delta_sequence_number.
	SetLlrAckNackIncorrectSequenceNumber(value UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) UltraEthernetImpairment
	// HasLlrAckNackIncorrectSequenceNumber checks if LlrAckNackIncorrectSequenceNumber has been set in UltraEthernetImpairment
	HasLlrAckNackIncorrectSequenceNumber() bool
	// LlrAckSequenceFreeze returns UltraEthernetImpairmentLlrAckSequenceFreeze, set in UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrAckSequenceFreeze is parameters for the LLR ACK Sequence Freeze impairment. After skipping
	// skip_count transmitted LLR_ACK Control Ordered Sets, the sequence number
	// carried in the LLR_ACKs stops incrementing.
	LlrAckSequenceFreeze() UltraEthernetImpairmentLlrAckSequenceFreeze
	// SetLlrAckSequenceFreeze assigns UltraEthernetImpairmentLlrAckSequenceFreeze provided by user to UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrAckSequenceFreeze is parameters for the LLR ACK Sequence Freeze impairment. After skipping
	// skip_count transmitted LLR_ACK Control Ordered Sets, the sequence number
	// carried in the LLR_ACKs stops incrementing.
	SetLlrAckSequenceFreeze(value UltraEthernetImpairmentLlrAckSequenceFreeze) UltraEthernetImpairment
	// HasLlrAckSequenceFreeze checks if LlrAckSequenceFreeze has been set in UltraEthernetImpairment
	HasLlrAckSequenceFreeze() bool
	// LlrTxForceReplay returns UltraEthernetImpairmentLlrTxForceReplay, set in UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrTxForceReplay is parameters for the LLR Tx Force Replay impairment. After skipping skip_count
	// transmitted LLR-eligible frames, the transmit LLR is forced to replay frames
	// held in the replay buffer.
	LlrTxForceReplay() UltraEthernetImpairmentLlrTxForceReplay
	// SetLlrTxForceReplay assigns UltraEthernetImpairmentLlrTxForceReplay provided by user to UltraEthernetImpairment.
	// UltraEthernetImpairmentLlrTxForceReplay is parameters for the LLR Tx Force Replay impairment. After skipping skip_count
	// transmitted LLR-eligible frames, the transmit LLR is forced to replay frames
	// held in the replay buffer.
	SetLlrTxForceReplay(value UltraEthernetImpairmentLlrTxForceReplay) UltraEthernetImpairment
	// HasLlrTxForceReplay checks if LlrTxForceReplay has been set in UltraEthernetImpairment
	HasLlrTxForceReplay() bool
	// TxCtlOsDrop returns UltraEthernetImpairmentCtlOsDrop, set in UltraEthernetImpairment.
	// UltraEthernetImpairmentCtlOsDrop is parameters for the Control Ordered Set (CtlOS) Drop impairment. Selects which
	// CtlOS message types are dropped while the impairment is running. If no message
	// type is selected, no CtlOS is dropped. Used for both the transmit and receive
	// direction CtlOS drop impairments.
	TxCtlOsDrop() UltraEthernetImpairmentCtlOsDrop
	// SetTxCtlOsDrop assigns UltraEthernetImpairmentCtlOsDrop provided by user to UltraEthernetImpairment.
	// UltraEthernetImpairmentCtlOsDrop is parameters for the Control Ordered Set (CtlOS) Drop impairment. Selects which
	// CtlOS message types are dropped while the impairment is running. If no message
	// type is selected, no CtlOS is dropped. Used for both the transmit and receive
	// direction CtlOS drop impairments.
	SetTxCtlOsDrop(value UltraEthernetImpairmentCtlOsDrop) UltraEthernetImpairment
	// HasTxCtlOsDrop checks if TxCtlOsDrop has been set in UltraEthernetImpairment
	HasTxCtlOsDrop() bool
	// RxCtlOsDrop returns UltraEthernetImpairmentCtlOsDrop, set in UltraEthernetImpairment.
	// UltraEthernetImpairmentCtlOsDrop is parameters for the Control Ordered Set (CtlOS) Drop impairment. Selects which
	// CtlOS message types are dropped while the impairment is running. If no message
	// type is selected, no CtlOS is dropped. Used for both the transmit and receive
	// direction CtlOS drop impairments.
	RxCtlOsDrop() UltraEthernetImpairmentCtlOsDrop
	// SetRxCtlOsDrop assigns UltraEthernetImpairmentCtlOsDrop provided by user to UltraEthernetImpairment.
	// UltraEthernetImpairmentCtlOsDrop is parameters for the Control Ordered Set (CtlOS) Drop impairment. Selects which
	// CtlOS message types are dropped while the impairment is running. If no message
	// type is selected, no CtlOS is dropped. Used for both the transmit and receive
	// direction CtlOS drop impairments.
	SetRxCtlOsDrop(value UltraEthernetImpairmentCtlOsDrop) UltraEthernetImpairment
	// HasRxCtlOsDrop checks if RxCtlOsDrop has been set in UltraEthernetImpairment
	HasRxCtlOsDrop() bool
	// TxCtlOsDelay returns UltraEthernetImpairmentTxCtlOsDelay, set in UltraEthernetImpairment.
	// UltraEthernetImpairmentTxCtlOsDelay is parameters for the Tx Control Ordered Set (CtlOS) Delay impairment.
	TxCtlOsDelay() UltraEthernetImpairmentTxCtlOsDelay
	// SetTxCtlOsDelay assigns UltraEthernetImpairmentTxCtlOsDelay provided by user to UltraEthernetImpairment.
	// UltraEthernetImpairmentTxCtlOsDelay is parameters for the Tx Control Ordered Set (CtlOS) Delay impairment.
	SetTxCtlOsDelay(value UltraEthernetImpairmentTxCtlOsDelay) UltraEthernetImpairment
	// HasTxCtlOsDelay checks if TxCtlOsDelay has been set in UltraEthernetImpairment
	HasTxCtlOsDelay() bool
	setNil()
}

// Inject a jump in the sequence number of transmitted LLR-eligible frames.
// LlrFrameSequenceJump returns a UltraEthernetImpairmentLlrFrameSequenceJump
func (obj *ultraEthernetImpairment) LlrFrameSequenceJump() UltraEthernetImpairmentLlrFrameSequenceJump {
	if obj.obj.LlrFrameSequenceJump == nil {
		obj.obj.LlrFrameSequenceJump = NewUltraEthernetImpairmentLlrFrameSequenceJump().msg()
	}
	if obj.llrFrameSequenceJumpHolder == nil {
		obj.llrFrameSequenceJumpHolder = &ultraEthernetImpairmentLlrFrameSequenceJump{obj: obj.obj.LlrFrameSequenceJump}
	}
	return obj.llrFrameSequenceJumpHolder
}

// Inject a jump in the sequence number of transmitted LLR-eligible frames.
// LlrFrameSequenceJump returns a UltraEthernetImpairmentLlrFrameSequenceJump
func (obj *ultraEthernetImpairment) HasLlrFrameSequenceJump() bool {
	return obj.obj.LlrFrameSequenceJump != nil
}

// Inject a jump in the sequence number of transmitted LLR-eligible frames.
// SetLlrFrameSequenceJump sets the UltraEthernetImpairmentLlrFrameSequenceJump value in the UltraEthernetImpairment object
func (obj *ultraEthernetImpairment) SetLlrFrameSequenceJump(value UltraEthernetImpairmentLlrFrameSequenceJump) UltraEthernetImpairment {

	obj.llrFrameSequenceJumpHolder = nil
	obj.obj.LlrFrameSequenceJump = value.msg()

	return obj
}

// Inject a CRC error into transmitted LLR-eligible frames.
// LlrFrameCrcError returns a UltraEthernetImpairmentLlrFrameCrcError
func (obj *ultraEthernetImpairment) LlrFrameCrcError() UltraEthernetImpairmentLlrFrameCrcError {
	if obj.obj.LlrFrameCrcError == nil {
		obj.obj.LlrFrameCrcError = NewUltraEthernetImpairmentLlrFrameCrcError().msg()
	}
	if obj.llrFrameCrcErrorHolder == nil {
		obj.llrFrameCrcErrorHolder = &ultraEthernetImpairmentLlrFrameCrcError{obj: obj.obj.LlrFrameCrcError}
	}
	return obj.llrFrameCrcErrorHolder
}

// Inject a CRC error into transmitted LLR-eligible frames.
// LlrFrameCrcError returns a UltraEthernetImpairmentLlrFrameCrcError
func (obj *ultraEthernetImpairment) HasLlrFrameCrcError() bool {
	return obj.obj.LlrFrameCrcError != nil
}

// Inject a CRC error into transmitted LLR-eligible frames.
// SetLlrFrameCrcError sets the UltraEthernetImpairmentLlrFrameCrcError value in the UltraEthernetImpairment object
func (obj *ultraEthernetImpairment) SetLlrFrameCrcError(value UltraEthernetImpairmentLlrFrameCrcError) UltraEthernetImpairment {

	obj.llrFrameCrcErrorHolder = nil
	obj.obj.LlrFrameCrcError = value.msg()

	return obj
}

// Inject a poisoned CRC (stomped CRC) into transmitted LLR-eligible frames.
// LlrPoisonedCrcError returns a UltraEthernetImpairmentLlrPoisonedCrcError
func (obj *ultraEthernetImpairment) LlrPoisonedCrcError() UltraEthernetImpairmentLlrPoisonedCrcError {
	if obj.obj.LlrPoisonedCrcError == nil {
		obj.obj.LlrPoisonedCrcError = NewUltraEthernetImpairmentLlrPoisonedCrcError().msg()
	}
	if obj.llrPoisonedCrcErrorHolder == nil {
		obj.llrPoisonedCrcErrorHolder = &ultraEthernetImpairmentLlrPoisonedCrcError{obj: obj.obj.LlrPoisonedCrcError}
	}
	return obj.llrPoisonedCrcErrorHolder
}

// Inject a poisoned CRC (stomped CRC) into transmitted LLR-eligible frames.
// LlrPoisonedCrcError returns a UltraEthernetImpairmentLlrPoisonedCrcError
func (obj *ultraEthernetImpairment) HasLlrPoisonedCrcError() bool {
	return obj.obj.LlrPoisonedCrcError != nil
}

// Inject a poisoned CRC (stomped CRC) into transmitted LLR-eligible frames.
// SetLlrPoisonedCrcError sets the UltraEthernetImpairmentLlrPoisonedCrcError value in the UltraEthernetImpairment object
func (obj *ultraEthernetImpairment) SetLlrPoisonedCrcError(value UltraEthernetImpairmentLlrPoisonedCrcError) UltraEthernetImpairment {

	obj.llrPoisonedCrcErrorHolder = nil
	obj.obj.LlrPoisonedCrcError = value.msg()

	return obj
}

// Inject incorrect content into transmitted LLR_INIT_ECHO Control Ordered
// Sets.
// LlrInitEchoIncorrectContent returns a UltraEthernetImpairmentLlrInitEchoIncorrectContent
func (obj *ultraEthernetImpairment) LlrInitEchoIncorrectContent() UltraEthernetImpairmentLlrInitEchoIncorrectContent {
	if obj.obj.LlrInitEchoIncorrectContent == nil {
		obj.obj.LlrInitEchoIncorrectContent = NewUltraEthernetImpairmentLlrInitEchoIncorrectContent().msg()
	}
	if obj.llrInitEchoIncorrectContentHolder == nil {
		obj.llrInitEchoIncorrectContentHolder = &ultraEthernetImpairmentLlrInitEchoIncorrectContent{obj: obj.obj.LlrInitEchoIncorrectContent}
	}
	return obj.llrInitEchoIncorrectContentHolder
}

// Inject incorrect content into transmitted LLR_INIT_ECHO Control Ordered
// Sets.
// LlrInitEchoIncorrectContent returns a UltraEthernetImpairmentLlrInitEchoIncorrectContent
func (obj *ultraEthernetImpairment) HasLlrInitEchoIncorrectContent() bool {
	return obj.obj.LlrInitEchoIncorrectContent != nil
}

// Inject incorrect content into transmitted LLR_INIT_ECHO Control Ordered
// Sets.
// SetLlrInitEchoIncorrectContent sets the UltraEthernetImpairmentLlrInitEchoIncorrectContent value in the UltraEthernetImpairment object
func (obj *ultraEthernetImpairment) SetLlrInitEchoIncorrectContent(value UltraEthernetImpairmentLlrInitEchoIncorrectContent) UltraEthernetImpairment {

	obj.llrInitEchoIncorrectContentHolder = nil
	obj.obj.LlrInitEchoIncorrectContent = value.msg()

	return obj
}

// Simulate received frame loss so the receiver generates an LLR_NACK.
// LlrGenerateNack returns a UltraEthernetImpairmentLlrGenerateNack
func (obj *ultraEthernetImpairment) LlrGenerateNack() UltraEthernetImpairmentLlrGenerateNack {
	if obj.obj.LlrGenerateNack == nil {
		obj.obj.LlrGenerateNack = NewUltraEthernetImpairmentLlrGenerateNack().msg()
	}
	if obj.llrGenerateNackHolder == nil {
		obj.llrGenerateNackHolder = &ultraEthernetImpairmentLlrGenerateNack{obj: obj.obj.LlrGenerateNack}
	}
	return obj.llrGenerateNackHolder
}

// Simulate received frame loss so the receiver generates an LLR_NACK.
// LlrGenerateNack returns a UltraEthernetImpairmentLlrGenerateNack
func (obj *ultraEthernetImpairment) HasLlrGenerateNack() bool {
	return obj.obj.LlrGenerateNack != nil
}

// Simulate received frame loss so the receiver generates an LLR_NACK.
// SetLlrGenerateNack sets the UltraEthernetImpairmentLlrGenerateNack value in the UltraEthernetImpairment object
func (obj *ultraEthernetImpairment) SetLlrGenerateNack(value UltraEthernetImpairmentLlrGenerateNack) UltraEthernetImpairment {

	obj.llrGenerateNackHolder = nil
	obj.obj.LlrGenerateNack = value.msg()

	return obj
}

// Inject an incorrect sequence number into transmitted LLR_ACK / LLR_NACK
// Control Ordered Sets.
// LlrAckNackIncorrectSequenceNumber returns a UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
func (obj *ultraEthernetImpairment) LlrAckNackIncorrectSequenceNumber() UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber {
	if obj.obj.LlrAckNackIncorrectSequenceNumber == nil {
		obj.obj.LlrAckNackIncorrectSequenceNumber = NewUltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber().msg()
	}
	if obj.llrAckNackIncorrectSequenceNumberHolder == nil {
		obj.llrAckNackIncorrectSequenceNumberHolder = &ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber{obj: obj.obj.LlrAckNackIncorrectSequenceNumber}
	}
	return obj.llrAckNackIncorrectSequenceNumberHolder
}

// Inject an incorrect sequence number into transmitted LLR_ACK / LLR_NACK
// Control Ordered Sets.
// LlrAckNackIncorrectSequenceNumber returns a UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
func (obj *ultraEthernetImpairment) HasLlrAckNackIncorrectSequenceNumber() bool {
	return obj.obj.LlrAckNackIncorrectSequenceNumber != nil
}

// Inject an incorrect sequence number into transmitted LLR_ACK / LLR_NACK
// Control Ordered Sets.
// SetLlrAckNackIncorrectSequenceNumber sets the UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber value in the UltraEthernetImpairment object
func (obj *ultraEthernetImpairment) SetLlrAckNackIncorrectSequenceNumber(value UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) UltraEthernetImpairment {

	obj.llrAckNackIncorrectSequenceNumberHolder = nil
	obj.obj.LlrAckNackIncorrectSequenceNumber = value.msg()

	return obj
}

// Stop incrementing the sequence number carried in transmitted LLR_ACK
// Control Ordered Sets.
// LlrAckSequenceFreeze returns a UltraEthernetImpairmentLlrAckSequenceFreeze
func (obj *ultraEthernetImpairment) LlrAckSequenceFreeze() UltraEthernetImpairmentLlrAckSequenceFreeze {
	if obj.obj.LlrAckSequenceFreeze == nil {
		obj.obj.LlrAckSequenceFreeze = NewUltraEthernetImpairmentLlrAckSequenceFreeze().msg()
	}
	if obj.llrAckSequenceFreezeHolder == nil {
		obj.llrAckSequenceFreezeHolder = &ultraEthernetImpairmentLlrAckSequenceFreeze{obj: obj.obj.LlrAckSequenceFreeze}
	}
	return obj.llrAckSequenceFreezeHolder
}

// Stop incrementing the sequence number carried in transmitted LLR_ACK
// Control Ordered Sets.
// LlrAckSequenceFreeze returns a UltraEthernetImpairmentLlrAckSequenceFreeze
func (obj *ultraEthernetImpairment) HasLlrAckSequenceFreeze() bool {
	return obj.obj.LlrAckSequenceFreeze != nil
}

// Stop incrementing the sequence number carried in transmitted LLR_ACK
// Control Ordered Sets.
// SetLlrAckSequenceFreeze sets the UltraEthernetImpairmentLlrAckSequenceFreeze value in the UltraEthernetImpairment object
func (obj *ultraEthernetImpairment) SetLlrAckSequenceFreeze(value UltraEthernetImpairmentLlrAckSequenceFreeze) UltraEthernetImpairment {

	obj.llrAckSequenceFreezeHolder = nil
	obj.obj.LlrAckSequenceFreeze = value.msg()

	return obj
}

// Force the transmit LLR to replay frames from the replay buffer.
// LlrTxForceReplay returns a UltraEthernetImpairmentLlrTxForceReplay
func (obj *ultraEthernetImpairment) LlrTxForceReplay() UltraEthernetImpairmentLlrTxForceReplay {
	if obj.obj.LlrTxForceReplay == nil {
		obj.obj.LlrTxForceReplay = NewUltraEthernetImpairmentLlrTxForceReplay().msg()
	}
	if obj.llrTxForceReplayHolder == nil {
		obj.llrTxForceReplayHolder = &ultraEthernetImpairmentLlrTxForceReplay{obj: obj.obj.LlrTxForceReplay}
	}
	return obj.llrTxForceReplayHolder
}

// Force the transmit LLR to replay frames from the replay buffer.
// LlrTxForceReplay returns a UltraEthernetImpairmentLlrTxForceReplay
func (obj *ultraEthernetImpairment) HasLlrTxForceReplay() bool {
	return obj.obj.LlrTxForceReplay != nil
}

// Force the transmit LLR to replay frames from the replay buffer.
// SetLlrTxForceReplay sets the UltraEthernetImpairmentLlrTxForceReplay value in the UltraEthernetImpairment object
func (obj *ultraEthernetImpairment) SetLlrTxForceReplay(value UltraEthernetImpairmentLlrTxForceReplay) UltraEthernetImpairment {

	obj.llrTxForceReplayHolder = nil
	obj.obj.LlrTxForceReplay = value.msg()

	return obj
}

// Drop selected transmitted Control Ordered Sets (CtlOS).
// TxCtlOsDrop returns a UltraEthernetImpairmentCtlOsDrop
func (obj *ultraEthernetImpairment) TxCtlOsDrop() UltraEthernetImpairmentCtlOsDrop {
	if obj.obj.TxCtlOsDrop == nil {
		obj.obj.TxCtlOsDrop = NewUltraEthernetImpairmentCtlOsDrop().msg()
	}
	if obj.txCtlOsDropHolder == nil {
		obj.txCtlOsDropHolder = &ultraEthernetImpairmentCtlOsDrop{obj: obj.obj.TxCtlOsDrop}
	}
	return obj.txCtlOsDropHolder
}

// Drop selected transmitted Control Ordered Sets (CtlOS).
// TxCtlOsDrop returns a UltraEthernetImpairmentCtlOsDrop
func (obj *ultraEthernetImpairment) HasTxCtlOsDrop() bool {
	return obj.obj.TxCtlOsDrop != nil
}

// Drop selected transmitted Control Ordered Sets (CtlOS).
// SetTxCtlOsDrop sets the UltraEthernetImpairmentCtlOsDrop value in the UltraEthernetImpairment object
func (obj *ultraEthernetImpairment) SetTxCtlOsDrop(value UltraEthernetImpairmentCtlOsDrop) UltraEthernetImpairment {

	obj.txCtlOsDropHolder = nil
	obj.obj.TxCtlOsDrop = value.msg()

	return obj
}

// Drop selected received Control Ordered Sets (CtlOS).
// RxCtlOsDrop returns a UltraEthernetImpairmentCtlOsDrop
func (obj *ultraEthernetImpairment) RxCtlOsDrop() UltraEthernetImpairmentCtlOsDrop {
	if obj.obj.RxCtlOsDrop == nil {
		obj.obj.RxCtlOsDrop = NewUltraEthernetImpairmentCtlOsDrop().msg()
	}
	if obj.rxCtlOsDropHolder == nil {
		obj.rxCtlOsDropHolder = &ultraEthernetImpairmentCtlOsDrop{obj: obj.obj.RxCtlOsDrop}
	}
	return obj.rxCtlOsDropHolder
}

// Drop selected received Control Ordered Sets (CtlOS).
// RxCtlOsDrop returns a UltraEthernetImpairmentCtlOsDrop
func (obj *ultraEthernetImpairment) HasRxCtlOsDrop() bool {
	return obj.obj.RxCtlOsDrop != nil
}

// Drop selected received Control Ordered Sets (CtlOS).
// SetRxCtlOsDrop sets the UltraEthernetImpairmentCtlOsDrop value in the UltraEthernetImpairment object
func (obj *ultraEthernetImpairment) SetRxCtlOsDrop(value UltraEthernetImpairmentCtlOsDrop) UltraEthernetImpairment {

	obj.rxCtlOsDropHolder = nil
	obj.obj.RxCtlOsDrop = value.msg()

	return obj
}

// Delay transmitted Control Ordered Sets (CtlOS).
// TxCtlOsDelay returns a UltraEthernetImpairmentTxCtlOsDelay
func (obj *ultraEthernetImpairment) TxCtlOsDelay() UltraEthernetImpairmentTxCtlOsDelay {
	if obj.obj.TxCtlOsDelay == nil {
		obj.obj.TxCtlOsDelay = NewUltraEthernetImpairmentTxCtlOsDelay().msg()
	}
	if obj.txCtlOsDelayHolder == nil {
		obj.txCtlOsDelayHolder = &ultraEthernetImpairmentTxCtlOsDelay{obj: obj.obj.TxCtlOsDelay}
	}
	return obj.txCtlOsDelayHolder
}

// Delay transmitted Control Ordered Sets (CtlOS).
// TxCtlOsDelay returns a UltraEthernetImpairmentTxCtlOsDelay
func (obj *ultraEthernetImpairment) HasTxCtlOsDelay() bool {
	return obj.obj.TxCtlOsDelay != nil
}

// Delay transmitted Control Ordered Sets (CtlOS).
// SetTxCtlOsDelay sets the UltraEthernetImpairmentTxCtlOsDelay value in the UltraEthernetImpairment object
func (obj *ultraEthernetImpairment) SetTxCtlOsDelay(value UltraEthernetImpairmentTxCtlOsDelay) UltraEthernetImpairment {

	obj.txCtlOsDelayHolder = nil
	obj.obj.TxCtlOsDelay = value.msg()

	return obj
}

func (obj *ultraEthernetImpairment) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.LlrFrameSequenceJump != nil {

		obj.LlrFrameSequenceJump().validateObj(vObj, set_default)
	}

	if obj.obj.LlrFrameCrcError != nil {

		obj.LlrFrameCrcError().validateObj(vObj, set_default)
	}

	if obj.obj.LlrPoisonedCrcError != nil {

		obj.LlrPoisonedCrcError().validateObj(vObj, set_default)
	}

	if obj.obj.LlrInitEchoIncorrectContent != nil {

		obj.LlrInitEchoIncorrectContent().validateObj(vObj, set_default)
	}

	if obj.obj.LlrGenerateNack != nil {

		obj.LlrGenerateNack().validateObj(vObj, set_default)
	}

	if obj.obj.LlrAckNackIncorrectSequenceNumber != nil {

		obj.LlrAckNackIncorrectSequenceNumber().validateObj(vObj, set_default)
	}

	if obj.obj.LlrAckSequenceFreeze != nil {

		obj.LlrAckSequenceFreeze().validateObj(vObj, set_default)
	}

	if obj.obj.LlrTxForceReplay != nil {

		obj.LlrTxForceReplay().validateObj(vObj, set_default)
	}

	if obj.obj.TxCtlOsDrop != nil {

		obj.TxCtlOsDrop().validateObj(vObj, set_default)
	}

	if obj.obj.RxCtlOsDrop != nil {

		obj.RxCtlOsDrop().validateObj(vObj, set_default)
	}

	if obj.obj.TxCtlOsDelay != nil {

		obj.TxCtlOsDelay().validateObj(vObj, set_default)
	}

}

func (obj *ultraEthernetImpairment) setDefault() {

}
