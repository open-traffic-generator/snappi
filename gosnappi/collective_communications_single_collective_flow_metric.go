package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectiveFlowMetric *****
type collectiveCommunicationsSingleCollectiveFlowMetric struct {
	validation
	obj          *otg.CollectiveCommunicationsSingleCollectiveFlowMetric
	marshaller   marshalCollectiveCommunicationsSingleCollectiveFlowMetric
	unMarshaller unMarshalCollectiveCommunicationsSingleCollectiveFlowMetric
}

func NewCollectiveCommunicationsSingleCollectiveFlowMetric() CollectiveCommunicationsSingleCollectiveFlowMetric {
	obj := collectiveCommunicationsSingleCollectiveFlowMetric{obj: &otg.CollectiveCommunicationsSingleCollectiveFlowMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) msg() *otg.CollectiveCommunicationsSingleCollectiveFlowMetric {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) setMsg(msg *otg.CollectiveCommunicationsSingleCollectiveFlowMetric) CollectiveCommunicationsSingleCollectiveFlowMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectiveFlowMetric struct {
	obj *collectiveCommunicationsSingleCollectiveFlowMetric
}

type marshalCollectiveCommunicationsSingleCollectiveFlowMetric interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectiveFlowMetric to protobuf object *otg.CollectiveCommunicationsSingleCollectiveFlowMetric
	ToProto() (*otg.CollectiveCommunicationsSingleCollectiveFlowMetric, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectiveFlowMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectiveFlowMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectiveFlowMetric to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectiveFlowMetric struct {
	obj *collectiveCommunicationsSingleCollectiveFlowMetric
}

type unMarshalCollectiveCommunicationsSingleCollectiveFlowMetric interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectiveFlowMetric from protobuf object *otg.CollectiveCommunicationsSingleCollectiveFlowMetric
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveFlowMetric) (CollectiveCommunicationsSingleCollectiveFlowMetric, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectiveFlowMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectiveFlowMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectiveFlowMetric from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) Marshal() marshalCollectiveCommunicationsSingleCollectiveFlowMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectiveFlowMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveFlowMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectiveFlowMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectiveFlowMetric) ToProto() (*otg.CollectiveCommunicationsSingleCollectiveFlowMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectiveFlowMetric) FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveFlowMetric) (CollectiveCommunicationsSingleCollectiveFlowMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectiveFlowMetric) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveFlowMetric) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveFlowMetric) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveFlowMetric) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveFlowMetric) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveFlowMetric) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) Clone() (CollectiveCommunicationsSingleCollectiveFlowMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectiveFlowMetric()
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

// CollectiveCommunicationsSingleCollectiveFlowMetric is one row of flow metrics.
type CollectiveCommunicationsSingleCollectiveFlowMetric interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectiveFlowMetric to protobuf object *otg.CollectiveCommunicationsSingleCollectiveFlowMetric
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectiveFlowMetric
	// setMsg unmarshals CollectiveCommunicationsSingleCollectiveFlowMetric from protobuf object *otg.CollectiveCommunicationsSingleCollectiveFlowMetric
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectiveFlowMetric) CollectiveCommunicationsSingleCollectiveFlowMetric
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectiveFlowMetric
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveFlowMetric
	// validate validates CollectiveCommunicationsSingleCollectiveFlowMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectiveFlowMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// DataSizeBytes returns uint64, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	DataSizeBytes() uint64
	// SetDataSizeBytes assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetDataSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasDataSizeBytes checks if DataSizeBytes has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasDataSizeBytes() bool
	// Collective returns string, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	Collective() string
	// SetCollective assigns string provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetCollective(value string) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasCollective checks if Collective has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasCollective() bool
	// Iteration returns uint32, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	Iteration() uint32
	// SetIteration assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetIteration(value uint32) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasIteration checks if Iteration has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasIteration() bool
	// SourceRank returns uint32, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	SourceRank() uint32
	// SetSourceRank assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetSourceRank(value uint32) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasSourceRank checks if SourceRank has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasSourceRank() bool
	// DestinationRank returns uint32, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	DestinationRank() uint32
	// SetDestinationRank assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetDestinationRank(value uint32) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasDestinationRank checks if DestinationRank has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasDestinationRank() bool
	// ChannelId returns uint32, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	ChannelId() uint32
	// SetChannelId assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetChannelId(value uint32) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasChannelId checks if ChannelId has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasChannelId() bool
	// EmulatedTxComponent returns string, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	EmulatedTxComponent() string
	// SetEmulatedTxComponent assigns string provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetEmulatedTxComponent(value string) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasEmulatedTxComponent checks if EmulatedTxComponent has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasEmulatedTxComponent() bool
	// TransmitType returns string, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	TransmitType() string
	// SetTransmitType assigns string provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetTransmitType(value string) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasTransmitType checks if TransmitType has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasTransmitType() bool
	// DataChunkTransferId returns uint32, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	DataChunkTransferId() uint32
	// SetDataChunkTransferId assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetDataChunkTransferId(value uint32) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasDataChunkTransferId checks if DataChunkTransferId has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasDataChunkTransferId() bool
	// DestinationQpId returns uint32, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	DestinationQpId() uint32
	// SetDestinationQpId assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetDestinationQpId(value uint32) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasDestinationQpId checks if DestinationQpId has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasDestinationQpId() bool
	// BufferOffset returns uint64, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	BufferOffset() uint64
	// SetBufferOffset assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetBufferOffset(value uint64) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasBufferOffset checks if BufferOffset has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasBufferOffset() bool
	// ChunkCount returns uint32, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	ChunkCount() uint32
	// SetChunkCount assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetChunkCount(value uint32) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasChunkCount checks if ChunkCount has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasChunkCount() bool
	// FlowSizeBytes returns uint64, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	FlowSizeBytes() uint64
	// SetFlowSizeBytes assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetFlowSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasFlowSizeBytes checks if FlowSizeBytes has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasFlowSizeBytes() bool
	// StartMs returns float32, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	StartMs() float32
	// SetStartMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetStartMs(value float32) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasStartMs checks if StartMs has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasStartMs() bool
	// EndMs returns float32, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	EndMs() float32
	// SetEndMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetEndMs(value float32) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasEndMs checks if EndMs has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasEndMs() bool
	// CompletionTimeMs returns float32, set in CollectiveCommunicationsSingleCollectiveFlowMetric.
	CompletionTimeMs() float32
	// SetCompletionTimeMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveFlowMetric
	SetCompletionTimeMs(value float32) CollectiveCommunicationsSingleCollectiveFlowMetric
	// HasCompletionTimeMs checks if CompletionTimeMs has been set in CollectiveCommunicationsSingleCollectiveFlowMetric
	HasCompletionTimeMs() bool
}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) DataSizeBytes() uint64 {

	return *obj.obj.DataSizeBytes

}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasDataSizeBytes() bool {
	return obj.obj.DataSizeBytes != nil
}

// Total data size in bytes of the collective across ranks.
// SetDataSizeBytes sets the uint64 value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetDataSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.DataSizeBytes = &value
	return obj
}

// Collective operation name.
// Collective returns a string
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) Collective() string {

	return *obj.obj.Collective

}

// Collective operation name.
// Collective returns a string
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasCollective() bool {
	return obj.obj.Collective != nil
}

// Collective operation name.
// SetCollective sets the string value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetCollective(value string) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.Collective = &value
	return obj
}

// Iteration number.
// Iteration returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) Iteration() uint32 {

	return *obj.obj.Iteration

}

// Iteration number.
// Iteration returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasIteration() bool {
	return obj.obj.Iteration != nil
}

// Iteration number.
// SetIteration sets the uint32 value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetIteration(value uint32) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.Iteration = &value
	return obj
}

// Source rank of the flow.
// SourceRank returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SourceRank() uint32 {

	return *obj.obj.SourceRank

}

// Source rank of the flow.
// SourceRank returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasSourceRank() bool {
	return obj.obj.SourceRank != nil
}

// Source rank of the flow.
// SetSourceRank sets the uint32 value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetSourceRank(value uint32) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.SourceRank = &value
	return obj
}

// Destination rank of the flow.
// DestinationRank returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) DestinationRank() uint32 {

	return *obj.obj.DestinationRank

}

// Destination rank of the flow.
// DestinationRank returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasDestinationRank() bool {
	return obj.obj.DestinationRank != nil
}

// Destination rank of the flow.
// SetDestinationRank sets the uint32 value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetDestinationRank(value uint32) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.DestinationRank = &value
	return obj
}

// Communication channel ID.
// ChannelId returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) ChannelId() uint32 {

	return *obj.obj.ChannelId

}

// Communication channel ID.
// ChannelId returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasChannelId() bool {
	return obj.obj.ChannelId != nil
}

// Communication channel ID.
// SetChannelId sets the uint32 value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetChannelId(value uint32) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.ChannelId = &value
	return obj
}

// Emulated infra component source of the flow transfer.
// EmulatedTxComponent returns a string
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) EmulatedTxComponent() string {

	return *obj.obj.EmulatedTxComponent

}

// Emulated infra component source of the flow transfer.
// EmulatedTxComponent returns a string
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasEmulatedTxComponent() bool {
	return obj.obj.EmulatedTxComponent != nil
}

// Emulated infra component source of the flow transfer.
// SetEmulatedTxComponent sets the string value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetEmulatedTxComponent(value string) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.EmulatedTxComponent = &value
	return obj
}

// Whether via NPU interconnect or NIC network interconnects.
// TransmitType returns a string
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) TransmitType() string {

	return *obj.obj.TransmitType

}

// Whether via NPU interconnect or NIC network interconnects.
// TransmitType returns a string
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasTransmitType() bool {
	return obj.obj.TransmitType != nil
}

// Whether via NPU interconnect or NIC network interconnects.
// SetTransmitType sets the string value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetTransmitType(value string) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.TransmitType = &value
	return obj
}

// Data Chunk Transfer ID.
// DataChunkTransferId returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) DataChunkTransferId() uint32 {

	return *obj.obj.DataChunkTransferId

}

// Data Chunk Transfer ID.
// DataChunkTransferId returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasDataChunkTransferId() bool {
	return obj.obj.DataChunkTransferId != nil
}

// Data Chunk Transfer ID.
// SetDataChunkTransferId sets the uint32 value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetDataChunkTransferId(value uint32) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.DataChunkTransferId = &value
	return obj
}

// Destination Queue pair ID.
// DestinationQpId returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) DestinationQpId() uint32 {

	return *obj.obj.DestinationQpId

}

// Destination Queue pair ID.
// DestinationQpId returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasDestinationQpId() bool {
	return obj.obj.DestinationQpId != nil
}

// Destination Queue pair ID.
// SetDestinationQpId sets the uint32 value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetDestinationQpId(value uint32) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.DestinationQpId = &value
	return obj
}

// Buffer offset where the chunk starts.
// BufferOffset returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) BufferOffset() uint64 {

	return *obj.obj.BufferOffset

}

// Buffer offset where the chunk starts.
// BufferOffset returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasBufferOffset() bool {
	return obj.obj.BufferOffset != nil
}

// Buffer offset where the chunk starts.
// SetBufferOffset sets the uint64 value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetBufferOffset(value uint64) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.BufferOffset = &value
	return obj
}

// Number of chunks being transmitted.
// ChunkCount returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) ChunkCount() uint32 {

	return *obj.obj.ChunkCount

}

// Number of chunks being transmitted.
// ChunkCount returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasChunkCount() bool {
	return obj.obj.ChunkCount != nil
}

// Number of chunks being transmitted.
// SetChunkCount sets the uint32 value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetChunkCount(value uint32) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.ChunkCount = &value
	return obj
}

// Flow size in Bytes.
// FlowSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) FlowSizeBytes() uint64 {

	return *obj.obj.FlowSizeBytes

}

// Flow size in Bytes.
// FlowSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasFlowSizeBytes() bool {
	return obj.obj.FlowSizeBytes != nil
}

// Flow size in Bytes.
// SetFlowSizeBytes sets the uint64 value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetFlowSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.FlowSizeBytes = &value
	return obj
}

// Start time of the flow expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// StartMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) StartMs() float32 {

	return *obj.obj.StartMs

}

// Start time of the flow expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// StartMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasStartMs() bool {
	return obj.obj.StartMs != nil
}

// Start time of the flow expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetStartMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetStartMs(value float32) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.StartMs = &value
	return obj
}

// End time of the flow expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// EndMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) EndMs() float32 {

	return *obj.obj.EndMs

}

// End time of the flow expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// EndMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasEndMs() bool {
	return obj.obj.EndMs != nil
}

// End time of the flow expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetEndMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetEndMs(value float32) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.EndMs = &value
	return obj
}

// Completion time of the flow expressed in ms.
// CompletionTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) CompletionTimeMs() float32 {

	return *obj.obj.CompletionTimeMs

}

// Completion time of the flow expressed in ms.
// CompletionTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) HasCompletionTimeMs() bool {
	return obj.obj.CompletionTimeMs != nil
}

// Completion time of the flow expressed in ms.
// SetCompletionTimeMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveFlowMetric object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) SetCompletionTimeMs(value float32) CollectiveCommunicationsSingleCollectiveFlowMetric {

	obj.obj.CompletionTimeMs = &value
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetric) setDefault() {

}
