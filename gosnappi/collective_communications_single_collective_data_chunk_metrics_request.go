package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest *****
type collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
	marshaller   marshalCollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
	unMarshaller unMarshalCollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
}

func NewCollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest() CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest {
	obj := collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest{obj: &otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) msg() *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
}

type marshalCollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
}

type unMarshalCollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) (CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) Marshal() marshalCollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) ToProto() (*otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) (CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) Clone() (CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest()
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

// CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest is request for data-chunk-transfer metrics. Contains payload size and timing information for each logical transfer from rank to rank.
type CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
	// validate validates CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum, set in CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
	ColumnNames() []CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum provided by user to CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
	SetColumnNames(value []CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum) CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
}

type CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest
var CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNames = struct {
	DATA_SIZE_BYTES        CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	COLLECTIVE             CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	ITERATION              CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	SOURCE_RANK            CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	DESTINATION_RANK       CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	DATA_CHUNK_TRANSFER_ID CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	BUFFER_OFFSET          CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	CHUNK_COUNT            CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	CHANNEL_ID             CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	EMULATED_TX_COMPONENT  CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	TRANSMIT_TYPE          CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	CHUNK_SIZE_BYTES       CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	PAYLOAD_BYTES          CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	START_MS               CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	END_MS                 CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
	COMPLETION_TIME_MS     CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum
}{
	DATA_SIZE_BYTES:        CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("data_size_bytes"),
	COLLECTIVE:             CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("collective"),
	ITERATION:              CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("iteration"),
	SOURCE_RANK:            CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("source_rank"),
	DESTINATION_RANK:       CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("destination_rank"),
	DATA_CHUNK_TRANSFER_ID: CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("data_chunk_transfer_id"),
	BUFFER_OFFSET:          CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("buffer_offset"),
	CHUNK_COUNT:            CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("chunk_count"),
	CHANNEL_ID:             CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("channel_id"),
	EMULATED_TX_COMPONENT:  CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("emulated_tx_component"),
	TRANSMIT_TYPE:          CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("transmit_type"),
	CHUNK_SIZE_BYTES:       CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("chunk_size_bytes"),
	PAYLOAD_BYTES:          CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("payload_bytes"),
	START_MS:               CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("start_ms"),
	END_MS:                 CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("end_ms"),
	COMPLETION_TIME_MS:     CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum("completion_time_ms"),
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) ColumnNames() []CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum {
	items := []CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned.
// SetColumnNames sets the []string value in the CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest object
func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) SetColumnNames(value []CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequestColumnNamesEnum) CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest {

	items := []otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.CollectiveCommunicationsSingleCollectiveDataChunkMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsSingleCollectiveDataChunkMetricsRequest) setDefault() {

}
