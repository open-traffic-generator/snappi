package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectiveMetricsResponse *****
type collectiveCommunicationsSingleCollectiveMetricsResponse struct {
	validation
	obj                           *otg.CollectiveCommunicationsSingleCollectiveMetricsResponse
	marshaller                    marshalCollectiveCommunicationsSingleCollectiveMetricsResponse
	unMarshaller                  unMarshalCollectiveCommunicationsSingleCollectiveMetricsResponse
	summaryHolder                 CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter
	dataChunksHolder              CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter
	flowsHolder                   CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter
	qpairsHolder                  CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter
	portsHolder                   CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter
	aggregationOfIterationsHolder CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter
	iterationHolder               CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter
}

func NewCollectiveCommunicationsSingleCollectiveMetricsResponse() CollectiveCommunicationsSingleCollectiveMetricsResponse {
	obj := collectiveCommunicationsSingleCollectiveMetricsResponse{obj: &otg.CollectiveCommunicationsSingleCollectiveMetricsResponse{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) msg() *otg.CollectiveCommunicationsSingleCollectiveMetricsResponse {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) setMsg(msg *otg.CollectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponse {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectiveMetricsResponse struct {
	obj *collectiveCommunicationsSingleCollectiveMetricsResponse
}

type marshalCollectiveCommunicationsSingleCollectiveMetricsResponse interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectiveMetricsResponse to protobuf object *otg.CollectiveCommunicationsSingleCollectiveMetricsResponse
	ToProto() (*otg.CollectiveCommunicationsSingleCollectiveMetricsResponse, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectiveMetricsResponse to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectiveMetricsResponse to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectiveMetricsResponse to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectiveMetricsResponse struct {
	obj *collectiveCommunicationsSingleCollectiveMetricsResponse
}

type unMarshalCollectiveCommunicationsSingleCollectiveMetricsResponse interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectiveMetricsResponse from protobuf object *otg.CollectiveCommunicationsSingleCollectiveMetricsResponse
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveMetricsResponse) (CollectiveCommunicationsSingleCollectiveMetricsResponse, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectiveMetricsResponse from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectiveMetricsResponse from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectiveMetricsResponse from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) Marshal() marshalCollectiveCommunicationsSingleCollectiveMetricsResponse {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectiveMetricsResponse{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveMetricsResponse {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectiveMetricsResponse{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectiveMetricsResponse) ToProto() (*otg.CollectiveCommunicationsSingleCollectiveMetricsResponse, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectiveMetricsResponse) FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveMetricsResponse) (CollectiveCommunicationsSingleCollectiveMetricsResponse, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectiveMetricsResponse) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveMetricsResponse) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveMetricsResponse) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveMetricsResponse) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveMetricsResponse) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveMetricsResponse) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) Clone() (CollectiveCommunicationsSingleCollectiveMetricsResponse, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectiveMetricsResponse()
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

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) setNil() {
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

// CollectiveCommunicationsSingleCollectiveMetricsResponse is response containing Single Collective metrics of the chosen type.
type CollectiveCommunicationsSingleCollectiveMetricsResponse interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectiveMetricsResponse to protobuf object *otg.CollectiveCommunicationsSingleCollectiveMetricsResponse
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectiveMetricsResponse
	// setMsg unmarshals CollectiveCommunicationsSingleCollectiveMetricsResponse from protobuf object *otg.CollectiveCommunicationsSingleCollectiveMetricsResponse
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponse
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectiveMetricsResponse
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveMetricsResponse
	// validate validates CollectiveCommunicationsSingleCollectiveMetricsResponse
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectiveMetricsResponse, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum, set in CollectiveCommunicationsSingleCollectiveMetricsResponse
	Choice() CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum
	// setChoice assigns CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum provided by user to CollectiveCommunicationsSingleCollectiveMetricsResponse
	setChoice(value CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum) CollectiveCommunicationsSingleCollectiveMetricsResponse
	// Summary returns CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIterIter, set in CollectiveCommunicationsSingleCollectiveMetricsResponse
	Summary() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter
	// DataChunks returns CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIterIter, set in CollectiveCommunicationsSingleCollectiveMetricsResponse
	DataChunks() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter
	// Flows returns CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIterIter, set in CollectiveCommunicationsSingleCollectiveMetricsResponse
	Flows() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter
	// Qpairs returns CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIterIter, set in CollectiveCommunicationsSingleCollectiveMetricsResponse
	Qpairs() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter
	// Ports returns CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIterIter, set in CollectiveCommunicationsSingleCollectiveMetricsResponse
	Ports() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter
	// AggregationOfIterations returns CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIterIter, set in CollectiveCommunicationsSingleCollectiveMetricsResponse
	AggregationOfIterations() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter
	// Iteration returns CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIterIter, set in CollectiveCommunicationsSingleCollectiveMetricsResponse
	Iteration() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter
	setNil()
}

type CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum string

// Enum of Choice on CollectiveCommunicationsSingleCollectiveMetricsResponse
var CollectiveCommunicationsSingleCollectiveMetricsResponseChoice = struct {
	SUMMARY                   CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum
	DATA_CHUNKS               CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum
	FLOWS                     CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum
	QPAIRS                    CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum
	PORTS                     CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum
	AGGREGATION_OF_ITERATIONS CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum
	ITERATION                 CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum
}{
	SUMMARY:                   CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum("summary"),
	DATA_CHUNKS:               CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum("data_chunks"),
	FLOWS:                     CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum("flows"),
	QPAIRS:                    CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum("qpairs"),
	PORTS:                     CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum("ports"),
	AGGREGATION_OF_ITERATIONS: CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum("aggregation_of_iterations"),
	ITERATION:                 CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum("iteration"),
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) Choice() CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum {
	return CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) setChoice(value CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum) CollectiveCommunicationsSingleCollectiveMetricsResponse {
	intValue, ok := otg.CollectiveCommunicationsSingleCollectiveMetricsResponse_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsSingleCollectiveMetricsResponse_Choice_Enum(intValue)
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

	if value == CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.SUMMARY {
		obj.obj.Summary = []*otg.CollectiveCommunicationsSingleCollectiveSummaryMetric{}
	}

	if value == CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.DATA_CHUNKS {
		obj.obj.DataChunks = []*otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric{}
	}

	if value == CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.FLOWS {
		obj.obj.Flows = []*otg.CollectiveCommunicationsSingleCollectiveFlowMetric{}
	}

	if value == CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.QPAIRS {
		obj.obj.Qpairs = []*otg.CollectiveCommunicationsSingleCollectiveQpMetric{}
	}

	if value == CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.PORTS {
		obj.obj.Ports = []*otg.CollectiveCommunicationsSingleCollectivePortsMetric{}
	}

	if value == CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.AGGREGATION_OF_ITERATIONS {
		obj.obj.AggregationOfIterations = []*otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric{}
	}

	if value == CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.ITERATION {
		obj.obj.Iteration = []*otg.CollectiveCommunicationsSingleCollectiveIterationMetric{}
	}

	return obj
}

// The rows of summary metrics.
// Summary returns a []CollectiveCommunicationsSingleCollectiveSummaryMetric
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) Summary() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter {
	if len(obj.obj.Summary) == 0 {
		obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.SUMMARY)
	}
	if obj.summaryHolder == nil {
		obj.summaryHolder = newCollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter(&obj.obj.Summary).setMsg(obj)
	}
	return obj.summaryHolder
}

type collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter struct {
	obj                                                        *collectiveCommunicationsSingleCollectiveMetricsResponse
	collectiveCommunicationsSingleCollectiveSummaryMetricSlice []CollectiveCommunicationsSingleCollectiveSummaryMetric
	fieldPtr                                                   *[]*otg.CollectiveCommunicationsSingleCollectiveSummaryMetric
}

func newCollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter(ptr *[]*otg.CollectiveCommunicationsSingleCollectiveSummaryMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter {
	return &collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter{fieldPtr: ptr}
}

type CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter interface {
	setMsg(*collectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter
	Items() []CollectiveCommunicationsSingleCollectiveSummaryMetric
	Add() CollectiveCommunicationsSingleCollectiveSummaryMetric
	Append(items ...CollectiveCommunicationsSingleCollectiveSummaryMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter
	Set(index int, newObj CollectiveCommunicationsSingleCollectiveSummaryMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter
	Clear() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter
	clearHolderSlice() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter
	appendHolderSlice(item CollectiveCommunicationsSingleCollectiveSummaryMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter) setMsg(msg *collectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsSingleCollectiveSummaryMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter) Items() []CollectiveCommunicationsSingleCollectiveSummaryMetric {
	return obj.collectiveCommunicationsSingleCollectiveSummaryMetricSlice
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter) Add() CollectiveCommunicationsSingleCollectiveSummaryMetric {
	newObj := &otg.CollectiveCommunicationsSingleCollectiveSummaryMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsSingleCollectiveSummaryMetric{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsSingleCollectiveSummaryMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveSummaryMetricSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter) Append(items ...CollectiveCommunicationsSingleCollectiveSummaryMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsSingleCollectiveSummaryMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveSummaryMetricSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter) Set(index int, newObj CollectiveCommunicationsSingleCollectiveSummaryMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsSingleCollectiveSummaryMetricSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter) Clear() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsSingleCollectiveSummaryMetric{}
		obj.collectiveCommunicationsSingleCollectiveSummaryMetricSlice = []CollectiveCommunicationsSingleCollectiveSummaryMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter) clearHolderSlice() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter {
	if len(obj.collectiveCommunicationsSingleCollectiveSummaryMetricSlice) > 0 {
		obj.collectiveCommunicationsSingleCollectiveSummaryMetricSlice = []CollectiveCommunicationsSingleCollectiveSummaryMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter) appendHolderSlice(item CollectiveCommunicationsSingleCollectiveSummaryMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveSummaryMetricIter {
	obj.collectiveCommunicationsSingleCollectiveSummaryMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveSummaryMetricSlice, item)
	return obj
}

// The rows of data-chunk-transfer metrics.
// DataChunks returns a []CollectiveCommunicationsSingleCollectiveDataChunkMetric
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) DataChunks() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter {
	if len(obj.obj.DataChunks) == 0 {
		obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.DATA_CHUNKS)
	}
	if obj.dataChunksHolder == nil {
		obj.dataChunksHolder = newCollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter(&obj.obj.DataChunks).setMsg(obj)
	}
	return obj.dataChunksHolder
}

type collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter struct {
	obj                                                          *collectiveCommunicationsSingleCollectiveMetricsResponse
	collectiveCommunicationsSingleCollectiveDataChunkMetricSlice []CollectiveCommunicationsSingleCollectiveDataChunkMetric
	fieldPtr                                                     *[]*otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric
}

func newCollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter(ptr *[]*otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter {
	return &collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter{fieldPtr: ptr}
}

type CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter interface {
	setMsg(*collectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter
	Items() []CollectiveCommunicationsSingleCollectiveDataChunkMetric
	Add() CollectiveCommunicationsSingleCollectiveDataChunkMetric
	Append(items ...CollectiveCommunicationsSingleCollectiveDataChunkMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter
	Set(index int, newObj CollectiveCommunicationsSingleCollectiveDataChunkMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter
	Clear() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter
	clearHolderSlice() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter
	appendHolderSlice(item CollectiveCommunicationsSingleCollectiveDataChunkMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter) setMsg(msg *collectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsSingleCollectiveDataChunkMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter) Items() []CollectiveCommunicationsSingleCollectiveDataChunkMetric {
	return obj.collectiveCommunicationsSingleCollectiveDataChunkMetricSlice
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter) Add() CollectiveCommunicationsSingleCollectiveDataChunkMetric {
	newObj := &otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsSingleCollectiveDataChunkMetric{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsSingleCollectiveDataChunkMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveDataChunkMetricSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter) Append(items ...CollectiveCommunicationsSingleCollectiveDataChunkMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsSingleCollectiveDataChunkMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveDataChunkMetricSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter) Set(index int, newObj CollectiveCommunicationsSingleCollectiveDataChunkMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsSingleCollectiveDataChunkMetricSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter) Clear() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsSingleCollectiveDataChunkMetric{}
		obj.collectiveCommunicationsSingleCollectiveDataChunkMetricSlice = []CollectiveCommunicationsSingleCollectiveDataChunkMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter) clearHolderSlice() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter {
	if len(obj.collectiveCommunicationsSingleCollectiveDataChunkMetricSlice) > 0 {
		obj.collectiveCommunicationsSingleCollectiveDataChunkMetricSlice = []CollectiveCommunicationsSingleCollectiveDataChunkMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter) appendHolderSlice(item CollectiveCommunicationsSingleCollectiveDataChunkMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveDataChunkMetricIter {
	obj.collectiveCommunicationsSingleCollectiveDataChunkMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveDataChunkMetricSlice, item)
	return obj
}

// The rows of flow metrics.
// Flows returns a []CollectiveCommunicationsSingleCollectiveFlowMetric
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) Flows() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter {
	if len(obj.obj.Flows) == 0 {
		obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.FLOWS)
	}
	if obj.flowsHolder == nil {
		obj.flowsHolder = newCollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter(&obj.obj.Flows).setMsg(obj)
	}
	return obj.flowsHolder
}

type collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter struct {
	obj                                                     *collectiveCommunicationsSingleCollectiveMetricsResponse
	collectiveCommunicationsSingleCollectiveFlowMetricSlice []CollectiveCommunicationsSingleCollectiveFlowMetric
	fieldPtr                                                *[]*otg.CollectiveCommunicationsSingleCollectiveFlowMetric
}

func newCollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter(ptr *[]*otg.CollectiveCommunicationsSingleCollectiveFlowMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter {
	return &collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter{fieldPtr: ptr}
}

type CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter interface {
	setMsg(*collectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter
	Items() []CollectiveCommunicationsSingleCollectiveFlowMetric
	Add() CollectiveCommunicationsSingleCollectiveFlowMetric
	Append(items ...CollectiveCommunicationsSingleCollectiveFlowMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter
	Set(index int, newObj CollectiveCommunicationsSingleCollectiveFlowMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter
	Clear() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter
	clearHolderSlice() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter
	appendHolderSlice(item CollectiveCommunicationsSingleCollectiveFlowMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter) setMsg(msg *collectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsSingleCollectiveFlowMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter) Items() []CollectiveCommunicationsSingleCollectiveFlowMetric {
	return obj.collectiveCommunicationsSingleCollectiveFlowMetricSlice
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter) Add() CollectiveCommunicationsSingleCollectiveFlowMetric {
	newObj := &otg.CollectiveCommunicationsSingleCollectiveFlowMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsSingleCollectiveFlowMetric{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsSingleCollectiveFlowMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveFlowMetricSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter) Append(items ...CollectiveCommunicationsSingleCollectiveFlowMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsSingleCollectiveFlowMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveFlowMetricSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter) Set(index int, newObj CollectiveCommunicationsSingleCollectiveFlowMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsSingleCollectiveFlowMetricSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter) Clear() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsSingleCollectiveFlowMetric{}
		obj.collectiveCommunicationsSingleCollectiveFlowMetricSlice = []CollectiveCommunicationsSingleCollectiveFlowMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter) clearHolderSlice() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter {
	if len(obj.collectiveCommunicationsSingleCollectiveFlowMetricSlice) > 0 {
		obj.collectiveCommunicationsSingleCollectiveFlowMetricSlice = []CollectiveCommunicationsSingleCollectiveFlowMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter) appendHolderSlice(item CollectiveCommunicationsSingleCollectiveFlowMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveFlowMetricIter {
	obj.collectiveCommunicationsSingleCollectiveFlowMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveFlowMetricSlice, item)
	return obj
}

// The rows of queue-pair (QP) metrics.
// Qpairs returns a []CollectiveCommunicationsSingleCollectiveQpMetric
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) Qpairs() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter {
	if len(obj.obj.Qpairs) == 0 {
		obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.QPAIRS)
	}
	if obj.qpairsHolder == nil {
		obj.qpairsHolder = newCollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter(&obj.obj.Qpairs).setMsg(obj)
	}
	return obj.qpairsHolder
}

type collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter struct {
	obj                                                   *collectiveCommunicationsSingleCollectiveMetricsResponse
	collectiveCommunicationsSingleCollectiveQpMetricSlice []CollectiveCommunicationsSingleCollectiveQpMetric
	fieldPtr                                              *[]*otg.CollectiveCommunicationsSingleCollectiveQpMetric
}

func newCollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter(ptr *[]*otg.CollectiveCommunicationsSingleCollectiveQpMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter {
	return &collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter{fieldPtr: ptr}
}

type CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter interface {
	setMsg(*collectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter
	Items() []CollectiveCommunicationsSingleCollectiveQpMetric
	Add() CollectiveCommunicationsSingleCollectiveQpMetric
	Append(items ...CollectiveCommunicationsSingleCollectiveQpMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter
	Set(index int, newObj CollectiveCommunicationsSingleCollectiveQpMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter
	Clear() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter
	clearHolderSlice() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter
	appendHolderSlice(item CollectiveCommunicationsSingleCollectiveQpMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter) setMsg(msg *collectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsSingleCollectiveQpMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter) Items() []CollectiveCommunicationsSingleCollectiveQpMetric {
	return obj.collectiveCommunicationsSingleCollectiveQpMetricSlice
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter) Add() CollectiveCommunicationsSingleCollectiveQpMetric {
	newObj := &otg.CollectiveCommunicationsSingleCollectiveQpMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsSingleCollectiveQpMetric{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsSingleCollectiveQpMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveQpMetricSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter) Append(items ...CollectiveCommunicationsSingleCollectiveQpMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsSingleCollectiveQpMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveQpMetricSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter) Set(index int, newObj CollectiveCommunicationsSingleCollectiveQpMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsSingleCollectiveQpMetricSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter) Clear() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsSingleCollectiveQpMetric{}
		obj.collectiveCommunicationsSingleCollectiveQpMetricSlice = []CollectiveCommunicationsSingleCollectiveQpMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter) clearHolderSlice() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter {
	if len(obj.collectiveCommunicationsSingleCollectiveQpMetricSlice) > 0 {
		obj.collectiveCommunicationsSingleCollectiveQpMetricSlice = []CollectiveCommunicationsSingleCollectiveQpMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter) appendHolderSlice(item CollectiveCommunicationsSingleCollectiveQpMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveQpMetricIter {
	obj.collectiveCommunicationsSingleCollectiveQpMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveQpMetricSlice, item)
	return obj
}

// The rows of port metrics.
// Ports returns a []CollectiveCommunicationsSingleCollectivePortsMetric
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) Ports() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter {
	if len(obj.obj.Ports) == 0 {
		obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.PORTS)
	}
	if obj.portsHolder == nil {
		obj.portsHolder = newCollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter(&obj.obj.Ports).setMsg(obj)
	}
	return obj.portsHolder
}

type collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter struct {
	obj                                                      *collectiveCommunicationsSingleCollectiveMetricsResponse
	collectiveCommunicationsSingleCollectivePortsMetricSlice []CollectiveCommunicationsSingleCollectivePortsMetric
	fieldPtr                                                 *[]*otg.CollectiveCommunicationsSingleCollectivePortsMetric
}

func newCollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter(ptr *[]*otg.CollectiveCommunicationsSingleCollectivePortsMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter {
	return &collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter{fieldPtr: ptr}
}

type CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter interface {
	setMsg(*collectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter
	Items() []CollectiveCommunicationsSingleCollectivePortsMetric
	Add() CollectiveCommunicationsSingleCollectivePortsMetric
	Append(items ...CollectiveCommunicationsSingleCollectivePortsMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter
	Set(index int, newObj CollectiveCommunicationsSingleCollectivePortsMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter
	Clear() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter
	clearHolderSlice() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter
	appendHolderSlice(item CollectiveCommunicationsSingleCollectivePortsMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter) setMsg(msg *collectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsSingleCollectivePortsMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter) Items() []CollectiveCommunicationsSingleCollectivePortsMetric {
	return obj.collectiveCommunicationsSingleCollectivePortsMetricSlice
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter) Add() CollectiveCommunicationsSingleCollectivePortsMetric {
	newObj := &otg.CollectiveCommunicationsSingleCollectivePortsMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsSingleCollectivePortsMetric{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsSingleCollectivePortsMetricSlice = append(obj.collectiveCommunicationsSingleCollectivePortsMetricSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter) Append(items ...CollectiveCommunicationsSingleCollectivePortsMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsSingleCollectivePortsMetricSlice = append(obj.collectiveCommunicationsSingleCollectivePortsMetricSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter) Set(index int, newObj CollectiveCommunicationsSingleCollectivePortsMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsSingleCollectivePortsMetricSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter) Clear() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsSingleCollectivePortsMetric{}
		obj.collectiveCommunicationsSingleCollectivePortsMetricSlice = []CollectiveCommunicationsSingleCollectivePortsMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter) clearHolderSlice() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter {
	if len(obj.collectiveCommunicationsSingleCollectivePortsMetricSlice) > 0 {
		obj.collectiveCommunicationsSingleCollectivePortsMetricSlice = []CollectiveCommunicationsSingleCollectivePortsMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter) appendHolderSlice(item CollectiveCommunicationsSingleCollectivePortsMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectivePortsMetricIter {
	obj.collectiveCommunicationsSingleCollectivePortsMetricSlice = append(obj.collectiveCommunicationsSingleCollectivePortsMetricSlice, item)
	return obj
}

// The rows of aggregated iteration metrics.
// AggregationOfIterations returns a []CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) AggregationOfIterations() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter {
	if len(obj.obj.AggregationOfIterations) == 0 {
		obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.AGGREGATION_OF_ITERATIONS)
	}
	if obj.aggregationOfIterationsHolder == nil {
		obj.aggregationOfIterationsHolder = newCollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter(&obj.obj.AggregationOfIterations).setMsg(obj)
	}
	return obj.aggregationOfIterationsHolder
}

type collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter struct {
	obj                                                                        *collectiveCommunicationsSingleCollectiveMetricsResponse
	collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricSlice []CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	fieldPtr                                                                   *[]*otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
}

func newCollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter(ptr *[]*otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter {
	return &collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter{fieldPtr: ptr}
}

type CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter interface {
	setMsg(*collectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter
	Items() []CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	Add() CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric
	Append(items ...CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter
	Set(index int, newObj CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter
	Clear() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter
	clearHolderSlice() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter
	appendHolderSlice(item CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter) setMsg(msg *collectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter) Items() []CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {
	return obj.collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricSlice
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter) Add() CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric {
	newObj := &otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter) Append(items ...CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter) Set(index int, newObj CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter) Clear() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric{}
		obj.collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricSlice = []CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter) clearHolderSlice() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter {
	if len(obj.collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricSlice) > 0 {
		obj.collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricSlice = []CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter) appendHolderSlice(item CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricIter {
	obj.collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricSlice, item)
	return obj
}

// The rows of iteration metrics.
// Iteration returns a []CollectiveCommunicationsSingleCollectiveIterationMetric
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) Iteration() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter {
	if len(obj.obj.Iteration) == 0 {
		obj.setChoice(CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.ITERATION)
	}
	if obj.iterationHolder == nil {
		obj.iterationHolder = newCollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter(&obj.obj.Iteration).setMsg(obj)
	}
	return obj.iterationHolder
}

type collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter struct {
	obj                                                          *collectiveCommunicationsSingleCollectiveMetricsResponse
	collectiveCommunicationsSingleCollectiveIterationMetricSlice []CollectiveCommunicationsSingleCollectiveIterationMetric
	fieldPtr                                                     *[]*otg.CollectiveCommunicationsSingleCollectiveIterationMetric
}

func newCollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter(ptr *[]*otg.CollectiveCommunicationsSingleCollectiveIterationMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter {
	return &collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter{fieldPtr: ptr}
}

type CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter interface {
	setMsg(*collectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter
	Items() []CollectiveCommunicationsSingleCollectiveIterationMetric
	Add() CollectiveCommunicationsSingleCollectiveIterationMetric
	Append(items ...CollectiveCommunicationsSingleCollectiveIterationMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter
	Set(index int, newObj CollectiveCommunicationsSingleCollectiveIterationMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter
	Clear() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter
	clearHolderSlice() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter
	appendHolderSlice(item CollectiveCommunicationsSingleCollectiveIterationMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter) setMsg(msg *collectiveCommunicationsSingleCollectiveMetricsResponse) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsSingleCollectiveIterationMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter) Items() []CollectiveCommunicationsSingleCollectiveIterationMetric {
	return obj.collectiveCommunicationsSingleCollectiveIterationMetricSlice
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter) Add() CollectiveCommunicationsSingleCollectiveIterationMetric {
	newObj := &otg.CollectiveCommunicationsSingleCollectiveIterationMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsSingleCollectiveIterationMetric{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsSingleCollectiveIterationMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveIterationMetricSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter) Append(items ...CollectiveCommunicationsSingleCollectiveIterationMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsSingleCollectiveIterationMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveIterationMetricSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter) Set(index int, newObj CollectiveCommunicationsSingleCollectiveIterationMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsSingleCollectiveIterationMetricSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter) Clear() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsSingleCollectiveIterationMetric{}
		obj.collectiveCommunicationsSingleCollectiveIterationMetricSlice = []CollectiveCommunicationsSingleCollectiveIterationMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter) clearHolderSlice() CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter {
	if len(obj.collectiveCommunicationsSingleCollectiveIterationMetricSlice) > 0 {
		obj.collectiveCommunicationsSingleCollectiveIterationMetricSlice = []CollectiveCommunicationsSingleCollectiveIterationMetric{}
	}
	return obj
}
func (obj *collectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter) appendHolderSlice(item CollectiveCommunicationsSingleCollectiveIterationMetric) CollectiveCommunicationsSingleCollectiveMetricsResponseCollectiveCommunicationsSingleCollectiveIterationMetricIter {
	obj.collectiveCommunicationsSingleCollectiveIterationMetricSlice = append(obj.collectiveCommunicationsSingleCollectiveIterationMetricSlice, item)
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsSingleCollectiveMetricsResponse")
	}

	if len(obj.obj.Summary) != 0 {

		if set_default {
			obj.Summary().clearHolderSlice()
			for _, item := range obj.obj.Summary {
				obj.Summary().appendHolderSlice(&collectiveCommunicationsSingleCollectiveSummaryMetric{obj: item})
			}
		}
		for _, item := range obj.Summary().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.DataChunks) != 0 {

		if set_default {
			obj.DataChunks().clearHolderSlice()
			for _, item := range obj.obj.DataChunks {
				obj.DataChunks().appendHolderSlice(&collectiveCommunicationsSingleCollectiveDataChunkMetric{obj: item})
			}
		}
		for _, item := range obj.DataChunks().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.Flows) != 0 {

		if set_default {
			obj.Flows().clearHolderSlice()
			for _, item := range obj.obj.Flows {
				obj.Flows().appendHolderSlice(&collectiveCommunicationsSingleCollectiveFlowMetric{obj: item})
			}
		}
		for _, item := range obj.Flows().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.Qpairs) != 0 {

		if set_default {
			obj.Qpairs().clearHolderSlice()
			for _, item := range obj.obj.Qpairs {
				obj.Qpairs().appendHolderSlice(&collectiveCommunicationsSingleCollectiveQpMetric{obj: item})
			}
		}
		for _, item := range obj.Qpairs().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.Ports) != 0 {

		if set_default {
			obj.Ports().clearHolderSlice()
			for _, item := range obj.obj.Ports {
				obj.Ports().appendHolderSlice(&collectiveCommunicationsSingleCollectivePortsMetric{obj: item})
			}
		}
		for _, item := range obj.Ports().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.AggregationOfIterations) != 0 {

		if set_default {
			obj.AggregationOfIterations().clearHolderSlice()
			for _, item := range obj.obj.AggregationOfIterations {
				obj.AggregationOfIterations().appendHolderSlice(&collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetric{obj: item})
			}
		}
		for _, item := range obj.AggregationOfIterations().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.Iteration) != 0 {

		if set_default {
			obj.Iteration().clearHolderSlice()
			for _, item := range obj.obj.Iteration {
				obj.Iteration().appendHolderSlice(&collectiveCommunicationsSingleCollectiveIterationMetric{obj: item})
			}
		}
		for _, item := range obj.Iteration().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *collectiveCommunicationsSingleCollectiveMetricsResponse) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsSingleCollectiveMetricsResponseChoiceEnum

	if len(obj.obj.Summary) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.SUMMARY
	}

	if len(obj.obj.DataChunks) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.DATA_CHUNKS
	}

	if len(obj.obj.Flows) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.FLOWS
	}

	if len(obj.obj.Qpairs) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.QPAIRS
	}

	if len(obj.obj.Ports) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.PORTS
	}

	if len(obj.obj.AggregationOfIterations) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.AGGREGATION_OF_ITERATIONS
	}

	if len(obj.obj.Iteration) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsSingleCollectiveMetricsResponseChoice.ITERATION
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsSingleCollectiveMetricsResponse")
			}
		} else {
			intVal := otg.CollectiveCommunicationsSingleCollectiveMetricsResponse_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsSingleCollectiveMetricsResponse_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
