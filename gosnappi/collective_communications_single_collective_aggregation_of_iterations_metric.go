package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric *****
type collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric struct {
	validation
	obj          *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	marshaller   marshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	unMarshaller unMarshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
}

func NewCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric() CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {
	obj := collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric{obj: &otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) msg() *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) setMsg(msg *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric struct {
	obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
}

type marshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric to protobuf object *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	ToProto() (*otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric struct {
	obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
}

type unMarshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric from protobuf object *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) (CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) Marshal() marshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) ToProto() (*otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) (CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) Clone() (CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric()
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

// CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric is one row of aggregated iteration metrics.
type CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric to protobuf object *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// setMsg unmarshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric from protobuf object *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// validate validates CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// DataSizeBytes returns uint64, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	DataSizeBytes() uint64
	// SetDataSizeBytes assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetDataSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasDataSizeBytes checks if DataSizeBytes has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasDataSizeBytes() bool
	// Collective returns string, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	Collective() string
	// SetCollective assigns string provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetCollective(value string) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasCollective checks if Collective has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasCollective() bool
	// Iterations returns uint32, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	Iterations() uint32
	// SetIterations assigns uint32 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetIterations(value uint32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasIterations checks if Iterations has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasIterations() bool
	// MinCollectiveTimeMs returns float32, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	MinCollectiveTimeMs() float32
	// SetMinCollectiveTimeMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetMinCollectiveTimeMs(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasMinCollectiveTimeMs checks if MinCollectiveTimeMs has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasMinCollectiveTimeMs() bool
	// AvgCollectiveTimeMs returns float32, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	AvgCollectiveTimeMs() float32
	// SetAvgCollectiveTimeMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetAvgCollectiveTimeMs(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasAvgCollectiveTimeMs checks if AvgCollectiveTimeMs has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasAvgCollectiveTimeMs() bool
	// MaxCollectiveTimeMs returns float32, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	MaxCollectiveTimeMs() float32
	// SetMaxCollectiveTimeMs assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetMaxCollectiveTimeMs(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasMaxCollectiveTimeMs checks if MaxCollectiveTimeMs has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasMaxCollectiveTimeMs() bool
	// MinAlgoBwGbps returns float32, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	MinAlgoBwGbps() float32
	// SetMinAlgoBwGbps assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetMinAlgoBwGbps(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasMinAlgoBwGbps checks if MinAlgoBwGbps has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasMinAlgoBwGbps() bool
	// AvgAlgoBwGbps returns float32, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	AvgAlgoBwGbps() float32
	// SetAvgAlgoBwGbps assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetAvgAlgoBwGbps(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasAvgAlgoBwGbps checks if AvgAlgoBwGbps has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasAvgAlgoBwGbps() bool
	// MaxAlgoBwGbps returns float32, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	MaxAlgoBwGbps() float32
	// SetMaxAlgoBwGbps assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetMaxAlgoBwGbps(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasMaxAlgoBwGbps checks if MaxAlgoBwGbps has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasMaxAlgoBwGbps() bool
	// MinBusBwGbps returns float32, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	MinBusBwGbps() float32
	// SetMinBusBwGbps assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetMinBusBwGbps(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasMinBusBwGbps checks if MinBusBwGbps has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasMinBusBwGbps() bool
	// AvgBusBwGbps returns float32, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	AvgBusBwGbps() float32
	// SetAvgBusBwGbps assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetAvgBusBwGbps(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasAvgBusBwGbps checks if AvgBusBwGbps has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasAvgBusBwGbps() bool
	// MaxBusBwGbps returns float32, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	MaxBusBwGbps() float32
	// SetMaxBusBwGbps assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetMaxBusBwGbps(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasMaxBusBwGbps checks if MaxBusBwGbps has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasMaxBusBwGbps() bool
	// MinIdealPercentage returns float32, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	MinIdealPercentage() float32
	// SetMinIdealPercentage assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetMinIdealPercentage(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasMinIdealPercentage checks if MinIdealPercentage has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasMinIdealPercentage() bool
	// AvgIdealPercentage returns float32, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	AvgIdealPercentage() float32
	// SetAvgIdealPercentage assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetAvgIdealPercentage(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasAvgIdealPercentage checks if AvgIdealPercentage has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasAvgIdealPercentage() bool
	// MaxIdealPercentage returns float32, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	MaxIdealPercentage() float32
	// SetMaxIdealPercentage assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetMaxIdealPercentage(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasMaxIdealPercentage checks if MaxIdealPercentage has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasMaxIdealPercentage() bool
	// PfcRx returns uint64, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	PfcRx() uint64
	// SetPfcRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetPfcRx(value uint64) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasPfcRx checks if PfcRx has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasPfcRx() bool
	// EcnCeRx returns uint64, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	EcnCeRx() uint64
	// SetEcnCeRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetEcnCeRx(value uint64) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasEcnCeRx checks if EcnCeRx has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasEcnCeRx() bool
	// FramesRetx returns uint64, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	FramesRetx() uint64
	// SetFramesRetx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetFramesRetx(value uint64) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasFramesRetx checks if FramesRetx has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasFramesRetx() bool
	// TotalTimeS returns float32, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	TotalTimeS() float32
	// SetTotalTimeS assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetTotalTimeS(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasTotalTimeS checks if TotalTimeS has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasTotalTimeS() bool
	// DutyCyclePercentage returns float32, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric.
	DutyCyclePercentage() float32
	// SetDutyCyclePercentage assigns float32 provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	SetDutyCyclePercentage(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	// HasDutyCyclePercentage checks if DutyCyclePercentage has been set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	HasDutyCyclePercentage() bool
}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) DataSizeBytes() uint64 {

	return *obj.obj.DataSizeBytes

}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasDataSizeBytes() bool {
	return obj.obj.DataSizeBytes != nil
}

// Total data size in bytes of the collective across ranks.
// SetDataSizeBytes sets the uint64 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetDataSizeBytes(value uint64) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.DataSizeBytes = &value
	return obj
}

// Collective operation name.
// Collective returns a string
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) Collective() string {

	return *obj.obj.Collective

}

// Collective operation name.
// Collective returns a string
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasCollective() bool {
	return obj.obj.Collective != nil
}

// Collective operation name.
// SetCollective sets the string value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetCollective(value string) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.Collective = &value
	return obj
}

// Number of benchmark runs per data size.
// Iterations returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) Iterations() uint32 {

	return *obj.obj.Iterations

}

// Number of benchmark runs per data size.
// Iterations returns a uint32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasIterations() bool {
	return obj.obj.Iterations != nil
}

// Number of benchmark runs per data size.
// SetIterations sets the uint32 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetIterations(value uint32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.Iterations = &value
	return obj
}

// Minimum collective time in milliseconds.
// MinCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) MinCollectiveTimeMs() float32 {

	return *obj.obj.MinCollectiveTimeMs

}

// Minimum collective time in milliseconds.
// MinCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasMinCollectiveTimeMs() bool {
	return obj.obj.MinCollectiveTimeMs != nil
}

// Minimum collective time in milliseconds.
// SetMinCollectiveTimeMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetMinCollectiveTimeMs(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.MinCollectiveTimeMs = &value
	return obj
}

// Average collective time in milliseconds.
// AvgCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) AvgCollectiveTimeMs() float32 {

	return *obj.obj.AvgCollectiveTimeMs

}

// Average collective time in milliseconds.
// AvgCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasAvgCollectiveTimeMs() bool {
	return obj.obj.AvgCollectiveTimeMs != nil
}

// Average collective time in milliseconds.
// SetAvgCollectiveTimeMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetAvgCollectiveTimeMs(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.AvgCollectiveTimeMs = &value
	return obj
}

// Maximum collective time in milliseconds.
// MaxCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) MaxCollectiveTimeMs() float32 {

	return *obj.obj.MaxCollectiveTimeMs

}

// Maximum collective time in milliseconds.
// MaxCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasMaxCollectiveTimeMs() bool {
	return obj.obj.MaxCollectiveTimeMs != nil
}

// Maximum collective time in milliseconds.
// SetMaxCollectiveTimeMs sets the float32 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetMaxCollectiveTimeMs(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.MaxCollectiveTimeMs = &value
	return obj
}

// Minimum algorithm bandwidth (GB/s).
// MinAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) MinAlgoBwGbps() float32 {

	return *obj.obj.MinAlgoBwGbps

}

// Minimum algorithm bandwidth (GB/s).
// MinAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasMinAlgoBwGbps() bool {
	return obj.obj.MinAlgoBwGbps != nil
}

// Minimum algorithm bandwidth (GB/s).
// SetMinAlgoBwGbps sets the float32 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetMinAlgoBwGbps(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.MinAlgoBwGbps = &value
	return obj
}

// Average algorithm bandwidth (GB/s).
// AvgAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) AvgAlgoBwGbps() float32 {

	return *obj.obj.AvgAlgoBwGbps

}

// Average algorithm bandwidth (GB/s).
// AvgAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasAvgAlgoBwGbps() bool {
	return obj.obj.AvgAlgoBwGbps != nil
}

// Average algorithm bandwidth (GB/s).
// SetAvgAlgoBwGbps sets the float32 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetAvgAlgoBwGbps(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.AvgAlgoBwGbps = &value
	return obj
}

// Maximum algorithm bandwidth (GB/s).
// MaxAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) MaxAlgoBwGbps() float32 {

	return *obj.obj.MaxAlgoBwGbps

}

// Maximum algorithm bandwidth (GB/s).
// MaxAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasMaxAlgoBwGbps() bool {
	return obj.obj.MaxAlgoBwGbps != nil
}

// Maximum algorithm bandwidth (GB/s).
// SetMaxAlgoBwGbps sets the float32 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetMaxAlgoBwGbps(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.MaxAlgoBwGbps = &value
	return obj
}

// Minimum bus bandwidth (GB/s). Equals min_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// MinBusBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) MinBusBwGbps() float32 {

	return *obj.obj.MinBusBwGbps

}

// Minimum bus bandwidth (GB/s). Equals min_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// MinBusBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasMinBusBwGbps() bool {
	return obj.obj.MinBusBwGbps != nil
}

// Minimum bus bandwidth (GB/s). Equals min_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// SetMinBusBwGbps sets the float32 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetMinBusBwGbps(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.MinBusBwGbps = &value
	return obj
}

// Average bus bandwidth (GB/s). Equals avg_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// AvgBusBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) AvgBusBwGbps() float32 {

	return *obj.obj.AvgBusBwGbps

}

// Average bus bandwidth (GB/s). Equals avg_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// AvgBusBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasAvgBusBwGbps() bool {
	return obj.obj.AvgBusBwGbps != nil
}

// Average bus bandwidth (GB/s). Equals avg_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// SetAvgBusBwGbps sets the float32 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetAvgBusBwGbps(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.AvgBusBwGbps = &value
	return obj
}

// Maximum bus bandwidth (GB/s). Equals max_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// MaxBusBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) MaxBusBwGbps() float32 {

	return *obj.obj.MaxBusBwGbps

}

// Maximum bus bandwidth (GB/s). Equals max_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// MaxBusBwGbps returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasMaxBusBwGbps() bool {
	return obj.obj.MaxBusBwGbps != nil
}

// Maximum bus bandwidth (GB/s). Equals max_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// SetMaxBusBwGbps sets the float32 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetMaxBusBwGbps(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.MaxBusBwGbps = &value
	return obj
}

// Minimum achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// MinIdealPercentage returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) MinIdealPercentage() float32 {

	return *obj.obj.MinIdealPercentage

}

// Minimum achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// MinIdealPercentage returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasMinIdealPercentage() bool {
	return obj.obj.MinIdealPercentage != nil
}

// Minimum achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// SetMinIdealPercentage sets the float32 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetMinIdealPercentage(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.MinIdealPercentage = &value
	return obj
}

// Average achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// AvgIdealPercentage returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) AvgIdealPercentage() float32 {

	return *obj.obj.AvgIdealPercentage

}

// Average achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// AvgIdealPercentage returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasAvgIdealPercentage() bool {
	return obj.obj.AvgIdealPercentage != nil
}

// Average achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// SetAvgIdealPercentage sets the float32 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetAvgIdealPercentage(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.AvgIdealPercentage = &value
	return obj
}

// Maximum achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// MaxIdealPercentage returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) MaxIdealPercentage() float32 {

	return *obj.obj.MaxIdealPercentage

}

// Maximum achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// MaxIdealPercentage returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasMaxIdealPercentage() bool {
	return obj.obj.MaxIdealPercentage != nil
}

// Maximum achieved bus bandwidth as a percentage of the ideal goodput.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// SetMaxIdealPercentage sets the float32 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetMaxIdealPercentage(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.MaxIdealPercentage = &value
	return obj
}

// Number of Priority Flow Control frames received.
// PfcRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) PfcRx() uint64 {

	return *obj.obj.PfcRx

}

// Number of Priority Flow Control frames received.
// PfcRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasPfcRx() bool {
	return obj.obj.PfcRx != nil
}

// Number of Priority Flow Control frames received.
// SetPfcRx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetPfcRx(value uint64) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.PfcRx = &value
	return obj
}

// Number of frames received with ECN congestion encountered.
// EcnCeRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) EcnCeRx() uint64 {

	return *obj.obj.EcnCeRx

}

// Number of frames received with ECN congestion encountered.
// EcnCeRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasEcnCeRx() bool {
	return obj.obj.EcnCeRx != nil
}

// Number of frames received with ECN congestion encountered.
// SetEcnCeRx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetEcnCeRx(value uint64) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.EcnCeRx = &value
	return obj
}

// Frames Retransmitted count.
// FramesRetx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) FramesRetx() uint64 {

	return *obj.obj.FramesRetx

}

// Frames Retransmitted count.
// FramesRetx returns a uint64
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasFramesRetx() bool {
	return obj.obj.FramesRetx != nil
}

// Frames Retransmitted count.
// SetFramesRetx sets the uint64 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetFramesRetx(value uint64) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.FramesRetx = &value
	return obj
}

// Time to complete all iterations, in seconds.
// TotalTimeS returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) TotalTimeS() float32 {

	return *obj.obj.TotalTimeS

}

// Time to complete all iterations, in seconds.
// TotalTimeS returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasTotalTimeS() bool {
	return obj.obj.TotalTimeS != nil
}

// Time to complete all iterations, in seconds.
// SetTotalTimeS sets the float32 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetTotalTimeS(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.TotalTimeS = &value
	return obj
}

// Ratio of total execution time utilized for actual collective operation (as percentage).
// DutyCyclePercentage returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) DutyCyclePercentage() float32 {

	return *obj.obj.DutyCyclePercentage

}

// Ratio of total execution time utilized for actual collective operation (as percentage).
// DutyCyclePercentage returns a float32
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) HasDutyCyclePercentage() bool {
	return obj.obj.DutyCyclePercentage != nil
}

// Ratio of total execution time utilized for actual collective operation (as percentage).
// SetDutyCyclePercentage sets the float32 value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) SetDutyCyclePercentage(value float32) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {

	obj.obj.DutyCyclePercentage = &value
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) setDefault() {

}
