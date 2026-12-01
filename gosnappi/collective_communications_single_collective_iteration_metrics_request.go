package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectiveIterationMetricsRequest *****
type collectiveCommunicationsSingleCollectiveIterationMetricsRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
	marshaller   marshalCollectiveCommunicationsSingleCollectiveIterationMetricsRequest
	unMarshaller unMarshalCollectiveCommunicationsSingleCollectiveIterationMetricsRequest
}

func NewCollectiveCommunicationsSingleCollectiveIterationMetricsRequest() CollectiveCommunicationsSingleCollectiveIterationMetricsRequest {
	obj := collectiveCommunicationsSingleCollectiveIterationMetricsRequest{obj: &otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetricsRequest) msg() *otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest) CollectiveCommunicationsSingleCollectiveIterationMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectiveIterationMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectiveIterationMetricsRequest
}

type marshalCollectiveCommunicationsSingleCollectiveIterationMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectiveIterationMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectiveIterationMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectiveIterationMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectiveIterationMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectiveIterationMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectiveIterationMetricsRequest
}

type unMarshalCollectiveCommunicationsSingleCollectiveIterationMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectiveIterationMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest) (CollectiveCommunicationsSingleCollectiveIterationMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectiveIterationMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectiveIterationMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectiveIterationMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetricsRequest) Marshal() marshalCollectiveCommunicationsSingleCollectiveIterationMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectiveIterationMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveIterationMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectiveIterationMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectiveIterationMetricsRequest) ToProto() (*otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectiveIterationMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest) (CollectiveCommunicationsSingleCollectiveIterationMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectiveIterationMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveIterationMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveIterationMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveIterationMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveIterationMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveIterationMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectiveIterationMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetricsRequest) Clone() (CollectiveCommunicationsSingleCollectiveIterationMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectiveIterationMetricsRequest()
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

// CollectiveCommunicationsSingleCollectiveIterationMetricsRequest is request for detailed iteration metrics. Contains completion time and throughput details for each iteration of each collective datasize.
type CollectiveCommunicationsSingleCollectiveIterationMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectiveIterationMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsSingleCollectiveIterationMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest) CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectiveIterationMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveIterationMetricsRequest
	// validate validates CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectiveIterationMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum, set in CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
	ColumnNames() []CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum provided by user to CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
	SetColumnNames(value []CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum) CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
}

type CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on CollectiveCommunicationsSingleCollectiveIterationMetricsRequest
var CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNames = struct {
	DATA_SIZE_BYTES               CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
	COLLECTIVE                    CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
	ITERATION                     CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
	COLLECTIVE_START_TIME_MS      CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
	COLLECTIVE_END_TIME_MS        CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
	COLLECTIVE_COMPLETION_TIME_MS CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
	ALGO_BW_GBPS                  CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
	BUS_BW_GBPS                   CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
	IDEAL_PERCENTAGE              CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
	MIN_FCT_MS                    CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
	P50_FCT_MS                    CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
	P95_FCT_MS                    CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
	P99_FCT_MS                    CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
	P99_99_FCT_MS                 CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
	MAX_FCT_MS                    CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum
}{
	DATA_SIZE_BYTES:               CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum("data_size_bytes"),
	COLLECTIVE:                    CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum("collective"),
	ITERATION:                     CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum("iteration"),
	COLLECTIVE_START_TIME_MS:      CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum("collective_start_time_ms"),
	COLLECTIVE_END_TIME_MS:        CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum("collective_end_time_ms"),
	COLLECTIVE_COMPLETION_TIME_MS: CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum("collective_completion_time_ms"),
	ALGO_BW_GBPS:                  CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum("algo_bw_gbps"),
	BUS_BW_GBPS:                   CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum("bus_bw_gbps"),
	IDEAL_PERCENTAGE:              CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum("ideal_percentage"),
	MIN_FCT_MS:                    CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum("min_fct_ms"),
	P50_FCT_MS:                    CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum("p50_fct_ms"),
	P95_FCT_MS:                    CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum("p95_fct_ms"),
	P99_FCT_MS:                    CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum("p99_fct_ms"),
	P99_99_FCT_MS:                 CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum("p99_99_fct_ms"),
	MAX_FCT_MS:                    CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum("max_fct_ms"),
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetricsRequest) ColumnNames() []CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum {
	items := []CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned.
// SetColumnNames sets the []string value in the CollectiveCommunicationsSingleCollectiveIterationMetricsRequest object
func (obj *collectiveCommunicationsSingleCollectiveIterationMetricsRequest) SetColumnNames(value []CollectiveCommunicationsSingleCollectiveIterationMetricsRequestColumnNamesEnum) CollectiveCommunicationsSingleCollectiveIterationMetricsRequest {

	items := []otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.CollectiveCommunicationsSingleCollectiveIterationMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsSingleCollectiveIterationMetricsRequest) setDefault() {

}
