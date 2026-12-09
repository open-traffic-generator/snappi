package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesOperationIterationMetric *****
type collectiveCommunicationsMixOfCollectivesOperationIterationMetric struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetric
}

func NewCollectiveCommunicationsMixOfCollectivesOperationIterationMetric() CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {
	obj := collectiveCommunicationsMixOfCollectivesOperationIterationMetric{obj: &otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) msg() *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric
}

type marshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetric interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetric to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric
}

type unMarshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetric interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric) (CollectiveCommunicationsMixOfCollectivesOperationIterationMetric, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetric from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) Marshal() marshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetric) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetric) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric) (CollectiveCommunicationsMixOfCollectivesOperationIterationMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetric) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetric) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetric) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetric) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetric) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetric) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) Clone() (CollectiveCommunicationsMixOfCollectivesOperationIterationMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesOperationIterationMetric()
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

// CollectiveCommunicationsMixOfCollectivesOperationIterationMetric is one row of operation iteration metrics.
type CollectiveCommunicationsMixOfCollectivesOperationIterationMetric interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// validate validates CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesOperationIterationMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// WorkloadSet returns string, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	WorkloadSet() string
	// SetWorkloadSet assigns string provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetWorkloadSet(value string) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasWorkloadSet checks if WorkloadSet has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasWorkloadSet() bool
	// Workload returns string, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	Workload() string
	// SetWorkload assigns string provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetWorkload(value string) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasWorkload checks if Workload has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasWorkload() bool
	// Operation returns string, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	Operation() string
	// SetOperation assigns string provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetOperation(value string) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasOperation checks if Operation has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasOperation() bool
	// ProcessGroup returns string, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	ProcessGroup() string
	// SetProcessGroup assigns string provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasProcessGroup checks if ProcessGroup has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasProcessGroup() bool
	// DataSizeBytes returns uint64, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	DataSizeBytes() uint64
	// SetDataSizeBytes assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetDataSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasDataSizeBytes checks if DataSizeBytes has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasDataSizeBytes() bool
	// Collective returns string, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	Collective() string
	// SetCollective assigns string provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetCollective(value string) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasCollective checks if Collective has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasCollective() bool
	// WorkloadSetIteration returns uint32, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	WorkloadSetIteration() uint32
	// SetWorkloadSetIteration assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetWorkloadSetIteration(value uint32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasWorkloadSetIteration checks if WorkloadSetIteration has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasWorkloadSetIteration() bool
	// WorkloadIteration returns uint32, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	WorkloadIteration() uint32
	// SetWorkloadIteration assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetWorkloadIteration(value uint32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasWorkloadIteration checks if WorkloadIteration has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasWorkloadIteration() bool
	// OperationIteration returns uint32, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	OperationIteration() uint32
	// SetOperationIteration assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetOperationIteration(value uint32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasOperationIteration checks if OperationIteration has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasOperationIteration() bool
	// CollectiveStartTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	CollectiveStartTimeMs() float32
	// SetCollectiveStartTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetCollectiveStartTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasCollectiveStartTimeMs checks if CollectiveStartTimeMs has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasCollectiveStartTimeMs() bool
	// CollectiveEndTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	CollectiveEndTimeMs() float32
	// SetCollectiveEndTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetCollectiveEndTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasCollectiveEndTimeMs checks if CollectiveEndTimeMs has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasCollectiveEndTimeMs() bool
	// CollectiveCompletionTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	CollectiveCompletionTimeMs() float32
	// SetCollectiveCompletionTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetCollectiveCompletionTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasCollectiveCompletionTimeMs checks if CollectiveCompletionTimeMs has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasCollectiveCompletionTimeMs() bool
	// AlgoBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	AlgoBwGbps() float32
	// SetAlgoBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasAlgoBwGbps checks if AlgoBwGbps has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasAlgoBwGbps() bool
	// BusBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	BusBwGbps() float32
	// SetBusBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasBusBwGbps checks if BusBwGbps has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasBusBwGbps() bool
	// IdealPercentage returns float32, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	IdealPercentage() float32
	// SetIdealPercentage assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasIdealPercentage checks if IdealPercentage has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasIdealPercentage() bool
	// MinFctMs returns float32, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	MinFctMs() float32
	// SetMinFctMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetMinFctMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasMinFctMs checks if MinFctMs has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasMinFctMs() bool
	// P50FctMs returns float32, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	P50FctMs() float32
	// SetP50FctMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetP50FctMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasP50FctMs checks if P50FctMs has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasP50FctMs() bool
	// P95FctMs returns float32, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	P95FctMs() float32
	// SetP95FctMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetP95FctMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasP95FctMs checks if P95FctMs has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasP95FctMs() bool
	// MaxFctMs returns float32, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	MaxFctMs() float32
	// SetMaxFctMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetMaxFctMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasMaxFctMs checks if MaxFctMs has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasMaxFctMs() bool
	// P99FctMs returns float32, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	P99FctMs() float32
	// SetP99FctMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetP99FctMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasP99FctMs checks if P99FctMs has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasP99FctMs() bool
	// P9999FctMs returns float32, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric.
	P9999FctMs() float32
	// SetP9999FctMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	SetP9999FctMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	// HasP9999FctMs checks if P9999FctMs has been set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	HasP9999FctMs() bool
}

// The name of the workload set (tenant) that owns this collective.
// WorkloadSet returns a string
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) WorkloadSet() string {

	return *obj.obj.WorkloadSet

}

// The name of the workload set (tenant) that owns this collective.
// WorkloadSet returns a string
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasWorkloadSet() bool {
	return obj.obj.WorkloadSet != nil
}

// The name of the workload set (tenant) that owns this collective.
// SetWorkloadSet sets the string value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetWorkloadSet(value string) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.WorkloadSet = &value
	return obj
}

// The name of the workload, within the workload set, that owns this collective.
// Workload returns a string
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) Workload() string {

	return *obj.obj.Workload

}

// The name of the workload, within the workload set, that owns this collective.
// Workload returns a string
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasWorkload() bool {
	return obj.obj.Workload != nil
}

// The name of the workload, within the workload set, that owns this collective.
// SetWorkload sets the string value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetWorkload(value string) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.Workload = &value
	return obj
}

// The name of the operation.
// Operation returns a string
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) Operation() string {

	return *obj.obj.Operation

}

// The name of the operation.
// Operation returns a string
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasOperation() bool {
	return obj.obj.Operation != nil
}

// The name of the operation.
// SetOperation sets the string value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetOperation(value string) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.Operation = &value
	return obj
}

// The process group whose NPUs executed the collective.
// ProcessGroup returns a string
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) ProcessGroup() string {

	return *obj.obj.ProcessGroup

}

// The process group whose NPUs executed the collective.
// ProcessGroup returns a string
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasProcessGroup() bool {
	return obj.obj.ProcessGroup != nil
}

// The process group whose NPUs executed the collective.
// SetProcessGroup sets the string value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.ProcessGroup = &value
	return obj
}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) DataSizeBytes() uint64 {

	return *obj.obj.DataSizeBytes

}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasDataSizeBytes() bool {
	return obj.obj.DataSizeBytes != nil
}

// Total data size in bytes of the collective across ranks.
// SetDataSizeBytes sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetDataSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.DataSizeBytes = &value
	return obj
}

// The collective algorithm type of the operation.
// Collective returns a string
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) Collective() string {

	return *obj.obj.Collective

}

// The collective algorithm type of the operation.
// Collective returns a string
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasCollective() bool {
	return obj.obj.Collective != nil
}

// The collective algorithm type of the operation.
// SetCollective sets the string value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetCollective(value string) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.Collective = &value
	return obj
}

// The workload set iteration in which this operation iteration was executed.
// WorkloadSetIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) WorkloadSetIteration() uint32 {

	return *obj.obj.WorkloadSetIteration

}

// The workload set iteration in which this operation iteration was executed.
// WorkloadSetIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasWorkloadSetIteration() bool {
	return obj.obj.WorkloadSetIteration != nil
}

// The workload set iteration in which this operation iteration was executed.
// SetWorkloadSetIteration sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetWorkloadSetIteration(value uint32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.WorkloadSetIteration = &value
	return obj
}

// The workload iteration in which this operation iteration was executed.
// WorkloadIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) WorkloadIteration() uint32 {

	return *obj.obj.WorkloadIteration

}

// The workload iteration in which this operation iteration was executed.
// WorkloadIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasWorkloadIteration() bool {
	return obj.obj.WorkloadIteration != nil
}

// The workload iteration in which this operation iteration was executed.
// SetWorkloadIteration sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetWorkloadIteration(value uint32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.WorkloadIteration = &value
	return obj
}

// The operation iteration index within the workload iteration for this collective.
// OperationIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) OperationIteration() uint32 {

	return *obj.obj.OperationIteration

}

// The operation iteration index within the workload iteration for this collective.
// OperationIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasOperationIteration() bool {
	return obj.obj.OperationIteration != nil
}

// The operation iteration index within the workload iteration for this collective.
// SetOperationIteration sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetOperationIteration(value uint32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.OperationIteration = &value
	return obj
}

// Start time of the collective operation iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// CollectiveStartTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) CollectiveStartTimeMs() float32 {

	return *obj.obj.CollectiveStartTimeMs

}

// Start time of the collective operation iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// CollectiveStartTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasCollectiveStartTimeMs() bool {
	return obj.obj.CollectiveStartTimeMs != nil
}

// Start time of the collective operation iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetCollectiveStartTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetCollectiveStartTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.CollectiveStartTimeMs = &value
	return obj
}

// End time of the collective operation iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// CollectiveEndTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) CollectiveEndTimeMs() float32 {

	return *obj.obj.CollectiveEndTimeMs

}

// End time of the collective operation iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// CollectiveEndTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasCollectiveEndTimeMs() bool {
	return obj.obj.CollectiveEndTimeMs != nil
}

// End time of the collective operation iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetCollectiveEndTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetCollectiveEndTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.CollectiveEndTimeMs = &value
	return obj
}

// Completion time of the collective operation iteration (end minus start), in ms.
// CollectiveCompletionTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) CollectiveCompletionTimeMs() float32 {

	return *obj.obj.CollectiveCompletionTimeMs

}

// Completion time of the collective operation iteration (end minus start), in ms.
// CollectiveCompletionTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasCollectiveCompletionTimeMs() bool {
	return obj.obj.CollectiveCompletionTimeMs != nil
}

// Completion time of the collective operation iteration (end minus start), in ms.
// SetCollectiveCompletionTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetCollectiveCompletionTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.CollectiveCompletionTimeMs = &value
	return obj
}

// Algorithmic bandwidth (GB/s) achieved during this operation iteration.
// AlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) AlgoBwGbps() float32 {

	return *obj.obj.AlgoBwGbps

}

// Algorithmic bandwidth (GB/s) achieved during this operation iteration.
// AlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasAlgoBwGbps() bool {
	return obj.obj.AlgoBwGbps != nil
}

// Algorithmic bandwidth (GB/s) achieved during this operation iteration.
// SetAlgoBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.AlgoBwGbps = &value
	return obj
}

// Bus bandwidth in GB/s. Equals algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// BusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) BusBwGbps() float32 {

	return *obj.obj.BusBwGbps

}

// Bus bandwidth in GB/s. Equals algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// BusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasBusBwGbps() bool {
	return obj.obj.BusBwGbps != nil
}

// Bus bandwidth in GB/s. Equals algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// SetBusBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.BusBwGbps = &value
	return obj
}

// Achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// IdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) IdealPercentage() float32 {

	return *obj.obj.IdealPercentage

}

// Achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// IdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasIdealPercentage() bool {
	return obj.obj.IdealPercentage != nil
}

// Achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// SetIdealPercentage sets the float32 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.IdealPercentage = &value
	return obj
}

// Minimum per-flow completion time (ms) observed in this operation iteration.
// MinFctMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) MinFctMs() float32 {

	return *obj.obj.MinFctMs

}

// Minimum per-flow completion time (ms) observed in this operation iteration.
// MinFctMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasMinFctMs() bool {
	return obj.obj.MinFctMs != nil
}

// Minimum per-flow completion time (ms) observed in this operation iteration.
// SetMinFctMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetMinFctMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.MinFctMs = &value
	return obj
}

// 50th percentile (median) per-flow completion time (ms) in this operation iteration.
// P50FctMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) P50FctMs() float32 {

	return *obj.obj.P50FctMs

}

// 50th percentile (median) per-flow completion time (ms) in this operation iteration.
// P50FctMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasP50FctMs() bool {
	return obj.obj.P50FctMs != nil
}

// 50th percentile (median) per-flow completion time (ms) in this operation iteration.
// SetP50FctMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetP50FctMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.P50FctMs = &value
	return obj
}

// 95th percentile per-flow completion time (ms) in this operation iteration.
// P95FctMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) P95FctMs() float32 {

	return *obj.obj.P95FctMs

}

// 95th percentile per-flow completion time (ms) in this operation iteration.
// P95FctMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasP95FctMs() bool {
	return obj.obj.P95FctMs != nil
}

// 95th percentile per-flow completion time (ms) in this operation iteration.
// SetP95FctMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetP95FctMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.P95FctMs = &value
	return obj
}

// Maximum per-flow completion time (ms) observed in this operation iteration.
// MaxFctMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) MaxFctMs() float32 {

	return *obj.obj.MaxFctMs

}

// Maximum per-flow completion time (ms) observed in this operation iteration.
// MaxFctMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasMaxFctMs() bool {
	return obj.obj.MaxFctMs != nil
}

// Maximum per-flow completion time (ms) observed in this operation iteration.
// SetMaxFctMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetMaxFctMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.MaxFctMs = &value
	return obj
}

// 99th percentile of Flow Completion Times, in milliseconds.
// P99FctMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) P99FctMs() float32 {

	return *obj.obj.P99FctMs

}

// 99th percentile of Flow Completion Times, in milliseconds.
// P99FctMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasP99FctMs() bool {
	return obj.obj.P99FctMs != nil
}

// 99th percentile of Flow Completion Times, in milliseconds.
// SetP99FctMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetP99FctMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.P99FctMs = &value
	return obj
}

// 99.99th percentile of Flow Completion Times, in milliseconds.
// P9999FctMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) P9999FctMs() float32 {

	return *obj.obj.P99_99FctMs

}

// 99.99th percentile of Flow Completion Times, in milliseconds.
// P9999FctMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) HasP9999FctMs() bool {
	return obj.obj.P99_99FctMs != nil
}

// 99.99th percentile of Flow Completion Times, in milliseconds.
// SetP9999FctMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) SetP9999FctMs(value float32) CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {

	obj.obj.P99_99FctMs = &value
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetric) setDefault() {

}
