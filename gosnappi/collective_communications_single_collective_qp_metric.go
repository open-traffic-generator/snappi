package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectiveQpMetric *****
type collectiveCommunicationsSingleCollectiveQpMetric struct {
	validation
	obj          *otg.CollectiveCommunicationsSingleCollectiveQpMetric
	marshaller   marshalCollectiveCommunicationsSingleCollectiveQpMetric
	unMarshaller unMarshalCollectiveCommunicationsSingleCollectiveQpMetric
}

func NewCollectiveCommunicationsSingleCollectiveQpMetric() CollectiveCommunicationsSingleCollectiveQpMetric {
	obj := collectiveCommunicationsSingleCollectiveQpMetric{obj: &otg.CollectiveCommunicationsSingleCollectiveQpMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetric) msg() *otg.CollectiveCommunicationsSingleCollectiveQpMetric {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetric) setMsg(msg *otg.CollectiveCommunicationsSingleCollectiveQpMetric) CollectiveCommunicationsSingleCollectiveQpMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectiveQpMetric struct {
	obj *collectiveCommunicationsSingleCollectiveQpMetric
}

type marshalCollectiveCommunicationsSingleCollectiveQpMetric interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectiveQpMetric to protobuf object *otg.CollectiveCommunicationsSingleCollectiveQpMetric
	ToProto() (*otg.CollectiveCommunicationsSingleCollectiveQpMetric, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectiveQpMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectiveQpMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectiveQpMetric to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectiveQpMetric struct {
	obj *collectiveCommunicationsSingleCollectiveQpMetric
}

type unMarshalCollectiveCommunicationsSingleCollectiveQpMetric interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectiveQpMetric from protobuf object *otg.CollectiveCommunicationsSingleCollectiveQpMetric
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveQpMetric) (CollectiveCommunicationsSingleCollectiveQpMetric, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectiveQpMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectiveQpMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectiveQpMetric from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetric) Marshal() marshalCollectiveCommunicationsSingleCollectiveQpMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectiveQpMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetric) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveQpMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectiveQpMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectiveQpMetric) ToProto() (*otg.CollectiveCommunicationsSingleCollectiveQpMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectiveQpMetric) FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveQpMetric) (CollectiveCommunicationsSingleCollectiveQpMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectiveQpMetric) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveQpMetric) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveQpMetric) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveQpMetric) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveQpMetric) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveQpMetric) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectiveQpMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetric) Clone() (CollectiveCommunicationsSingleCollectiveQpMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectiveQpMetric()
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

// CollectiveCommunicationsSingleCollectiveQpMetric is one row of queue-pair (QP) metrics.
type CollectiveCommunicationsSingleCollectiveQpMetric interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectiveQpMetric to protobuf object *otg.CollectiveCommunicationsSingleCollectiveQpMetric
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectiveQpMetric
	// setMsg unmarshals CollectiveCommunicationsSingleCollectiveQpMetric from protobuf object *otg.CollectiveCommunicationsSingleCollectiveQpMetric
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectiveQpMetric) CollectiveCommunicationsSingleCollectiveQpMetric
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectiveQpMetric
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveQpMetric
	// validate validates CollectiveCommunicationsSingleCollectiveQpMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectiveQpMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// DataSizeBytes returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	DataSizeBytes() uint64
	// SetDataSizeBytes assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetDataSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasDataSizeBytes checks if DataSizeBytes has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasDataSizeBytes() bool
	// Collective returns string, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	Collective() string
	// SetCollective assigns string provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetCollective(value string) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasCollective checks if Collective has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasCollective() bool
	// SourceRank returns uint32, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	SourceRank() uint32
	// SetSourceRank assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetSourceRank(value uint32) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasSourceRank checks if SourceRank has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasSourceRank() bool
	// DestinationRank returns uint32, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	DestinationRank() uint32
	// SetDestinationRank assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetDestinationRank(value uint32) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasDestinationRank checks if DestinationRank has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasDestinationRank() bool
	// SourceQpId returns uint32, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	SourceQpId() uint32
	// SetSourceQpId assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetSourceQpId(value uint32) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasSourceQpId checks if SourceQpId has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasSourceQpId() bool
	// DestinationQpId returns uint32, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	DestinationQpId() uint32
	// SetDestinationQpId assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetDestinationQpId(value uint32) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasDestinationQpId checks if DestinationQpId has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasDestinationQpId() bool
	// MessagesSent returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	MessagesSent() uint64
	// SetMessagesSent assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetMessagesSent(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasMessagesSent checks if MessagesSent has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasMessagesSent() bool
	// MessagesReceived returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	MessagesReceived() uint64
	// SetMessagesReceived assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetMessagesReceived(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasMessagesReceived checks if MessagesReceived has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasMessagesReceived() bool
	// MessagesFailed returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	MessagesFailed() uint64
	// SetMessagesFailed assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetMessagesFailed(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasMessagesFailed checks if MessagesFailed has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasMessagesFailed() bool
	// BytesTx returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	BytesTx() uint64
	// SetBytesTx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetBytesTx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasBytesTx checks if BytesTx has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasBytesTx() bool
	// BytesRx returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	BytesRx() uint64
	// SetBytesRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetBytesRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasBytesRx checks if BytesRx has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasBytesRx() bool
	// FramesTx returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	FramesTx() uint64
	// SetFramesTx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetFramesTx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasFramesTx checks if FramesTx has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasFramesTx() bool
	// FramesRx returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	FramesRx() uint64
	// SetFramesRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetFramesRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasFramesRx checks if FramesRx has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasFramesRx() bool
	// FramesDelta returns int32, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	FramesDelta() int32
	// SetFramesDelta assigns int32 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetFramesDelta(value int32) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasFramesDelta checks if FramesDelta has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasFramesDelta() bool
	// FramesSeqError returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	FramesSeqError() uint64
	// SetFramesSeqError assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetFramesSeqError(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasFramesSeqError checks if FramesSeqError has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasFramesSeqError() bool
	// FramesRetx returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	FramesRetx() uint64
	// SetFramesRetx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetFramesRetx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasFramesRetx checks if FramesRetx has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasFramesRetx() bool
	// AckTx returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	AckTx() uint64
	// SetAckTx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetAckTx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasAckTx checks if AckTx has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasAckTx() bool
	// AckRx returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	AckRx() uint64
	// SetAckRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetAckRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasAckRx checks if AckRx has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasAckRx() bool
	// NackTx returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	NackTx() uint64
	// SetNackTx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetNackTx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasNackTx checks if NackTx has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasNackTx() bool
	// NackRx returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	NackRx() uint64
	// SetNackRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetNackRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasNackRx checks if NackRx has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasNackRx() bool
	// NackRnrRx returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	NackRnrRx() uint64
	// SetNackRnrRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetNackRnrRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasNackRnrRx checks if NackRnrRx has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasNackRnrRx() bool
	// ReorderedRx returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	ReorderedRx() uint64
	// SetReorderedRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetReorderedRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasReorderedRx checks if ReorderedRx has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasReorderedRx() bool
	// DuplicateRx returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	DuplicateRx() uint64
	// SetDuplicateRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetDuplicateRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasDuplicateRx checks if DuplicateRx has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasDuplicateRx() bool
	// EcnCeRx returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	EcnCeRx() uint64
	// SetEcnCeRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetEcnCeRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasEcnCeRx checks if EcnCeRx has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasEcnCeRx() bool
	// CnpTx returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	CnpTx() uint64
	// SetCnpTx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetCnpTx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasCnpTx checks if CnpTx has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasCnpTx() bool
	// CnpRx returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	CnpRx() uint64
	// SetCnpRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetCnpRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasCnpRx checks if CnpRx has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasCnpRx() bool
	// MinLatencyNs returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	MinLatencyNs() uint64
	// SetMinLatencyNs assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetMinLatencyNs(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasMinLatencyNs checks if MinLatencyNs has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasMinLatencyNs() bool
	// MaxLatencyNs returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	MaxLatencyNs() uint64
	// SetMaxLatencyNs assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetMaxLatencyNs(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasMaxLatencyNs checks if MaxLatencyNs has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasMaxLatencyNs() bool
	// AvgLatencyNs returns uint64, set in CollectiveCommunicationsSingleCollectiveQpMetric.
	AvgLatencyNs() uint64
	// SetAvgLatencyNs assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveQpMetric
	SetAvgLatencyNs(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric
	// HasAvgLatencyNs checks if AvgLatencyNs has been set in CollectiveCommunicationsSingleCollectiveQpMetric
	HasAvgLatencyNs() bool
}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) DataSizeBytes() uint64 {

	return *obj.obj.DataSizeBytes

}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasDataSizeBytes() bool {
	return obj.obj.DataSizeBytes != nil
}

// Total data size in bytes of the collective across ranks.
// SetDataSizeBytes sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetDataSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.DataSizeBytes = &value
	return obj
}

// Collective operation name.
// Collective returns a string
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) Collective() string {

	return *obj.obj.Collective

}

// Collective operation name.
// Collective returns a string
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasCollective() bool {
	return obj.obj.Collective != nil
}

// Collective operation name.
// SetCollective sets the string value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetCollective(value string) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.Collective = &value
	return obj
}

// Source rank.
// SourceRank returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SourceRank() uint32 {

	return *obj.obj.SourceRank

}

// Source rank.
// SourceRank returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasSourceRank() bool {
	return obj.obj.SourceRank != nil
}

// Source rank.
// SetSourceRank sets the uint32 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetSourceRank(value uint32) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.SourceRank = &value
	return obj
}

// Destination rank.
// DestinationRank returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) DestinationRank() uint32 {

	return *obj.obj.DestinationRank

}

// Destination rank.
// DestinationRank returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasDestinationRank() bool {
	return obj.obj.DestinationRank != nil
}

// Destination rank.
// SetDestinationRank sets the uint32 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetDestinationRank(value uint32) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.DestinationRank = &value
	return obj
}

// Source QP ID.
// SourceQpId returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SourceQpId() uint32 {

	return *obj.obj.SourceQpId

}

// Source QP ID.
// SourceQpId returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasSourceQpId() bool {
	return obj.obj.SourceQpId != nil
}

// Source QP ID.
// SetSourceQpId sets the uint32 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetSourceQpId(value uint32) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.SourceQpId = &value
	return obj
}

// Destination QP ID.
// DestinationQpId returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) DestinationQpId() uint32 {

	return *obj.obj.DestinationQpId

}

// Destination QP ID.
// DestinationQpId returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasDestinationQpId() bool {
	return obj.obj.DestinationQpId != nil
}

// Destination QP ID.
// SetDestinationQpId sets the uint32 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetDestinationQpId(value uint32) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.DestinationQpId = &value
	return obj
}

// Messages sent.
// MessagesSent returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) MessagesSent() uint64 {

	return *obj.obj.MessagesSent

}

// Messages sent.
// MessagesSent returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasMessagesSent() bool {
	return obj.obj.MessagesSent != nil
}

// Messages sent.
// SetMessagesSent sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetMessagesSent(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.MessagesSent = &value
	return obj
}

// Messages received.
// MessagesReceived returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) MessagesReceived() uint64 {

	return *obj.obj.MessagesReceived

}

// Messages received.
// MessagesReceived returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasMessagesReceived() bool {
	return obj.obj.MessagesReceived != nil
}

// Messages received.
// SetMessagesReceived sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetMessagesReceived(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.MessagesReceived = &value
	return obj
}

// Messages failed.
// MessagesFailed returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) MessagesFailed() uint64 {

	return *obj.obj.MessagesFailed

}

// Messages failed.
// MessagesFailed returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasMessagesFailed() bool {
	return obj.obj.MessagesFailed != nil
}

// Messages failed.
// SetMessagesFailed sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetMessagesFailed(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.MessagesFailed = &value
	return obj
}

// Total bytes transmitted (this includes retransmitted bytes as well).
// BytesTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) BytesTx() uint64 {

	return *obj.obj.BytesTx

}

// Total bytes transmitted (this includes retransmitted bytes as well).
// BytesTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasBytesTx() bool {
	return obj.obj.BytesTx != nil
}

// Total bytes transmitted (this includes retransmitted bytes as well).
// SetBytesTx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetBytesTx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.BytesTx = &value
	return obj
}

// Total bytes received (this includes retransmitted bytes as well).
// BytesRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) BytesRx() uint64 {

	return *obj.obj.BytesRx

}

// Total bytes received (this includes retransmitted bytes as well).
// BytesRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasBytesRx() bool {
	return obj.obj.BytesRx != nil
}

// Total bytes received (this includes retransmitted bytes as well).
// SetBytesRx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetBytesRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.BytesRx = &value
	return obj
}

// Frames transmitted.
// FramesTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) FramesTx() uint64 {

	return *obj.obj.FramesTx

}

// Frames transmitted.
// FramesTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasFramesTx() bool {
	return obj.obj.FramesTx != nil
}

// Frames transmitted.
// SetFramesTx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetFramesTx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.FramesTx = &value
	return obj
}

// Frames received.
// FramesRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) FramesRx() uint64 {

	return *obj.obj.FramesRx

}

// Frames received.
// FramesRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasFramesRx() bool {
	return obj.obj.FramesRx != nil
}

// Frames received.
// SetFramesRx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetFramesRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.FramesRx = &value
	return obj
}

// Frames delta.
// FramesDelta returns a int32
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) FramesDelta() int32 {

	return *obj.obj.FramesDelta

}

// Frames delta.
// FramesDelta returns a int32
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasFramesDelta() bool {
	return obj.obj.FramesDelta != nil
}

// Frames delta.
// SetFramesDelta sets the int32 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetFramesDelta(value int32) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.FramesDelta = &value
	return obj
}

// Frames sequence error.
// FramesSeqError returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) FramesSeqError() uint64 {

	return *obj.obj.FramesSeqError

}

// Frames sequence error.
// FramesSeqError returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasFramesSeqError() bool {
	return obj.obj.FramesSeqError != nil
}

// Frames sequence error.
// SetFramesSeqError sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetFramesSeqError(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.FramesSeqError = &value
	return obj
}

// Frames retransmitted.
// FramesRetx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) FramesRetx() uint64 {

	return *obj.obj.FramesRetx

}

// Frames retransmitted.
// FramesRetx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasFramesRetx() bool {
	return obj.obj.FramesRetx != nil
}

// Frames retransmitted.
// SetFramesRetx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetFramesRetx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.FramesRetx = &value
	return obj
}

// ACK transmitted.
// AckTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) AckTx() uint64 {

	return *obj.obj.AckTx

}

// ACK transmitted.
// AckTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasAckTx() bool {
	return obj.obj.AckTx != nil
}

// ACK transmitted.
// SetAckTx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetAckTx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.AckTx = &value
	return obj
}

// ACK received.
// AckRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) AckRx() uint64 {

	return *obj.obj.AckRx

}

// ACK received.
// AckRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasAckRx() bool {
	return obj.obj.AckRx != nil
}

// ACK received.
// SetAckRx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetAckRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.AckRx = &value
	return obj
}

// NACK transmitted.
// NackTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) NackTx() uint64 {

	return *obj.obj.NackTx

}

// NACK transmitted.
// NackTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasNackTx() bool {
	return obj.obj.NackTx != nil
}

// NACK transmitted.
// SetNackTx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetNackTx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.NackTx = &value
	return obj
}

// NACK received.
// NackRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) NackRx() uint64 {

	return *obj.obj.NackRx

}

// NACK received.
// NackRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasNackRx() bool {
	return obj.obj.NackRx != nil
}

// NACK received.
// SetNackRx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetNackRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.NackRx = &value
	return obj
}

// NACK RNR received.
// NackRnrRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) NackRnrRx() uint64 {

	return *obj.obj.NackRnrRx

}

// NACK RNR received.
// NackRnrRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasNackRnrRx() bool {
	return obj.obj.NackRnrRx != nil
}

// NACK RNR received.
// SetNackRnrRx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetNackRnrRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.NackRnrRx = &value
	return obj
}

// Reordered frames received.
// ReorderedRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) ReorderedRx() uint64 {

	return *obj.obj.ReorderedRx

}

// Reordered frames received.
// ReorderedRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasReorderedRx() bool {
	return obj.obj.ReorderedRx != nil
}

// Reordered frames received.
// SetReorderedRx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetReorderedRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.ReorderedRx = &value
	return obj
}

// Duplicate frames received.
// DuplicateRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) DuplicateRx() uint64 {

	return *obj.obj.DuplicateRx

}

// Duplicate frames received.
// DuplicateRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasDuplicateRx() bool {
	return obj.obj.DuplicateRx != nil
}

// Duplicate frames received.
// SetDuplicateRx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetDuplicateRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.DuplicateRx = &value
	return obj
}

// ECN-CE received.
// EcnCeRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) EcnCeRx() uint64 {

	return *obj.obj.EcnCeRx

}

// ECN-CE received.
// EcnCeRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasEcnCeRx() bool {
	return obj.obj.EcnCeRx != nil
}

// ECN-CE received.
// SetEcnCeRx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetEcnCeRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.EcnCeRx = &value
	return obj
}

// CNP transmitted.
// CnpTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) CnpTx() uint64 {

	return *obj.obj.CnpTx

}

// CNP transmitted.
// CnpTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasCnpTx() bool {
	return obj.obj.CnpTx != nil
}

// CNP transmitted.
// SetCnpTx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetCnpTx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.CnpTx = &value
	return obj
}

// CNP received.
// CnpRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) CnpRx() uint64 {

	return *obj.obj.CnpRx

}

// CNP received.
// CnpRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasCnpRx() bool {
	return obj.obj.CnpRx != nil
}

// CNP received.
// SetCnpRx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetCnpRx(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.CnpRx = &value
	return obj
}

// Minimum latency in nanoseconds.
// MinLatencyNs returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) MinLatencyNs() uint64 {

	return *obj.obj.MinLatencyNs

}

// Minimum latency in nanoseconds.
// MinLatencyNs returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasMinLatencyNs() bool {
	return obj.obj.MinLatencyNs != nil
}

// Minimum latency in nanoseconds.
// SetMinLatencyNs sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetMinLatencyNs(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.MinLatencyNs = &value
	return obj
}

// Maximum latency in nanoseconds.
// MaxLatencyNs returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) MaxLatencyNs() uint64 {

	return *obj.obj.MaxLatencyNs

}

// Maximum latency in nanoseconds.
// MaxLatencyNs returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasMaxLatencyNs() bool {
	return obj.obj.MaxLatencyNs != nil
}

// Maximum latency in nanoseconds.
// SetMaxLatencyNs sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetMaxLatencyNs(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.MaxLatencyNs = &value
	return obj
}

// Average latency in nanoseconds.
// AvgLatencyNs returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) AvgLatencyNs() uint64 {

	return *obj.obj.AvgLatencyNs

}

// Average latency in nanoseconds.
// AvgLatencyNs returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) HasAvgLatencyNs() bool {
	return obj.obj.AvgLatencyNs != nil
}

// Average latency in nanoseconds.
// SetAvgLatencyNs sets the uint64 value in the CollectiveCommunicationsSingleCollectiveQpMetric object
func (obj *collectiveCommunicationsSingleCollectiveQpMetric) SetAvgLatencyNs(value uint64) CollectiveCommunicationsSingleCollectiveQpMetric {

	obj.obj.AvgLatencyNs = &value
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsSingleCollectiveQpMetric) setDefault() {

}
