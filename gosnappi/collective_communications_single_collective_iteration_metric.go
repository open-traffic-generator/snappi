package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectiveIterationMetric *****
type collectiveCommunicationsSingleCollectiveIterationMetric struct {
	validation
	obj          *otg.CollectiveCommunicationsSingleCollectiveIterationMetric
	marshaller   marshalCollectiveCommunicationsSingleCollectiveIterationMetric
	unMarshaller unMarshalCollectiveCommunicationsSingleCollectiveIterationMetric
}

func NewCollectiveCommunicationsSingleCollectiveIterationMetric() CollectiveCommunicationsSingleCollectiveIterationMetric {
	obj := collectiveCommunicationsSingleCollectiveIterationMetric{obj: &otg.CollectiveCommunicationsSingleCollectiveIterationMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) msg() *otg.CollectiveCommunicationsSingleCollectiveIterationMetric {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) setMsg(msg *otg.CollectiveCommunicationsSingleCollectiveIterationMetric) CollectiveCommunicationsSingleCollectiveIterationMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectiveIterationMetric struct {
	obj *collectiveCommunicationsSingleCollectiveIterationMetric
}

type marshalCollectiveCommunicationsSingleCollectiveIterationMetric interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectiveIterationMetric to protobuf object *otg.CollectiveCommunicationsSingleCollectiveIterationMetric
	ToProto() (*otg.CollectiveCommunicationsSingleCollectiveIterationMetric, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectiveIterationMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectiveIterationMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectiveIterationMetric to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectiveIterationMetric struct {
	obj *collectiveCommunicationsSingleCollectiveIterationMetric
}

type unMarshalCollectiveCommunicationsSingleCollectiveIterationMetric interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectiveIterationMetric from protobuf object *otg.CollectiveCommunicationsSingleCollectiveIterationMetric
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveIterationMetric) (CollectiveCommunicationsSingleCollectiveIterationMetric, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectiveIterationMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectiveIterationMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectiveIterationMetric from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) Marshal() marshalCollectiveCommunicationsSingleCollectiveIterationMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectiveIterationMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveIterationMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectiveIterationMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectiveIterationMetric) ToProto() (*otg.CollectiveCommunicationsSingleCollectiveIterationMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectiveIterationMetric) FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveIterationMetric) (CollectiveCommunicationsSingleCollectiveIterationMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectiveIterationMetric) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveIterationMetric) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveIterationMetric) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveIterationMetric) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveIterationMetric) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveIterationMetric) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) Clone() (CollectiveCommunicationsSingleCollectiveIterationMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectiveIterationMetric()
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

// CollectiveCommunicationsSingleCollectiveIterationMetric is one row of iteration metrics.
type CollectiveCommunicationsSingleCollectiveIterationMetric interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectiveIterationMetric to protobuf object *otg.CollectiveCommunicationsSingleCollectiveIterationMetric
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectiveIterationMetric
	// setMsg unmarshals CollectiveCommunicationsSingleCollectiveIterationMetric from protobuf object *otg.CollectiveCommunicationsSingleCollectiveIterationMetric
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectiveIterationMetric) CollectiveCommunicationsSingleCollectiveIterationMetric
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectiveIterationMetric
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveIterationMetric
	// validate validates CollectiveCommunicationsSingleCollectiveIterationMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectiveIterationMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// DataSizeBytes returns uint64, set in CollectiveCommunicationsSingleCollectiveIterationMetric.
	DataSizeBytes() uint64
	// SetDataSizeBytes assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveIterationMetric
	SetDataSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveIterationMetric
	// HasDataSizeBytes checks if DataSizeBytes has been set in CollectiveCommunicationsSingleCollectiveIterationMetric
	HasDataSizeBytes() bool
	// Collective returns string, set in CollectiveCommunicationsSingleCollectiveIterationMetric.
	Collective() string
	// SetCollective assigns string provided by user to CollectiveCommunicationsSingleCollectiveIterationMetric
	SetCollective(value string) CollectiveCommunicationsSingleCollectiveIterationMetric
	// HasCollective checks if Collective has been set in CollectiveCommunicationsSingleCollectiveIterationMetric
	HasCollective() bool
	// Iteration returns uint32, set in CollectiveCommunicationsSingleCollectiveIterationMetric.
	Iteration() uint32
	// SetIteration assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveIterationMetric
	SetIteration(value uint32) CollectiveCommunicationsSingleCollectiveIterationMetric
	// HasIteration checks if Iteration has been set in CollectiveCommunicationsSingleCollectiveIterationMetric
	HasIteration() bool
	// CollectiveStartTimeMs returns float32, set in CollectiveCommunicationsSingleCollectiveIterationMetric.
	CollectiveStartTimeMs() float32
	// SetCollectiveStartTimeMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveIterationMetric
	SetCollectiveStartTimeMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric
	// HasCollectiveStartTimeMs checks if CollectiveStartTimeMs has been set in CollectiveCommunicationsSingleCollectiveIterationMetric
	HasCollectiveStartTimeMs() bool
	// CollectiveEndTimeMs returns float32, set in CollectiveCommunicationsSingleCollectiveIterationMetric.
	CollectiveEndTimeMs() float32
	// SetCollectiveEndTimeMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveIterationMetric
	SetCollectiveEndTimeMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric
	// HasCollectiveEndTimeMs checks if CollectiveEndTimeMs has been set in CollectiveCommunicationsSingleCollectiveIterationMetric
	HasCollectiveEndTimeMs() bool
	// CollectiveCompletionTimeMs returns float32, set in CollectiveCommunicationsSingleCollectiveIterationMetric.
	CollectiveCompletionTimeMs() float32
	// SetCollectiveCompletionTimeMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveIterationMetric
	SetCollectiveCompletionTimeMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric
	// HasCollectiveCompletionTimeMs checks if CollectiveCompletionTimeMs has been set in CollectiveCommunicationsSingleCollectiveIterationMetric
	HasCollectiveCompletionTimeMs() bool
	// AlgoBwGbps returns float32, set in CollectiveCommunicationsSingleCollectiveIterationMetric.
	AlgoBwGbps() float32
	// SetAlgoBwGbps assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveIterationMetric
	SetAlgoBwGbps(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric
	// HasAlgoBwGbps checks if AlgoBwGbps has been set in CollectiveCommunicationsSingleCollectiveIterationMetric
	HasAlgoBwGbps() bool
	// BusBwGbps returns float32, set in CollectiveCommunicationsSingleCollectiveIterationMetric.
	BusBwGbps() float32
	// SetBusBwGbps assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveIterationMetric
	SetBusBwGbps(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric
	// HasBusBwGbps checks if BusBwGbps has been set in CollectiveCommunicationsSingleCollectiveIterationMetric
	HasBusBwGbps() bool
	// IdealPercentage returns float32, set in CollectiveCommunicationsSingleCollectiveIterationMetric.
	IdealPercentage() float32
	// SetIdealPercentage assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveIterationMetric
	SetIdealPercentage(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric
	// HasIdealPercentage checks if IdealPercentage has been set in CollectiveCommunicationsSingleCollectiveIterationMetric
	HasIdealPercentage() bool
	// MinFctMs returns float32, set in CollectiveCommunicationsSingleCollectiveIterationMetric.
	MinFctMs() float32
	// SetMinFctMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveIterationMetric
	SetMinFctMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric
	// HasMinFctMs checks if MinFctMs has been set in CollectiveCommunicationsSingleCollectiveIterationMetric
	HasMinFctMs() bool
	// P50FctMs returns float32, set in CollectiveCommunicationsSingleCollectiveIterationMetric.
	P50FctMs() float32
	// SetP50FctMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveIterationMetric
	SetP50FctMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric
	// HasP50FctMs checks if P50FctMs has been set in CollectiveCommunicationsSingleCollectiveIterationMetric
	HasP50FctMs() bool
	// P95FctMs returns float32, set in CollectiveCommunicationsSingleCollectiveIterationMetric.
	P95FctMs() float32
	// SetP95FctMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveIterationMetric
	SetP95FctMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric
	// HasP95FctMs checks if P95FctMs has been set in CollectiveCommunicationsSingleCollectiveIterationMetric
	HasP95FctMs() bool
	// P99FctMs returns float32, set in CollectiveCommunicationsSingleCollectiveIterationMetric.
	P99FctMs() float32
	// SetP99FctMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveIterationMetric
	SetP99FctMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric
	// HasP99FctMs checks if P99FctMs has been set in CollectiveCommunicationsSingleCollectiveIterationMetric
	HasP99FctMs() bool
	// P9999FctMs returns float32, set in CollectiveCommunicationsSingleCollectiveIterationMetric.
	P9999FctMs() float32
	// SetP9999FctMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveIterationMetric
	SetP9999FctMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric
	// HasP9999FctMs checks if P9999FctMs has been set in CollectiveCommunicationsSingleCollectiveIterationMetric
	HasP9999FctMs() bool
	// MaxFctMs returns float32, set in CollectiveCommunicationsSingleCollectiveIterationMetric.
	MaxFctMs() float32
	// SetMaxFctMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveIterationMetric
	SetMaxFctMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric
	// HasMaxFctMs checks if MaxFctMs has been set in CollectiveCommunicationsSingleCollectiveIterationMetric
	HasMaxFctMs() bool
}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) DataSizeBytes() uint64 {

	return *obj.obj.DataSizeBytes

}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) HasDataSizeBytes() bool {
	return obj.obj.DataSizeBytes != nil
}

// Total data size in bytes of the collective across ranks.
// SetDataSizeBytes sets the uint64 value in the CollectiveCommunicationsSingleCollectiveIterationMetric object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) SetDataSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveIterationMetric {

	obj.obj.DataSizeBytes = &value
	return obj
}

// Collective operation name.
// Collective returns a string
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) Collective() string {

	return *obj.obj.Collective

}

// Collective operation name.
// Collective returns a string
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) HasCollective() bool {
	return obj.obj.Collective != nil
}

// Collective operation name.
// SetCollective sets the string value in the CollectiveCommunicationsSingleCollectiveIterationMetric object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) SetCollective(value string) CollectiveCommunicationsSingleCollectiveIterationMetric {

	obj.obj.Collective = &value
	return obj
}

// Iteration number.
// Iteration returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) Iteration() uint32 {

	return *obj.obj.Iteration

}

// Iteration number.
// Iteration returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) HasIteration() bool {
	return obj.obj.Iteration != nil
}

// Iteration number.
// SetIteration sets the uint32 value in the CollectiveCommunicationsSingleCollectiveIterationMetric object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) SetIteration(value uint32) CollectiveCommunicationsSingleCollectiveIterationMetric {

	obj.obj.Iteration = &value
	return obj
}

// Start time of the collective of the current iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// CollectiveStartTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) CollectiveStartTimeMs() float32 {

	return *obj.obj.CollectiveStartTimeMs

}

// Start time of the collective of the current iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// CollectiveStartTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) HasCollectiveStartTimeMs() bool {
	return obj.obj.CollectiveStartTimeMs != nil
}

// Start time of the collective of the current iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetCollectiveStartTimeMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveIterationMetric object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) SetCollectiveStartTimeMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric {

	obj.obj.CollectiveStartTimeMs = &value
	return obj
}

// End time of the collective of the current iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// CollectiveEndTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) CollectiveEndTimeMs() float32 {

	return *obj.obj.CollectiveEndTimeMs

}

// End time of the collective of the current iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// CollectiveEndTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) HasCollectiveEndTimeMs() bool {
	return obj.obj.CollectiveEndTimeMs != nil
}

// End time of the collective of the current iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetCollectiveEndTimeMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveIterationMetric object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) SetCollectiveEndTimeMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric {

	obj.obj.CollectiveEndTimeMs = &value
	return obj
}

// Collective completion time of the current iteration in milliseconds (end - start).
// CollectiveCompletionTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) CollectiveCompletionTimeMs() float32 {

	return *obj.obj.CollectiveCompletionTimeMs

}

// Collective completion time of the current iteration in milliseconds (end - start).
// CollectiveCompletionTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) HasCollectiveCompletionTimeMs() bool {
	return obj.obj.CollectiveCompletionTimeMs != nil
}

// Collective completion time of the current iteration in milliseconds (end - start).
// SetCollectiveCompletionTimeMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveIterationMetric object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) SetCollectiveCompletionTimeMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric {

	obj.obj.CollectiveCompletionTimeMs = &value
	return obj
}

// Algorithm bandwidth, calculated as Collective Size / Time (in 1e9 Bytes/sec).
// AlgoBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) AlgoBwGbps() float32 {

	return *obj.obj.AlgoBwGbps

}

// Algorithm bandwidth, calculated as Collective Size / Time (in 1e9 Bytes/sec).
// AlgoBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) HasAlgoBwGbps() bool {
	return obj.obj.AlgoBwGbps != nil
}

// Algorithm bandwidth, calculated as Collective Size / Time (in 1e9 Bytes/sec).
// SetAlgoBwGbps sets the float32 value in the CollectiveCommunicationsSingleCollectiveIterationMetric object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) SetAlgoBwGbps(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric {

	obj.obj.AlgoBwGbps = &value
	return obj
}

// Bus bandwidth in GB/s. Equals algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// BusBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) BusBwGbps() float32 {

	return *obj.obj.BusBwGbps

}

// Bus bandwidth in GB/s. Equals algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// BusBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) HasBusBwGbps() bool {
	return obj.obj.BusBwGbps != nil
}

// Bus bandwidth in GB/s. Equals algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// SetBusBwGbps sets the float32 value in the CollectiveCommunicationsSingleCollectiveIterationMetric object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) SetBusBwGbps(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric {

	obj.obj.BusBwGbps = &value
	return obj
}

// Achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// IdealPercentage returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) IdealPercentage() float32 {

	return *obj.obj.IdealPercentage

}

// Achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// IdealPercentage returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) HasIdealPercentage() bool {
	return obj.obj.IdealPercentage != nil
}

// Achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// SetIdealPercentage sets the float32 value in the CollectiveCommunicationsSingleCollectiveIterationMetric object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) SetIdealPercentage(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric {

	obj.obj.IdealPercentage = &value
	return obj
}

// Smallest Flow Completion Time of any of the flows, in milliseconds.
// MinFctMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) MinFctMs() float32 {

	return *obj.obj.MinFctMs

}

// Smallest Flow Completion Time of any of the flows, in milliseconds.
// MinFctMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) HasMinFctMs() bool {
	return obj.obj.MinFctMs != nil
}

// Smallest Flow Completion Time of any of the flows, in milliseconds.
// SetMinFctMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveIterationMetric object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) SetMinFctMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric {

	obj.obj.MinFctMs = &value
	return obj
}

// 50th percentile of Flow Completion Times, in milliseconds.
// P50FctMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) P50FctMs() float32 {

	return *obj.obj.P50FctMs

}

// 50th percentile of Flow Completion Times, in milliseconds.
// P50FctMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) HasP50FctMs() bool {
	return obj.obj.P50FctMs != nil
}

// 50th percentile of Flow Completion Times, in milliseconds.
// SetP50FctMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveIterationMetric object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) SetP50FctMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric {

	obj.obj.P50FctMs = &value
	return obj
}

// 95th percentile of Flow Completion Times, in milliseconds.
// P95FctMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) P95FctMs() float32 {

	return *obj.obj.P95FctMs

}

// 95th percentile of Flow Completion Times, in milliseconds.
// P95FctMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) HasP95FctMs() bool {
	return obj.obj.P95FctMs != nil
}

// 95th percentile of Flow Completion Times, in milliseconds.
// SetP95FctMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveIterationMetric object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) SetP95FctMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric {

	obj.obj.P95FctMs = &value
	return obj
}

// 99th percentile of Flow Completion Times, in milliseconds.
// P99FctMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) P99FctMs() float32 {

	return *obj.obj.P99FctMs

}

// 99th percentile of Flow Completion Times, in milliseconds.
// P99FctMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) HasP99FctMs() bool {
	return obj.obj.P99FctMs != nil
}

// 99th percentile of Flow Completion Times, in milliseconds.
// SetP99FctMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveIterationMetric object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) SetP99FctMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric {

	obj.obj.P99FctMs = &value
	return obj
}

// 99.99th percentile of Flow Completion Times, in milliseconds.
// P9999FctMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) P9999FctMs() float32 {

	return *obj.obj.P99_99FctMs

}

// 99.99th percentile of Flow Completion Times, in milliseconds.
// P9999FctMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) HasP9999FctMs() bool {
	return obj.obj.P99_99FctMs != nil
}

// 99.99th percentile of Flow Completion Times, in milliseconds.
// SetP9999FctMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveIterationMetric object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) SetP9999FctMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric {

	obj.obj.P99_99FctMs = &value
	return obj
}

// Largest Flow Completion Time of all flows, in milliseconds.
// MaxFctMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) MaxFctMs() float32 {

	return *obj.obj.MaxFctMs

}

// Largest Flow Completion Time of all flows, in milliseconds.
// MaxFctMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) HasMaxFctMs() bool {
	return obj.obj.MaxFctMs != nil
}

// Largest Flow Completion Time of all flows, in milliseconds.
// SetMaxFctMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveIterationMetric object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) SetMaxFctMs(value float32) CollectiveCommunicationsSingleCollectiveIterationMetric {

	obj.obj.MaxFctMs = &value
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetric) setDefault() {

}
