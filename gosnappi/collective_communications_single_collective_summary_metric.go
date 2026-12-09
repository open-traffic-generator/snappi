package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectiveSummaryMetric *****
type collectiveCommunicationsSingleCollectiveSummaryMetric struct {
	validation
	obj          *otg.CollectiveCommunicationsSingleCollectiveSummaryMetric
	marshaller   marshalCollectiveCommunicationsSingleCollectiveSummaryMetric
	unMarshaller unMarshalCollectiveCommunicationsSingleCollectiveSummaryMetric
}

func NewCollectiveCommunicationsSingleCollectiveSummaryMetric() CollectiveCommunicationsSingleCollectiveSummaryMetric {
	obj := collectiveCommunicationsSingleCollectiveSummaryMetric{obj: &otg.CollectiveCommunicationsSingleCollectiveSummaryMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) msg() *otg.CollectiveCommunicationsSingleCollectiveSummaryMetric {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) setMsg(msg *otg.CollectiveCommunicationsSingleCollectiveSummaryMetric) CollectiveCommunicationsSingleCollectiveSummaryMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectiveSummaryMetric struct {
	obj *collectiveCommunicationsSingleCollectiveSummaryMetric
}

type marshalCollectiveCommunicationsSingleCollectiveSummaryMetric interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectiveSummaryMetric to protobuf object *otg.CollectiveCommunicationsSingleCollectiveSummaryMetric
	ToProto() (*otg.CollectiveCommunicationsSingleCollectiveSummaryMetric, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectiveSummaryMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectiveSummaryMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectiveSummaryMetric to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectiveSummaryMetric struct {
	obj *collectiveCommunicationsSingleCollectiveSummaryMetric
}

type unMarshalCollectiveCommunicationsSingleCollectiveSummaryMetric interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectiveSummaryMetric from protobuf object *otg.CollectiveCommunicationsSingleCollectiveSummaryMetric
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveSummaryMetric) (CollectiveCommunicationsSingleCollectiveSummaryMetric, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectiveSummaryMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectiveSummaryMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectiveSummaryMetric from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) Marshal() marshalCollectiveCommunicationsSingleCollectiveSummaryMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectiveSummaryMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveSummaryMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectiveSummaryMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectiveSummaryMetric) ToProto() (*otg.CollectiveCommunicationsSingleCollectiveSummaryMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectiveSummaryMetric) FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveSummaryMetric) (CollectiveCommunicationsSingleCollectiveSummaryMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectiveSummaryMetric) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveSummaryMetric) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveSummaryMetric) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveSummaryMetric) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveSummaryMetric) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveSummaryMetric) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) Clone() (CollectiveCommunicationsSingleCollectiveSummaryMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectiveSummaryMetric()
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

// CollectiveCommunicationsSingleCollectiveSummaryMetric is one row of summary metrics.
type CollectiveCommunicationsSingleCollectiveSummaryMetric interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectiveSummaryMetric to protobuf object *otg.CollectiveCommunicationsSingleCollectiveSummaryMetric
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectiveSummaryMetric
	// setMsg unmarshals CollectiveCommunicationsSingleCollectiveSummaryMetric from protobuf object *otg.CollectiveCommunicationsSingleCollectiveSummaryMetric
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectiveSummaryMetric) CollectiveCommunicationsSingleCollectiveSummaryMetric
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectiveSummaryMetric
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveSummaryMetric
	// validate validates CollectiveCommunicationsSingleCollectiveSummaryMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectiveSummaryMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// DataSizeBytes returns uint64, set in CollectiveCommunicationsSingleCollectiveSummaryMetric.
	DataSizeBytes() uint64
	// SetDataSizeBytes assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveSummaryMetric
	SetDataSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveSummaryMetric
	// HasDataSizeBytes checks if DataSizeBytes has been set in CollectiveCommunicationsSingleCollectiveSummaryMetric
	HasDataSizeBytes() bool
	// Collective returns string, set in CollectiveCommunicationsSingleCollectiveSummaryMetric.
	Collective() string
	// SetCollective assigns string provided by user to CollectiveCommunicationsSingleCollectiveSummaryMetric
	SetCollective(value string) CollectiveCommunicationsSingleCollectiveSummaryMetric
	// HasCollective checks if Collective has been set in CollectiveCommunicationsSingleCollectiveSummaryMetric
	HasCollective() bool
	// Iterations returns uint32, set in CollectiveCommunicationsSingleCollectiveSummaryMetric.
	Iterations() uint32
	// SetIterations assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveSummaryMetric
	SetIterations(value uint32) CollectiveCommunicationsSingleCollectiveSummaryMetric
	// HasIterations checks if Iterations has been set in CollectiveCommunicationsSingleCollectiveSummaryMetric
	HasIterations() bool
	// AvgCollectiveTimeMs returns float32, set in CollectiveCommunicationsSingleCollectiveSummaryMetric.
	AvgCollectiveTimeMs() float32
	// SetAvgCollectiveTimeMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveSummaryMetric
	SetAvgCollectiveTimeMs(value float32) CollectiveCommunicationsSingleCollectiveSummaryMetric
	// HasAvgCollectiveTimeMs checks if AvgCollectiveTimeMs has been set in CollectiveCommunicationsSingleCollectiveSummaryMetric
	HasAvgCollectiveTimeMs() bool
	// AlgoBwGbps returns float32, set in CollectiveCommunicationsSingleCollectiveSummaryMetric.
	AlgoBwGbps() float32
	// SetAlgoBwGbps assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveSummaryMetric
	SetAlgoBwGbps(value float32) CollectiveCommunicationsSingleCollectiveSummaryMetric
	// HasAlgoBwGbps checks if AlgoBwGbps has been set in CollectiveCommunicationsSingleCollectiveSummaryMetric
	HasAlgoBwGbps() bool
	// BusBwGbps returns float32, set in CollectiveCommunicationsSingleCollectiveSummaryMetric.
	BusBwGbps() float32
	// SetBusBwGbps assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveSummaryMetric
	SetBusBwGbps(value float32) CollectiveCommunicationsSingleCollectiveSummaryMetric
	// HasBusBwGbps checks if BusBwGbps has been set in CollectiveCommunicationsSingleCollectiveSummaryMetric
	HasBusBwGbps() bool
	// IdealPercentage returns float32, set in CollectiveCommunicationsSingleCollectiveSummaryMetric.
	IdealPercentage() float32
	// SetIdealPercentage assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveSummaryMetric
	SetIdealPercentage(value float32) CollectiveCommunicationsSingleCollectiveSummaryMetric
	// HasIdealPercentage checks if IdealPercentage has been set in CollectiveCommunicationsSingleCollectiveSummaryMetric
	HasIdealPercentage() bool
	// PfcRx returns uint64, set in CollectiveCommunicationsSingleCollectiveSummaryMetric.
	PfcRx() uint64
	// SetPfcRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveSummaryMetric
	SetPfcRx(value uint64) CollectiveCommunicationsSingleCollectiveSummaryMetric
	// HasPfcRx checks if PfcRx has been set in CollectiveCommunicationsSingleCollectiveSummaryMetric
	HasPfcRx() bool
	// EcnCeRx returns uint64, set in CollectiveCommunicationsSingleCollectiveSummaryMetric.
	EcnCeRx() uint64
	// SetEcnCeRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveSummaryMetric
	SetEcnCeRx(value uint64) CollectiveCommunicationsSingleCollectiveSummaryMetric
	// HasEcnCeRx checks if EcnCeRx has been set in CollectiveCommunicationsSingleCollectiveSummaryMetric
	HasEcnCeRx() bool
	// FramesRetx returns uint64, set in CollectiveCommunicationsSingleCollectiveSummaryMetric.
	FramesRetx() uint64
	// SetFramesRetx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveSummaryMetric
	SetFramesRetx(value uint64) CollectiveCommunicationsSingleCollectiveSummaryMetric
	// HasFramesRetx checks if FramesRetx has been set in CollectiveCommunicationsSingleCollectiveSummaryMetric
	HasFramesRetx() bool
	// TotalTimeS returns float32, set in CollectiveCommunicationsSingleCollectiveSummaryMetric.
	TotalTimeS() float32
	// SetTotalTimeS assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveSummaryMetric
	SetTotalTimeS(value float32) CollectiveCommunicationsSingleCollectiveSummaryMetric
	// HasTotalTimeS checks if TotalTimeS has been set in CollectiveCommunicationsSingleCollectiveSummaryMetric
	HasTotalTimeS() bool
	// DutyCyclePercentage returns float32, set in CollectiveCommunicationsSingleCollectiveSummaryMetric.
	DutyCyclePercentage() float32
	// SetDutyCyclePercentage assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveSummaryMetric
	SetDutyCyclePercentage(value float32) CollectiveCommunicationsSingleCollectiveSummaryMetric
	// HasDutyCyclePercentage checks if DutyCyclePercentage has been set in CollectiveCommunicationsSingleCollectiveSummaryMetric
	HasDutyCyclePercentage() bool
}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) DataSizeBytes() uint64 {

	return *obj.obj.DataSizeBytes

}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) HasDataSizeBytes() bool {
	return obj.obj.DataSizeBytes != nil
}

// Total data size in bytes of the collective across ranks.
// SetDataSizeBytes sets the uint64 value in the CollectiveCommunicationsSingleCollectiveSummaryMetric object
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) SetDataSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveSummaryMetric {

	obj.obj.DataSizeBytes = &value
	return obj
}

// Collective operation name.
// Collective returns a string
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) Collective() string {

	return *obj.obj.Collective

}

// Collective operation name.
// Collective returns a string
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) HasCollective() bool {
	return obj.obj.Collective != nil
}

// Collective operation name.
// SetCollective sets the string value in the CollectiveCommunicationsSingleCollectiveSummaryMetric object
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) SetCollective(value string) CollectiveCommunicationsSingleCollectiveSummaryMetric {

	obj.obj.Collective = &value
	return obj
}

// Number of benchmark runs per data size.
// Iterations returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) Iterations() uint32 {

	return *obj.obj.Iterations

}

// Number of benchmark runs per data size.
// Iterations returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) HasIterations() bool {
	return obj.obj.Iterations != nil
}

// Number of benchmark runs per data size.
// SetIterations sets the uint32 value in the CollectiveCommunicationsSingleCollectiveSummaryMetric object
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) SetIterations(value uint32) CollectiveCommunicationsSingleCollectiveSummaryMetric {

	obj.obj.Iterations = &value
	return obj
}

// Average time over all iterations to complete one collective operation, in milliseconds.
// AvgCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) AvgCollectiveTimeMs() float32 {

	return *obj.obj.AvgCollectiveTimeMs

}

// Average time over all iterations to complete one collective operation, in milliseconds.
// AvgCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) HasAvgCollectiveTimeMs() bool {
	return obj.obj.AvgCollectiveTimeMs != nil
}

// Average time over all iterations to complete one collective operation, in milliseconds.
// SetAvgCollectiveTimeMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveSummaryMetric object
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) SetAvgCollectiveTimeMs(value float32) CollectiveCommunicationsSingleCollectiveSummaryMetric {

	obj.obj.AvgCollectiveTimeMs = &value
	return obj
}

// Algorithm bandwidth, calculated as Collective Size / Time (in 1e9 Bytes/sec).
// AlgoBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) AlgoBwGbps() float32 {

	return *obj.obj.AlgoBwGbps

}

// Algorithm bandwidth, calculated as Collective Size / Time (in 1e9 Bytes/sec).
// AlgoBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) HasAlgoBwGbps() bool {
	return obj.obj.AlgoBwGbps != nil
}

// Algorithm bandwidth, calculated as Collective Size / Time (in 1e9 Bytes/sec).
// SetAlgoBwGbps sets the float32 value in the CollectiveCommunicationsSingleCollectiveSummaryMetric object
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) SetAlgoBwGbps(value float32) CollectiveCommunicationsSingleCollectiveSummaryMetric {

	obj.obj.AlgoBwGbps = &value
	return obj
}

// Bus bandwidth in GB/s. Equals algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// BusBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) BusBwGbps() float32 {

	return *obj.obj.BusBwGbps

}

// Bus bandwidth in GB/s. Equals algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// BusBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) HasBusBwGbps() bool {
	return obj.obj.BusBwGbps != nil
}

// Bus bandwidth in GB/s. Equals algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// SetBusBwGbps sets the float32 value in the CollectiveCommunicationsSingleCollectiveSummaryMetric object
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) SetBusBwGbps(value float32) CollectiveCommunicationsSingleCollectiveSummaryMetric {

	obj.obj.BusBwGbps = &value
	return obj
}

// Achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// IdealPercentage returns a float32
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) IdealPercentage() float32 {

	return *obj.obj.IdealPercentage

}

// Achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// IdealPercentage returns a float32
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) HasIdealPercentage() bool {
	return obj.obj.IdealPercentage != nil
}

// Achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// SetIdealPercentage sets the float32 value in the CollectiveCommunicationsSingleCollectiveSummaryMetric object
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) SetIdealPercentage(value float32) CollectiveCommunicationsSingleCollectiveSummaryMetric {

	obj.obj.IdealPercentage = &value
	return obj
}

// Total number of Priority Flow Control frames received.
// PfcRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) PfcRx() uint64 {

	return *obj.obj.PfcRx

}

// Total number of Priority Flow Control frames received.
// PfcRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) HasPfcRx() bool {
	return obj.obj.PfcRx != nil
}

// Total number of Priority Flow Control frames received.
// SetPfcRx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveSummaryMetric object
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) SetPfcRx(value uint64) CollectiveCommunicationsSingleCollectiveSummaryMetric {

	obj.obj.PfcRx = &value
	return obj
}

// Total number of frames received with ECN congestion encountered.
// EcnCeRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) EcnCeRx() uint64 {

	return *obj.obj.EcnCeRx

}

// Total number of frames received with ECN congestion encountered.
// EcnCeRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) HasEcnCeRx() bool {
	return obj.obj.EcnCeRx != nil
}

// Total number of frames received with ECN congestion encountered.
// SetEcnCeRx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveSummaryMetric object
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) SetEcnCeRx(value uint64) CollectiveCommunicationsSingleCollectiveSummaryMetric {

	obj.obj.EcnCeRx = &value
	return obj
}

// Frames Retransmitted count.
// FramesRetx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) FramesRetx() uint64 {

	return *obj.obj.FramesRetx

}

// Frames Retransmitted count.
// FramesRetx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) HasFramesRetx() bool {
	return obj.obj.FramesRetx != nil
}

// Frames Retransmitted count.
// SetFramesRetx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveSummaryMetric object
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) SetFramesRetx(value uint64) CollectiveCommunicationsSingleCollectiveSummaryMetric {

	obj.obj.FramesRetx = &value
	return obj
}

// Time to complete all iterations, in seconds.
// TotalTimeS returns a float32
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) TotalTimeS() float32 {

	return *obj.obj.TotalTimeS

}

// Time to complete all iterations, in seconds.
// TotalTimeS returns a float32
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) HasTotalTimeS() bool {
	return obj.obj.TotalTimeS != nil
}

// Time to complete all iterations, in seconds.
// SetTotalTimeS sets the float32 value in the CollectiveCommunicationsSingleCollectiveSummaryMetric object
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) SetTotalTimeS(value float32) CollectiveCommunicationsSingleCollectiveSummaryMetric {

	obj.obj.TotalTimeS = &value
	return obj
}

// Ratio of total execution time utilized for actual collective operation (as percentage).
// DutyCyclePercentage returns a float32
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) DutyCyclePercentage() float32 {

	return *obj.obj.DutyCyclePercentage

}

// Ratio of total execution time utilized for actual collective operation (as percentage).
// DutyCyclePercentage returns a float32
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) HasDutyCyclePercentage() bool {
	return obj.obj.DutyCyclePercentage != nil
}

// Ratio of total execution time utilized for actual collective operation (as percentage).
// SetDutyCyclePercentage sets the float32 value in the CollectiveCommunicationsSingleCollectiveSummaryMetric object
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) SetDutyCyclePercentage(value float32) CollectiveCommunicationsSingleCollectiveSummaryMetric {

	obj.obj.DutyCyclePercentage = &value
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetric) setDefault() {

}
