package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest *****
type collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
}

func NewCollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest() CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest {
	obj := collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest{obj: &otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) msg() *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
}

type marshalCollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
}

type unMarshalCollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) (CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) Marshal() marshalCollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) (CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) Clone() (CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest()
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

// CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest is request for summary metrics. Summarizes the completion times and throughput rates per collective datasize.
type CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
	// validate validates CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum, set in CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
	ColumnNames() []CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum provided by user to CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
	SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
}

type CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest
var CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNames = struct {
	WORKLOAD_SET            CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
	OPERATION               CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
	PROCESS_GROUP           CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
	DATA_SIZE_BYTES         CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
	COLLECTIVE              CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
	WORKLOAD_SET_ITERATIONS CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
	AVG_COLLECTIVE_TIME_MS  CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
	ALGO_BW_GBPS            CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
	BUS_BW_GBPS             CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
	IDEAL_PERCENTAGE        CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
	TOTAL_TIME_S            CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
	DUTY_CYCLE_PERCENTAGE   CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
	PFC_RX                  CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
	ECN_CE_RX               CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
	FRAMES_RETX             CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum
}{
	WORKLOAD_SET:            CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum("workload_set"),
	OPERATION:               CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum("operation"),
	PROCESS_GROUP:           CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum("process_group"),
	DATA_SIZE_BYTES:         CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum("data_size_bytes"),
	COLLECTIVE:              CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum("collective"),
	WORKLOAD_SET_ITERATIONS: CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum("workload_set_iterations"),
	AVG_COLLECTIVE_TIME_MS:  CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum("avg_collective_time_ms"),
	ALGO_BW_GBPS:            CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum("algo_bw_gbps"),
	BUS_BW_GBPS:             CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum("bus_bw_gbps"),
	IDEAL_PERCENTAGE:        CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum("ideal_percentage"),
	TOTAL_TIME_S:            CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum("total_time_s"),
	DUTY_CYCLE_PERCENTAGE:   CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum("duty_cycle_percentage"),
	PFC_RX:                  CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum("pfc_rx"),
	ECN_CE_RX:               CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum("ecn_ce_rx"),
	FRAMES_RETX:             CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum("frames_retx"),
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) ColumnNames() []CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum {
	items := []CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned.
// SetColumnNames sets the []string value in the CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest {

	items := []otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.CollectiveCommunicationsMixOfCollectivesSummaryMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesSummaryMetricsRequest) setDefault() {

}
