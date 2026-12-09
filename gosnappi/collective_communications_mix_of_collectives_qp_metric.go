package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesQpMetric *****
type collectiveCommunicationsMixOfCollectivesQpMetric struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesQpMetric
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesQpMetric
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesQpMetric
}

func NewCollectiveCommunicationsMixOfCollectivesQpMetric() CollectiveCommunicationsMixOfCollectivesQpMetric {
	obj := collectiveCommunicationsMixOfCollectivesQpMetric{obj: &otg.CollectiveCommunicationsMixOfCollectivesQpMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) msg() *otg.CollectiveCommunicationsMixOfCollectivesQpMetric {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesQpMetric) CollectiveCommunicationsMixOfCollectivesQpMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesQpMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesQpMetric
}

type marshalCollectiveCommunicationsMixOfCollectivesQpMetric interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesQpMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesQpMetric
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesQpMetric, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesQpMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesQpMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesQpMetric to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesQpMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesQpMetric
}

type unMarshalCollectiveCommunicationsMixOfCollectivesQpMetric interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesQpMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesQpMetric
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesQpMetric) (CollectiveCommunicationsMixOfCollectivesQpMetric, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesQpMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesQpMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesQpMetric from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) Marshal() marshalCollectiveCommunicationsMixOfCollectivesQpMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesQpMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesQpMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesQpMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesQpMetric) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesQpMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesQpMetric) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesQpMetric) (CollectiveCommunicationsMixOfCollectivesQpMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesQpMetric) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesQpMetric) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesQpMetric) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesQpMetric) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesQpMetric) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesQpMetric) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) Clone() (CollectiveCommunicationsMixOfCollectivesQpMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesQpMetric()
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

// CollectiveCommunicationsMixOfCollectivesQpMetric is one row of queue-pair (QP) metrics.
type CollectiveCommunicationsMixOfCollectivesQpMetric interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesQpMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesQpMetric
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesQpMetric
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesQpMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesQpMetric
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesQpMetric) CollectiveCommunicationsMixOfCollectivesQpMetric
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesQpMetric
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesQpMetric
	// validate validates CollectiveCommunicationsMixOfCollectivesQpMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesQpMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// WorkloadSet returns string, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	WorkloadSet() string
	// SetWorkloadSet assigns string provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetWorkloadSet(value string) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasWorkloadSet checks if WorkloadSet has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasWorkloadSet() bool
	// Workload returns string, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	Workload() string
	// SetWorkload assigns string provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetWorkload(value string) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasWorkload checks if Workload has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasWorkload() bool
	// Operation returns string, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	Operation() string
	// SetOperation assigns string provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetOperation(value string) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasOperation checks if Operation has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasOperation() bool
	// ProcessGroup returns string, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	ProcessGroup() string
	// SetProcessGroup assigns string provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasProcessGroup checks if ProcessGroup has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasProcessGroup() bool
	// DataSizeBytes returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	DataSizeBytes() uint64
	// SetDataSizeBytes assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetDataSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasDataSizeBytes checks if DataSizeBytes has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasDataSizeBytes() bool
	// Collective returns string, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	Collective() string
	// SetCollective assigns string provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetCollective(value string) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasCollective checks if Collective has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasCollective() bool
	// SrcQpId returns uint32, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	SrcQpId() uint32
	// SetSrcQpId assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetSrcQpId(value uint32) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasSrcQpId checks if SrcQpId has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasSrcQpId() bool
	// DstQpId returns uint32, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	DstQpId() uint32
	// SetDstQpId assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetDstQpId(value uint32) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasDstQpId checks if DstQpId has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasDstQpId() bool
	// SourceRank returns uint32, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	SourceRank() uint32
	// SetSourceRank assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetSourceRank(value uint32) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasSourceRank checks if SourceRank has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasSourceRank() bool
	// DestinationRank returns uint32, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	DestinationRank() uint32
	// SetDestinationRank assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetDestinationRank(value uint32) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasDestinationRank checks if DestinationRank has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasDestinationRank() bool
	// MessagesSent returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	MessagesSent() uint64
	// SetMessagesSent assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetMessagesSent(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasMessagesSent checks if MessagesSent has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasMessagesSent() bool
	// MessagesReceived returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	MessagesReceived() uint64
	// SetMessagesReceived assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetMessagesReceived(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasMessagesReceived checks if MessagesReceived has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasMessagesReceived() bool
	// MessagesFailed returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	MessagesFailed() uint64
	// SetMessagesFailed assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetMessagesFailed(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasMessagesFailed checks if MessagesFailed has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasMessagesFailed() bool
	// BytesTx returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	BytesTx() uint64
	// SetBytesTx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetBytesTx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasBytesTx checks if BytesTx has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasBytesTx() bool
	// BytesRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	BytesRx() uint64
	// SetBytesRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetBytesRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasBytesRx checks if BytesRx has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasBytesRx() bool
	// FramesTx returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	FramesTx() uint64
	// SetFramesTx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetFramesTx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasFramesTx checks if FramesTx has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasFramesTx() bool
	// FramesRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	FramesRx() uint64
	// SetFramesRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetFramesRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasFramesRx checks if FramesRx has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasFramesRx() bool
	// FramesDelta returns int32, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	FramesDelta() int32
	// SetFramesDelta assigns int32 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetFramesDelta(value int32) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasFramesDelta checks if FramesDelta has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasFramesDelta() bool
	// FramesSeqError returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	FramesSeqError() uint64
	// SetFramesSeqError assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetFramesSeqError(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasFramesSeqError checks if FramesSeqError has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasFramesSeqError() bool
	// FramesReTx returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	FramesReTx() uint64
	// SetFramesReTx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetFramesReTx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasFramesReTx checks if FramesReTx has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasFramesReTx() bool
	// AckTx returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	AckTx() uint64
	// SetAckTx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetAckTx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasAckTx checks if AckTx has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasAckTx() bool
	// AckRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	AckRx() uint64
	// SetAckRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetAckRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasAckRx checks if AckRx has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasAckRx() bool
	// NackTx returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	NackTx() uint64
	// SetNackTx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetNackTx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasNackTx checks if NackTx has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasNackTx() bool
	// NackRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	NackRx() uint64
	// SetNackRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetNackRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasNackRx checks if NackRx has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasNackRx() bool
	// NackRnrRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	NackRnrRx() uint64
	// SetNackRnrRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetNackRnrRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasNackRnrRx checks if NackRnrRx has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasNackRnrRx() bool
	// ReorderedRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	ReorderedRx() uint64
	// SetReorderedRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetReorderedRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasReorderedRx checks if ReorderedRx has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasReorderedRx() bool
	// DuplicateRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	DuplicateRx() uint64
	// SetDuplicateRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetDuplicateRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasDuplicateRx checks if DuplicateRx has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasDuplicateRx() bool
	// EcnCeRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	EcnCeRx() uint64
	// SetEcnCeRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetEcnCeRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasEcnCeRx checks if EcnCeRx has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasEcnCeRx() bool
	// CnpTx returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	CnpTx() uint64
	// SetCnpTx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetCnpTx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasCnpTx checks if CnpTx has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasCnpTx() bool
	// CnpRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	CnpRx() uint64
	// SetCnpRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetCnpRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasCnpRx checks if CnpRx has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasCnpRx() bool
	// MinLatencyNs returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	MinLatencyNs() uint64
	// SetMinLatencyNs assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetMinLatencyNs(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasMinLatencyNs checks if MinLatencyNs has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasMinLatencyNs() bool
	// AvgLatencyNs returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	AvgLatencyNs() uint64
	// SetAvgLatencyNs assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetAvgLatencyNs(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasAvgLatencyNs checks if AvgLatencyNs has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasAvgLatencyNs() bool
	// MaxLatencyNs returns uint64, set in CollectiveCommunicationsMixOfCollectivesQpMetric.
	MaxLatencyNs() uint64
	// SetMaxLatencyNs assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesQpMetric
	SetMaxLatencyNs(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric
	// HasMaxLatencyNs checks if MaxLatencyNs has been set in CollectiveCommunicationsMixOfCollectivesQpMetric
	HasMaxLatencyNs() bool
}

// The workload set (tenant) that owns this collective.
// WorkloadSet returns a string
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) WorkloadSet() string {

	return *obj.obj.WorkloadSet

}

// The workload set (tenant) that owns this collective.
// WorkloadSet returns a string
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasWorkloadSet() bool {
	return obj.obj.WorkloadSet != nil
}

// The workload set (tenant) that owns this collective.
// SetWorkloadSet sets the string value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetWorkloadSet(value string) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.WorkloadSet = &value
	return obj
}

// The name of the workload, within the workload set, that owns this collective.
// Workload returns a string
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) Workload() string {

	return *obj.obj.Workload

}

// The name of the workload, within the workload set, that owns this collective.
// Workload returns a string
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasWorkload() bool {
	return obj.obj.Workload != nil
}

// The name of the workload, within the workload set, that owns this collective.
// SetWorkload sets the string value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetWorkload(value string) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.Workload = &value
	return obj
}

// Name of the operation that owns this queue pair.
// Operation returns a string
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) Operation() string {

	return *obj.obj.Operation

}

// Name of the operation that owns this queue pair.
// Operation returns a string
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasOperation() bool {
	return obj.obj.Operation != nil
}

// Name of the operation that owns this queue pair.
// SetOperation sets the string value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetOperation(value string) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.Operation = &value
	return obj
}

// The process group whose NPUs executed the collective.
// ProcessGroup returns a string
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) ProcessGroup() string {

	return *obj.obj.ProcessGroup

}

// The process group whose NPUs executed the collective.
// ProcessGroup returns a string
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasProcessGroup() bool {
	return obj.obj.ProcessGroup != nil
}

// The process group whose NPUs executed the collective.
// SetProcessGroup sets the string value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.ProcessGroup = &value
	return obj
}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) DataSizeBytes() uint64 {

	return *obj.obj.DataSizeBytes

}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasDataSizeBytes() bool {
	return obj.obj.DataSizeBytes != nil
}

// Total data size in bytes of the collective across ranks.
// SetDataSizeBytes sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetDataSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.DataSizeBytes = &value
	return obj
}

// The collective algorithm type of the operation that owns this queue pair.
// Collective returns a string
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) Collective() string {

	return *obj.obj.Collective

}

// The collective algorithm type of the operation that owns this queue pair.
// Collective returns a string
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasCollective() bool {
	return obj.obj.Collective != nil
}

// The collective algorithm type of the operation that owns this queue pair.
// SetCollective sets the string value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetCollective(value string) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.Collective = &value
	return obj
}

// Source QP ID.
// SrcQpId returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SrcQpId() uint32 {

	return *obj.obj.SrcQpId

}

// Source QP ID.
// SrcQpId returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasSrcQpId() bool {
	return obj.obj.SrcQpId != nil
}

// Source QP ID.
// SetSrcQpId sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetSrcQpId(value uint32) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.SrcQpId = &value
	return obj
}

// Destination QP ID.
// DstQpId returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) DstQpId() uint32 {

	return *obj.obj.DstQpId

}

// Destination QP ID.
// DstQpId returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasDstQpId() bool {
	return obj.obj.DstQpId != nil
}

// Destination QP ID.
// SetDstQpId sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetDstQpId(value uint32) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.DstQpId = &value
	return obj
}

// Source rank.
// SourceRank returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SourceRank() uint32 {

	return *obj.obj.SourceRank

}

// Source rank.
// SourceRank returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasSourceRank() bool {
	return obj.obj.SourceRank != nil
}

// Source rank.
// SetSourceRank sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetSourceRank(value uint32) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.SourceRank = &value
	return obj
}

// Destination rank.
// DestinationRank returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) DestinationRank() uint32 {

	return *obj.obj.DestinationRank

}

// Destination rank.
// DestinationRank returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasDestinationRank() bool {
	return obj.obj.DestinationRank != nil
}

// Destination rank.
// SetDestinationRank sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetDestinationRank(value uint32) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.DestinationRank = &value
	return obj
}

// Messages sent.
// MessagesSent returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) MessagesSent() uint64 {

	return *obj.obj.MessagesSent

}

// Messages sent.
// MessagesSent returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasMessagesSent() bool {
	return obj.obj.MessagesSent != nil
}

// Messages sent.
// SetMessagesSent sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetMessagesSent(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.MessagesSent = &value
	return obj
}

// Messages received.
// MessagesReceived returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) MessagesReceived() uint64 {

	return *obj.obj.MessagesReceived

}

// Messages received.
// MessagesReceived returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasMessagesReceived() bool {
	return obj.obj.MessagesReceived != nil
}

// Messages received.
// SetMessagesReceived sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetMessagesReceived(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.MessagesReceived = &value
	return obj
}

// Messages failed.
// MessagesFailed returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) MessagesFailed() uint64 {

	return *obj.obj.MessagesFailed

}

// Messages failed.
// MessagesFailed returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasMessagesFailed() bool {
	return obj.obj.MessagesFailed != nil
}

// Messages failed.
// SetMessagesFailed sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetMessagesFailed(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.MessagesFailed = &value
	return obj
}

// Total bytes Tx (this includes retransmitted bytes as well).
// BytesTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) BytesTx() uint64 {

	return *obj.obj.BytesTx

}

// Total bytes Tx (this includes retransmitted bytes as well).
// BytesTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasBytesTx() bool {
	return obj.obj.BytesTx != nil
}

// Total bytes Tx (this includes retransmitted bytes as well).
// SetBytesTx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetBytesTx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.BytesTx = &value
	return obj
}

// Total bytes Rx (this includes retransmitted bytes as well).
// BytesRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) BytesRx() uint64 {

	return *obj.obj.BytesRx

}

// Total bytes Rx (this includes retransmitted bytes as well).
// BytesRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasBytesRx() bool {
	return obj.obj.BytesRx != nil
}

// Total bytes Rx (this includes retransmitted bytes as well).
// SetBytesRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetBytesRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.BytesRx = &value
	return obj
}

// Frames Tx.
// FramesTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) FramesTx() uint64 {

	return *obj.obj.FramesTx

}

// Frames Tx.
// FramesTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasFramesTx() bool {
	return obj.obj.FramesTx != nil
}

// Frames Tx.
// SetFramesTx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetFramesTx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.FramesTx = &value
	return obj
}

// Frames Rx.
// FramesRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) FramesRx() uint64 {

	return *obj.obj.FramesRx

}

// Frames Rx.
// FramesRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasFramesRx() bool {
	return obj.obj.FramesRx != nil
}

// Frames Rx.
// SetFramesRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetFramesRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.FramesRx = &value
	return obj
}

// Frames delta.
// FramesDelta returns a int32
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) FramesDelta() int32 {

	return *obj.obj.FramesDelta

}

// Frames delta.
// FramesDelta returns a int32
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasFramesDelta() bool {
	return obj.obj.FramesDelta != nil
}

// Frames delta.
// SetFramesDelta sets the int32 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetFramesDelta(value int32) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.FramesDelta = &value
	return obj
}

// Frames sequence error.
// FramesSeqError returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) FramesSeqError() uint64 {

	return *obj.obj.FramesSeqError

}

// Frames sequence error.
// FramesSeqError returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasFramesSeqError() bool {
	return obj.obj.FramesSeqError != nil
}

// Frames sequence error.
// SetFramesSeqError sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetFramesSeqError(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.FramesSeqError = &value
	return obj
}

// Frames ReTx.
// FramesReTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) FramesReTx() uint64 {

	return *obj.obj.FramesReTx

}

// Frames ReTx.
// FramesReTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasFramesReTx() bool {
	return obj.obj.FramesReTx != nil
}

// Frames ReTx.
// SetFramesReTx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetFramesReTx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.FramesReTx = &value
	return obj
}

// ACK Tx.
// AckTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) AckTx() uint64 {

	return *obj.obj.AckTx

}

// ACK Tx.
// AckTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasAckTx() bool {
	return obj.obj.AckTx != nil
}

// ACK Tx.
// SetAckTx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetAckTx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.AckTx = &value
	return obj
}

// ACK Rx.
// AckRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) AckRx() uint64 {

	return *obj.obj.AckRx

}

// ACK Rx.
// AckRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasAckRx() bool {
	return obj.obj.AckRx != nil
}

// ACK Rx.
// SetAckRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetAckRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.AckRx = &value
	return obj
}

// NACK Tx.
// NackTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) NackTx() uint64 {

	return *obj.obj.NackTx

}

// NACK Tx.
// NackTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasNackTx() bool {
	return obj.obj.NackTx != nil
}

// NACK Tx.
// SetNackTx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetNackTx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.NackTx = &value
	return obj
}

// NACK Rx.
// NackRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) NackRx() uint64 {

	return *obj.obj.NackRx

}

// NACK Rx.
// NackRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasNackRx() bool {
	return obj.obj.NackRx != nil
}

// NACK Rx.
// SetNackRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetNackRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.NackRx = &value
	return obj
}

// NACK RNR Rx.
// NackRnrRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) NackRnrRx() uint64 {

	return *obj.obj.NackRnrRx

}

// NACK RNR Rx.
// NackRnrRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasNackRnrRx() bool {
	return obj.obj.NackRnrRx != nil
}

// NACK RNR Rx.
// SetNackRnrRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetNackRnrRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.NackRnrRx = &value
	return obj
}

// Reordered Rx.
// ReorderedRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) ReorderedRx() uint64 {

	return *obj.obj.ReorderedRx

}

// Reordered Rx.
// ReorderedRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasReorderedRx() bool {
	return obj.obj.ReorderedRx != nil
}

// Reordered Rx.
// SetReorderedRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetReorderedRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.ReorderedRx = &value
	return obj
}

// Duplicate Rx.
// DuplicateRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) DuplicateRx() uint64 {

	return *obj.obj.DuplicateRx

}

// Duplicate Rx.
// DuplicateRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasDuplicateRx() bool {
	return obj.obj.DuplicateRx != nil
}

// Duplicate Rx.
// SetDuplicateRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetDuplicateRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.DuplicateRx = &value
	return obj
}

// ECN-CE Rx.
// EcnCeRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) EcnCeRx() uint64 {

	return *obj.obj.EcnCeRx

}

// ECN-CE Rx.
// EcnCeRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasEcnCeRx() bool {
	return obj.obj.EcnCeRx != nil
}

// ECN-CE Rx.
// SetEcnCeRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetEcnCeRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.EcnCeRx = &value
	return obj
}

// CNP Tx.
// CnpTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) CnpTx() uint64 {

	return *obj.obj.CnpTx

}

// CNP Tx.
// CnpTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasCnpTx() bool {
	return obj.obj.CnpTx != nil
}

// CNP Tx.
// SetCnpTx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetCnpTx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.CnpTx = &value
	return obj
}

// CNP Rx.
// CnpRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) CnpRx() uint64 {

	return *obj.obj.CnpRx

}

// CNP Rx.
// CnpRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasCnpRx() bool {
	return obj.obj.CnpRx != nil
}

// CNP Rx.
// SetCnpRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetCnpRx(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.CnpRx = &value
	return obj
}

// Minimum latency in nanoseconds.
// MinLatencyNs returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) MinLatencyNs() uint64 {

	return *obj.obj.MinLatencyNs

}

// Minimum latency in nanoseconds.
// MinLatencyNs returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasMinLatencyNs() bool {
	return obj.obj.MinLatencyNs != nil
}

// Minimum latency in nanoseconds.
// SetMinLatencyNs sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetMinLatencyNs(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.MinLatencyNs = &value
	return obj
}

// Average latency in nanoseconds.
// AvgLatencyNs returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) AvgLatencyNs() uint64 {

	return *obj.obj.AvgLatencyNs

}

// Average latency in nanoseconds.
// AvgLatencyNs returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasAvgLatencyNs() bool {
	return obj.obj.AvgLatencyNs != nil
}

// Average latency in nanoseconds.
// SetAvgLatencyNs sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetAvgLatencyNs(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.AvgLatencyNs = &value
	return obj
}

// Maximum latency in nanoseconds.
// MaxLatencyNs returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) MaxLatencyNs() uint64 {

	return *obj.obj.MaxLatencyNs

}

// Maximum latency in nanoseconds.
// MaxLatencyNs returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) HasMaxLatencyNs() bool {
	return obj.obj.MaxLatencyNs != nil
}

// Maximum latency in nanoseconds.
// SetMaxLatencyNs sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesQpMetric object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) SetMaxLatencyNs(value uint64) CollectiveCommunicationsMixOfCollectivesQpMetric {

	obj.obj.MaxLatencyNs = &value
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetric) setDefault() {

}
