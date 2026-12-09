package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectiveFlowMetricsRequest *****
type collectiveCommunicationsSingleCollectiveFlowMetricsRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
	marshaller   marshalCollectiveCommunicationsSingleCollectiveFlowMetricsRequest
	unMarshaller unMarshalCollectiveCommunicationsSingleCollectiveFlowMetricsRequest
}

func NewCollectiveCommunicationsSingleCollectiveFlowMetricsRequest() CollectiveCommunicationsSingleCollectiveFlowMetricsRequest {
	obj := collectiveCommunicationsSingleCollectiveFlowMetricsRequest{obj: &otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetricsRequest) msg() *otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest) CollectiveCommunicationsSingleCollectiveFlowMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectiveFlowMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectiveFlowMetricsRequest
}

type marshalCollectiveCommunicationsSingleCollectiveFlowMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectiveFlowMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectiveFlowMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectiveFlowMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectiveFlowMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectiveFlowMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectiveFlowMetricsRequest
}

type unMarshalCollectiveCommunicationsSingleCollectiveFlowMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectiveFlowMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest) (CollectiveCommunicationsSingleCollectiveFlowMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectiveFlowMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectiveFlowMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectiveFlowMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetricsRequest) Marshal() marshalCollectiveCommunicationsSingleCollectiveFlowMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectiveFlowMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveFlowMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectiveFlowMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectiveFlowMetricsRequest) ToProto() (*otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectiveFlowMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest) (CollectiveCommunicationsSingleCollectiveFlowMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectiveFlowMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveFlowMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveFlowMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveFlowMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveFlowMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveFlowMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectiveFlowMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetricsRequest) Clone() (CollectiveCommunicationsSingleCollectiveFlowMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectiveFlowMetricsRequest()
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

// CollectiveCommunicationsSingleCollectiveFlowMetricsRequest is request for flow metrics. Contains flow size and timing statistics for each queue pair per logical transfer from rank to rank.
type CollectiveCommunicationsSingleCollectiveFlowMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectiveFlowMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsSingleCollectiveFlowMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest) CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectiveFlowMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveFlowMetricsRequest
	// validate validates CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectiveFlowMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum, set in CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
	ColumnNames() []CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum provided by user to CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
	SetColumnNames(value []CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum) CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
}

type CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on CollectiveCommunicationsSingleCollectiveFlowMetricsRequest
var CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNames = struct {
	DATA_SIZE_BYTES        CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	COLLECTIVE             CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	ITERATION              CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	SOURCE_RANK            CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	DESTINATION_RANK       CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	CHANNEL_ID             CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	EMULATED_TX_COMPONENT  CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	TRANSMIT_TYPE          CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	DATA_CHUNK_TRANSFER_ID CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	DESTINATION_QP_ID      CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	BUFFER_OFFSET          CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	CHUNK_COUNT            CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	FLOW_SIZE_BYTES        CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	START_MS               CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	END_MS                 CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
	COMPLETION_TIME_MS     CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum
}{
	DATA_SIZE_BYTES:        CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("data_size_bytes"),
	COLLECTIVE:             CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("collective"),
	ITERATION:              CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("iteration"),
	SOURCE_RANK:            CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("source_rank"),
	DESTINATION_RANK:       CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("destination_rank"),
	CHANNEL_ID:             CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("channel_id"),
	EMULATED_TX_COMPONENT:  CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("emulated_tx_component"),
	TRANSMIT_TYPE:          CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("transmit_type"),
	DATA_CHUNK_TRANSFER_ID: CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("data_chunk_transfer_id"),
	DESTINATION_QP_ID:      CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("destination_qp_id"),
	BUFFER_OFFSET:          CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("buffer_offset"),
	CHUNK_COUNT:            CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("chunk_count"),
	FLOW_SIZE_BYTES:        CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("flow_size_bytes"),
	START_MS:               CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("start_ms"),
	END_MS:                 CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("end_ms"),
	COMPLETION_TIME_MS:     CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum("completion_time_ms"),
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetricsRequest) ColumnNames() []CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum {
	items := []CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned.
// SetColumnNames sets the []string value in the CollectiveCommunicationsSingleCollectiveFlowMetricsRequest object
func (obj *collectiveCommunicationsSingleCollectiveFlowMetricsRequest) SetColumnNames(value []CollectiveCommunicationsSingleCollectiveFlowMetricsRequestColumnNamesEnum) CollectiveCommunicationsSingleCollectiveFlowMetricsRequest {

	items := []otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.CollectiveCommunicationsSingleCollectiveFlowMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsSingleCollectiveFlowMetricsRequest) setDefault() {

}
