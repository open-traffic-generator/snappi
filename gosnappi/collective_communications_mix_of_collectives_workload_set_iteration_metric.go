package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric *****
type collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
}

func NewCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric() CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {
	obj := collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric{obj: &otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) msg() *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
}

type marshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
}

type unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) (CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) Marshal() marshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) (CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) Clone() (CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric()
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

// CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric is one row of workload set iteration metrics.
type CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// validate validates CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// WorkloadSet returns string, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	WorkloadSet() string
	// SetWorkloadSet assigns string provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetWorkloadSet(value string) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasWorkloadSet checks if WorkloadSet has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasWorkloadSet() bool
	// Operation returns string, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	Operation() string
	// SetOperation assigns string provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetOperation(value string) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasOperation checks if Operation has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasOperation() bool
	// ProcessGroup returns string, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	ProcessGroup() string
	// SetProcessGroup assigns string provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasProcessGroup checks if ProcessGroup has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasProcessGroup() bool
	// DataSizeBytes returns uint64, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	DataSizeBytes() uint64
	// SetDataSizeBytes assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetDataSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasDataSizeBytes checks if DataSizeBytes has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasDataSizeBytes() bool
	// Collective returns string, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	Collective() string
	// SetCollective assigns string provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetCollective(value string) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasCollective checks if Collective has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasCollective() bool
	// WorkloadSetIteration returns uint32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	WorkloadSetIteration() uint32
	// SetWorkloadSetIteration assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetWorkloadSetIteration(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasWorkloadSetIteration checks if WorkloadSetIteration has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasWorkloadSetIteration() bool
	// WorkloadIterations returns uint32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	WorkloadIterations() uint32
	// SetWorkloadIterations assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetWorkloadIterations(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasWorkloadIterations checks if WorkloadIterations has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasWorkloadIterations() bool
	// OperationIterations returns uint32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	OperationIterations() uint32
	// SetOperationIterations assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetOperationIterations(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasOperationIterations checks if OperationIterations has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasOperationIterations() bool
	// MinCollectiveTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	MinCollectiveTimeMs() float32
	// SetMinCollectiveTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetMinCollectiveTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasMinCollectiveTimeMs checks if MinCollectiveTimeMs has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasMinCollectiveTimeMs() bool
	// AvgCollectiveTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	AvgCollectiveTimeMs() float32
	// SetAvgCollectiveTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetAvgCollectiveTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasAvgCollectiveTimeMs checks if AvgCollectiveTimeMs has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasAvgCollectiveTimeMs() bool
	// MaxCollectiveTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	MaxCollectiveTimeMs() float32
	// SetMaxCollectiveTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetMaxCollectiveTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasMaxCollectiveTimeMs checks if MaxCollectiveTimeMs has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasMaxCollectiveTimeMs() bool
	// MinAlgoBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	MinAlgoBwGbps() float32
	// SetMinAlgoBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetMinAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasMinAlgoBwGbps checks if MinAlgoBwGbps has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasMinAlgoBwGbps() bool
	// AvgAlgoBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	AvgAlgoBwGbps() float32
	// SetAvgAlgoBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetAvgAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasAvgAlgoBwGbps checks if AvgAlgoBwGbps has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasAvgAlgoBwGbps() bool
	// MaxAlgoBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	MaxAlgoBwGbps() float32
	// SetMaxAlgoBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetMaxAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasMaxAlgoBwGbps checks if MaxAlgoBwGbps has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasMaxAlgoBwGbps() bool
	// MinBusBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	MinBusBwGbps() float32
	// SetMinBusBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetMinBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasMinBusBwGbps checks if MinBusBwGbps has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasMinBusBwGbps() bool
	// AvgBusBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	AvgBusBwGbps() float32
	// SetAvgBusBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetAvgBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasAvgBusBwGbps checks if AvgBusBwGbps has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasAvgBusBwGbps() bool
	// MaxBusBwGbps returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	MaxBusBwGbps() float32
	// SetMaxBusBwGbps assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetMaxBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasMaxBusBwGbps checks if MaxBusBwGbps has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasMaxBusBwGbps() bool
	// MinIdealPercentage returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	MinIdealPercentage() float32
	// SetMinIdealPercentage assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetMinIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasMinIdealPercentage checks if MinIdealPercentage has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasMinIdealPercentage() bool
	// AvgIdealPercentage returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	AvgIdealPercentage() float32
	// SetAvgIdealPercentage assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetAvgIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasAvgIdealPercentage checks if AvgIdealPercentage has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasAvgIdealPercentage() bool
	// MaxIdealPercentage returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	MaxIdealPercentage() float32
	// SetMaxIdealPercentage assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetMaxIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasMaxIdealPercentage checks if MaxIdealPercentage has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasMaxIdealPercentage() bool
	// WorkloadSetIterationStartTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	WorkloadSetIterationStartTimeMs() float32
	// SetWorkloadSetIterationStartTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetWorkloadSetIterationStartTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasWorkloadSetIterationStartTimeMs checks if WorkloadSetIterationStartTimeMs has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasWorkloadSetIterationStartTimeMs() bool
	// WorkloadSetIterationEndTimeMs returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	WorkloadSetIterationEndTimeMs() float32
	// SetWorkloadSetIterationEndTimeMs assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetWorkloadSetIterationEndTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasWorkloadSetIterationEndTimeMs checks if WorkloadSetIterationEndTimeMs has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasWorkloadSetIterationEndTimeMs() bool
	// TotalTimeS returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	TotalTimeS() float32
	// SetTotalTimeS assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetTotalTimeS(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasTotalTimeS checks if TotalTimeS has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasTotalTimeS() bool
	// DutyCyclePercentage returns float32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric.
	DutyCyclePercentage() float32
	// SetDutyCyclePercentage assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	SetDutyCyclePercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	// HasDutyCyclePercentage checks if DutyCyclePercentage has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	HasDutyCyclePercentage() bool
}

// The name of the workload set (tenant) that owns this collective.
// WorkloadSet returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) WorkloadSet() string {

	return *obj.obj.WorkloadSet

}

// The name of the workload set (tenant) that owns this collective.
// WorkloadSet returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasWorkloadSet() bool {
	return obj.obj.WorkloadSet != nil
}

// The name of the workload set (tenant) that owns this collective.
// SetWorkloadSet sets the string value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetWorkloadSet(value string) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.WorkloadSet = &value
	return obj
}

// The name of the operation aggregated in this row.
// Operation returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) Operation() string {

	return *obj.obj.Operation

}

// The name of the operation aggregated in this row.
// Operation returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasOperation() bool {
	return obj.obj.Operation != nil
}

// The name of the operation aggregated in this row.
// SetOperation sets the string value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetOperation(value string) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.Operation = &value
	return obj
}

// The process group whose NPUs executed the collective.
// ProcessGroup returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) ProcessGroup() string {

	return *obj.obj.ProcessGroup

}

// The process group whose NPUs executed the collective.
// ProcessGroup returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasProcessGroup() bool {
	return obj.obj.ProcessGroup != nil
}

// The process group whose NPUs executed the collective.
// SetProcessGroup sets the string value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.ProcessGroup = &value
	return obj
}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) DataSizeBytes() uint64 {

	return *obj.obj.DataSizeBytes

}

// Total data size in bytes of the collective across ranks.
// DataSizeBytes returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasDataSizeBytes() bool {
	return obj.obj.DataSizeBytes != nil
}

// Total data size in bytes of the collective across ranks.
// SetDataSizeBytes sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetDataSizeBytes(value uint64) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.DataSizeBytes = &value
	return obj
}

// The collective algorithm type of the operation aggregated in this row.
// Collective returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) Collective() string {

	return *obj.obj.Collective

}

// The collective algorithm type of the operation aggregated in this row.
// Collective returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasCollective() bool {
	return obj.obj.Collective != nil
}

// The collective algorithm type of the operation aggregated in this row.
// SetCollective sets the string value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetCollective(value string) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.Collective = &value
	return obj
}

// The workload set iteration aggregated in this row.
// WorkloadSetIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) WorkloadSetIteration() uint32 {

	return *obj.obj.WorkloadSetIteration

}

// The workload set iteration aggregated in this row.
// WorkloadSetIteration returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasWorkloadSetIteration() bool {
	return obj.obj.WorkloadSetIteration != nil
}

// The workload set iteration aggregated in this row.
// SetWorkloadSetIteration sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetWorkloadSetIteration(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.WorkloadSetIteration = &value
	return obj
}

// Number of iterations of each workload within this workload set iteration.
// WorkloadIterations returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) WorkloadIterations() uint32 {

	return *obj.obj.WorkloadIterations

}

// Number of iterations of each workload within this workload set iteration.
// WorkloadIterations returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasWorkloadIterations() bool {
	return obj.obj.WorkloadIterations != nil
}

// Number of iterations of each workload within this workload set iteration.
// SetWorkloadIterations sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetWorkloadIterations(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.WorkloadIterations = &value
	return obj
}

// Number of iterations of each operation within each workload iteration.
// OperationIterations returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) OperationIterations() uint32 {

	return *obj.obj.OperationIterations

}

// Number of iterations of each operation within each workload iteration.
// OperationIterations returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasOperationIterations() bool {
	return obj.obj.OperationIterations != nil
}

// Number of iterations of each operation within each workload iteration.
// SetOperationIterations sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetOperationIterations(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.OperationIterations = &value
	return obj
}

// Minimum collective completion time (ms) observed across operation iterations of this workload set iteration.
// MinCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) MinCollectiveTimeMs() float32 {

	return *obj.obj.MinCollectiveTimeMs

}

// Minimum collective completion time (ms) observed across operation iterations of this workload set iteration.
// MinCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasMinCollectiveTimeMs() bool {
	return obj.obj.MinCollectiveTimeMs != nil
}

// Minimum collective completion time (ms) observed across operation iterations of this workload set iteration.
// SetMinCollectiveTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetMinCollectiveTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.MinCollectiveTimeMs = &value
	return obj
}

// Average collective completion time (ms) across operation iterations of this workload set iteration.
// AvgCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) AvgCollectiveTimeMs() float32 {

	return *obj.obj.AvgCollectiveTimeMs

}

// Average collective completion time (ms) across operation iterations of this workload set iteration.
// AvgCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasAvgCollectiveTimeMs() bool {
	return obj.obj.AvgCollectiveTimeMs != nil
}

// Average collective completion time (ms) across operation iterations of this workload set iteration.
// SetAvgCollectiveTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetAvgCollectiveTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.AvgCollectiveTimeMs = &value
	return obj
}

// Maximum collective completion time (ms) observed across operation iterations of this workload set iteration.
// MaxCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) MaxCollectiveTimeMs() float32 {

	return *obj.obj.MaxCollectiveTimeMs

}

// Maximum collective completion time (ms) observed across operation iterations of this workload set iteration.
// MaxCollectiveTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasMaxCollectiveTimeMs() bool {
	return obj.obj.MaxCollectiveTimeMs != nil
}

// Maximum collective completion time (ms) observed across operation iterations of this workload set iteration.
// SetMaxCollectiveTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetMaxCollectiveTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.MaxCollectiveTimeMs = &value
	return obj
}

// Minimum algorithmic bandwidth (GB/s) observed across operation iterations of this workload set iteration.
// MinAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) MinAlgoBwGbps() float32 {

	return *obj.obj.MinAlgoBwGbps

}

// Minimum algorithmic bandwidth (GB/s) observed across operation iterations of this workload set iteration.
// MinAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasMinAlgoBwGbps() bool {
	return obj.obj.MinAlgoBwGbps != nil
}

// Minimum algorithmic bandwidth (GB/s) observed across operation iterations of this workload set iteration.
// SetMinAlgoBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetMinAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.MinAlgoBwGbps = &value
	return obj
}

// Average algorithmic bandwidth (GB/s) across operation iterations of this workload set iteration.
// AvgAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) AvgAlgoBwGbps() float32 {

	return *obj.obj.AvgAlgoBwGbps

}

// Average algorithmic bandwidth (GB/s) across operation iterations of this workload set iteration.
// AvgAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasAvgAlgoBwGbps() bool {
	return obj.obj.AvgAlgoBwGbps != nil
}

// Average algorithmic bandwidth (GB/s) across operation iterations of this workload set iteration.
// SetAvgAlgoBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetAvgAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.AvgAlgoBwGbps = &value
	return obj
}

// Maximum algorithmic bandwidth (GB/s) observed across operation iterations of this workload set iteration.
// MaxAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) MaxAlgoBwGbps() float32 {

	return *obj.obj.MaxAlgoBwGbps

}

// Maximum algorithmic bandwidth (GB/s) observed across operation iterations of this workload set iteration.
// MaxAlgoBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasMaxAlgoBwGbps() bool {
	return obj.obj.MaxAlgoBwGbps != nil
}

// Maximum algorithmic bandwidth (GB/s) observed across operation iterations of this workload set iteration.
// SetMaxAlgoBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetMaxAlgoBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.MaxAlgoBwGbps = &value
	return obj
}

// Minimum bus bandwidth in GB/s. Equals min_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// MinBusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) MinBusBwGbps() float32 {

	return *obj.obj.MinBusBwGbps

}

// Minimum bus bandwidth in GB/s. Equals min_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// MinBusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasMinBusBwGbps() bool {
	return obj.obj.MinBusBwGbps != nil
}

// Minimum bus bandwidth in GB/s. Equals min_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// SetMinBusBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetMinBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.MinBusBwGbps = &value
	return obj
}

// Average bus bandwidth in GB/s. Equals avg_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// AvgBusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) AvgBusBwGbps() float32 {

	return *obj.obj.AvgBusBwGbps

}

// Average bus bandwidth in GB/s. Equals avg_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// AvgBusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasAvgBusBwGbps() bool {
	return obj.obj.AvgBusBwGbps != nil
}

// Average bus bandwidth in GB/s. Equals avg_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// SetAvgBusBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetAvgBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.AvgBusBwGbps = &value
	return obj
}

// Maximum bus bandwidth in GB/s. Equals max_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// MaxBusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) MaxBusBwGbps() float32 {

	return *obj.obj.MaxBusBwGbps

}

// Maximum bus bandwidth in GB/s. Equals max_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// MaxBusBwGbps returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasMaxBusBwGbps() bool {
	return obj.obj.MaxBusBwGbps != nil
}

// Maximum bus bandwidth in GB/s. Equals max_algo_bw_gbps multiplied by the bus factor of the corresponding nccl-tests collective, for example 2(n-1)/n for all-reduce and (n-1)/n for all-gather, reduce-scatter and all-to-all, where n is the number of ranks in the process group.
// SetMaxBusBwGbps sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetMaxBusBwGbps(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.MaxBusBwGbps = &value
	return obj
}

// Minimum achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload set iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// MinIdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) MinIdealPercentage() float32 {

	return *obj.obj.MinIdealPercentage

}

// Minimum achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload set iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// MinIdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasMinIdealPercentage() bool {
	return obj.obj.MinIdealPercentage != nil
}

// Minimum achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload set iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// SetMinIdealPercentage sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetMinIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.MinIdealPercentage = &value
	return obj
}

// Average achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload set iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// AvgIdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) AvgIdealPercentage() float32 {

	return *obj.obj.AvgIdealPercentage

}

// Average achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload set iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// AvgIdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasAvgIdealPercentage() bool {
	return obj.obj.AvgIdealPercentage != nil
}

// Average achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload set iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// SetAvgIdealPercentage sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetAvgIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.AvgIdealPercentage = &value
	return obj
}

// Maximum achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload set iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// MaxIdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) MaxIdealPercentage() float32 {

	return *obj.obj.MaxIdealPercentage

}

// Maximum achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload set iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// MaxIdealPercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasMaxIdealPercentage() bool {
	return obj.obj.MaxIdealPercentage != nil
}

// Maximum achieved bus bandwidth as a percentage of the ideal goodput, across operation iterations of this workload set iteration.
// Goodput is defined as the rate of transfer of useful application data, excluding protocol headers, retransmissions etc.
// SetMaxIdealPercentage sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetMaxIdealPercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.MaxIdealPercentage = &value
	return obj
}

// Start time of the workload set iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// WorkloadSetIterationStartTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) WorkloadSetIterationStartTimeMs() float32 {

	return *obj.obj.WorkloadSetIterationStartTimeMs

}

// Start time of the workload set iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// WorkloadSetIterationStartTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasWorkloadSetIterationStartTimeMs() bool {
	return obj.obj.WorkloadSetIterationStartTimeMs != nil
}

// Start time of the workload set iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetWorkloadSetIterationStartTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetWorkloadSetIterationStartTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.WorkloadSetIterationStartTimeMs = &value
	return obj
}

// End time of the workload set iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// WorkloadSetIterationEndTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) WorkloadSetIterationEndTimeMs() float32 {

	return *obj.obj.WorkloadSetIterationEndTimeMs

}

// End time of the workload set iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// WorkloadSetIterationEndTimeMs returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasWorkloadSetIterationEndTimeMs() bool {
	return obj.obj.WorkloadSetIterationEndTimeMs != nil
}

// End time of the workload set iteration expressed in ms. The time is expressed relative to the moment when test traffic starts (the earliest send/receive, which has a time of 0).
// SetWorkloadSetIterationEndTimeMs sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetWorkloadSetIterationEndTimeMs(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.WorkloadSetIterationEndTimeMs = &value
	return obj
}

// Wall-clock time (s) the collective was active during this workload set iteration.
// TotalTimeS returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) TotalTimeS() float32 {

	return *obj.obj.TotalTimeS

}

// Wall-clock time (s) the collective was active during this workload set iteration.
// TotalTimeS returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasTotalTimeS() bool {
	return obj.obj.TotalTimeS != nil
}

// Wall-clock time (s) the collective was active during this workload set iteration.
// SetTotalTimeS sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetTotalTimeS(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.TotalTimeS = &value
	return obj
}

// Fraction of workload set iteration time the collective was actively transferring data (as percentage).
// DutyCyclePercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) DutyCyclePercentage() float32 {

	return *obj.obj.DutyCyclePercentage

}

// Fraction of workload set iteration time the collective was actively transferring data (as percentage).
// DutyCyclePercentage returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) HasDutyCyclePercentage() bool {
	return obj.obj.DutyCyclePercentage != nil
}

// Fraction of workload set iteration time the collective was actively transferring data (as percentage).
// SetDutyCyclePercentage sets the float32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) SetDutyCyclePercentage(value float32) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {

	obj.obj.DutyCyclePercentage = &value
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) setDefault() {

}
