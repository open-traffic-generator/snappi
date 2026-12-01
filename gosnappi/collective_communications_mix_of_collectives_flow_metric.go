package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesFlowMetric *****
type collectiveCommunicationsMixOfCollectivesFlowMetric struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesFlowMetric
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesFlowMetric
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesFlowMetric
}

func NewCollectiveCommunicationsMixOfCollectivesFlowMetric() CollectiveCommunicationsMixOfCollectivesFlowMetric {
	obj := collectiveCommunicationsMixOfCollectivesFlowMetric{obj: &otg.CollectiveCommunicationsMixOfCollectivesFlowMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) msg() *otg.CollectiveCommunicationsMixOfCollectivesFlowMetric {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesFlowMetric) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesFlowMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesFlowMetric
}

type marshalCollectiveCommunicationsMixOfCollectivesFlowMetric interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesFlowMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesFlowMetric
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesFlowMetric, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesFlowMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesFlowMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesFlowMetric to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesFlowMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesFlowMetric
}

type unMarshalCollectiveCommunicationsMixOfCollectivesFlowMetric interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesFlowMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesFlowMetric
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesFlowMetric) (CollectiveCommunicationsMixOfCollectivesFlowMetric, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesFlowMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesFlowMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesFlowMetric from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) Marshal() marshalCollectiveCommunicationsMixOfCollectivesFlowMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesFlowMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesFlowMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesFlowMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesFlowMetric) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesFlowMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesFlowMetric) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesFlowMetric) (CollectiveCommunicationsMixOfCollectivesFlowMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesFlowMetric) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesFlowMetric) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesFlowMetric) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesFlowMetric) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesFlowMetric) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesFlowMetric) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) Clone() (CollectiveCommunicationsMixOfCollectivesFlowMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesFlowMetric()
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

// CollectiveCommunicationsMixOfCollectivesFlowMetric is one row of flow metrics.
type CollectiveCommunicationsMixOfCollectivesFlowMetric interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesFlowMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesFlowMetric
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesFlowMetric
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesFlowMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesFlowMetric
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesFlowMetric) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesFlowMetric
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesFlowMetric
	// validate validates CollectiveCommunicationsMixOfCollectivesFlowMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesFlowMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// SourceRank returns uint32, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	SourceRank() uint32
	// SetSourceRank assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetSourceRank(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasSourceRank checks if SourceRank has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasSourceRank() bool
	// DestinationRank returns uint32, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	DestinationRank() uint32
	// SetDestinationRank assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetDestinationRank(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasDestinationRank checks if DestinationRank has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasDestinationRank() bool
	// WorkloadSet returns string, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	WorkloadSet() string
	// SetWorkloadSet assigns string provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetWorkloadSet(value string) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasWorkloadSet checks if WorkloadSet has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasWorkloadSet() bool
	// Workload returns string, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	Workload() string
	// SetWorkload assigns string provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetWorkload(value string) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasWorkload checks if Workload has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasWorkload() bool
	// Operation returns string, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	Operation() string
	// SetOperation assigns string provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetOperation(value string) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasOperation checks if Operation has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasOperation() bool
	// ProcessGroup returns string, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	ProcessGroup() string
	// SetProcessGroup assigns string provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasProcessGroup checks if ProcessGroup has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasProcessGroup() bool
	// Collective returns string, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	Collective() string
	// SetCollective assigns string provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetCollective(value string) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasCollective checks if Collective has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasCollective() bool
	// DataSizeBytes returns uint64, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	DataSizeBytes() uint64
	// SetDataSizeBytes assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetDataSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasDataSizeBytes checks if DataSizeBytes has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasDataSizeBytes() bool
	// OperationIteration returns uint32, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	OperationIteration() uint32
	// SetOperationIteration assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetOperationIteration(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasOperationIteration checks if OperationIteration has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasOperationIteration() bool
	// DataChunkTransferId returns uint32, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	DataChunkTransferId() uint32
	// SetDataChunkTransferId assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetDataChunkTransferId(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasDataChunkTransferId checks if DataChunkTransferId has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasDataChunkTransferId() bool
	// QpId returns uint32, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	QpId() uint32
	// SetQpId assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetQpId(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasQpId checks if QpId has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasQpId() bool
	// ChannelId returns uint32, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	ChannelId() uint32
	// SetChannelId assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetChannelId(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasChannelId checks if ChannelId has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasChannelId() bool
	// BufferOffset returns uint64, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	BufferOffset() uint64
	// SetBufferOffset assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetBufferOffset(value uint64) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasBufferOffset checks if BufferOffset has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasBufferOffset() bool
	// ChunkCount returns uint32, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	ChunkCount() uint32
	// SetChunkCount assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetChunkCount(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasChunkCount checks if ChunkCount has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasChunkCount() bool
	// StartMs returns float32, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	StartMs() float32
	// SetStartMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetStartMs(value float32) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasStartMs checks if StartMs has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasStartMs() bool
	// EndMs returns float32, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	EndMs() float32
	// SetEndMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetEndMs(value float32) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasEndMs checks if EndMs has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasEndMs() bool
	// CompletionTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	CompletionTimeMs() float32
	// SetCompletionTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetCompletionTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasCompletionTimeMs checks if CompletionTimeMs has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasCompletionTimeMs() bool
	// TransmitType returns string, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	TransmitType() string
	// SetTransmitType assigns string provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetTransmitType(value string) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasTransmitType checks if TransmitType has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasTransmitType() bool
	// EmulatedTxComponent returns string, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	EmulatedTxComponent() string
	// SetEmulatedTxComponent assigns string provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetEmulatedTxComponent(value string) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasEmulatedTxComponent checks if EmulatedTxComponent has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasEmulatedTxComponent() bool
	// FlowSizeBytes returns uint64, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	FlowSizeBytes() uint64
	// SetFlowSizeBytes assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetFlowSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasFlowSizeBytes checks if FlowSizeBytes has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasFlowSizeBytes() bool
	// WorkloadSetIteration returns uint32, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	WorkloadSetIteration() uint32
	// SetWorkloadSetIteration assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetWorkloadSetIteration(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasWorkloadSetIteration checks if WorkloadSetIteration has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasWorkloadSetIteration() bool
	// WorkloadIteration returns uint32, set in CollectiveCommunicationsMixOfCollectivesFlowMetric.
	WorkloadIteration() uint32
	// SetWorkloadIteration assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetric
	SetWorkloadIteration(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric
	// HasWorkloadIteration checks if WorkloadIteration has been set in CollectiveCommunicationsMixOfCollectivesFlowMetric
	HasWorkloadIteration() bool
}

// Source rank of the flow.
// SourceRank returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SourceRank() uint32 {

	return *obj.obj.SourceRank

}

// Source rank of the flow.
// SourceRank returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasSourceRank() bool {
	return obj.obj.SourceRank != nil
}

// Source rank of the flow.
// SetSourceRank sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetSourceRank(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.SourceRank = &value
	return obj
}

// Destination rank of the flow.
// DestinationRank returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) DestinationRank() uint32 {

	return *obj.obj.DestinationRank

}

// Destination rank of the flow.
// DestinationRank returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasDestinationRank() bool {
	return obj.obj.DestinationRank != nil
}

// Destination rank of the flow.
// SetDestinationRank sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetDestinationRank(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.DestinationRank = &value
	return obj
}

// The name of the workload set (tenant) that owns this flow.
// WorkloadSet returns a string
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) WorkloadSet() string {

	return *obj.obj.WorkloadSet

}

// The name of the workload set (tenant) that owns this flow.
// WorkloadSet returns a string
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasWorkloadSet() bool {
	return obj.obj.WorkloadSet != nil
}

// The name of the workload set (tenant) that owns this flow.
// SetWorkloadSet sets the string value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetWorkloadSet(value string) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.WorkloadSet = &value
	return obj
}

// The name of the workload, within the workload set, that owns this flow.
// Workload returns a string
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) Workload() string {

	return *obj.obj.Workload

}

// The name of the workload, within the workload set, that owns this flow.
// Workload returns a string
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasWorkload() bool {
	return obj.obj.Workload != nil
}

// The name of the workload, within the workload set, that owns this flow.
// SetWorkload sets the string value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetWorkload(value string) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.Workload = &value
	return obj
}

// The name of the operation that owns this flow.
// Operation returns a string
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) Operation() string {

	return *obj.obj.Operation

}

// The name of the operation that owns this flow.
// Operation returns a string
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasOperation() bool {
	return obj.obj.Operation != nil
}

// The name of the operation that owns this flow.
// SetOperation sets the string value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetOperation(value string) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.Operation = &value
	return obj
}

// The process group whose NPUs executed this flow.
// ProcessGroup returns a string
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) ProcessGroup() string {

	return *obj.obj.ProcessGroup

}

// The process group whose NPUs executed this flow.
// ProcessGroup returns a string
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasProcessGroup() bool {
	return obj.obj.ProcessGroup != nil
}

// The process group whose NPUs executed this flow.
// SetProcessGroup sets the string value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.ProcessGroup = &value
	return obj
}

// The collective algorithm type of the operation that owns this flow.
// Collective returns a string
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) Collective() string {

	return *obj.obj.Collective

}

// The collective algorithm type of the operation that owns this flow.
// Collective returns a string
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasCollective() bool {
	return obj.obj.Collective != nil
}

// The collective algorithm type of the operation that owns this flow.
// SetCollective sets the string value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetCollective(value string) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.Collective = &value
	return obj
}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) DataSizeBytes() uint64 {

	return *obj.obj.DataSizeBytes

}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasDataSizeBytes() bool {
	return obj.obj.DataSizeBytes != nil
}

// Total data size in bytes of the collective across ranks.
// SetDataSizeBytes sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetDataSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.DataSizeBytes = &value
	return obj
}

// Operation iteration number.
// OperationIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) OperationIteration() uint32 {

	return *obj.obj.OperationIteration

}

// Operation iteration number.
// OperationIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasOperationIteration() bool {
	return obj.obj.OperationIteration != nil
}

// Operation iteration number.
// SetOperationIteration sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetOperationIteration(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.OperationIteration = &value
	return obj
}

// Data Chunk Transfer ID.
// DataChunkTransferId returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) DataChunkTransferId() uint32 {

	return *obj.obj.DataChunkTransferId

}

// Data Chunk Transfer ID.
// DataChunkTransferId returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasDataChunkTransferId() bool {
	return obj.obj.DataChunkTransferId != nil
}

// Data Chunk Transfer ID.
// SetDataChunkTransferId sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetDataChunkTransferId(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.DataChunkTransferId = &value
	return obj
}

// Destination Queue pair ID.
// QpId returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) QpId() uint32 {

	return *obj.obj.QpId

}

// Destination Queue pair ID.
// QpId returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasQpId() bool {
	return obj.obj.QpId != nil
}

// Destination Queue pair ID.
// SetQpId sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetQpId(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.QpId = &value
	return obj
}

// Communication channel ID.
// ChannelId returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) ChannelId() uint32 {

	return *obj.obj.ChannelId

}

// Communication channel ID.
// ChannelId returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasChannelId() bool {
	return obj.obj.ChannelId != nil
}

// Communication channel ID.
// SetChannelId sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetChannelId(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.ChannelId = &value
	return obj
}

// Buffer offset where the chunk starts.
// BufferOffset returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) BufferOffset() uint64 {

	return *obj.obj.BufferOffset

}

// Buffer offset where the chunk starts.
// BufferOffset returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasBufferOffset() bool {
	return obj.obj.BufferOffset != nil
}

// Buffer offset where the chunk starts.
// SetBufferOffset sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetBufferOffset(value uint64) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.BufferOffset = &value
	return obj
}

// Number of chunks being transmitted.
// ChunkCount returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) ChunkCount() uint32 {

	return *obj.obj.ChunkCount

}

// Number of chunks being transmitted.
// ChunkCount returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasChunkCount() bool {
	return obj.obj.ChunkCount != nil
}

// Number of chunks being transmitted.
// SetChunkCount sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetChunkCount(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.ChunkCount = &value
	return obj
}

// Start time of the flow expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// StartMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) StartMs() float32 {

	return *obj.obj.StartMs

}

// Start time of the flow expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// StartMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasStartMs() bool {
	return obj.obj.StartMs != nil
}

// Start time of the flow expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetStartMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetStartMs(value float32) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.StartMs = &value
	return obj
}

// End time of the flow expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// EndMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) EndMs() float32 {

	return *obj.obj.EndMs

}

// End time of the flow expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// EndMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasEndMs() bool {
	return obj.obj.EndMs != nil
}

// End time of the flow expressed in ms.
// The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetEndMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetEndMs(value float32) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.EndMs = &value
	return obj
}

// Completion time of the flow expressed in ms.
// CompletionTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) CompletionTimeMs() float32 {

	return *obj.obj.CompletionTimeMs

}

// Completion time of the flow expressed in ms.
// CompletionTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasCompletionTimeMs() bool {
	return obj.obj.CompletionTimeMs != nil
}

// Completion time of the flow expressed in ms.
// SetCompletionTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetCompletionTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.CompletionTimeMs = &value
	return obj
}

// Whether via NPU interconnect or NIC network interconnects.
// TransmitType returns a string
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) TransmitType() string {

	return *obj.obj.TransmitType

}

// Whether via NPU interconnect or NIC network interconnects.
// TransmitType returns a string
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasTransmitType() bool {
	return obj.obj.TransmitType != nil
}

// Whether via NPU interconnect or NIC network interconnects.
// SetTransmitType sets the string value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetTransmitType(value string) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.TransmitType = &value
	return obj
}

// Emulated infra component source of the flow transfer.
// EmulatedTxComponent returns a string
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) EmulatedTxComponent() string {

	return *obj.obj.EmulatedTxComponent

}

// Emulated infra component source of the flow transfer.
// EmulatedTxComponent returns a string
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasEmulatedTxComponent() bool {
	return obj.obj.EmulatedTxComponent != nil
}

// Emulated infra component source of the flow transfer.
// SetEmulatedTxComponent sets the string value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetEmulatedTxComponent(value string) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.EmulatedTxComponent = &value
	return obj
}

// Flow size in Bytes.
// FlowSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) FlowSizeBytes() uint64 {

	return *obj.obj.FlowSizeBytes

}

// Flow size in Bytes.
// FlowSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasFlowSizeBytes() bool {
	return obj.obj.FlowSizeBytes != nil
}

// Flow size in Bytes.
// SetFlowSizeBytes sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetFlowSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.FlowSizeBytes = &value
	return obj
}

// Workload Set iteration number.
// WorkloadSetIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) WorkloadSetIteration() uint32 {

	return *obj.obj.WorkloadSetIteration

}

// Workload Set iteration number.
// WorkloadSetIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasWorkloadSetIteration() bool {
	return obj.obj.WorkloadSetIteration != nil
}

// Workload Set iteration number.
// SetWorkloadSetIteration sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetWorkloadSetIteration(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.WorkloadSetIteration = &value
	return obj
}

// Workload iteration number.
// WorkloadIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) WorkloadIteration() uint32 {

	return *obj.obj.WorkloadIteration

}

// Workload iteration number.
// WorkloadIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) HasWorkloadIteration() bool {
	return obj.obj.WorkloadIteration != nil
}

// Workload iteration number.
// SetWorkloadIteration sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesFlowMetric object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) SetWorkloadIteration(value uint32) CollectiveCommunicationsMixOfCollectivesFlowMetric {

	obj.obj.WorkloadIteration = &value
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetric) setDefault() {

}
