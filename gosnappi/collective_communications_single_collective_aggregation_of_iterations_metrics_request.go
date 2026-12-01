package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest *****
type collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
	marshaller   marshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
	unMarshaller unMarshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
}

func NewCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest() CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest {
	obj := collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest{obj: &otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) msg() *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
}

type marshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
}

type unMarshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) (CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) Marshal() marshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) ToProto() (*otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) (CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) Clone() (CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest()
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

// CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest is request for aggregated iteration metrics. Each row summarizes the iterations per collective datasize.
type CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
	// validate validates CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum, set in CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
	ColumnNames() []CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum provided by user to CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
	SetColumnNames(value []CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
}

type CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest
var CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNames = struct {
	DATA_SIZE_BYTES        CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	COLLECTIVE             CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	ITERATIONS             CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	MIN_COLLECTIVE_TIME_MS CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	AVG_COLLECTIVE_TIME_MS CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	MAX_COLLECTIVE_TIME_MS CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	MIN_ALGO_BW_GBPS       CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	AVG_ALGO_BW_GBPS       CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	MAX_ALGO_BW_GBPS       CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	MIN_BUS_BW_GBPS        CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	AVG_BUS_BW_GBPS        CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	MAX_BUS_BW_GBPS        CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	MIN_IDEAL_PERCENTAGE   CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	AVG_IDEAL_PERCENTAGE   CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	MAX_IDEAL_PERCENTAGE   CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	PFC_RX                 CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	ECN_CE_RX              CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	FRAMES_RETX            CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	TOTAL_TIME_S           CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
	DUTY_CYCLE_PERCENTAGE  CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum
}{
	DATA_SIZE_BYTES:        CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("data_size_bytes"),
	COLLECTIVE:             CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("collective"),
	ITERATIONS:             CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("iterations"),
	MIN_COLLECTIVE_TIME_MS: CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("min_collective_time_ms"),
	AVG_COLLECTIVE_TIME_MS: CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("avg_collective_time_ms"),
	MAX_COLLECTIVE_TIME_MS: CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("max_collective_time_ms"),
	MIN_ALGO_BW_GBPS:       CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("min_algo_bw_gbps"),
	AVG_ALGO_BW_GBPS:       CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("avg_algo_bw_gbps"),
	MAX_ALGO_BW_GBPS:       CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("max_algo_bw_gbps"),
	MIN_BUS_BW_GBPS:        CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("min_bus_bw_gbps"),
	AVG_BUS_BW_GBPS:        CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("avg_bus_bw_gbps"),
	MAX_BUS_BW_GBPS:        CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("max_bus_bw_gbps"),
	MIN_IDEAL_PERCENTAGE:   CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("min_ideal_percentage"),
	AVG_IDEAL_PERCENTAGE:   CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("avg_ideal_percentage"),
	MAX_IDEAL_PERCENTAGE:   CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("max_ideal_percentage"),
	PFC_RX:                 CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("pfc_rx"),
	ECN_CE_RX:              CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("ecn_ce_rx"),
	FRAMES_RETX:            CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("frames_retx"),
	TOTAL_TIME_S:           CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("total_time_s"),
	DUTY_CYCLE_PERCENTAGE:  CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum("duty_cycle_percentage"),
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) ColumnNames() []CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum {
	items := []CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned.
// SetColumnNames sets the []string value in the CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest object
func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) SetColumnNames(value []CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequestColumnNamesEnum) CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest {

	items := []otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.CollectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsSingleCollectiveAggregationOfIterationsMetricsRequest) setDefault() {

}
