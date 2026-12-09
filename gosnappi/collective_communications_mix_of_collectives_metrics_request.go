package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesMetricsRequest *****
type collectiveCommunicationsMixOfCollectivesMetricsRequest struct {
	validation
	obj                        *otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest
	marshaller                 marshalCollectiveCommunicationsMixOfCollectivesMetricsRequest
	unMarshaller               unMarshalCollectiveCommunicationsMixOfCollectivesMetricsRequest
	summaryHolder              CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
	workloadSetIterationHolder CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
	workloadIterationHolder    CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
	qpairsHolder               CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
	operationIterationHolder   CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
	portsHolder                CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
	flowsHolder                CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
	dataChunksHolder           CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
}

func NewCollectiveCommunicationsMixOfCollectivesMetricsRequest() CollectiveCommunicationsMixOfCollectivesMetricsRequest {
	obj := collectiveCommunicationsMixOfCollectivesMetricsRequest{obj: &otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) msg() *otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesMetricsRequest
}

type marshalCollectiveCommunicationsMixOfCollectivesMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesMetricsRequest
}

type unMarshalCollectiveCommunicationsMixOfCollectivesMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest) (CollectiveCommunicationsMixOfCollectivesMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) Marshal() marshalCollectiveCommunicationsMixOfCollectivesMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesMetricsRequest) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest) (CollectiveCommunicationsMixOfCollectivesMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) Clone() (CollectiveCommunicationsMixOfCollectivesMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesMetricsRequest()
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

func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) setNil() {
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

// CollectiveCommunicationsMixOfCollectivesMetricsRequest is request for metrics from a Collective Communication Benchmark run with a mix of collectives.
type CollectiveCommunicationsMixOfCollectivesMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesMetricsRequest
	// validate validates CollectiveCommunicationsMixOfCollectivesMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum, set in CollectiveCommunicationsMixOfCollectivesMetricsRequest
	Choice() CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum
	// setChoice assigns CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum provided by user to CollectiveCommunicationsMixOfCollectivesMetricsRequest
	setChoice(value CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum) CollectiveCommunicationsMixOfCollectivesMetricsRequest
	// Summary returns CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest, set in CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest is request for summary metrics. Summarizes the completion times and throughput rates per collective datasize.
	Summary() CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
	// SetSummary assigns CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest provided by user to CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest is request for summary metrics. Summarizes the completion times and throughput rates per collective datasize.
	SetSummary(value CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest
	// HasSummary checks if Summary has been set in CollectiveCommunicationsMixOfCollectivesMetricsRequest
	HasSummary() bool
	// WorkloadSetIteration returns CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest, set in CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest is request for workload set iteration metrics. Contains details timing and throughput statistics for each collective in each workload set iteration.
	WorkloadSetIteration() CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
	// SetWorkloadSetIteration assigns CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest provided by user to CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest is request for workload set iteration metrics. Contains details timing and throughput statistics for each collective in each workload set iteration.
	SetWorkloadSetIteration(value CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest
	// HasWorkloadSetIteration checks if WorkloadSetIteration has been set in CollectiveCommunicationsMixOfCollectivesMetricsRequest
	HasWorkloadSetIteration() bool
	// WorkloadIteration returns CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest, set in CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest is request for workload iteration metrics. Contains timing and throughput statistics for each collective in each workload iteration.
	WorkloadIteration() CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
	// SetWorkloadIteration assigns CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest provided by user to CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest is request for workload iteration metrics. Contains timing and throughput statistics for each collective in each workload iteration.
	SetWorkloadIteration(value CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest
	// HasWorkloadIteration checks if WorkloadIteration has been set in CollectiveCommunicationsMixOfCollectivesMetricsRequest
	HasWorkloadIteration() bool
	// Qpairs returns CollectiveCommunicationsMixOfCollectivesQpMetricsRequest, set in CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesQpMetricsRequest is request for queue-pair (QP) metrics. Contains detailed message statistics for each queue-pair used in the collective.
	Qpairs() CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
	// SetQpairs assigns CollectiveCommunicationsMixOfCollectivesQpMetricsRequest provided by user to CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesQpMetricsRequest is request for queue-pair (QP) metrics. Contains detailed message statistics for each queue-pair used in the collective.
	SetQpairs(value CollectiveCommunicationsMixOfCollectivesQpMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest
	// HasQpairs checks if Qpairs has been set in CollectiveCommunicationsMixOfCollectivesMetricsRequest
	HasQpairs() bool
	// OperationIteration returns CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest, set in CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest is request for operation iteration metrics. Contains completion time and throughput details for each operation iteration of each collective datasize.
	OperationIteration() CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
	// SetOperationIteration assigns CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest provided by user to CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest is request for operation iteration metrics. Contains completion time and throughput details for each operation iteration of each collective datasize.
	SetOperationIteration(value CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest
	// HasOperationIteration checks if OperationIteration has been set in CollectiveCommunicationsMixOfCollectivesMetricsRequest
	HasOperationIteration() bool
	// Ports returns CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest, set in CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest is request for port metrics. Contains byte, frame, and congestion packet counts for each port.
	Ports() CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
	// SetPorts assigns CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest provided by user to CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest is request for port metrics. Contains byte, frame, and congestion packet counts for each port.
	SetPorts(value CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest
	// HasPorts checks if Ports has been set in CollectiveCommunicationsMixOfCollectivesMetricsRequest
	HasPorts() bool
	// Flows returns CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest, set in CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest is request for flow metrics. Contains flow size and timing statistics for each queue pair per logical transfer from rank to rank.
	Flows() CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
	// SetFlows assigns CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest provided by user to CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest is request for flow metrics. Contains flow size and timing statistics for each queue pair per logical transfer from rank to rank.
	SetFlows(value CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest
	// HasFlows checks if Flows has been set in CollectiveCommunicationsMixOfCollectivesMetricsRequest
	HasFlows() bool
	// DataChunks returns CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest, set in CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest is request for data-chunk-transfer metrics. Contains payload size and timing information for each logical transfer from rank to rank.
	DataChunks() CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
	// SetDataChunks assigns CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest provided by user to CollectiveCommunicationsMixOfCollectivesMetricsRequest.
	// CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest is request for data-chunk-transfer metrics. Contains payload size and timing information for each logical transfer from rank to rank.
	SetDataChunks(value CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest
	// HasDataChunks checks if DataChunks has been set in CollectiveCommunicationsMixOfCollectivesMetricsRequest
	HasDataChunks() bool
	setNil()
}

type CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum string

// Enum of Choice on CollectiveCommunicationsMixOfCollectivesMetricsRequest
var CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice = struct {
	SUMMARY                CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum
	WORKLOAD_SET_ITERATION CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum
	WORKLOAD_ITERATION     CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum
	QPAIRS                 CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum
	OPERATION_ITERATION    CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum
	PORTS                  CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum
	FLOWS                  CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum
	DATA_CHUNKS            CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum
}{
	SUMMARY:                CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum("summary"),
	WORKLOAD_SET_ITERATION: CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum("workload_set_iteration"),
	WORKLOAD_ITERATION:     CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum("workload_iteration"),
	QPAIRS:                 CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum("qpairs"),
	OPERATION_ITERATION:    CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum("operation_iteration"),
	PORTS:                  CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum("ports"),
	FLOWS:                  CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum("flows"),
	DATA_CHUNKS:            CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum("data_chunks"),
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) Choice() CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum {
	return CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) setChoice(value CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum) CollectiveCommunicationsMixOfCollectivesMetricsRequest {
	intValue, ok := otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest_Choice_Enum(intValue)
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

	if value == CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.SUMMARY {
		obj.obj.Summary = NewCollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest().msg()
	}

	if value == CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.WORKLOAD_SET_ITERATION {
		obj.obj.WorkloadSetIteration = NewCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest().msg()
	}

	if value == CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.WORKLOAD_ITERATION {
		obj.obj.WorkloadIteration = NewCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest().msg()
	}

	if value == CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.QPAIRS {
		obj.obj.Qpairs = NewCollectiveCommunicationsMixOfCollectivesQpMetricsRequest().msg()
	}

	if value == CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.OPERATION_ITERATION {
		obj.obj.OperationIteration = NewCollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest().msg()
	}

	if value == CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.PORTS {
		obj.obj.Ports = NewCollectiveCommunicationsMixOfCollectivesPortsMetricsRequest().msg()
	}

	if value == CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.FLOWS {
		obj.obj.Flows = NewCollectiveCommunicationsMixOfCollectivesFlowMetricsRequest().msg()
	}

	if value == CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.DATA_CHUNKS {
		obj.obj.DataChunks = NewCollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest().msg()
	}

	return obj
}

// description is TBD
// Summary returns a CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) Summary() CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest {
	if obj.obj.Summary == nil {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.SUMMARY)
	}
	if obj.summaryHolder == nil {
		obj.summaryHolder = &collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest{obj: obj.obj.Summary}
	}
	return obj.summaryHolder
}

// description is TBD
// Summary returns a CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) HasSummary() bool {
	return obj.obj.Summary != nil
}

// description is TBD
// SetSummary sets the CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest value in the CollectiveCommunicationsMixOfCollectivesMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) SetSummary(value CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest {
	obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.SUMMARY)
	obj.summaryHolder = nil
	obj.obj.Summary = value.msg()

	return obj
}

// description is TBD
// WorkloadSetIteration returns a CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) WorkloadSetIteration() CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest {
	if obj.obj.WorkloadSetIteration == nil {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.WORKLOAD_SET_ITERATION)
	}
	if obj.workloadSetIterationHolder == nil {
		obj.workloadSetIterationHolder = &collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest{obj: obj.obj.WorkloadSetIteration}
	}
	return obj.workloadSetIterationHolder
}

// description is TBD
// WorkloadSetIteration returns a CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) HasWorkloadSetIteration() bool {
	return obj.obj.WorkloadSetIteration != nil
}

// description is TBD
// SetWorkloadSetIteration sets the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest value in the CollectiveCommunicationsMixOfCollectivesMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) SetWorkloadSetIteration(value CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest {
	obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.WORKLOAD_SET_ITERATION)
	obj.workloadSetIterationHolder = nil
	obj.obj.WorkloadSetIteration = value.msg()

	return obj
}

// description is TBD
// WorkloadIteration returns a CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) WorkloadIteration() CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest {
	if obj.obj.WorkloadIteration == nil {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.WORKLOAD_ITERATION)
	}
	if obj.workloadIterationHolder == nil {
		obj.workloadIterationHolder = &collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest{obj: obj.obj.WorkloadIteration}
	}
	return obj.workloadIterationHolder
}

// description is TBD
// WorkloadIteration returns a CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) HasWorkloadIteration() bool {
	return obj.obj.WorkloadIteration != nil
}

// description is TBD
// SetWorkloadIteration sets the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest value in the CollectiveCommunicationsMixOfCollectivesMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) SetWorkloadIteration(value CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest {
	obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.WORKLOAD_ITERATION)
	obj.workloadIterationHolder = nil
	obj.obj.WorkloadIteration = value.msg()

	return obj
}

// description is TBD
// Qpairs returns a CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) Qpairs() CollectiveCommunicationsMixOfCollectivesQpMetricsRequest {
	if obj.obj.Qpairs == nil {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.QPAIRS)
	}
	if obj.qpairsHolder == nil {
		obj.qpairsHolder = &collectiveCommunicationsMixOfCollectivesQpMetricsRequest{obj: obj.obj.Qpairs}
	}
	return obj.qpairsHolder
}

// description is TBD
// Qpairs returns a CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) HasQpairs() bool {
	return obj.obj.Qpairs != nil
}

// description is TBD
// SetQpairs sets the CollectiveCommunicationsMixOfCollectivesQpMetricsRequest value in the CollectiveCommunicationsMixOfCollectivesMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) SetQpairs(value CollectiveCommunicationsMixOfCollectivesQpMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest {
	obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.QPAIRS)
	obj.qpairsHolder = nil
	obj.obj.Qpairs = value.msg()

	return obj
}

// description is TBD
// OperationIteration returns a CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) OperationIteration() CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest {
	if obj.obj.OperationIteration == nil {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.OPERATION_ITERATION)
	}
	if obj.operationIterationHolder == nil {
		obj.operationIterationHolder = &collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest{obj: obj.obj.OperationIteration}
	}
	return obj.operationIterationHolder
}

// description is TBD
// OperationIteration returns a CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) HasOperationIteration() bool {
	return obj.obj.OperationIteration != nil
}

// description is TBD
// SetOperationIteration sets the CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest value in the CollectiveCommunicationsMixOfCollectivesMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) SetOperationIteration(value CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest {
	obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.OPERATION_ITERATION)
	obj.operationIterationHolder = nil
	obj.obj.OperationIteration = value.msg()

	return obj
}

// description is TBD
// Ports returns a CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) Ports() CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest {
	if obj.obj.Ports == nil {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.PORTS)
	}
	if obj.portsHolder == nil {
		obj.portsHolder = &collectiveCommunicationsMixOfCollectivesPortsMetricsRequest{obj: obj.obj.Ports}
	}
	return obj.portsHolder
}

// description is TBD
// Ports returns a CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) HasPorts() bool {
	return obj.obj.Ports != nil
}

// description is TBD
// SetPorts sets the CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest value in the CollectiveCommunicationsMixOfCollectivesMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) SetPorts(value CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest {
	obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.PORTS)
	obj.portsHolder = nil
	obj.obj.Ports = value.msg()

	return obj
}

// description is TBD
// Flows returns a CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) Flows() CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest {
	if obj.obj.Flows == nil {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.FLOWS)
	}
	if obj.flowsHolder == nil {
		obj.flowsHolder = &collectiveCommunicationsMixOfCollectivesFlowMetricsRequest{obj: obj.obj.Flows}
	}
	return obj.flowsHolder
}

// description is TBD
// Flows returns a CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) HasFlows() bool {
	return obj.obj.Flows != nil
}

// description is TBD
// SetFlows sets the CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest value in the CollectiveCommunicationsMixOfCollectivesMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) SetFlows(value CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest {
	obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.FLOWS)
	obj.flowsHolder = nil
	obj.obj.Flows = value.msg()

	return obj
}

// description is TBD
// DataChunks returns a CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) DataChunks() CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest {
	if obj.obj.DataChunks == nil {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.DATA_CHUNKS)
	}
	if obj.dataChunksHolder == nil {
		obj.dataChunksHolder = &collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest{obj: obj.obj.DataChunks}
	}
	return obj.dataChunksHolder
}

// description is TBD
// DataChunks returns a CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) HasDataChunks() bool {
	return obj.obj.DataChunks != nil
}

// description is TBD
// SetDataChunks sets the CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest value in the CollectiveCommunicationsMixOfCollectivesMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) SetDataChunks(value CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) CollectiveCommunicationsMixOfCollectivesMetricsRequest {
	obj.setChoice(CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.DATA_CHUNKS)
	obj.dataChunksHolder = nil
	obj.obj.DataChunks = value.msg()

	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsMixOfCollectivesMetricsRequest")
	}

	if obj.obj.Summary != nil {

		obj.Summary().validateObj(vObj, set_default)
	}

	if obj.obj.WorkloadSetIteration != nil {

		obj.WorkloadSetIteration().validateObj(vObj, set_default)
	}

	if obj.obj.WorkloadIteration != nil {

		obj.WorkloadIteration().validateObj(vObj, set_default)
	}

	if obj.obj.Qpairs != nil {

		obj.Qpairs().validateObj(vObj, set_default)
	}

	if obj.obj.OperationIteration != nil {

		obj.OperationIteration().validateObj(vObj, set_default)
	}

	if obj.obj.Ports != nil {

		obj.Ports().validateObj(vObj, set_default)
	}

	if obj.obj.Flows != nil {

		obj.Flows().validateObj(vObj, set_default)
	}

	if obj.obj.DataChunks != nil {

		obj.DataChunks().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesMetricsRequest) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsMixOfCollectivesMetricsRequestChoiceEnum

	if obj.obj.Summary != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.SUMMARY
	}

	if obj.obj.WorkloadSetIteration != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.WORKLOAD_SET_ITERATION
	}

	if obj.obj.WorkloadIteration != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.WORKLOAD_ITERATION
	}

	if obj.obj.Qpairs != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.QPAIRS
	}

	if obj.obj.OperationIteration != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.OPERATION_ITERATION
	}

	if obj.obj.Ports != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.PORTS
	}

	if obj.obj.Flows != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.FLOWS
	}

	if obj.obj.DataChunks != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesMetricsRequestChoice.DATA_CHUNKS
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsMixOfCollectivesMetricsRequest")
			}
		} else {
			intVal := otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsMixOfCollectivesMetricsRequest_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
