package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric *****
type collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
}

func NewCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric() CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {
	obj := collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric{obj: &otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) msg() *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
}

type marshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
}

type unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) (CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) Marshal() marshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) (CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) Clone() (CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric()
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

// CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric is one row of workload iteration metrics.
type CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// validate validates CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// WorkloadSet returns string, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	WorkloadSet() string
	// SetWorkloadSet assigns string provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetWorkloadSet(value string) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasWorkloadSet checks if WorkloadSet has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasWorkloadSet() bool
	// Workload returns string, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	Workload() string
	// SetWorkload assigns string provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetWorkload(value string) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasWorkload checks if Workload has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasWorkload() bool
	// Operation returns string, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	Operation() string
	// SetOperation assigns string provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetOperation(value string) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasOperation checks if Operation has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasOperation() bool
	// ProcessGroup returns string, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	ProcessGroup() string
	// SetProcessGroup assigns string provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasProcessGroup checks if ProcessGroup has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasProcessGroup() bool
	// DataSizeBytes returns uint64, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	DataSizeBytes() uint64
	// SetDataSizeBytes assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetDataSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasDataSizeBytes checks if DataSizeBytes has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasDataSizeBytes() bool
	// Collective returns string, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	Collective() string
	// SetCollective assigns string provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetCollective(value string) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasCollective checks if Collective has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasCollective() bool
	// WorkloadSetIteration returns uint32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	WorkloadSetIteration() uint32
	// SetWorkloadSetIteration assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetWorkloadSetIteration(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasWorkloadSetIteration checks if WorkloadSetIteration has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasWorkloadSetIteration() bool
	// WorkloadIteration returns uint32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	WorkloadIteration() uint32
	// SetWorkloadIteration assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetWorkloadIteration(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasWorkloadIteration checks if WorkloadIteration has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasWorkloadIteration() bool
	// OperationIterations returns uint32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	OperationIterations() uint32
	// SetOperationIterations assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetOperationIterations(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasOperationIterations checks if OperationIterations has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasOperationIterations() bool
	// MinCollectiveTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	MinCollectiveTimeMs() float32
	// SetMinCollectiveTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetMinCollectiveTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasMinCollectiveTimeMs checks if MinCollectiveTimeMs has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasMinCollectiveTimeMs() bool
	// AvgCollectiveTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	AvgCollectiveTimeMs() float32
	// SetAvgCollectiveTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetAvgCollectiveTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasAvgCollectiveTimeMs checks if AvgCollectiveTimeMs has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasAvgCollectiveTimeMs() bool
	// MaxCollectiveTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	MaxCollectiveTimeMs() float32
	// SetMaxCollectiveTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetMaxCollectiveTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasMaxCollectiveTimeMs checks if MaxCollectiveTimeMs has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasMaxCollectiveTimeMs() bool
	// MinAlgoBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	MinAlgoBwGbps() float32
	// SetMinAlgoBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetMinAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasMinAlgoBwGbps checks if MinAlgoBwGbps has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasMinAlgoBwGbps() bool
	// AvgAlgoBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	AvgAlgoBwGbps() float32
	// SetAvgAlgoBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetAvgAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasAvgAlgoBwGbps checks if AvgAlgoBwGbps has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasAvgAlgoBwGbps() bool
	// MaxAlgoBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	MaxAlgoBwGbps() float32
	// SetMaxAlgoBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetMaxAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasMaxAlgoBwGbps checks if MaxAlgoBwGbps has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasMaxAlgoBwGbps() bool
	// MinBusBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	MinBusBwGbps() float32
	// SetMinBusBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetMinBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasMinBusBwGbps checks if MinBusBwGbps has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasMinBusBwGbps() bool
	// AvgBusBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	AvgBusBwGbps() float32
	// SetAvgBusBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetAvgBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasAvgBusBwGbps checks if AvgBusBwGbps has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasAvgBusBwGbps() bool
	// MaxBusBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	MaxBusBwGbps() float32
	// SetMaxBusBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetMaxBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasMaxBusBwGbps checks if MaxBusBwGbps has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasMaxBusBwGbps() bool
	// MinIdealPercentage returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	MinIdealPercentage() float32
	// SetMinIdealPercentage assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetMinIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasMinIdealPercentage checks if MinIdealPercentage has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasMinIdealPercentage() bool
	// AvgIdealPercentage returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	AvgIdealPercentage() float32
	// SetAvgIdealPercentage assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetAvgIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasAvgIdealPercentage checks if AvgIdealPercentage has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasAvgIdealPercentage() bool
	// MaxIdealPercentage returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	MaxIdealPercentage() float32
	// SetMaxIdealPercentage assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetMaxIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasMaxIdealPercentage checks if MaxIdealPercentage has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasMaxIdealPercentage() bool
	// WorkloadIterationStartTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	WorkloadIterationStartTimeMs() float32
	// SetWorkloadIterationStartTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetWorkloadIterationStartTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasWorkloadIterationStartTimeMs checks if WorkloadIterationStartTimeMs has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasWorkloadIterationStartTimeMs() bool
	// WorkloadIterationEndTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	WorkloadIterationEndTimeMs() float32
	// SetWorkloadIterationEndTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetWorkloadIterationEndTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasWorkloadIterationEndTimeMs checks if WorkloadIterationEndTimeMs has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasWorkloadIterationEndTimeMs() bool
	// TotalTimeS returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	TotalTimeS() float32
	// SetTotalTimeS assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetTotalTimeS(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasTotalTimeS checks if TotalTimeS has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasTotalTimeS() bool
	// DutyCyclePercentage returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric.
	DutyCyclePercentage() float32
	// SetDutyCyclePercentage assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	SetDutyCyclePercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	// HasDutyCyclePercentage checks if DutyCyclePercentage has been set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	HasDutyCyclePercentage() bool
}

// The name of the workload set (tenant) that owns this collective.
// WorkloadSet returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) WorkloadSet() string {

	return *obj.obj.WorkloadSet

}

// The name of the workload set (tenant) that owns this collective.
// WorkloadSet returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasWorkloadSet() bool {
	return obj.obj.WorkloadSet != nil
}

// The name of the workload set (tenant) that owns this collective.
// SetWorkloadSet sets the string value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetWorkloadSet(value string) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.WorkloadSet = &value
	return obj
}

// The name of the workload, within the workload set, that owns this collective.
// Workload returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) Workload() string {

	return *obj.obj.Workload

}

// The name of the workload, within the workload set, that owns this collective.
// Workload returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasWorkload() bool {
	return obj.obj.Workload != nil
}

// The name of the workload, within the workload set, that owns this collective.
// SetWorkload sets the string value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetWorkload(value string) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.Workload = &value
	return obj
}

// The name of the operation aggregated in this row.
// Operation returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) Operation() string {

	return *obj.obj.Operation

}

// The name of the operation aggregated in this row.
// Operation returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasOperation() bool {
	return obj.obj.Operation != nil
}

// The name of the operation aggregated in this row.
// SetOperation sets the string value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetOperation(value string) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.Operation = &value
	return obj
}

// The process group whose NPUs executed the collective.
// ProcessGroup returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) ProcessGroup() string {

	return *obj.obj.ProcessGroup

}

// The process group whose NPUs executed the collective.
// ProcessGroup returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasProcessGroup() bool {
	return obj.obj.ProcessGroup != nil
}

// The process group whose NPUs executed the collective.
// SetProcessGroup sets the string value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.ProcessGroup = &value
	return obj
}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) DataSizeBytes() uint64 {

	return *obj.obj.DataSizeBytes

}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasDataSizeBytes() bool {
	return obj.obj.DataSizeBytes != nil
}

// Total data size in bytes of the collective across ranks.
// SetDataSizeBytes sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetDataSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.DataSizeBytes = &value
	return obj
}

// The collective algorithm type of the operation aggregated in this row.
// Collective returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) Collective() string {

	return *obj.obj.Collective

}

// The collective algorithm type of the operation aggregated in this row.
// Collective returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasCollective() bool {
	return obj.obj.Collective != nil
}

// The collective algorithm type of the operation aggregated in this row.
// SetCollective sets the string value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetCollective(value string) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.Collective = &value
	return obj
}

// The workload set iteration in which this workload iteration was executed.
// WorkloadSetIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) WorkloadSetIteration() uint32 {

	return *obj.obj.WorkloadSetIteration

}

// The workload set iteration in which this workload iteration was executed.
// WorkloadSetIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasWorkloadSetIteration() bool {
	return obj.obj.WorkloadSetIteration != nil
}

// The workload set iteration in which this workload iteration was executed.
// SetWorkloadSetIteration sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetWorkloadSetIteration(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.WorkloadSetIteration = &value
	return obj
}

// The workload iteration aggregated in this row.
// WorkloadIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) WorkloadIteration() uint32 {

	return *obj.obj.WorkloadIteration

}

// The workload iteration aggregated in this row.
// WorkloadIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasWorkloadIteration() bool {
	return obj.obj.WorkloadIteration != nil
}

// The workload iteration aggregated in this row.
// SetWorkloadIteration sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetWorkloadIteration(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.WorkloadIteration = &value
	return obj
}

// Number of iterations of the operation within this workload iteration.
// OperationIterations returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) OperationIterations() uint32 {

	return *obj.obj.OperationIterations

}

// Number of iterations of the operation within this workload iteration.
// OperationIterations returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasOperationIterations() bool {
	return obj.obj.OperationIterations != nil
}

// Number of iterations of the operation within this workload iteration.
// SetOperationIterations sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetOperationIterations(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.OperationIterations = &value
	return obj
}

// Minimum collective completion time (ms) observed across operation iterations of this workload iteration.
// MinCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) MinCollectiveTimeMs() float32 {

	return *obj.obj.MinCollectiveTimeMs

}

// Minimum collective completion time (ms) observed across operation iterations of this workload iteration.
// MinCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasMinCollectiveTimeMs() bool {
	return obj.obj.MinCollectiveTimeMs != nil
}

// Minimum collective completion time (ms) observed across operation iterations of this workload iteration.
// SetMinCollectiveTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetMinCollectiveTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.MinCollectiveTimeMs = &value
	return obj
}

// Average collective completion time (ms) across operation iterations of this workload iteration.
// AvgCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) AvgCollectiveTimeMs() float32 {

	return *obj.obj.AvgCollectiveTimeMs

}

// Average collective completion time (ms) across operation iterations of this workload iteration.
// AvgCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasAvgCollectiveTimeMs() bool {
	return obj.obj.AvgCollectiveTimeMs != nil
}

// Average collective completion time (ms) across operation iterations of this workload iteration.
// SetAvgCollectiveTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetAvgCollectiveTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.AvgCollectiveTimeMs = &value
	return obj
}

// Maximum collective completion time (ms) observed across operation iterations of this workload iteration.
// MaxCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) MaxCollectiveTimeMs() float32 {

	return *obj.obj.MaxCollectiveTimeMs

}

// Maximum collective completion time (ms) observed across operation iterations of this workload iteration.
// MaxCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasMaxCollectiveTimeMs() bool {
	return obj.obj.MaxCollectiveTimeMs != nil
}

// Maximum collective completion time (ms) observed across operation iterations of this workload iteration.
// SetMaxCollectiveTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetMaxCollectiveTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.MaxCollectiveTimeMs = &value
	return obj
}

// Minimum algorithmic bandwidth (GB/s) observed across operation iterations of this workload iteration.
// MinAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) MinAlgoBwGbps() float32 {

	return *obj.obj.MinAlgoBwGbps

}

// Minimum algorithmic bandwidth (GB/s) observed across operation iterations of this workload iteration.
// MinAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasMinAlgoBwGbps() bool {
	return obj.obj.MinAlgoBwGbps != nil
}

// Minimum algorithmic bandwidth (GB/s) observed across operation iterations of this workload iteration.
// SetMinAlgoBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetMinAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.MinAlgoBwGbps = &value
	return obj
}

// Average algorithmic bandwidth (GB/s) across operation iterations of this workload iteration.
// AvgAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) AvgAlgoBwGbps() float32 {

	return *obj.obj.AvgAlgoBwGbps

}

// Average algorithmic bandwidth (GB/s) across operation iterations of this workload iteration.
// AvgAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasAvgAlgoBwGbps() bool {
	return obj.obj.AvgAlgoBwGbps != nil
}

// Average algorithmic bandwidth (GB/s) across operation iterations of this workload iteration.
// SetAvgAlgoBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetAvgAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.AvgAlgoBwGbps = &value
	return obj
}

// Maximum algorithmic bandwidth (GB/s) observed across operation iterations of this workload iteration.
// MaxAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) MaxAlgoBwGbps() float32 {

	return *obj.obj.MaxAlgoBwGbps

}

// Maximum algorithmic bandwidth (GB/s) observed across operation iterations of this workload iteration.
// MaxAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasMaxAlgoBwGbps() bool {
	return obj.obj.MaxAlgoBwGbps != nil
}

// Maximum algorithmic bandwidth (GB/s) observed across operation iterations of this workload iteration.
// SetMaxAlgoBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetMaxAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.MaxAlgoBwGbps = &value
	return obj
}

// Minimum bus bandwidth in GB/s. Equals min_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// MinBusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) MinBusBwGbps() float32 {

	return *obj.obj.MinBusBwGbps

}

// Minimum bus bandwidth in GB/s. Equals min_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// MinBusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasMinBusBwGbps() bool {
	return obj.obj.MinBusBwGbps != nil
}

// Minimum bus bandwidth in GB/s. Equals min_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// SetMinBusBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetMinBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.MinBusBwGbps = &value
	return obj
}

// Average bus bandwidth in GB/s. Equals avg_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// AvgBusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) AvgBusBwGbps() float32 {

	return *obj.obj.AvgBusBwGbps

}

// Average bus bandwidth in GB/s. Equals avg_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// AvgBusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasAvgBusBwGbps() bool {
	return obj.obj.AvgBusBwGbps != nil
}

// Average bus bandwidth in GB/s. Equals avg_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// SetAvgBusBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetAvgBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.AvgBusBwGbps = &value
	return obj
}

// Maximum bus bandwidth in GB/s. Equals max_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// MaxBusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) MaxBusBwGbps() float32 {

	return *obj.obj.MaxBusBwGbps

}

// Maximum bus bandwidth in GB/s. Equals max_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// MaxBusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasMaxBusBwGbps() bool {
	return obj.obj.MaxBusBwGbps != nil
}

// Maximum bus bandwidth in GB/s. Equals max_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// SetMaxBusBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetMaxBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.MaxBusBwGbps = &value
	return obj
}

// Minimum achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// MinIdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) MinIdealPercentage() float32 {

	return *obj.obj.MinIdealPercentage

}

// Minimum achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// MinIdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasMinIdealPercentage() bool {
	return obj.obj.MinIdealPercentage != nil
}

// Minimum achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// SetMinIdealPercentage sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetMinIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.MinIdealPercentage = &value
	return obj
}

// Average achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// AvgIdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) AvgIdealPercentage() float32 {

	return *obj.obj.AvgIdealPercentage

}

// Average achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// AvgIdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasAvgIdealPercentage() bool {
	return obj.obj.AvgIdealPercentage != nil
}

// Average achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// SetAvgIdealPercentage sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetAvgIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.AvgIdealPercentage = &value
	return obj
}

// Maximum achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// MaxIdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) MaxIdealPercentage() float32 {

	return *obj.obj.MaxIdealPercentage

}

// Maximum achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// MaxIdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasMaxIdealPercentage() bool {
	return obj.obj.MaxIdealPercentage != nil
}

// Maximum achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// SetMaxIdealPercentage sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetMaxIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.MaxIdealPercentage = &value
	return obj
}

// Start time of the workload iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// WorkloadIterationStartTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) WorkloadIterationStartTimeMs() float32 {

	return *obj.obj.WorkloadIterationStartTimeMs

}

// Start time of the workload iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// WorkloadIterationStartTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasWorkloadIterationStartTimeMs() bool {
	return obj.obj.WorkloadIterationStartTimeMs != nil
}

// Start time of the workload iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetWorkloadIterationStartTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetWorkloadIterationStartTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.WorkloadIterationStartTimeMs = &value
	return obj
}

// End time of the workload iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// WorkloadIterationEndTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) WorkloadIterationEndTimeMs() float32 {

	return *obj.obj.WorkloadIterationEndTimeMs

}

// End time of the workload iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// WorkloadIterationEndTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasWorkloadIterationEndTimeMs() bool {
	return obj.obj.WorkloadIterationEndTimeMs != nil
}

// End time of the workload iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetWorkloadIterationEndTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetWorkloadIterationEndTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.WorkloadIterationEndTimeMs = &value
	return obj
}

// Wall-clock time (s) the collective was active during this workload iteration.
// TotalTimeS returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) TotalTimeS() float32 {

	return *obj.obj.TotalTimeS

}

// Wall-clock time (s) the collective was active during this workload iteration.
// TotalTimeS returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasTotalTimeS() bool {
	return obj.obj.TotalTimeS != nil
}

// Wall-clock time (s) the collective was active during this workload iteration.
// SetTotalTimeS sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetTotalTimeS(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.TotalTimeS = &value
	return obj
}

// Fraction of workload iteration time the collective was actively transferring data (as percentage).
// DutyCyclePercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) DutyCyclePercentage() float32 {

	return *obj.obj.DutyCyclePercentage

}

// Fraction of workload iteration time the collective was actively transferring data (as percentage).
// DutyCyclePercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) HasDutyCyclePercentage() bool {
	return obj.obj.DutyCyclePercentage != nil
}

// Fraction of workload iteration time the collective was actively transferring data (as percentage).
// SetDutyCyclePercentage sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) SetDutyCyclePercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {

	obj.obj.DutyCyclePercentage = &value
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) setDefault() {

}
