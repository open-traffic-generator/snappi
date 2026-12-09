package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest *****
type collectiveCommunicationsMixOfCollectivesFlowMetricsRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
}

func NewCollectiveCommunicationsMixOfCollectivesFlowMetricsRequest() CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest {
	obj := collectiveCommunicationsMixOfCollectivesFlowMetricsRequest{obj: &otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetricsRequest) msg() *otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest) CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesFlowMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesFlowMetricsRequest
}

type marshalCollectiveCommunicationsMixOfCollectivesFlowMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesFlowMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesFlowMetricsRequest
}

type unMarshalCollectiveCommunicationsMixOfCollectivesFlowMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest) (CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetricsRequest) Marshal() marshalCollectiveCommunicationsMixOfCollectivesFlowMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesFlowMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesFlowMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesFlowMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesFlowMetricsRequest) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesFlowMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest) (CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesFlowMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesFlowMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesFlowMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesFlowMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesFlowMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesFlowMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetricsRequest) Clone() (CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesFlowMetricsRequest()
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

// CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest is request for flow metrics. Contains flow size and timing statistics for each queue pair per logical transfer from rank to rank.
type CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest) CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
	// validate validates CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum, set in CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
	ColumnNames() []CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum provided by user to CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
	SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
}

type CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest
var CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNames = struct {
	WORKLOAD_SET           CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	WORKLOAD               CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	OPERATION              CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	PROCESS_GROUP          CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	COLLECTIVE             CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	DATA_SIZE_BYTES        CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	OPERATION_ITERATION    CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	DATA_CHUNK_TRANSFER_ID CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	QP_ID                  CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	CHANNEL_ID             CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	BUFFER_OFFSET          CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	CHUNK_COUNT            CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	START_MS               CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	END_MS                 CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	COMPLETION_TIME_MS     CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	TRANSMIT_TYPE          CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	EMULATED_TX_COMPONENT  CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	FLOW_SIZE_BYTES        CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	SOURCE_RANK            CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	DESTINATION_RANK       CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	WORKLOAD_SET_ITERATION CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
	WORKLOAD_ITERATION     CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum
}{
	WORKLOAD_SET:           CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("workload_set"),
	WORKLOAD:               CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("workload"),
	OPERATION:              CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("operation"),
	PROCESS_GROUP:          CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("process_group"),
	COLLECTIVE:             CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("collective"),
	DATA_SIZE_BYTES:        CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("data_size_bytes"),
	OPERATION_ITERATION:    CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("operation_iteration"),
	DATA_CHUNK_TRANSFER_ID: CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("data_chunk_transfer_id"),
	QP_ID:                  CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("qp_id"),
	CHANNEL_ID:             CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("channel_id"),
	BUFFER_OFFSET:          CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("buffer_offset"),
	CHUNK_COUNT:            CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("chunk_count"),
	START_MS:               CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("start_ms"),
	END_MS:                 CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("end_ms"),
	COMPLETION_TIME_MS:     CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("completion_time_ms"),
	TRANSMIT_TYPE:          CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("transmit_type"),
	EMULATED_TX_COMPONENT:  CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("emulated_tx_component"),
	FLOW_SIZE_BYTES:        CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("flow_size_bytes"),
	SOURCE_RANK:            CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("source_rank"),
	DESTINATION_RANK:       CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("destination_rank"),
	WORKLOAD_SET_ITERATION: CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("workload_set_iteration"),
	WORKLOAD_ITERATION:     CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum("workload_iteration"),
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetricsRequest) ColumnNames() []CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum {
	items := []CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned.
// SetColumnNames sets the []string value in the CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesFlowMetricsRequest) SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesFlowMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest {

	items := []otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.CollectiveCommunicationsMixOfCollectivesFlowMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesFlowMetricsRequest) setDefault() {

}
