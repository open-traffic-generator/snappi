package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest *****
type collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
}

func NewCollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest() CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest {
	obj := collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest{obj: &otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) msg() *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
}

type marshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
}

type unMarshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) (CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) Marshal() marshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) (CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) Clone() (CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest()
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

// CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest is request for operation iteration metrics. Contains completion time and throughput details for each operation iteration of each collective datasize.
type CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
	// validate validates CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum, set in CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
	ColumnNames() []CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum provided by user to CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
	SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
}

type CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest
var CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNames = struct {
	WORKLOAD_SET                  CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	WORKLOAD                      CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	OPERATION                     CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	PROCESS_GROUP                 CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	DATA_SIZE_BYTES               CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	COLLECTIVE                    CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	WORKLOAD_SET_ITERATION        CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	WORKLOAD_ITERATION            CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	OPERATION_ITERATION           CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	COLLECTIVE_START_TIME_MS      CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	COLLECTIVE_END_TIME_MS        CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	COLLECTIVE_COMPLETION_TIME_MS CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	ALGO_BW_GBPS                  CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	BUS_BW_GBPS                   CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	IDEAL_PERCENTAGE              CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	MIN_FCT_MS                    CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	P50_FCT_MS                    CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	P95_FCT_MS                    CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	MAX_FCT_MS                    CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	P99_FCT_MS                    CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
	P99_99_FCT_MS                 CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum
}{
	WORKLOAD_SET:                  CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("workload_set"),
	WORKLOAD:                      CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("workload"),
	OPERATION:                     CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("operation"),
	PROCESS_GROUP:                 CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("process_group"),
	DATA_SIZE_BYTES:               CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("data_size_bytes"),
	COLLECTIVE:                    CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("collective"),
	WORKLOAD_SET_ITERATION:        CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("workload_set_iteration"),
	WORKLOAD_ITERATION:            CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("workload_iteration"),
	OPERATION_ITERATION:           CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("operation_iteration"),
	COLLECTIVE_START_TIME_MS:      CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("collective_start_time_ms"),
	COLLECTIVE_END_TIME_MS:        CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("collective_end_time_ms"),
	COLLECTIVE_COMPLETION_TIME_MS: CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("collective_completion_time_ms"),
	ALGO_BW_GBPS:                  CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("algo_bw_gbps"),
	BUS_BW_GBPS:                   CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("bus_bw_gbps"),
	IDEAL_PERCENTAGE:              CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("ideal_percentage"),
	MIN_FCT_MS:                    CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("min_fct_ms"),
	P50_FCT_MS:                    CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("p50_fct_ms"),
	P95_FCT_MS:                    CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("p95_fct_ms"),
	MAX_FCT_MS:                    CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("max_fct_ms"),
	P99_FCT_MS:                    CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("p99_fct_ms"),
	P99_99_FCT_MS:                 CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum("p99_99_fct_ms"),
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) ColumnNames() []CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum {
	items := []CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned.
// SetColumnNames sets the []string value in the CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest {

	items := []otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.CollectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesOperationIterationMetricsRequest) setDefault() {

}
