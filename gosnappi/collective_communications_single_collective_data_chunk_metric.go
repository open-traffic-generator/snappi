package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectiveDataChunkMetric *****
type collectiveCommunicationsSingleCollectiveDataChunkMetric struct {
	validation
	obj          *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric
	marshaller   marshalCollectiveCommunicationsSingleCollectiveDataChunkMetric
	unMarshaller unMarshalCollectiveCommunicationsSingleCollectiveDataChunkMetric
}

func NewCollectiveCommunicationsSingleCollectiveDataChunkMetric() CollectiveCommunicationsSingleCollectiveDataChunkMetric {
	obj := collectiveCommunicationsSingleCollectiveDataChunkMetric{obj: &otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) msg() *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) setMsg(msg *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectiveDataChunkMetric struct {
	obj *collectiveCommunicationsSingleCollectiveDataChunkMetric
}

type marshalCollectiveCommunicationsSingleCollectiveDataChunkMetric interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectiveDataChunkMetric to protobuf object *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric
	ToProto() (*otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectiveDataChunkMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectiveDataChunkMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectiveDataChunkMetric to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectiveDataChunkMetric struct {
	obj *collectiveCommunicationsSingleCollectiveDataChunkMetric
}

type unMarshalCollectiveCommunicationsSingleCollectiveDataChunkMetric interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectiveDataChunkMetric from protobuf object *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric) (CollectiveCommunicationsSingleCollectiveDataChunkMetric, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectiveDataChunkMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectiveDataChunkMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectiveDataChunkMetric from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) Marshal() marshalCollectiveCommunicationsSingleCollectiveDataChunkMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectiveDataChunkMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveDataChunkMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectiveDataChunkMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectiveDataChunkMetric) ToProto() (*otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectiveDataChunkMetric) FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric) (CollectiveCommunicationsSingleCollectiveDataChunkMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectiveDataChunkMetric) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveDataChunkMetric) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveDataChunkMetric) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveDataChunkMetric) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveDataChunkMetric) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveDataChunkMetric) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) Clone() (CollectiveCommunicationsSingleCollectiveDataChunkMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectiveDataChunkMetric()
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

// CollectiveCommunicationsSingleCollectiveDataChunkMetric is one row of data-chunk-transfer metrics.
type CollectiveCommunicationsSingleCollectiveDataChunkMetric interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectiveDataChunkMetric to protobuf object *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// setMsg unmarshals CollectiveCommunicationsSingleCollectiveDataChunkMetric from protobuf object *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectiveDataChunkMetric
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveDataChunkMetric
	// validate validates CollectiveCommunicationsSingleCollectiveDataChunkMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectiveDataChunkMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// DataSizeBytes returns uint64, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	DataSizeBytes() uint64
	// SetDataSizeBytes assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetDataSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasDataSizeBytes checks if DataSizeBytes has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasDataSizeBytes() bool
	// Collective returns string, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	Collective() string
	// SetCollective assigns string provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetCollective(value string) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasCollective checks if Collective has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasCollective() bool
	// Iteration returns uint32, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	Iteration() uint32
	// SetIteration assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetIteration(value uint32) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasIteration checks if Iteration has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasIteration() bool
	// SourceRank returns uint32, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	SourceRank() uint32
	// SetSourceRank assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetSourceRank(value uint32) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasSourceRank checks if SourceRank has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasSourceRank() bool
	// DestinationRank returns uint32, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	DestinationRank() uint32
	// SetDestinationRank assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetDestinationRank(value uint32) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasDestinationRank checks if DestinationRank has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasDestinationRank() bool
	// DataChunkTransferId returns uint32, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	DataChunkTransferId() uint32
	// SetDataChunkTransferId assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetDataChunkTransferId(value uint32) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasDataChunkTransferId checks if DataChunkTransferId has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasDataChunkTransferId() bool
	// BufferOffset returns uint64, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	BufferOffset() uint64
	// SetBufferOffset assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetBufferOffset(value uint64) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasBufferOffset checks if BufferOffset has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasBufferOffset() bool
	// ChunkCount returns uint32, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	ChunkCount() uint32
	// SetChunkCount assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetChunkCount(value uint32) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasChunkCount checks if ChunkCount has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasChunkCount() bool
	// ChannelId returns uint32, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	ChannelId() uint32
	// SetChannelId assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetChannelId(value uint32) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasChannelId checks if ChannelId has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasChannelId() bool
	// EmulatedTxComponent returns string, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	EmulatedTxComponent() string
	// SetEmulatedTxComponent assigns string provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetEmulatedTxComponent(value string) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasEmulatedTxComponent checks if EmulatedTxComponent has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasEmulatedTxComponent() bool
	// TransmitType returns string, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	TransmitType() string
	// SetTransmitType assigns string provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetTransmitType(value string) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasTransmitType checks if TransmitType has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasTransmitType() bool
	// ChunkSizeBytes returns uint64, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	ChunkSizeBytes() uint64
	// SetChunkSizeBytes assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetChunkSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasChunkSizeBytes checks if ChunkSizeBytes has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasChunkSizeBytes() bool
	// PayloadBytes returns uint64, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	PayloadBytes() uint64
	// SetPayloadBytes assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetPayloadBytes(value uint64) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasPayloadBytes checks if PayloadBytes has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasPayloadBytes() bool
	// StartMs returns float32, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	StartMs() float32
	// SetStartMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetStartMs(value float32) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasStartMs checks if StartMs has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasStartMs() bool
	// EndMs returns float32, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	EndMs() float32
	// SetEndMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetEndMs(value float32) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasEndMs checks if EndMs has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasEndMs() bool
	// CompletionTimeMs returns float32, set in CollectiveCommunicationsSingleCollectiveDataChunkMetric.
	CompletionTimeMs() float32
	// SetCompletionTimeMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetric
	SetCompletionTimeMs(value float32) CollectiveCommunicationsSingleCollectiveDataChunkMetric
	// HasCompletionTimeMs checks if CompletionTimeMs has been set in CollectiveCommunicationsSingleCollectiveDataChunkMetric
	HasCompletionTimeMs() bool
}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) DataSizeBytes() uint64 {

	return *obj.obj.DataSizeBytes

}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasDataSizeBytes() bool {
	return obj.obj.DataSizeBytes != nil
}

// Total data size in bytes of the collective across ranks.
// SetDataSizeBytes sets the uint64 value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetDataSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.DataSizeBytes = &value
	return obj
}

// Collective operation name.
// Collective returns a string
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) Collective() string {

	return *obj.obj.Collective

}

// Collective operation name.
// Collective returns a string
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasCollective() bool {
	return obj.obj.Collective != nil
}

// Collective operation name.
// SetCollective sets the string value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetCollective(value string) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.Collective = &value
	return obj
}

// Iteration number.
// Iteration returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) Iteration() uint32 {

	return *obj.obj.Iteration

}

// Iteration number.
// Iteration returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasIteration() bool {
	return obj.obj.Iteration != nil
}

// Iteration number.
// SetIteration sets the uint32 value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetIteration(value uint32) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.Iteration = &value
	return obj
}

// Source rank of the chunk transfer.
// SourceRank returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SourceRank() uint32 {

	return *obj.obj.SourceRank

}

// Source rank of the chunk transfer.
// SourceRank returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasSourceRank() bool {
	return obj.obj.SourceRank != nil
}

// Source rank of the chunk transfer.
// SetSourceRank sets the uint32 value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetSourceRank(value uint32) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.SourceRank = &value
	return obj
}

// Destination rank of the chunk transfer.
// DestinationRank returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) DestinationRank() uint32 {

	return *obj.obj.DestinationRank

}

// Destination rank of the chunk transfer.
// DestinationRank returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasDestinationRank() bool {
	return obj.obj.DestinationRank != nil
}

// Destination rank of the chunk transfer.
// SetDestinationRank sets the uint32 value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetDestinationRank(value uint32) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.DestinationRank = &value
	return obj
}

// Data Chunk Transfer ID.
// DataChunkTransferId returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) DataChunkTransferId() uint32 {

	return *obj.obj.DataChunkTransferId

}

// Data Chunk Transfer ID.
// DataChunkTransferId returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasDataChunkTransferId() bool {
	return obj.obj.DataChunkTransferId != nil
}

// Data Chunk Transfer ID.
// SetDataChunkTransferId sets the uint32 value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetDataChunkTransferId(value uint32) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.DataChunkTransferId = &value
	return obj
}

// Buffer offset where the chunk starts.
// BufferOffset returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) BufferOffset() uint64 {

	return *obj.obj.BufferOffset

}

// Buffer offset where the chunk starts.
// BufferOffset returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasBufferOffset() bool {
	return obj.obj.BufferOffset != nil
}

// Buffer offset where the chunk starts.
// SetBufferOffset sets the uint64 value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetBufferOffset(value uint64) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.BufferOffset = &value
	return obj
}

// Number of chunks being transmitted.
// ChunkCount returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) ChunkCount() uint32 {

	return *obj.obj.ChunkCount

}

// Number of chunks being transmitted.
// ChunkCount returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasChunkCount() bool {
	return obj.obj.ChunkCount != nil
}

// Number of chunks being transmitted.
// SetChunkCount sets the uint32 value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetChunkCount(value uint32) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.ChunkCount = &value
	return obj
}

// Communication channel ID.
// ChannelId returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) ChannelId() uint32 {

	return *obj.obj.ChannelId

}

// Communication channel ID.
// ChannelId returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasChannelId() bool {
	return obj.obj.ChannelId != nil
}

// Communication channel ID.
// SetChannelId sets the uint32 value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetChannelId(value uint32) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.ChannelId = &value
	return obj
}

// Emulated infra component source of the chunk transfer.
// EmulatedTxComponent returns a string
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) EmulatedTxComponent() string {

	return *obj.obj.EmulatedTxComponent

}

// Emulated infra component source of the chunk transfer.
// EmulatedTxComponent returns a string
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasEmulatedTxComponent() bool {
	return obj.obj.EmulatedTxComponent != nil
}

// Emulated infra component source of the chunk transfer.
// SetEmulatedTxComponent sets the string value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetEmulatedTxComponent(value string) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.EmulatedTxComponent = &value
	return obj
}

// Whether via NPU interconnect or NIC network interconnects.
// TransmitType returns a string
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) TransmitType() string {

	return *obj.obj.TransmitType

}

// Whether via NPU interconnect or NIC network interconnects.
// TransmitType returns a string
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasTransmitType() bool {
	return obj.obj.TransmitType != nil
}

// Whether via NPU interconnect or NIC network interconnects.
// SetTransmitType sets the string value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetTransmitType(value string) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.TransmitType = &value
	return obj
}

// Chunk size in Bytes.
// ChunkSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) ChunkSizeBytes() uint64 {

	return *obj.obj.ChunkSizeBytes

}

// Chunk size in Bytes.
// ChunkSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasChunkSizeBytes() bool {
	return obj.obj.ChunkSizeBytes != nil
}

// Chunk size in Bytes.
// SetChunkSizeBytes sets the uint64 value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetChunkSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.ChunkSizeBytes = &value
	return obj
}

// Payload bytes.
// PayloadBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) PayloadBytes() uint64 {

	return *obj.obj.PayloadBytes

}

// Payload bytes.
// PayloadBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasPayloadBytes() bool {
	return obj.obj.PayloadBytes != nil
}

// Payload bytes.
// SetPayloadBytes sets the uint64 value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetPayloadBytes(value uint64) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.PayloadBytes = &value
	return obj
}

// Start time of the chunk transfer expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// StartMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) StartMs() float32 {

	return *obj.obj.StartMs

}

// Start time of the chunk transfer expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// StartMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasStartMs() bool {
	return obj.obj.StartMs != nil
}

// Start time of the chunk transfer expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetStartMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetStartMs(value float32) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.StartMs = &value
	return obj
}

// End time of the chunk transfer expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// EndMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) EndMs() float32 {

	return *obj.obj.EndMs

}

// End time of the chunk transfer expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// EndMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasEndMs() bool {
	return obj.obj.EndMs != nil
}

// End time of the chunk transfer expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetEndMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetEndMs(value float32) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.EndMs = &value
	return obj
}

// Completion time of the chunk transfer expressed in ms.
// CompletionTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) CompletionTimeMs() float32 {

	return *obj.obj.CompletionTimeMs

}

// Completion time of the chunk transfer expressed in ms.
// CompletionTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) HasCompletionTimeMs() bool {
	return obj.obj.CompletionTimeMs != nil
}

// Completion time of the chunk transfer expressed in ms.
// SetCompletionTimeMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveDataChunkMetric object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) SetCompletionTimeMs(value float32) CollectiveCommunicationsSingleCollectiveDataChunkMetric {

	obj.obj.CompletionTimeMs = &value
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetric) setDefault() {

}
