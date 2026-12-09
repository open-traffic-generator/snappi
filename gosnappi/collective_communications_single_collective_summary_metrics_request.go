package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest *****
type collectiveCommunicationsSingleCollectiveSummaryMetricsRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
	marshaller   marshalCollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
	unMarshaller unMarshalCollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
}

func NewCollectiveCommunicationsSingleCollectiveSummaryMetricsRequest() CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest {
	obj := collectiveCommunicationsSingleCollectiveSummaryMetricsRequest{obj: &otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetricsRequest) msg() *otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest) CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectiveSummaryMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectiveSummaryMetricsRequest
}

type marshalCollectiveCommunicationsSingleCollectiveSummaryMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectiveSummaryMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectiveSummaryMetricsRequest
}

type unMarshalCollectiveCommunicationsSingleCollectiveSummaryMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest) (CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetricsRequest) Marshal() marshalCollectiveCommunicationsSingleCollectiveSummaryMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectiveSummaryMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveSummaryMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectiveSummaryMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectiveSummaryMetricsRequest) ToProto() (*otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectiveSummaryMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest) (CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectiveSummaryMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveSummaryMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveSummaryMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveSummaryMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveSummaryMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveSummaryMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetricsRequest) Clone() (CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectiveSummaryMetricsRequest()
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

// CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest is request for summary metrics. Summarizes the completion times and throughput rates per collective datasize.
type CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest) CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
	// validate validates CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum, set in CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
	ColumnNames() []CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum provided by user to CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
	SetColumnNames(value []CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum) CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
}

type CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest
var CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNames = struct {
	DATA_SIZE_BYTES        CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum
	COLLECTIVE             CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum
	ITERATIONS             CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum
	AVG_COLLECTIVE_TIME_MS CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum
	ALGO_BW_GBPS           CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum
	BUS_BW_GBPS            CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum
	IDEAL_PERCENTAGE       CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum
	PFC_RX                 CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum
	ECN_CE_RX              CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum
	FRAMES_RETX            CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum
	TOTAL_TIME_S           CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum
	DUTY_CYCLE_PERCENTAGE  CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum
}{
	DATA_SIZE_BYTES:        CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum("data_size_bytes"),
	COLLECTIVE:             CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum("collective"),
	ITERATIONS:             CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum("iterations"),
	AVG_COLLECTIVE_TIME_MS: CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum("avg_collective_time_ms"),
	ALGO_BW_GBPS:           CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum("algo_bw_gbps"),
	BUS_BW_GBPS:            CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum("bus_bw_gbps"),
	IDEAL_PERCENTAGE:       CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum("ideal_percentage"),
	PFC_RX:                 CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum("pfc_rx"),
	ECN_CE_RX:              CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum("ecn_ce_rx"),
	FRAMES_RETX:            CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum("frames_retx"),
	TOTAL_TIME_S:           CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum("total_time_s"),
	DUTY_CYCLE_PERCENTAGE:  CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum("duty_cycle_percentage"),
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetricsRequest) ColumnNames() []CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum {
	items := []CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned.
// SetColumnNames sets the []string value in the CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest object
func (obj *collectiveCommunicationsSingleCollectiveSummaryMetricsRequest) SetColumnNames(value []CollectiveCommunicationsSingleCollectiveSummaryMetricsRequestColumnNamesEnum) CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest {

	items := []otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.CollectiveCommunicationsSingleCollectiveSummaryMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsSingleCollectiveSummaryMetricsRequest) setDefault() {

}
