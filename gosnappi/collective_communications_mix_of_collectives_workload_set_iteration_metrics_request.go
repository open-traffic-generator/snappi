package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest *****
type collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
}

func NewCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest() CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest {
	obj := collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest{obj: &otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) msg() *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
}

type marshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
}

type unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) (CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) Marshal() marshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) (CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) Clone() (CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest()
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

// CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest is request for workload set iteration metrics. Contains details timing and throughput statistics for each collective in each workload set iteration.
type CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
	// validate validates CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum, set in CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
	ColumnNames() []CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
	SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
}

type CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest
var CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNames = struct {
	WORKLOAD_SET                         CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	OPERATION                            CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	PROCESS_GROUP                        CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	DATA_SIZE_BYTES                      CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	COLLECTIVE                           CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	WORKLOAD_SET_ITERATION               CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	WORKLOAD_ITERATIONS                  CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	OPERATION_ITERATIONS                 CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	MIN_COLLECTIVE_TIME_MS               CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	AVG_COLLECTIVE_TIME_MS               CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	MAX_COLLECTIVE_TIME_MS               CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	MIN_ALGO_BW_GBPS                     CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	AVG_ALGO_BW_GBPS                     CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	MAX_ALGO_BW_GBPS                     CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	MIN_BUS_BW_GBPS                      CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	AVG_BUS_BW_GBPS                      CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	MAX_BUS_BW_GBPS                      CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	MIN_IDEAL_PERCENTAGE                 CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	AVG_IDEAL_PERCENTAGE                 CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	MAX_IDEAL_PERCENTAGE                 CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	WORKLOAD_SET_ITERATION_START_TIME_MS CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	WORKLOAD_SET_ITERATION_END_TIME_MS   CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	TOTAL_TIME_S                         CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
	DUTY_CYCLE_PERCENTAGE                CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum
}{
	WORKLOAD_SET:                         CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("workload_set"),
	OPERATION:                            CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("operation"),
	PROCESS_GROUP:                        CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("process_group"),
	DATA_SIZE_BYTES:                      CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("data_size_bytes"),
	COLLECTIVE:                           CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("collective"),
	WORKLOAD_SET_ITERATION:               CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("workload_set_iteration"),
	WORKLOAD_ITERATIONS:                  CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("workload_iterations"),
	OPERATION_ITERATIONS:                 CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("operation_iterations"),
	MIN_COLLECTIVE_TIME_MS:               CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("min_collective_time_ms"),
	AVG_COLLECTIVE_TIME_MS:               CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("avg_collective_time_ms"),
	MAX_COLLECTIVE_TIME_MS:               CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("max_collective_time_ms"),
	MIN_ALGO_BW_GBPS:                     CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("min_algo_bw_gbps"),
	AVG_ALGO_BW_GBPS:                     CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("avg_algo_bw_gbps"),
	MAX_ALGO_BW_GBPS:                     CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("max_algo_bw_gbps"),
	MIN_BUS_BW_GBPS:                      CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("min_bus_bw_gbps"),
	AVG_BUS_BW_GBPS:                      CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("avg_bus_bw_gbps"),
	MAX_BUS_BW_GBPS:                      CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("max_bus_bw_gbps"),
	MIN_IDEAL_PERCENTAGE:                 CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("min_ideal_percentage"),
	AVG_IDEAL_PERCENTAGE:                 CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("avg_ideal_percentage"),
	MAX_IDEAL_PERCENTAGE:                 CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("max_ideal_percentage"),
	WORKLOAD_SET_ITERATION_START_TIME_MS: CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("workload_set_iteration_start_time_ms"),
	WORKLOAD_SET_ITERATION_END_TIME_MS:   CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("workload_set_iteration_end_time_ms"),
	TOTAL_TIME_S:                         CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("total_time_s"),
	DUTY_CYCLE_PERCENTAGE:                CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum("duty_cycle_percentage"),
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) ColumnNames() []CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum {
	items := []CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned.
// SetColumnNames sets the []string value in the CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest {

	items := []otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.CollectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetIterationMetricsRequest) setDefault() {

}
