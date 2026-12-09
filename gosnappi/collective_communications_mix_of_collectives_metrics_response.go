package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesMetricsResponse *****
type collectiveCommunicationsMixOfCollectivesMetricsResponse struct {
	validation
	obj                        *otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse
	marshaller                 marshalCollectiveCommunicationsMixOfCollectivesMetricsResponse
	unMarshaller               unMarshalCollectiveCommunicationsMixOfCollectivesMetricsResponse
	summaryHolder              CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter
	workloadSetIterationHolder CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter
	workloadIterationHolder    CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter
	qpairsHolder               CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter
	operationIterationHolder   CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter
	portsHolder                CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter
	flowsHolder                CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter
	dataChunksHolder           CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter
}

func NewCollectiveCommunicationsMixOfCollectivesMetricsResponse() CollectiveCommunicationsMixOfCollectivesMetricsResponse {
	obj := collectiveCommunicationsMixOfCollectivesMetricsResponse{obj: &otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) msg() *otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponse {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesMetricsResponse struct {
	obj *collectiveCommunicationsMixOfCollectivesMetricsResponse
}

type marshalCollectiveCommunicationsMixOfCollectivesMetricsResponse interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesMetricsResponse to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesMetricsResponse to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesMetricsResponse to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesMetricsResponse to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesMetricsResponse struct {
	obj *collectiveCommunicationsMixOfCollectivesMetricsResponse
}

type unMarshalCollectiveCommunicationsMixOfCollectivesMetricsResponse interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesMetricsResponse from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse) (CollectiveCommunicationsMixOfCollectivesMetricsResponse, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesMetricsResponse from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesMetricsResponse from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesMetricsResponse from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) Marshal() marshalCollectiveCommunicationsMixOfCollectivesMetricsResponse {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesMetricsResponse{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesMetricsResponse {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesMetricsResponse{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesMetricsResponse) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesMetricsResponse) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse) (CollectiveCommunicationsMixOfCollectivesMetricsResponse, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesMetricsResponse) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesMetricsResponse) FromPbText(value string) error {
	retObj := proto.Unmarshal([]byte(value), m.obj.msg())
	if retObj != nil {
		return retObj
	}
	m.obj.setNil()
	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return retObj
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesMetricsResponse) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesMetricsResponse) FromYaml(value string) error {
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
	m.obj.setNil()
	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesMetricsResponse) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesMetricsResponse) FromJson(value string) error {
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
	m.obj.setNil()
	err := m.obj.validateToAndFrom()
	if err != nil {
		return err
	}
	return nil
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) Clone() (CollectiveCommunicationsMixOfCollectivesMetricsResponse, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesMetricsResponse()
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

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) setNil() {
	obj.summaryHolder = nil
	obj.workloadSetIterationHolder = nil
	obj.workloadIterationHolder = nil
	obj.qpairsHolder = nil
	obj.operationIterationHolder = nil
	obj.portsHolder = nil
	obj.flowsHolder = nil
	obj.dataChunksHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsMixOfCollectivesMetricsResponse is response containing Mix of Collectives metrics of the chosen type.
type CollectiveCommunicationsMixOfCollectivesMetricsResponse interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesMetricsResponse to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesMetricsResponse from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponse
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesMetricsResponse
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesMetricsResponse
	// validate validates CollectiveCommunicationsMixOfCollectivesMetricsResponse
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesMetricsResponse, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum, set in CollectiveCommunicationsMixOfCollectivesMetricsResponse
	Choice() CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum
	// setChoice assigns CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum provided by user to CollectiveCommunicationsMixOfCollectivesMetricsResponse
	setChoice(value CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum) CollectiveCommunicationsMixOfCollectivesMetricsResponse
	// Summary returns CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIterIter, set in CollectiveCommunicationsMixOfCollectivesMetricsResponse
	Summary() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter
	// WorkloadSetIteration returns CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIterIter, set in CollectiveCommunicationsMixOfCollectivesMetricsResponse
	WorkloadSetIteration() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter
	// WorkloadIteration returns CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIterIter, set in CollectiveCommunicationsMixOfCollectivesMetricsResponse
	WorkloadIteration() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter
	// Qpairs returns CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIterIter, set in CollectiveCommunicationsMixOfCollectivesMetricsResponse
	Qpairs() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter
	// OperationIteration returns CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIterIter, set in CollectiveCommunicationsMixOfCollectivesMetricsResponse
	OperationIteration() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter
	// Ports returns CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIterIter, set in CollectiveCommunicationsMixOfCollectivesMetricsResponse
	Ports() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter
	// Flows returns CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIterIter, set in CollectiveCommunicationsMixOfCollectivesMetricsResponse
	Flows() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter
	// DataChunks returns CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIterIter, set in CollectiveCommunicationsMixOfCollectivesMetricsResponse
	DataChunks() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter
	setNil()
}

type CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum string

// Enum of Choice on CollectiveCommunicationsMixOfCollectivesMetricsResponse
var CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice = struct {
	SUMMARY                CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum
	WORKLOAD_SET_ITERATION CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum
	QPAIRS                 CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum
	OPERATION_ITERATION    CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum
	PORTS                  CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum
	FLOWS                  CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum
	DATA_CHUNKS            CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum
	WORKLOAD_ITERATION     CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum
}{
	SUMMARY:                CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum("summary"),
	WORKLOAD_SET_ITERATION: CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum("workload_set_iteration"),
	QPAIRS:                 CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum("qpairs"),
	OPERATION_ITERATION:    CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum("operation_iteration"),
	PORTS:                  CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum("ports"),
	FLOWS:                  CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum("flows"),
	DATA_CHUNKS:            CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum("data_chunks"),
	WORKLOAD_ITERATION:     CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum("workload_iteration"),
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) Choice() CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum {
	return CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) setChoice(value CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum) CollectiveCommunicationsMixOfCollectivesMetricsResponse {
	intValue, ok := otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.DataChunks = nil
	obj.dataChunksHolder = nil
	obj.obj.Flows = nil
	obj.flowsHolder = nil
	obj.obj.Ports = nil
	obj.portsHolder = nil
	obj.obj.OperationIteration = nil
	obj.operationIterationHolder = nil
	obj.obj.Qpairs = nil
	obj.qpairsHolder = nil
	obj.obj.WorkloadIteration = nil
	obj.workloadIterationHolder = nil
	obj.obj.WorkloadSetIteration = nil
	obj.workloadSetIterationHolder = nil
	obj.obj.Summary = nil
	obj.summaryHolder = nil

	if value == CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.SUMMARY {
		obj.obj.Summary = []*otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric{}
	}

	if value == CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.WORKLOAD_SET_ITERATION {
		obj.obj.WorkloadSetIteration = []*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric{}
	}

	if value == CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.WORKLOAD_ITERATION {
		obj.obj.WorkloadIteration = []*otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric{}
	}

	if value == CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.QPAIRS {
		obj.obj.Qpairs = []*otg.CollectiveCommunicationsMixOfCollectivesQpMetric{}
	}

	if value == CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.OPERATION_ITERATION {
		obj.obj.OperationIteration = []*otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric{}
	}

	if value == CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.PORTS {
		obj.obj.Ports = []*otg.CollectiveCommunicationsMixOfCollectivesPortsMetric{}
	}

	if value == CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.FLOWS {
		obj.obj.Flows = []*otg.CollectiveCommunicationsMixOfCollectivesFlowMetric{}
	}

	if value == CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.DATA_CHUNKS {
		obj.obj.DataChunks = []*otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric{}
	}

	return obj
}

// The rows of summary metrics.
// Summary returns a []CollectiveCommunicationsMixOfCollectivesSummaryMetric
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) Summary() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter {
	if len(obj.obj.Summary) == 0 {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.SUMMARY)
	}
	if obj.summaryHolder == nil {
		obj.summaryHolder = newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter(&obj.obj.Summary).setMsg(obj)
	}
	return obj.summaryHolder
}

type collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter struct {
	obj                                                        *collectiveCommunicationsMixOfCollectivesMetricsResponse
	collectiveCommunicationsMixOfCollectivesSummaryMetricSlice []CollectiveCommunicationsMixOfCollectivesSummaryMetric
	fieldPtr                                                   *[]*otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric
}

func newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter(ptr *[]*otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter {
	return &collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter{fieldPtr: ptr}
}

type CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter interface {
	setMsg(*collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter
	Items() []CollectiveCommunicationsMixOfCollectivesSummaryMetric
	Add() CollectiveCommunicationsMixOfCollectivesSummaryMetric
	Append(items ...CollectiveCommunicationsMixOfCollectivesSummaryMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter
	Set(index int, newObj CollectiveCommunicationsMixOfCollectivesSummaryMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter
	Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter
	clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter
	appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesSummaryMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter) setMsg(msg *collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsMixOfCollectivesSummaryMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter) Items() []CollectiveCommunicationsMixOfCollectivesSummaryMetric {
	return obj.collectiveCommunicationsMixOfCollectivesSummaryMetricSlice
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter) Add() CollectiveCommunicationsMixOfCollectivesSummaryMetric {
	newObj := &otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsMixOfCollectivesSummaryMetric{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsMixOfCollectivesSummaryMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesSummaryMetricSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter) Append(items ...CollectiveCommunicationsMixOfCollectivesSummaryMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsMixOfCollectivesSummaryMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesSummaryMetricSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter) Set(index int, newObj CollectiveCommunicationsMixOfCollectivesSummaryMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsMixOfCollectivesSummaryMetricSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter) Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsMixOfCollectivesSummaryMetric{}
		obj.collectiveCommunicationsMixOfCollectivesSummaryMetricSlice = []CollectiveCommunicationsMixOfCollectivesSummaryMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter) clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter {
	if len(obj.collectiveCommunicationsMixOfCollectivesSummaryMetricSlice) > 0 {
		obj.collectiveCommunicationsMixOfCollectivesSummaryMetricSlice = []CollectiveCommunicationsMixOfCollectivesSummaryMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter) appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesSummaryMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesSummaryMetricIter {
	obj.collectiveCommunicationsMixOfCollectivesSummaryMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesSummaryMetricSlice, item)
	return obj
}

// The rows of workload set iteration metrics.
// WorkloadSetIteration returns a []CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) WorkloadSetIteration() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter {
	if len(obj.obj.WorkloadSetIteration) == 0 {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.WORKLOAD_SET_ITERATION)
	}
	if obj.workloadSetIterationHolder == nil {
		obj.workloadSetIterationHolder = newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter(&obj.obj.WorkloadSetIteration).setMsg(obj)
	}
	return obj.workloadSetIterationHolder
}

type collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter struct {
	obj                                                                     *collectiveCommunicationsMixOfCollectivesMetricsResponse
	collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricSlice []CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	fieldPtr                                                                *[]*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
}

func newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter(ptr *[]*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter {
	return &collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter{fieldPtr: ptr}
}

type CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter interface {
	setMsg(*collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter
	Items() []CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	Add() CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric
	Append(items ...CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter
	Set(index int, newObj CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter
	Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter
	clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter
	appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter) setMsg(msg *collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter) Items() []CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {
	return obj.collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricSlice
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter) Add() CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric {
	newObj := &otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter) Append(items ...CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter) Set(index int, newObj CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter) Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric{}
		obj.collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricSlice = []CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter) clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter {
	if len(obj.collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricSlice) > 0 {
		obj.collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricSlice = []CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter) appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricIter {
	obj.collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricSlice, item)
	return obj
}

// The rows of workload iteration metrics.
// WorkloadIteration returns a []CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) WorkloadIteration() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter {
	if len(obj.obj.WorkloadIteration) == 0 {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.WORKLOAD_ITERATION)
	}
	if obj.workloadIterationHolder == nil {
		obj.workloadIterationHolder = newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter(&obj.obj.WorkloadIteration).setMsg(obj)
	}
	return obj.workloadIterationHolder
}

type collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter struct {
	obj                                                                  *collectiveCommunicationsMixOfCollectivesMetricsResponse
	collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricSlice []CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	fieldPtr                                                             *[]*otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
}

func newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter(ptr *[]*otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter {
	return &collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter{fieldPtr: ptr}
}

type CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter interface {
	setMsg(*collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter
	Items() []CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	Add() CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric
	Append(items ...CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter
	Set(index int, newObj CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter
	Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter
	clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter
	appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter) setMsg(msg *collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter) Items() []CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {
	return obj.collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricSlice
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter) Add() CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric {
	newObj := &otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter) Append(items ...CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter) Set(index int, newObj CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter) Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric{}
		obj.collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricSlice = []CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter) clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter {
	if len(obj.collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricSlice) > 0 {
		obj.collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricSlice = []CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter) appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricIter {
	obj.collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricSlice, item)
	return obj
}

// The rows of queue-pair (QP) metrics.
// Qpairs returns a []CollectiveCommunicationsMixOfCollectivesQpMetric
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) Qpairs() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter {
	if len(obj.obj.Qpairs) == 0 {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.QPAIRS)
	}
	if obj.qpairsHolder == nil {
		obj.qpairsHolder = newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter(&obj.obj.Qpairs).setMsg(obj)
	}
	return obj.qpairsHolder
}

type collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter struct {
	obj                                                   *collectiveCommunicationsMixOfCollectivesMetricsResponse
	collectiveCommunicationsMixOfCollectivesQpMetricSlice []CollectiveCommunicationsMixOfCollectivesQpMetric
	fieldPtr                                              *[]*otg.CollectiveCommunicationsMixOfCollectivesQpMetric
}

func newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter(ptr *[]*otg.CollectiveCommunicationsMixOfCollectivesQpMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter {
	return &collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter{fieldPtr: ptr}
}

type CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter interface {
	setMsg(*collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter
	Items() []CollectiveCommunicationsMixOfCollectivesQpMetric
	Add() CollectiveCommunicationsMixOfCollectivesQpMetric
	Append(items ...CollectiveCommunicationsMixOfCollectivesQpMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter
	Set(index int, newObj CollectiveCommunicationsMixOfCollectivesQpMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter
	Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter
	clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter
	appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesQpMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter) setMsg(msg *collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsMixOfCollectivesQpMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter) Items() []CollectiveCommunicationsMixOfCollectivesQpMetric {
	return obj.collectiveCommunicationsMixOfCollectivesQpMetricSlice
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter) Add() CollectiveCommunicationsMixOfCollectivesQpMetric {
	newObj := &otg.CollectiveCommunicationsMixOfCollectivesQpMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsMixOfCollectivesQpMetric{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsMixOfCollectivesQpMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesQpMetricSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter) Append(items ...CollectiveCommunicationsMixOfCollectivesQpMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsMixOfCollectivesQpMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesQpMetricSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter) Set(index int, newObj CollectiveCommunicationsMixOfCollectivesQpMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsMixOfCollectivesQpMetricSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter) Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsMixOfCollectivesQpMetric{}
		obj.collectiveCommunicationsMixOfCollectivesQpMetricSlice = []CollectiveCommunicationsMixOfCollectivesQpMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter) clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter {
	if len(obj.collectiveCommunicationsMixOfCollectivesQpMetricSlice) > 0 {
		obj.collectiveCommunicationsMixOfCollectivesQpMetricSlice = []CollectiveCommunicationsMixOfCollectivesQpMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter) appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesQpMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesQpMetricIter {
	obj.collectiveCommunicationsMixOfCollectivesQpMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesQpMetricSlice, item)
	return obj
}

// The rows of operation iteration metrics.
// OperationIteration returns a []CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) OperationIteration() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter {
	if len(obj.obj.OperationIteration) == 0 {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.OPERATION_ITERATION)
	}
	if obj.operationIterationHolder == nil {
		obj.operationIterationHolder = newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter(&obj.obj.OperationIteration).setMsg(obj)
	}
	return obj.operationIterationHolder
}

type collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter struct {
	obj                                                                   *collectiveCommunicationsMixOfCollectivesMetricsResponse
	collectiveCommunicationsMixOfCollectivesOperationIterationMetricSlice []CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	fieldPtr                                                              *[]*otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
}

func newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter(ptr *[]*otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter {
	return &collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter{fieldPtr: ptr}
}

type CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter interface {
	setMsg(*collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter
	Items() []CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	Add() CollectiveCommunicationsMixOfCollectivesOperationIterationMetric
	Append(items ...CollectiveCommunicationsMixOfCollectivesOperationIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter
	Set(index int, newObj CollectiveCommunicationsMixOfCollectivesOperationIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter
	Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter
	clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter
	appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesOperationIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter) setMsg(msg *collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsMixOfCollectivesOperationIterationMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter) Items() []CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {
	return obj.collectiveCommunicationsMixOfCollectivesOperationIterationMetricSlice
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter) Add() CollectiveCommunicationsMixOfCollectivesOperationIterationMetric {
	newObj := &otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsMixOfCollectivesOperationIterationMetric{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsMixOfCollectivesOperationIterationMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesOperationIterationMetricSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter) Append(items ...CollectiveCommunicationsMixOfCollectivesOperationIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsMixOfCollectivesOperationIterationMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesOperationIterationMetricSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter) Set(index int, newObj CollectiveCommunicationsMixOfCollectivesOperationIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsMixOfCollectivesOperationIterationMetricSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter) Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetric{}
		obj.collectiveCommunicationsMixOfCollectivesOperationIterationMetricSlice = []CollectiveCommunicationsMixOfCollectivesOperationIterationMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter) clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter {
	if len(obj.collectiveCommunicationsMixOfCollectivesOperationIterationMetricSlice) > 0 {
		obj.collectiveCommunicationsMixOfCollectivesOperationIterationMetricSlice = []CollectiveCommunicationsMixOfCollectivesOperationIterationMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter) appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesOperationIterationMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesOperationIterationMetricIter {
	obj.collectiveCommunicationsMixOfCollectivesOperationIterationMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesOperationIterationMetricSlice, item)
	return obj
}

// The rows of port metrics.
// Ports returns a []CollectiveCommunicationsMixOfCollectivesPortsMetric
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) Ports() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter {
	if len(obj.obj.Ports) == 0 {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.PORTS)
	}
	if obj.portsHolder == nil {
		obj.portsHolder = newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter(&obj.obj.Ports).setMsg(obj)
	}
	return obj.portsHolder
}

type collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter struct {
	obj                                                      *collectiveCommunicationsMixOfCollectivesMetricsResponse
	collectiveCommunicationsMixOfCollectivesPortsMetricSlice []CollectiveCommunicationsMixOfCollectivesPortsMetric
	fieldPtr                                                 *[]*otg.CollectiveCommunicationsMixOfCollectivesPortsMetric
}

func newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter(ptr *[]*otg.CollectiveCommunicationsMixOfCollectivesPortsMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter {
	return &collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter{fieldPtr: ptr}
}

type CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter interface {
	setMsg(*collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter
	Items() []CollectiveCommunicationsMixOfCollectivesPortsMetric
	Add() CollectiveCommunicationsMixOfCollectivesPortsMetric
	Append(items ...CollectiveCommunicationsMixOfCollectivesPortsMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter
	Set(index int, newObj CollectiveCommunicationsMixOfCollectivesPortsMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter
	Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter
	clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter
	appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesPortsMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter) setMsg(msg *collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsMixOfCollectivesPortsMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter) Items() []CollectiveCommunicationsMixOfCollectivesPortsMetric {
	return obj.collectiveCommunicationsMixOfCollectivesPortsMetricSlice
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter) Add() CollectiveCommunicationsMixOfCollectivesPortsMetric {
	newObj := &otg.CollectiveCommunicationsMixOfCollectivesPortsMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsMixOfCollectivesPortsMetric{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsMixOfCollectivesPortsMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesPortsMetricSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter) Append(items ...CollectiveCommunicationsMixOfCollectivesPortsMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsMixOfCollectivesPortsMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesPortsMetricSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter) Set(index int, newObj CollectiveCommunicationsMixOfCollectivesPortsMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsMixOfCollectivesPortsMetricSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter) Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsMixOfCollectivesPortsMetric{}
		obj.collectiveCommunicationsMixOfCollectivesPortsMetricSlice = []CollectiveCommunicationsMixOfCollectivesPortsMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter) clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter {
	if len(obj.collectiveCommunicationsMixOfCollectivesPortsMetricSlice) > 0 {
		obj.collectiveCommunicationsMixOfCollectivesPortsMetricSlice = []CollectiveCommunicationsMixOfCollectivesPortsMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter) appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesPortsMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesPortsMetricIter {
	obj.collectiveCommunicationsMixOfCollectivesPortsMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesPortsMetricSlice, item)
	return obj
}

// The rows of flow metrics.
// Flows returns a []CollectiveCommunicationsMixOfCollectivesFlowMetric
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) Flows() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter {
	if len(obj.obj.Flows) == 0 {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.FLOWS)
	}
	if obj.flowsHolder == nil {
		obj.flowsHolder = newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter(&obj.obj.Flows).setMsg(obj)
	}
	return obj.flowsHolder
}

type collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter struct {
	obj                                                     *collectiveCommunicationsMixOfCollectivesMetricsResponse
	collectiveCommunicationsMixOfCollectivesFlowMetricSlice []CollectiveCommunicationsMixOfCollectivesFlowMetric
	fieldPtr                                                *[]*otg.CollectiveCommunicationsMixOfCollectivesFlowMetric
}

func newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter(ptr *[]*otg.CollectiveCommunicationsMixOfCollectivesFlowMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter {
	return &collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter{fieldPtr: ptr}
}

type CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter interface {
	setMsg(*collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter
	Items() []CollectiveCommunicationsMixOfCollectivesFlowMetric
	Add() CollectiveCommunicationsMixOfCollectivesFlowMetric
	Append(items ...CollectiveCommunicationsMixOfCollectivesFlowMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter
	Set(index int, newObj CollectiveCommunicationsMixOfCollectivesFlowMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter
	Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter
	clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter
	appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesFlowMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter) setMsg(msg *collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsMixOfCollectivesFlowMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter) Items() []CollectiveCommunicationsMixOfCollectivesFlowMetric {
	return obj.collectiveCommunicationsMixOfCollectivesFlowMetricSlice
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter) Add() CollectiveCommunicationsMixOfCollectivesFlowMetric {
	newObj := &otg.CollectiveCommunicationsMixOfCollectivesFlowMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsMixOfCollectivesFlowMetric{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsMixOfCollectivesFlowMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesFlowMetricSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter) Append(items ...CollectiveCommunicationsMixOfCollectivesFlowMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsMixOfCollectivesFlowMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesFlowMetricSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter) Set(index int, newObj CollectiveCommunicationsMixOfCollectivesFlowMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsMixOfCollectivesFlowMetricSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter) Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsMixOfCollectivesFlowMetric{}
		obj.collectiveCommunicationsMixOfCollectivesFlowMetricSlice = []CollectiveCommunicationsMixOfCollectivesFlowMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter) clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter {
	if len(obj.collectiveCommunicationsMixOfCollectivesFlowMetricSlice) > 0 {
		obj.collectiveCommunicationsMixOfCollectivesFlowMetricSlice = []CollectiveCommunicationsMixOfCollectivesFlowMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter) appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesFlowMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesFlowMetricIter {
	obj.collectiveCommunicationsMixOfCollectivesFlowMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesFlowMetricSlice, item)
	return obj
}

// The rows of data-chunk-transfer metrics.
// DataChunks returns a []CollectiveCommunicationsMixOfCollectivesDataChunkMetric
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) DataChunks() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter {
	if len(obj.obj.DataChunks) == 0 {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.DATA_CHUNKS)
	}
	if obj.dataChunksHolder == nil {
		obj.dataChunksHolder = newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter(&obj.obj.DataChunks).setMsg(obj)
	}
	return obj.dataChunksHolder
}

type collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter struct {
	obj                                                          *collectiveCommunicationsMixOfCollectivesMetricsResponse
	collectiveCommunicationsMixOfCollectivesDataChunkMetricSlice []CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	fieldPtr                                                     *[]*otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric
}

func newCollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter(ptr *[]*otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter {
	return &collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter{fieldPtr: ptr}
}

type CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter interface {
	setMsg(*collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter
	Items() []CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	Add() CollectiveCommunicationsMixOfCollectivesDataChunkMetric
	Append(items ...CollectiveCommunicationsMixOfCollectivesDataChunkMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter
	Set(index int, newObj CollectiveCommunicationsMixOfCollectivesDataChunkMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter
	Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter
	clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter
	appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesDataChunkMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter) setMsg(msg *collectiveCommunicationsMixOfCollectivesMetricsResponse) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsMixOfCollectivesDataChunkMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter) Items() []CollectiveCommunicationsMixOfCollectivesDataChunkMetric {
	return obj.collectiveCommunicationsMixOfCollectivesDataChunkMetricSlice
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter) Add() CollectiveCommunicationsMixOfCollectivesDataChunkMetric {
	newObj := &otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsMixOfCollectivesDataChunkMetric{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsMixOfCollectivesDataChunkMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesDataChunkMetricSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter) Append(items ...CollectiveCommunicationsMixOfCollectivesDataChunkMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsMixOfCollectivesDataChunkMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesDataChunkMetricSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter) Set(index int, newObj CollectiveCommunicationsMixOfCollectivesDataChunkMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsMixOfCollectivesDataChunkMetricSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter) Clear() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetric{}
		obj.collectiveCommunicationsMixOfCollectivesDataChunkMetricSlice = []CollectiveCommunicationsMixOfCollectivesDataChunkMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter) clearHolderSlice() CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter {
	if len(obj.collectiveCommunicationsMixOfCollectivesDataChunkMetricSlice) > 0 {
		obj.collectiveCommunicationsMixOfCollectivesDataChunkMetricSlice = []CollectiveCommunicationsMixOfCollectivesDataChunkMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter) appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesDataChunkMetric) CollectiveCommunicationsMixOfCollectivesMetricsResponseCollectiveCommunicationsMixOfCollectivesDataChunkMetricIter {
	obj.collectiveCommunicationsMixOfCollectivesDataChunkMetricSlice = append(obj.collectiveCommunicationsMixOfCollectivesDataChunkMetricSlice, item)
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsMixOfCollectivesMetricsResponse")
	}

	if len(obj.obj.Summary) != 0 {

		if set_default {
			obj.Summary().clearHolderSlice()
			for _, item := range obj.obj.Summary {
				obj.Summary().appendHolderSlice(&collectiveCommunicationsMixOfCollectivesSummaryMetric{obj: item})
			}
		}
		for _, item := range obj.Summary().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.WorkloadSetIteration) != 0 {

		if set_default {
			obj.WorkloadSetIteration().clearHolderSlice()
			for _, item := range obj.obj.WorkloadSetIteration {
				obj.WorkloadSetIteration().appendHolderSlice(&collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetric{obj: item})
			}
		}
		for _, item := range obj.WorkloadSetIteration().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.WorkloadIteration) != 0 {

		if set_default {
			obj.WorkloadIteration().clearHolderSlice()
			for _, item := range obj.obj.WorkloadIteration {
				obj.WorkloadIteration().appendHolderSlice(&collectiveCommunicationsMixOfCollectivesWorkloadIterationMetric{obj: item})
			}
		}
		for _, item := range obj.WorkloadIteration().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.Qpairs) != 0 {

		if set_default {
			obj.Qpairs().clearHolderSlice()
			for _, item := range obj.obj.Qpairs {
				obj.Qpairs().appendHolderSlice(&collectiveCommunicationsMixOfCollectivesQpMetric{obj: item})
			}
		}
		for _, item := range obj.Qpairs().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.OperationIteration) != 0 {

		if set_default {
			obj.OperationIteration().clearHolderSlice()
			for _, item := range obj.obj.OperationIteration {
				obj.OperationIteration().appendHolderSlice(&collectiveCommunicationsMixOfCollectivesOperationIterationMetric{obj: item})
			}
		}
		for _, item := range obj.OperationIteration().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.Ports) != 0 {

		if set_default {
			obj.Ports().clearHolderSlice()
			for _, item := range obj.obj.Ports {
				obj.Ports().appendHolderSlice(&collectiveCommunicationsMixOfCollectivesPortsMetric{obj: item})
			}
		}
		for _, item := range obj.Ports().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.Flows) != 0 {

		if set_default {
			obj.Flows().clearHolderSlice()
			for _, item := range obj.obj.Flows {
				obj.Flows().appendHolderSlice(&collectiveCommunicationsMixOfCollectivesFlowMetric{obj: item})
			}
		}
		for _, item := range obj.Flows().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.DataChunks) != 0 {

		if set_default {
			obj.DataChunks().clearHolderSlice()
			for _, item := range obj.obj.DataChunks {
				obj.DataChunks().appendHolderSlice(&collectiveCommunicationsMixOfCollectivesDataChunkMetric{obj: item})
			}
		}
		for _, item := range obj.DataChunks().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsResponse) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsMixOfCollectivesMetricsResponseChoiceEnum

	if len(obj.obj.Summary) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.SUMMARY
	}

	if len(obj.obj.WorkloadSetIteration) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.WORKLOAD_SET_ITERATION
	}

	if len(obj.obj.Qpairs) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.QPAIRS
	}

	if len(obj.obj.OperationIteration) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.OPERATION_ITERATION
	}

	if len(obj.obj.Ports) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.PORTS
	}

	if len(obj.obj.Flows) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.FLOWS
	}

	if len(obj.obj.DataChunks) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.DATA_CHUNKS
	}

	if len(obj.obj.WorkloadIteration) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsResponseChoice.WORKLOAD_ITERATION
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsMixOfCollectivesMetricsResponse")
			}
		} else {
			intVal := otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsMixOfCollectivesMetricsResponse_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
