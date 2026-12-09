package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesDataChunkMetric *****
type collectiveCommunicationsMixOfCollectivesDataChunkMetric struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesDataChunkMetric
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesDataChunkMetric
}

func NewCollectiveCommunicationsMixOfCollectivesDataChunkMetric() CollectiveCommunicationsMixOfCollectivesDataChunkMetric {
	obj := collectiveCommunicationsMixOfCollectivesDataChunkMetric{obj: &otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) msg() *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesDataChunkMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric
}

type marshalCollectiveCommunicationsMixOfCollectivesDataChunkMetric interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesDataChunkMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesDataChunkMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesDataChunkMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesDataChunkMetric to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesDataChunkMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric
}

type unMarshalCollectiveCommunicationsMixOfCollectivesDataChunkMetric interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesDataChunkMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric) (CollectiveCommunicationsMixOfCollectivesDataChunkMetric, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesDataChunkMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesDataChunkMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesDataChunkMetric from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) Marshal() marshalCollectiveCommunicationsMixOfCollectivesDataChunkMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesDataChunkMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesDataChunkMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesDataChunkMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesDataChunkMetric) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesDataChunkMetric) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric) (CollectiveCommunicationsMixOfCollectivesDataChunkMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesDataChunkMetric) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesDataChunkMetric) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesDataChunkMetric) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesDataChunkMetric) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesDataChunkMetric) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesDataChunkMetric) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) Clone() (CollectiveCommunicationsMixOfCollectivesDataChunkMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesDataChunkMetric()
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

// CollectiveCommunicationsMixOfCollectivesDataChunkMetric is one row of data-chunk-transfer metrics.
type CollectiveCommunicationsMixOfCollectivesDataChunkMetric interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesDataChunkMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesDataChunkMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// validate validates CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesDataChunkMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// SourceRank returns uint32, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	SourceRank() uint32
	// SetSourceRank assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetSourceRank(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasSourceRank checks if SourceRank has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasSourceRank() bool
	// DestinationRank returns uint32, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	DestinationRank() uint32
	// SetDestinationRank assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetDestinationRank(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasDestinationRank checks if DestinationRank has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasDestinationRank() bool
	// WorkloadSet returns string, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	WorkloadSet() string
	// SetWorkloadSet assigns string provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetWorkloadSet(value string) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasWorkloadSet checks if WorkloadSet has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasWorkloadSet() bool
	// Workload returns string, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	Workload() string
	// SetWorkload assigns string provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetWorkload(value string) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasWorkload checks if Workload has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasWorkload() bool
	// Operation returns string, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	Operation() string
	// SetOperation assigns string provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetOperation(value string) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasOperation checks if Operation has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasOperation() bool
	// ProcessGroup returns string, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	ProcessGroup() string
	// SetProcessGroup assigns string provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasProcessGroup checks if ProcessGroup has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasProcessGroup() bool
	// Collective returns string, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	Collective() string
	// SetCollective assigns string provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetCollective(value string) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasCollective checks if Collective has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasCollective() bool
	// OperationIteration returns uint32, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	OperationIteration() uint32
	// SetOperationIteration assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetOperationIteration(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasOperationIteration checks if OperationIteration has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasOperationIteration() bool
	// DataChunkTransferId returns uint32, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	DataChunkTransferId() uint32
	// SetDataChunkTransferId assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetDataChunkTransferId(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasDataChunkTransferId checks if DataChunkTransferId has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasDataChunkTransferId() bool
	// ChannelId returns uint32, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	ChannelId() uint32
	// SetChannelId assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetChannelId(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasChannelId checks if ChannelId has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasChannelId() bool
	// BufferOffset returns uint64, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	BufferOffset() uint64
	// SetBufferOffset assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetBufferOffset(value uint64) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasBufferOffset checks if BufferOffset has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasBufferOffset() bool
	// ChunkCount returns uint32, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	ChunkCount() uint32
	// SetChunkCount assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetChunkCount(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasChunkCount checks if ChunkCount has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasChunkCount() bool
	// DataSizeBytes returns uint64, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	DataSizeBytes() uint64
	// SetDataSizeBytes assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetDataSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasDataSizeBytes checks if DataSizeBytes has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasDataSizeBytes() bool
	// ChunkSizeBytes returns uint64, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	ChunkSizeBytes() uint64
	// SetChunkSizeBytes assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetChunkSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasChunkSizeBytes checks if ChunkSizeBytes has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasChunkSizeBytes() bool
	// StartMs returns float32, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	StartMs() float32
	// SetStartMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetStartMs(value float32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasStartMs checks if StartMs has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasStartMs() bool
	// EndMs returns float32, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	EndMs() float32
	// SetEndMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetEndMs(value float32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasEndMs checks if EndMs has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasEndMs() bool
	// CompletionTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	CompletionTimeMs() float32
	// SetCompletionTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetCompletionTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasCompletionTimeMs checks if CompletionTimeMs has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasCompletionTimeMs() bool
	// TransmitType returns string, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	TransmitType() string
	// SetTransmitType assigns string provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetTransmitType(value string) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasTransmitType checks if TransmitType has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasTransmitType() bool
	// EmulatedTxComponent returns string, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	EmulatedTxComponent() string
	// SetEmulatedTxComponent assigns string provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetEmulatedTxComponent(value string) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasEmulatedTxComponent checks if EmulatedTxComponent has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasEmulatedTxComponent() bool
	// PayloadBytes returns uint64, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	PayloadBytes() uint64
	// SetPayloadBytes assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetPayloadBytes(value uint64) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasPayloadBytes checks if PayloadBytes has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasPayloadBytes() bool
	// WorkloadSetIteration returns uint32, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	WorkloadSetIteration() uint32
	// SetWorkloadSetIteration assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetWorkloadSetIteration(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasWorkloadSetIteration checks if WorkloadSetIteration has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasWorkloadSetIteration() bool
	// WorkloadIteration returns uint32, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric.
	WorkloadIteration() uint32
	// SetWorkloadIteration assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	SetWorkloadIteration(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	// HasWorkloadIteration checks if WorkloadIteration has been set in CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	HasWorkloadIteration() bool
}

// Source rank of the chunk transfer.
// SourceRank returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SourceRank() uint32 {

	return *obj.obj.SourceRank

}

// Source rank of the chunk transfer.
// SourceRank returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasSourceRank() bool {
	return obj.obj.SourceRank != nil
}

// Source rank of the chunk transfer.
// SetSourceRank sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetSourceRank(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.SourceRank = &value
	return obj
}

// Destination rank of the chunk transfer.
// DestinationRank returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) DestinationRank() uint32 {

	return *obj.obj.DestinationRank

}

// Destination rank of the chunk transfer.
// DestinationRank returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasDestinationRank() bool {
	return obj.obj.DestinationRank != nil
}

// Destination rank of the chunk transfer.
// SetDestinationRank sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetDestinationRank(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.DestinationRank = &value
	return obj
}

// The name of the workload set (tenant) that owns this chunk transfer.
// WorkloadSet returns a string
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) WorkloadSet() string {

	return *obj.obj.WorkloadSet

}

// The name of the workload set (tenant) that owns this chunk transfer.
// WorkloadSet returns a string
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasWorkloadSet() bool {
	return obj.obj.WorkloadSet != nil
}

// The name of the workload set (tenant) that owns this chunk transfer.
// SetWorkloadSet sets the string value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetWorkloadSet(value string) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.WorkloadSet = &value
	return obj
}

// The name of the workload, within the workload set, that owns this chunk transfer.
// Workload returns a string
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) Workload() string {

	return *obj.obj.Workload

}

// The name of the workload, within the workload set, that owns this chunk transfer.
// Workload returns a string
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasWorkload() bool {
	return obj.obj.Workload != nil
}

// The name of the workload, within the workload set, that owns this chunk transfer.
// SetWorkload sets the string value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetWorkload(value string) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.Workload = &value
	return obj
}

// The name of the operation that owns this chunk transfer.
// Operation returns a string
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) Operation() string {

	return *obj.obj.Operation

}

// The name of the operation that owns this chunk transfer.
// Operation returns a string
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasOperation() bool {
	return obj.obj.Operation != nil
}

// The name of the operation that owns this chunk transfer.
// SetOperation sets the string value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetOperation(value string) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.Operation = &value
	return obj
}

// The process group whose NPUs executed this chunk transfer.
// ProcessGroup returns a string
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) ProcessGroup() string {

	return *obj.obj.ProcessGroup

}

// The process group whose NPUs executed this chunk transfer.
// ProcessGroup returns a string
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasProcessGroup() bool {
	return obj.obj.ProcessGroup != nil
}

// The process group whose NPUs executed this chunk transfer.
// SetProcessGroup sets the string value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.ProcessGroup = &value
	return obj
}

// The collective algorithm type of the operation that owns this chunk transfer.
// Collective returns a string
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) Collective() string {

	return *obj.obj.Collective

}

// The collective algorithm type of the operation that owns this chunk transfer.
// Collective returns a string
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasCollective() bool {
	return obj.obj.Collective != nil
}

// The collective algorithm type of the operation that owns this chunk transfer.
// SetCollective sets the string value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetCollective(value string) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.Collective = &value
	return obj
}

// Operation iteration number.
// OperationIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) OperationIteration() uint32 {

	return *obj.obj.OperationIteration

}

// Operation iteration number.
// OperationIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasOperationIteration() bool {
	return obj.obj.OperationIteration != nil
}

// Operation iteration number.
// SetOperationIteration sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetOperationIteration(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.OperationIteration = &value
	return obj
}

// Data Chunk Transfer ID.
// DataChunkTransferId returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) DataChunkTransferId() uint32 {

	return *obj.obj.DataChunkTransferId

}

// Data Chunk Transfer ID.
// DataChunkTransferId returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasDataChunkTransferId() bool {
	return obj.obj.DataChunkTransferId != nil
}

// Data Chunk Transfer ID.
// SetDataChunkTransferId sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetDataChunkTransferId(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.DataChunkTransferId = &value
	return obj
}

// Communication channel ID.
// ChannelId returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) ChannelId() uint32 {

	return *obj.obj.ChannelId

}

// Communication channel ID.
// ChannelId returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasChannelId() bool {
	return obj.obj.ChannelId != nil
}

// Communication channel ID.
// SetChannelId sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetChannelId(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.ChannelId = &value
	return obj
}

// Buffer offset where the chunk starts.
// BufferOffset returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) BufferOffset() uint64 {

	return *obj.obj.BufferOffset

}

// Buffer offset where the chunk starts.
// BufferOffset returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasBufferOffset() bool {
	return obj.obj.BufferOffset != nil
}

// Buffer offset where the chunk starts.
// SetBufferOffset sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetBufferOffset(value uint64) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.BufferOffset = &value
	return obj
}

// Number of chunks being transmitted.
// ChunkCount returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) ChunkCount() uint32 {

	return *obj.obj.ChunkCount

}

// Number of chunks being transmitted.
// ChunkCount returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasChunkCount() bool {
	return obj.obj.ChunkCount != nil
}

// Number of chunks being transmitted.
// SetChunkCount sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetChunkCount(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.ChunkCount = &value
	return obj
}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) DataSizeBytes() uint64 {

	return *obj.obj.DataSizeBytes

}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasDataSizeBytes() bool {
	return obj.obj.DataSizeBytes != nil
}

// Total data size in bytes of the collective across ranks.
// SetDataSizeBytes sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetDataSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.DataSizeBytes = &value
	return obj
}

// Chunk size in Bytes.
// ChunkSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) ChunkSizeBytes() uint64 {

	return *obj.obj.ChunkSizeBytes

}

// Chunk size in Bytes.
// ChunkSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasChunkSizeBytes() bool {
	return obj.obj.ChunkSizeBytes != nil
}

// Chunk size in Bytes.
// SetChunkSizeBytes sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetChunkSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.ChunkSizeBytes = &value
	return obj
}

// Start time of the chunk transfer expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// StartMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) StartMs() float32 {

	return *obj.obj.StartMs

}

// Start time of the chunk transfer expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// StartMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasStartMs() bool {
	return obj.obj.StartMs != nil
}

// Start time of the chunk transfer expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetStartMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetStartMs(value float32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.StartMs = &value
	return obj
}

// End time of the chunk transfer expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// EndMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) EndMs() float32 {

	return *obj.obj.EndMs

}

// End time of the chunk transfer expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// EndMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasEndMs() bool {
	return obj.obj.EndMs != nil
}

// End time of the chunk transfer expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetEndMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetEndMs(value float32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.EndMs = &value
	return obj
}

// Completion time of the chunk transfer expressed in ms.
// CompletionTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) CompletionTimeMs() float32 {

	return *obj.obj.CompletionTimeMs

}

// Completion time of the chunk transfer expressed in ms.
// CompletionTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasCompletionTimeMs() bool {
	return obj.obj.CompletionTimeMs != nil
}

// Completion time of the chunk transfer expressed in ms.
// SetCompletionTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetCompletionTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.CompletionTimeMs = &value
	return obj
}

// Whether via NPU interconnect or NIC network interconnects.
// TransmitType returns a string
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) TransmitType() string {

	return *obj.obj.TransmitType

}

// Whether via NPU interconnect or NIC network interconnects.
// TransmitType returns a string
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasTransmitType() bool {
	return obj.obj.TransmitType != nil
}

// Whether via NPU interconnect or NIC network interconnects.
// SetTransmitType sets the string value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetTransmitType(value string) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.TransmitType = &value
	return obj
}

// Emulated infra component source of the chunk transfer.
// EmulatedTxComponent returns a string
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) EmulatedTxComponent() string {

	return *obj.obj.EmulatedTxComponent

}

// Emulated infra component source of the chunk transfer.
// EmulatedTxComponent returns a string
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasEmulatedTxComponent() bool {
	return obj.obj.EmulatedTxComponent != nil
}

// Emulated infra component source of the chunk transfer.
// SetEmulatedTxComponent sets the string value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetEmulatedTxComponent(value string) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.EmulatedTxComponent = &value
	return obj
}

// Payload bytes.
// PayloadBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) PayloadBytes() uint64 {

	return *obj.obj.PayloadBytes

}

// Payload bytes.
// PayloadBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasPayloadBytes() bool {
	return obj.obj.PayloadBytes != nil
}

// Payload bytes.
// SetPayloadBytes sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetPayloadBytes(value uint64) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.PayloadBytes = &value
	return obj
}

// Workload Set iteration number.
// WorkloadSetIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) WorkloadSetIteration() uint32 {

	return *obj.obj.WorkloadSetIteration

}

// Workload Set iteration number.
// WorkloadSetIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasWorkloadSetIteration() bool {
	return obj.obj.WorkloadSetIteration != nil
}

// Workload Set iteration number.
// SetWorkloadSetIteration sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetWorkloadSetIteration(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.WorkloadSetIteration = &value
	return obj
}

// Workload iteration number.
// WorkloadIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) WorkloadIteration() uint32 {

	return *obj.obj.WorkloadIteration

}

// Workload iteration number.
// WorkloadIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) HasWorkloadIteration() bool {
	return obj.obj.WorkloadIteration != nil
}

// Workload iteration number.
// SetWorkloadIteration sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetric object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) SetWorkloadIteration(value uint32) CollectiveCommunicationsMixOfCollectivesDataChunkMetric {

	obj.obj.WorkloadIteration = &value
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetric) setDefault() {

}
