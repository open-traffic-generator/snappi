package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectiveMetricsRequest *****
type collectiveCommunicationsSingleCollectiveMetricsRequest struct {
	validation
	obj                           *otg.CollectiveCommunicationsSingleCollectiveMetricsRequest
	marshaller                    marshalCollectiveCommunicationsSingleCollectiveMetricsRequest
	unMarshaller                  unMarshalCollectiveCommunicationsSingleCollectiveMetricsRequest
	summaryHolder                 CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
	dataChunksHolder              CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
	flowsHolder                   CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
	qpairsHolder                  CollectiveCommunicationsSingleCollectiveQpMetricsRequest
	portsHolder                   CollectiveCommunicationsSingleCollectivePortsMetricsRequest
	aggregationOfIterationsHolder CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
	iterationHolder               CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
}

func NewCollectiveCommunicationsSingleCollectiveMetricsRequest() CollectiveCommunicationsSingleCollectiveMetricsRequest {
	obj := collectiveCommunicationsSingleCollectiveMetricsRequest{obj: &otg.CollectiveCommunicationsSingleCollectiveMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) msg() *otg.CollectiveCommunicationsSingleCollectiveMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsSingleCollectiveMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectiveMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectiveMetricsRequest
}

type marshalCollectiveCommunicationsSingleCollectiveMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectiveMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectiveMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsSingleCollectiveMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectiveMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectiveMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectiveMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectiveMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectiveMetricsRequest
}

type unMarshalCollectiveCommunicationsSingleCollectiveMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectiveMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectiveMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveMetricsRequest) (CollectiveCommunicationsSingleCollectiveMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectiveMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectiveMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectiveMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) Marshal() marshalCollectiveCommunicationsSingleCollectiveMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectiveMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectiveMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectiveMetricsRequest) ToProto() (*otg.CollectiveCommunicationsSingleCollectiveMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectiveMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveMetricsRequest) (CollectiveCommunicationsSingleCollectiveMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectiveMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) Clone() (CollectiveCommunicationsSingleCollectiveMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectiveMetricsRequest()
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

func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) setNil() {
	obj.summaryHolder = nil
	obj.dataChunksHolder = nil
	obj.flowsHolder = nil
	obj.qpairsHolder = nil
	obj.portsHolder = nil
	obj.aggregationOfIterationsHolder = nil
	obj.iterationHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsSingleCollectiveMetricsRequest is request for metrics from a Collective Communication Benchmark run with a single collective.
type CollectiveCommunicationsSingleCollectiveMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectiveMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectiveMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectiveMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsSingleCollectiveMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectiveMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectiveMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectiveMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveMetricsRequest
	// validate validates CollectiveCommunicationsSingleCollectiveMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectiveMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum, set in CollectiveCommunicationsSingleCollectiveMetricsRequest
	Choice() CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum
	// setChoice assigns CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum provided by user to CollectiveCommunicationsSingleCollectiveMetricsRequest
	setChoice(value CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum) CollectiveCommunicationsSingleCollectiveMetricsRequest
	// Summary returns CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest, set in CollectiveCommunicationsSingleCollectiveMetricsRequest.
	// CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest is request for summary metrics. Summarizes the completion times and throughput rates per collective datasize.
	Summary() CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
	// SetSummary assigns CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest provided by user to CollectiveCommunicationsSingleCollectiveMetricsRequest.
	// CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest is request for summary metrics. Summarizes the completion times and throughput rates per collective datasize.
	SetSummary(value CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest
	// HasSummary checks if Summary has been set in CollectiveCommunicationsSingleCollectiveMetricsRequest
	HasSummary() bool
	// DataChunks returns CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest, set in CollectiveCommunicationsSingleCollectiveMetricsRequest.
	// CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest is request for data-chunk-transfer metrics. Contains payload size and timing information for each logical transfer from rank to rank.
	DataChunks() CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
	// SetDataChunks assigns CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest provided by user to CollectiveCommunicationsSingleCollectiveMetricsRequest.
	// CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest is request for data-chunk-transfer metrics. Contains payload size and timing information for each logical transfer from rank to rank.
	SetDataChunks(value CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest
	// HasDataChunks checks if DataChunks has been set in CollectiveCommunicationsSingleCollectiveMetricsRequest
	HasDataChunks() bool
	// Flows returns CollectiveCommunicationsSingleCollectiveFlowMetricsRequest, set in CollectiveCommunicationsSingleCollectiveMetricsRequest.
	// CollectiveCommunicationsSingleCollectiveFlowMetricsRequest is request for flow metrics. Contains flow size and timing statistics for each queue pair per logical transfer from rank to rank.
	Flows() CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
	// SetFlows assigns CollectiveCommunicationsSingleCollectiveFlowMetricsRequest provided by user to CollectiveCommunicationsSingleCollectiveMetricsRequest.
	// CollectiveCommunicationsSingleCollectiveFlowMetricsRequest is request for flow metrics. Contains flow size and timing statistics for each queue pair per logical transfer from rank to rank.
	SetFlows(value CollectiveCommunicationsSingleCollectiveFlowMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest
	// HasFlows checks if Flows has been set in CollectiveCommunicationsSingleCollectiveMetricsRequest
	HasFlows() bool
	// Qpairs returns CollectiveCommunicationsSingleCollectiveQpMetricsRequest, set in CollectiveCommunicationsSingleCollectiveMetricsRequest.
	// CollectiveCommunicationsSingleCollectiveQpMetricsRequest is request for queue-pair (QP) metrics. Contains detailed message statistics for each queue-pair used in the collective.
	Qpairs() CollectiveCommunicationsSingleCollectiveQpMetricsRequest
	// SetQpairs assigns CollectiveCommunicationsSingleCollectiveQpMetricsRequest provided by user to CollectiveCommunicationsSingleCollectiveMetricsRequest.
	// CollectiveCommunicationsSingleCollectiveQpMetricsRequest is request for queue-pair (QP) metrics. Contains detailed message statistics for each queue-pair used in the collective.
	SetQpairs(value CollectiveCommunicationsSingleCollectiveQpMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest
	// HasQpairs checks if Qpairs has been set in CollectiveCommunicationsSingleCollectiveMetricsRequest
	HasQpairs() bool
	// Ports returns CollectiveCommunicationsSingleCollectivePortsMetricsRequest, set in CollectiveCommunicationsSingleCollectiveMetricsRequest.
	// CollectiveCommunicationsSingleCollectivePortsMetricsRequest is request for port metrics. Contains byte, frame, and congestion packet counts for each port.
	Ports() CollectiveCommunicationsSingleCollectivePortsMetricsRequest
	// SetPorts assigns CollectiveCommunicationsSingleCollectivePortsMetricsRequest provided by user to CollectiveCommunicationsSingleCollectiveMetricsRequest.
	// CollectiveCommunicationsSingleCollectivePortsMetricsRequest is request for port metrics. Contains byte, frame, and congestion packet counts for each port.
	SetPorts(value CollectiveCommunicationsSingleCollectivePortsMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest
	// HasPorts checks if Ports has been set in CollectiveCommunicationsSingleCollectiveMetricsRequest
	HasPorts() bool
	// AggregationOfIterations returns CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest, set in CollectiveCommunicationsSingleCollectiveMetricsRequest.
	// CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest is request for aggregated iteration metrics. Each row summarizes the iterations per collective datasize.
	AggregationOfIterations() CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
	// SetAggregationOfIterations assigns CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest provided by user to CollectiveCommunicationsSingleCollectiveMetricsRequest.
	// CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest is request for aggregated iteration metrics. Each row summarizes the iterations per collective datasize.
	SetAggregationOfIterations(value CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest
	// HasAggregationOfIterations checks if AggregationOfIterations has been set in CollectiveCommunicationsSingleCollectiveMetricsRequest
	HasAggregationOfIterations() bool
	// Iteration returns CollectiveCommunicationsSingleCollectiveIterationMetricsRequest, set in CollectiveCommunicationsSingleCollectiveMetricsRequest.
	// CollectiveCommunicationsSingleCollectiveIterationMetricsRequest is request for detailed iteration metrics. Contains completion time and throughput details for each iteration of each collective datasize.
	Iteration() CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
	// SetIteration assigns CollectiveCommunicationsSingleCollectiveIterationMetricsRequest provided by user to CollectiveCommunicationsSingleCollectiveMetricsRequest.
	// CollectiveCommunicationsSingleCollectiveIterationMetricsRequest is request for detailed iteration metrics. Contains completion time and throughput details for each iteration of each collective datasize.
	SetIteration(value CollectiveCommunicationsSingleCollectiveIterationMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest
	// HasIteration checks if Iteration has been set in CollectiveCommunicationsSingleCollectiveMetricsRequest
	HasIteration() bool
	setNil()
}

type CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum string

// Enum of Choice on CollectiveCommunicationsSingleCollectiveMetricsRequest
var CollectiveCommunicationsSingleCollectiveMetricsRequestChoice = struct {
	SUMMARY                   CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum
	DATA_CHUNKS               CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum
	FLOWS                     CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum
	QPAIRS                    CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum
	PORTS                     CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum
	AGGREGATION_OF_ITERATIONS CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum
	ITERATION                 CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum
}{
	SUMMARY:                   CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum("summary"),
	DATA_CHUNKS:               CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum("data_chunks"),
	FLOWS:                     CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum("flows"),
	QPAIRS:                    CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum("qpairs"),
	PORTS:                     CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum("ports"),
	AGGREGATION_OF_ITERATIONS: CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum("aggregation_of_iterations"),
	ITERATION:                 CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum("iteration"),
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) Choice() CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum {
	return CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) setChoice(value CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum) CollectiveCommunicationsSingleCollectiveMetricsRequest {
	intValue, ok := otg.CollectiveCommunicationsSingleCollectiveMetricsRequest_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsSingleCollectiveMetricsRequest_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Iteration = nil
	obj.iterationHolder = nil
	obj.obj.AggregationOfIterations = nil
	obj.aggregationOfIterationsHolder = nil
	obj.obj.Ports = nil
	obj.portsHolder = nil
	obj.obj.Qpairs = nil
	obj.qpairsHolder = nil
	obj.obj.Flows = nil
	obj.flowsHolder = nil
	obj.obj.DataChunks = nil
	obj.dataChunksHolder = nil
	obj.obj.Summary = nil
	obj.summaryHolder = nil

	if value == CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.SUMMARY {
		obj.obj.Summary = NewCollectiveCommunicationsSingleCollectiveSummaryMetricsRequest().msg()
	}

	if value == CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.DATA_CHUNKS {
		obj.obj.DataChunks = NewCollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest().msg()
	}

	if value == CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.FLOWS {
		obj.obj.Flows = NewCollectiveCommunicationsSingleCollectiveFlowMetricsRequest().msg()
	}

	if value == CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.QPAIRS {
		obj.obj.Qpairs = NewCollectiveCommunicationsSingleCollectiveQpMetricsRequest().msg()
	}

	if value == CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.PORTS {
		obj.obj.Ports = NewCollectiveCommunicationsSingleCollectivePortsMetricsRequest().msg()
	}

	if value == CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.AGGREGATION_OF_ITERATIONS {
		obj.obj.AggregationOfIterations = NewCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest().msg()
	}

	if value == CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.ITERATION {
		obj.obj.Iteration = NewCollectiveCommunicationsSingleCollectiveIterationMetricsRequest().msg()
	}

	return obj
}

// description is TBD
// Summary returns a CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) Summary() CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest {
	if obj.obj.Summary == nil {
		obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.SUMMARY)
	}
	if obj.summaryHolder == nil {
		obj.summaryHolder = &collectiveCommunicationsSingleCollectiveSummaryMetricsRequest{obj: obj.obj.Summary}
	}
	return obj.summaryHolder
}

// description is TBD
// Summary returns a CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) HasSummary() bool {
	return obj.obj.Summary != nil
}

// description is TBD
// SetSummary sets the CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest value in the CollectiveCommunicationsSingleCollectiveMetricsRequest object
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) SetSummary(value CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest {
	obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.SUMMARY)
	obj.summaryHolder = nil
	obj.obj.Summary = value.msg()

	return obj
}

// description is TBD
// DataChunks returns a CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) DataChunks() CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest {
	if obj.obj.DataChunks == nil {
		obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.DATA_CHUNKS)
	}
	if obj.dataChunksHolder == nil {
		obj.dataChunksHolder = &collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest{obj: obj.obj.DataChunks}
	}
	return obj.dataChunksHolder
}

// description is TBD
// DataChunks returns a CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) HasDataChunks() bool {
	return obj.obj.DataChunks != nil
}

// description is TBD
// SetDataChunks sets the CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest value in the CollectiveCommunicationsSingleCollectiveMetricsRequest object
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) SetDataChunks(value CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest {
	obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.DATA_CHUNKS)
	obj.dataChunksHolder = nil
	obj.obj.DataChunks = value.msg()

	return obj
}

// description is TBD
// Flows returns a CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) Flows() CollectiveCommunicationsSingleCollectiveFlowMetricsRequest {
	if obj.obj.Flows == nil {
		obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.FLOWS)
	}
	if obj.flowsHolder == nil {
		obj.flowsHolder = &collectiveCommunicationsSingleCollectiveFlowMetricsRequest{obj: obj.obj.Flows}
	}
	return obj.flowsHolder
}

// description is TBD
// Flows returns a CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) HasFlows() bool {
	return obj.obj.Flows != nil
}

// description is TBD
// SetFlows sets the CollectiveCommunicationsSingleCollectiveFlowMetricsRequest value in the CollectiveCommunicationsSingleCollectiveMetricsRequest object
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) SetFlows(value CollectiveCommunicationsSingleCollectiveFlowMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest {
	obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.FLOWS)
	obj.flowsHolder = nil
	obj.obj.Flows = value.msg()

	return obj
}

// description is TBD
// Qpairs returns a CollectiveCommunicationsSingleCollectiveQpMetricsRequest
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) Qpairs() CollectiveCommunicationsSingleCollectiveQpMetricsRequest {
	if obj.obj.Qpairs == nil {
		obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.QPAIRS)
	}
	if obj.qpairsHolder == nil {
		obj.qpairsHolder = &collectiveCommunicationsSingleCollectiveQpMetricsRequest{obj: obj.obj.Qpairs}
	}
	return obj.qpairsHolder
}

// description is TBD
// Qpairs returns a CollectiveCommunicationsSingleCollectiveQpMetricsRequest
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) HasQpairs() bool {
	return obj.obj.Qpairs != nil
}

// description is TBD
// SetQpairs sets the CollectiveCommunicationsSingleCollectiveQpMetricsRequest value in the CollectiveCommunicationsSingleCollectiveMetricsRequest object
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) SetQpairs(value CollectiveCommunicationsSingleCollectiveQpMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest {
	obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.QPAIRS)
	obj.qpairsHolder = nil
	obj.obj.Qpairs = value.msg()

	return obj
}

// description is TBD
// Ports returns a CollectiveCommunicationsSingleCollectivePortsMetricsRequest
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) Ports() CollectiveCommunicationsSingleCollectivePortsMetricsRequest {
	if obj.obj.Ports == nil {
		obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.PORTS)
	}
	if obj.portsHolder == nil {
		obj.portsHolder = &collectiveCommunicationsSingleCollectivePortsMetricsRequest{obj: obj.obj.Ports}
	}
	return obj.portsHolder
}

// description is TBD
// Ports returns a CollectiveCommunicationsSingleCollectivePortsMetricsRequest
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) HasPorts() bool {
	return obj.obj.Ports != nil
}

// description is TBD
// SetPorts sets the CollectiveCommunicationsSingleCollectivePortsMetricsRequest value in the CollectiveCommunicationsSingleCollectiveMetricsRequest object
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) SetPorts(value CollectiveCommunicationsSingleCollectivePortsMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest {
	obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.PORTS)
	obj.portsHolder = nil
	obj.obj.Ports = value.msg()

	return obj
}

// description is TBD
// AggregationOfIterations returns a CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) AggregationOfIterations() CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest {
	if obj.obj.AggregationOfIterations == nil {
		obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.AGGREGATION_OF_ITERATIONS)
	}
	if obj.aggregationOfIterationsHolder == nil {
		obj.aggregationOfIterationsHolder = &collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest{obj: obj.obj.AggregationOfIterations}
	}
	return obj.aggregationOfIterationsHolder
}

// description is TBD
// AggregationOfIterations returns a CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) HasAggregationOfIterations() bool {
	return obj.obj.AggregationOfIterations != nil
}

// description is TBD
// SetAggregationOfIterations sets the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest value in the CollectiveCommunicationsSingleCollectiveMetricsRequest object
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) SetAggregationOfIterations(value CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest {
	obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.AGGREGATION_OF_ITERATIONS)
	obj.aggregationOfIterationsHolder = nil
	obj.obj.AggregationOfIterations = value.msg()

	return obj
}

// description is TBD
// Iteration returns a CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) Iteration() CollectiveCommunicationsSingleCollectiveIterationMetricsRequest {
	if obj.obj.Iteration == nil {
		obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.ITERATION)
	}
	if obj.iterationHolder == nil {
		obj.iterationHolder = &collectiveCommunicationsSingleCollectiveIterationMetricsRequest{obj: obj.obj.Iteration}
	}
	return obj.iterationHolder
}

// description is TBD
// Iteration returns a CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) HasIteration() bool {
	return obj.obj.Iteration != nil
}

// description is TBD
// SetIteration sets the CollectiveCommunicationsSingleCollectiveIterationMetricsRequest value in the CollectiveCommunicationsSingleCollectiveMetricsRequest object
func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) SetIteration(value CollectiveCommunicationsSingleCollectiveIterationMetricsRequest) CollectiveCommunicationsSingleCollectiveMetricsRequest {
	obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.ITERATION)
	obj.iterationHolder = nil
	obj.obj.Iteration = value.msg()

	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsSingleCollectiveMetricsRequest")
	}

	if obj.obj.Summary != nil {

		obj.Summary().validateObj(vObj, set_default)
	}

	if obj.obj.DataChunks != nil {

		obj.DataChunks().validateObj(vObj, set_default)
	}

	if obj.obj.Flows != nil {

		obj.Flows().validateObj(vObj, set_default)
	}

	if obj.obj.Qpairs != nil {

		obj.Qpairs().validateObj(vObj, set_default)
	}

	if obj.obj.Ports != nil {

		obj.Ports().validateObj(vObj, set_default)
	}

	if obj.obj.AggregationOfIterations != nil {

		obj.AggregationOfIterations().validateObj(vObj, set_default)
	}

	if obj.obj.Iteration != nil {

		obj.Iteration().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsSingleCollectiveMetricsRequest) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsSingleCollectiveMetricsRequestChoiceEnum

	if obj.obj.Summary != nil {
		choices_set += 1
		choice = CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.SUMMARY
	}

	if obj.obj.DataChunks != nil {
		choices_set += 1
		choice = CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.DATA_CHUNKS
	}

	if obj.obj.Flows != nil {
		choices_set += 1
		choice = CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.FLOWS
	}

	if obj.obj.Qpairs != nil {
		choices_set += 1
		choice = CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.QPAIRS
	}

	if obj.obj.Ports != nil {
		choices_set += 1
		choice = CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.PORTS
	}

	if obj.obj.AggregationOfIterations != nil {
		choices_set += 1
		choice = CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.AGGREGATION_OF_ITERATIONS
	}

	if obj.obj.Iteration != nil {
		choices_set += 1
		choice = CollectiveCommunicationsSingleCollectiveMetricsRequestChoice.ITERATION
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsSingleCollectiveMetricsRequest")
			}
		} else {
			intVal := otg.CollectiveCommunicationsSingleCollectiveMetricsRequest_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsSingleCollectiveMetricsRequest_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
