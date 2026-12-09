package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesSummaryMetric *****
type collectiveCommunicationsMixOfCollectivesSummaryMetric struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesSummaryMetric
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesSummaryMetric
}

func NewCollectiveCommunicationsMixOfCollectivesSummaryMetric() CollectiveCommunicationsMixOfCollectivesSummaryMetric {
	obj := collectiveCommunicationsMixOfCollectivesSummaryMetric{obj: &otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) msg() *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesSummaryMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesSummaryMetric
}

type marshalCollectiveCommunicationsMixOfCollectivesSummaryMetric interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesSummaryMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesSummaryMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesSummaryMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesSummaryMetric to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesSummaryMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesSummaryMetric
}

type unMarshalCollectiveCommunicationsMixOfCollectivesSummaryMetric interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesSummaryMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric) (CollectiveCommunicationsMixOfCollectivesSummaryMetric, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesSummaryMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesSummaryMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesSummaryMetric from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) Marshal() marshalCollectiveCommunicationsMixOfCollectivesSummaryMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesSummaryMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesSummaryMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesSummaryMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesSummaryMetric) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesSummaryMetric) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric) (CollectiveCommunicationsMixOfCollectivesSummaryMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesSummaryMetric) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesSummaryMetric) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesSummaryMetric) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesSummaryMetric) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesSummaryMetric) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesSummaryMetric) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) Clone() (CollectiveCommunicationsMixOfCollectivesSummaryMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesSummaryMetric()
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

// CollectiveCommunicationsMixOfCollectivesSummaryMetric is one row of summary metrics.
type CollectiveCommunicationsMixOfCollectivesSummaryMetric interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesSummaryMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesSummaryMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesSummaryMetric
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesSummaryMetric
	// validate validates CollectiveCommunicationsMixOfCollectivesSummaryMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesSummaryMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// WorkloadSet returns string, set in CollectiveCommunicationsMixOfCollectivesSummaryMetric.
	WorkloadSet() string
	// SetWorkloadSet assigns string provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetric
	SetWorkloadSet(value string) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// HasWorkloadSet checks if WorkloadSet has been set in CollectiveCommunicationsMixOfCollectivesSummaryMetric
	HasWorkloadSet() bool
	// Operation returns string, set in CollectiveCommunicationsMixOfCollectivesSummaryMetric.
	Operation() string
	// SetOperation assigns string provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetric
	SetOperation(value string) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// HasOperation checks if Operation has been set in CollectiveCommunicationsMixOfCollectivesSummaryMetric
	HasOperation() bool
	// ProcessGroup returns string, set in CollectiveCommunicationsMixOfCollectivesSummaryMetric.
	ProcessGroup() string
	// SetProcessGroup assigns string provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetric
	SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// HasProcessGroup checks if ProcessGroup has been set in CollectiveCommunicationsMixOfCollectivesSummaryMetric
	HasProcessGroup() bool
	// DataSizeBytes returns uint64, set in CollectiveCommunicationsMixOfCollectivesSummaryMetric.
	DataSizeBytes() uint64
	// SetDataSizeBytes assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetric
	SetDataSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// HasDataSizeBytes checks if DataSizeBytes has been set in CollectiveCommunicationsMixOfCollectivesSummaryMetric
	HasDataSizeBytes() bool
	// Collective returns string, set in CollectiveCommunicationsMixOfCollectivesSummaryMetric.
	Collective() string
	// SetCollective assigns string provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetric
	SetCollective(value string) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// HasCollective checks if Collective has been set in CollectiveCommunicationsMixOfCollectivesSummaryMetric
	HasCollective() bool
	// WorkloadSetIterations returns uint32, set in CollectiveCommunicationsMixOfCollectivesSummaryMetric.
	WorkloadSetIterations() uint32
	// SetWorkloadSetIterations assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetric
	SetWorkloadSetIterations(value uint32) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// HasWorkloadSetIterations checks if WorkloadSetIterations has been set in CollectiveCommunicationsMixOfCollectivesSummaryMetric
	HasWorkloadSetIterations() bool
	// AvgCollectiveTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesSummaryMetric.
	AvgCollectiveTimeMs() float32
	// SetAvgCollectiveTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetric
	SetAvgCollectiveTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// HasAvgCollectiveTimeMs checks if AvgCollectiveTimeMs has been set in CollectiveCommunicationsMixOfCollectivesSummaryMetric
	HasAvgCollectiveTimeMs() bool
	// AlgoBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesSummaryMetric.
	AlgoBwGbps() float32
	// SetAlgoBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetric
	SetAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// HasAlgoBwGbps checks if AlgoBwGbps has been set in CollectiveCommunicationsMixOfCollectivesSummaryMetric
	HasAlgoBwGbps() bool
	// BusBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesSummaryMetric.
	BusBwGbps() float32
	// SetBusBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetric
	SetBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// HasBusBwGbps checks if BusBwGbps has been set in CollectiveCommunicationsMixOfCollectivesSummaryMetric
	HasBusBwGbps() bool
	// IdealPercentage returns float32, set in CollectiveCommunicationsMixOfCollectivesSummaryMetric.
	IdealPercentage() float32
	// SetIdealPercentage assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetric
	SetIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// HasIdealPercentage checks if IdealPercentage has been set in CollectiveCommunicationsMixOfCollectivesSummaryMetric
	HasIdealPercentage() bool
	// TotalTimeS returns float32, set in CollectiveCommunicationsMixOfCollectivesSummaryMetric.
	TotalTimeS() float32
	// SetTotalTimeS assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetric
	SetTotalTimeS(value float32) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// HasTotalTimeS checks if TotalTimeS has been set in CollectiveCommunicationsMixOfCollectivesSummaryMetric
	HasTotalTimeS() bool
	// DutyCyclePercentage returns float32, set in CollectiveCommunicationsMixOfCollectivesSummaryMetric.
	DutyCyclePercentage() float32
	// SetDutyCyclePercentage assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetric
	SetDutyCyclePercentage(value float32) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// HasDutyCyclePercentage checks if DutyCyclePercentage has been set in CollectiveCommunicationsMixOfCollectivesSummaryMetric
	HasDutyCyclePercentage() bool
	// PfcRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesSummaryMetric.
	PfcRx() uint64
	// SetPfcRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetric
	SetPfcRx(value uint64) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// HasPfcRx checks if PfcRx has been set in CollectiveCommunicationsMixOfCollectivesSummaryMetric
	HasPfcRx() bool
	// EcnCeRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesSummaryMetric.
	EcnCeRx() uint64
	// SetEcnCeRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetric
	SetEcnCeRx(value uint64) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// HasEcnCeRx checks if EcnCeRx has been set in CollectiveCommunicationsMixOfCollectivesSummaryMetric
	HasEcnCeRx() bool
	// FramesRetx returns uint64, set in CollectiveCommunicationsMixOfCollectivesSummaryMetric.
	FramesRetx() uint64
	// SetFramesRetx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetric
	SetFramesRetx(value uint64) CollectiveCommunicationsMixOfCollectivesSummaryMetric
	// HasFramesRetx checks if FramesRetx has been set in CollectiveCommunicationsMixOfCollectivesSummaryMetric
	HasFramesRetx() bool
}

// The name of the workload set (tenant) that owns this collective.
// WorkloadSet returns a string
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) WorkloadSet() string {

	return *obj.obj.WorkloadSet

}

// The name of the workload set (tenant) that owns this collective.
// WorkloadSet returns a string
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) HasWorkloadSet() bool {
	return obj.obj.WorkloadSet != nil
}

// The name of the workload set (tenant) that owns this collective.
// SetWorkloadSet sets the string value in the CollectiveCommunicationsMixOfCollectivesSummaryMetric object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) SetWorkloadSet(value string) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	obj.obj.WorkloadSet = &value
	return obj
}

// The name of the operation aggregated in this row.
// Operation returns a string
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) Operation() string {

	return *obj.obj.Operation

}

// The name of the operation aggregated in this row.
// Operation returns a string
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) HasOperation() bool {
	return obj.obj.Operation != nil
}

// The name of the operation aggregated in this row.
// SetOperation sets the string value in the CollectiveCommunicationsMixOfCollectivesSummaryMetric object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) SetOperation(value string) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	obj.obj.Operation = &value
	return obj
}

// The process group whose NPUs executed the collective.
// ProcessGroup returns a string
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) ProcessGroup() string {

	return *obj.obj.ProcessGroup

}

// The process group whose NPUs executed the collective.
// ProcessGroup returns a string
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) HasProcessGroup() bool {
	return obj.obj.ProcessGroup != nil
}

// The process group whose NPUs executed the collective.
// SetProcessGroup sets the string value in the CollectiveCommunicationsMixOfCollectivesSummaryMetric object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	obj.obj.ProcessGroup = &value
	return obj
}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) DataSizeBytes() uint64 {

	return *obj.obj.DataSizeBytes

}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) HasDataSizeBytes() bool {
	return obj.obj.DataSizeBytes != nil
}

// Total data size in bytes of the collective across ranks.
// SetDataSizeBytes sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesSummaryMetric object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) SetDataSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	obj.obj.DataSizeBytes = &value
	return obj
}

// The collective algorithm type of the operation aggregated in this row.
// Collective returns a string
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) Collective() string {

	return *obj.obj.Collective

}

// The collective algorithm type of the operation aggregated in this row.
// Collective returns a string
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) HasCollective() bool {
	return obj.obj.Collective != nil
}

// The collective algorithm type of the operation aggregated in this row.
// SetCollective sets the string value in the CollectiveCommunicationsMixOfCollectivesSummaryMetric object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) SetCollective(value string) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	obj.obj.Collective = &value
	return obj
}

// The number of cycles over which this collective was executed.
// WorkloadSetIterations returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) WorkloadSetIterations() uint32 {

	return *obj.obj.WorkloadSetIterations

}

// The number of cycles over which this collective was executed.
// WorkloadSetIterations returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) HasWorkloadSetIterations() bool {
	return obj.obj.WorkloadSetIterations != nil
}

// The number of cycles over which this collective was executed.
// SetWorkloadSetIterations sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesSummaryMetric object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) SetWorkloadSetIterations(value uint32) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	obj.obj.WorkloadSetIterations = &value
	return obj
}

// Average completion time (ms) of the collective across all workload set iterations.
// AvgCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) AvgCollectiveTimeMs() float32 {

	return *obj.obj.AvgCollectiveTimeMs

}

// Average completion time (ms) of the collective across all workload set iterations.
// AvgCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) HasAvgCollectiveTimeMs() bool {
	return obj.obj.AvgCollectiveTimeMs != nil
}

// Average completion time (ms) of the collective across all workload set iterations.
// SetAvgCollectiveTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesSummaryMetric object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) SetAvgCollectiveTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	obj.obj.AvgCollectiveTimeMs = &value
	return obj
}

// Algorithmic bandwidth (data size divided by collective time), GB/s.
// AlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) AlgoBwGbps() float32 {

	return *obj.obj.AlgoBwGbps

}

// Algorithmic bandwidth (data size divided by collective time), GB/s.
// AlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) HasAlgoBwGbps() bool {
	return obj.obj.AlgoBwGbps != nil
}

// Algorithmic bandwidth (data size divided by collective time), GB/s.
// SetAlgoBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesSummaryMetric object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) SetAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	obj.obj.AlgoBwGbps = &value
	return obj
}

// Bus bandwidth in GB/s. Equals algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// BusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) BusBwGbps() float32 {

	return *obj.obj.BusBwGbps

}

// Bus bandwidth in GB/s. Equals algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// BusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) HasBusBwGbps() bool {
	return obj.obj.BusBwGbps != nil
}

// Bus bandwidth in GB/s. Equals algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// SetBusBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesSummaryMetric object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) SetBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	obj.obj.BusBwGbps = &value
	return obj
}

// Achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// IdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) IdealPercentage() float32 {

	return *obj.obj.IdealPercentage

}

// Achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// IdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) HasIdealPercentage() bool {
	return obj.obj.IdealPercentage != nil
}

// Achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// SetIdealPercentage sets the float32 value in the CollectiveCommunicationsMixOfCollectivesSummaryMetric object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) SetIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	obj.obj.IdealPercentage = &value
	return obj
}

// Wall-clock time (s) the collective was active across all workload set iterations.
// TotalTimeS returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) TotalTimeS() float32 {

	return *obj.obj.TotalTimeS

}

// Wall-clock time (s) the collective was active across all workload set iterations.
// TotalTimeS returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) HasTotalTimeS() bool {
	return obj.obj.TotalTimeS != nil
}

// Wall-clock time (s) the collective was active across all workload set iterations.
// SetTotalTimeS sets the float32 value in the CollectiveCommunicationsMixOfCollectivesSummaryMetric object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) SetTotalTimeS(value float32) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	obj.obj.TotalTimeS = &value
	return obj
}

// Fraction of total time the collective was actively transferring data (as percentage).
// DutyCyclePercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) DutyCyclePercentage() float32 {

	return *obj.obj.DutyCyclePercentage

}

// Fraction of total time the collective was actively transferring data (as percentage).
// DutyCyclePercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) HasDutyCyclePercentage() bool {
	return obj.obj.DutyCyclePercentage != nil
}

// Fraction of total time the collective was actively transferring data (as percentage).
// SetDutyCyclePercentage sets the float32 value in the CollectiveCommunicationsMixOfCollectivesSummaryMetric object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) SetDutyCyclePercentage(value float32) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	obj.obj.DutyCyclePercentage = &value
	return obj
}

// Total Priority Flow Control pause frames received during execution.
// PfcRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) PfcRx() uint64 {

	return *obj.obj.PfcRx

}

// Total Priority Flow Control pause frames received during execution.
// PfcRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) HasPfcRx() bool {
	return obj.obj.PfcRx != nil
}

// Total Priority Flow Control pause frames received during execution.
// SetPfcRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesSummaryMetric object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) SetPfcRx(value uint64) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	obj.obj.PfcRx = &value
	return obj
}

// Total ECN Congestion Experienced packets received during execution.
// EcnCeRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) EcnCeRx() uint64 {

	return *obj.obj.EcnCeRx

}

// Total ECN Congestion Experienced packets received during execution.
// EcnCeRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) HasEcnCeRx() bool {
	return obj.obj.EcnCeRx != nil
}

// Total ECN Congestion Experienced packets received during execution.
// SetEcnCeRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesSummaryMetric object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) SetEcnCeRx(value uint64) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	obj.obj.EcnCeRx = &value
	return obj
}

// Total frames retransmitted during execution.
// FramesRetx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) FramesRetx() uint64 {

	return *obj.obj.FramesRetx

}

// Total frames retransmitted during execution.
// FramesRetx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) HasFramesRetx() bool {
	return obj.obj.FramesRetx != nil
}

// Total frames retransmitted during execution.
// SetFramesRetx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesSummaryMetric object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) SetFramesRetx(value uint64) CollectiveCommunicationsMixOfCollectivesSummaryMetric {

	obj.obj.FramesRetx = &value
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetric) setDefault() {

}
