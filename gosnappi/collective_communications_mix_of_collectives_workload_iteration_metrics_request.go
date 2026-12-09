package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest *****
type collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
}

func NewCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest() CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest {
	obj := collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest{obj: &otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) msg() *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
}

type marshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
}

type unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) (CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) Marshal() marshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) (CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) Clone() (CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest()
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

// CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest is request for workload iteration metrics. Contains timing and throughput statistics for each collective in each workload iteration.
type CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
	// validate validates CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum, set in CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
	ColumnNames() []CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
	SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
}

type CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest
var CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNames = struct {
	WORKLOAD_SET                     CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	WORKLOAD                         CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	OPERATION                        CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	PROCESS_GROUP                    CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	DATA_SIZE_BYTES                  CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	COLLECTIVE                       CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	WORKLOAD_SET_ITERATION           CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	WORKLOAD_ITERATION               CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	OPERATION_ITERATIONS             CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	MIN_COLLECTIVE_TIME_MS           CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	AVG_COLLECTIVE_TIME_MS           CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	MAX_COLLECTIVE_TIME_MS           CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	MIN_ALGO_BW_GBPS                 CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	AVG_ALGO_BW_GBPS                 CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	MAX_ALGO_BW_GBPS                 CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	MIN_BUS_BW_GBPS                  CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	AVG_BUS_BW_GBPS                  CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	MAX_BUS_BW_GBPS                  CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	MIN_IDEAL_PERCENTAGE             CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	AVG_IDEAL_PERCENTAGE             CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	MAX_IDEAL_PERCENTAGE             CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	WORKLOAD_ITERATION_START_TIME_MS CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	WORKLOAD_ITERATION_END_TIME_MS   CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	TOTAL_TIME_S                     CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
	DUTY_CYCLE_PERCENTAGE            CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum
}{
	WORKLOAD_SET:                     CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("workload_set"),
	WORKLOAD:                         CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("workload"),
	OPERATION:                        CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("operation"),
	PROCESS_GROUP:                    CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("process_group"),
	DATA_SIZE_BYTES:                  CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("data_size_bytes"),
	COLLECTIVE:                       CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("collective"),
	WORKLOAD_SET_ITERATION:           CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("workload_set_iteration"),
	WORKLOAD_ITERATION:               CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("workload_iteration"),
	OPERATION_ITERATIONS:             CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("operation_iterations"),
	MIN_COLLECTIVE_TIME_MS:           CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("min_collective_time_ms"),
	AVG_COLLECTIVE_TIME_MS:           CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("avg_collective_time_ms"),
	MAX_COLLECTIVE_TIME_MS:           CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("max_collective_time_ms"),
	MIN_ALGO_BW_GBPS:                 CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("min_algo_bw_gbps"),
	AVG_ALGO_BW_GBPS:                 CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("avg_algo_bw_gbps"),
	MAX_ALGO_BW_GBPS:                 CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("max_algo_bw_gbps"),
	MIN_BUS_BW_GBPS:                  CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("min_bus_bw_gbps"),
	AVG_BUS_BW_GBPS:                  CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("avg_bus_bw_gbps"),
	MAX_BUS_BW_GBPS:                  CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("max_bus_bw_gbps"),
	MIN_IDEAL_PERCENTAGE:             CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("min_ideal_percentage"),
	AVG_IDEAL_PERCENTAGE:             CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("avg_ideal_percentage"),
	MAX_IDEAL_PERCENTAGE:             CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("max_ideal_percentage"),
	WORKLOAD_ITERATION_START_TIME_MS: CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("workload_iteration_start_time_ms"),
	WORKLOAD_ITERATION_END_TIME_MS:   CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("workload_iteration_end_time_ms"),
	TOTAL_TIME_S:                     CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("total_time_s"),
	DUTY_CYCLE_PERCENTAGE:            CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum("duty_cycle_percentage"),
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) ColumnNames() []CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum {
	items := []CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned.
// SetColumnNames sets the []string value in the CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest {

	items := []otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.CollectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadIterationMetricsRequest) setDefault() {

}
