package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest *****
type collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
}

func NewCollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest() CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest {
	obj := collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest{obj: &otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) msg() *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
}

type marshalCollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
}

type unMarshalCollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) (CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) Marshal() marshalCollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) (CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) Clone() (CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest()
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

// CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest is request for data-chunk-transfer metrics. Contains payload size and timing information for each logical transfer from rank to rank.
type CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
	// validate validates CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum, set in CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
	ColumnNames() []CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum provided by user to CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
	SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
}

type CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest
var CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNames = struct {
	WORKLOAD_SET           CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	WORKLOAD               CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	OPERATION              CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	PROCESS_GROUP          CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	COLLECTIVE             CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	OPERATION_ITERATION    CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	DATA_CHUNK_TRANSFER_ID CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	CHANNEL_ID             CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	BUFFER_OFFSET          CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	CHUNK_COUNT            CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	DATA_SIZE_BYTES        CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	CHUNK_SIZE_BYTES       CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	START_MS               CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	END_MS                 CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	COMPLETION_TIME_MS     CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	TRANSMIT_TYPE          CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	EMULATED_TX_COMPONENT  CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	PAYLOAD_BYTES          CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	SOURCE_RANK            CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	DESTINATION_RANK       CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	WORKLOAD_SET_ITERATION CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
	WORKLOAD_ITERATION     CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum
}{
	WORKLOAD_SET:           CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("workload_set"),
	WORKLOAD:               CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("workload"),
	OPERATION:              CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("operation"),
	PROCESS_GROUP:          CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("process_group"),
	COLLECTIVE:             CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("collective"),
	OPERATION_ITERATION:    CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("operation_iteration"),
	DATA_CHUNK_TRANSFER_ID: CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("data_chunk_transfer_id"),
	CHANNEL_ID:             CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("channel_id"),
	BUFFER_OFFSET:          CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("buffer_offset"),
	CHUNK_COUNT:            CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("chunk_count"),
	DATA_SIZE_BYTES:        CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("data_size_bytes"),
	CHUNK_SIZE_BYTES:       CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("chunk_size_bytes"),
	START_MS:               CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("start_ms"),
	END_MS:                 CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("end_ms"),
	COMPLETION_TIME_MS:     CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("completion_time_ms"),
	TRANSMIT_TYPE:          CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("transmit_type"),
	EMULATED_TX_COMPONENT:  CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("emulated_tx_component"),
	PAYLOAD_BYTES:          CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("payload_bytes"),
	SOURCE_RANK:            CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("source_rank"),
	DESTINATION_RANK:       CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("destination_rank"),
	WORKLOAD_SET_ITERATION: CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("workload_set_iteration"),
	WORKLOAD_ITERATION:     CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum("workload_iteration"),
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) ColumnNames() []CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum {
	items := []CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned.
// SetColumnNames sets the []string value in the CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest {

	items := []otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.CollectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesDataChunkMetricsRequest) setDefault() {

}
