package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectiveQpMetricsRequest *****
type collectiveCommunicationsSingleCollectiveQpMetricsRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest
	marshaller   marshalCollectiveCommunicationsSingleCollectiveQpMetricsRequest
	unMarshaller unMarshalCollectiveCommunicationsSingleCollectiveQpMetricsRequest
}

func NewCollectiveCommunicationsSingleCollectiveQpMetricsRequest() CollectiveCommunicationsSingleCollectiveQpMetricsRequest {
	obj := collectiveCommunicationsSingleCollectiveQpMetricsRequest{obj: &otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetricsRequest) msg() *otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest) CollectiveCommunicationsSingleCollectiveQpMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectiveQpMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectiveQpMetricsRequest
}

type marshalCollectiveCommunicationsSingleCollectiveQpMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectiveQpMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectiveQpMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectiveQpMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectiveQpMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectiveQpMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectiveQpMetricsRequest
}

type unMarshalCollectiveCommunicationsSingleCollectiveQpMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectiveQpMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest) (CollectiveCommunicationsSingleCollectiveQpMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectiveQpMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectiveQpMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectiveQpMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetricsRequest) Marshal() marshalCollectiveCommunicationsSingleCollectiveQpMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectiveQpMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveQpMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectiveQpMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectiveQpMetricsRequest) ToProto() (*otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectiveQpMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest) (CollectiveCommunicationsSingleCollectiveQpMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectiveQpMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveQpMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveQpMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveQpMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectiveQpMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectiveQpMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectiveQpMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetricsRequest) Clone() (CollectiveCommunicationsSingleCollectiveQpMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectiveQpMetricsRequest()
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

// CollectiveCommunicationsSingleCollectiveQpMetricsRequest is request for queue-pair (QP) metrics. Contains detailed message statistics for each queue-pair used in the collective.
type CollectiveCommunicationsSingleCollectiveQpMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectiveQpMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsSingleCollectiveQpMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest) CollectiveCommunicationsSingleCollectiveQpMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectiveQpMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectiveQpMetricsRequest
	// validate validates CollectiveCommunicationsSingleCollectiveQpMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectiveQpMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum, set in CollectiveCommunicationsSingleCollectiveQpMetricsRequest
	ColumnNames() []CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum provided by user to CollectiveCommunicationsSingleCollectiveQpMetricsRequest
	SetColumnNames(value []CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum) CollectiveCommunicationsSingleCollectiveQpMetricsRequest
}

type CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on CollectiveCommunicationsSingleCollectiveQpMetricsRequest
var CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNames = struct {
	DATA_SIZE_BYTES   CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	COLLECTIVE        CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	SOURCE_RANK       CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	DESTINATION_RANK  CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	SOURCE_QP_ID      CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	DESTINATION_QP_ID CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	MESSAGES_SENT     CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	MESSAGES_RECEIVED CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	MESSAGES_FAILED   CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	BYTES_TX          CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	BYTES_RX          CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	FRAMES_TX         CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	FRAMES_RX         CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	FRAMES_DELTA      CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	FRAMES_SEQ_ERROR  CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	FRAMES_RETX       CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	ACK_TX            CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	ACK_RX            CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	NACK_TX           CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	NACK_RX           CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	NACK_RNR_RX       CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	REORDERED_RX      CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	DUPLICATE_RX      CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	ECN_CE_RX         CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	CNP_TX            CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	CNP_RX            CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	MIN_LATENCY_NS    CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	MAX_LATENCY_NS    CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
	AVG_LATENCY_NS    CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum
}{
	DATA_SIZE_BYTES:   CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("data_size_bytes"),
	COLLECTIVE:        CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("collective"),
	SOURCE_RANK:       CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("source_rank"),
	DESTINATION_RANK:  CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("destination_rank"),
	SOURCE_QP_ID:      CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("source_qp_id"),
	DESTINATION_QP_ID: CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("destination_qp_id"),
	MESSAGES_SENT:     CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("messages_sent"),
	MESSAGES_RECEIVED: CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("messages_received"),
	MESSAGES_FAILED:   CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("messages_failed"),
	BYTES_TX:          CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("bytes_tx"),
	BYTES_RX:          CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("bytes_rx"),
	FRAMES_TX:         CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("frames_tx"),
	FRAMES_RX:         CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("frames_rx"),
	FRAMES_DELTA:      CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("frames_delta"),
	FRAMES_SEQ_ERROR:  CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("frames_seq_error"),
	FRAMES_RETX:       CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("frames_retx"),
	ACK_TX:            CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("ack_tx"),
	ACK_RX:            CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("ack_rx"),
	NACK_TX:           CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("nack_tx"),
	NACK_RX:           CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("nack_rx"),
	NACK_RNR_RX:       CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("nack_rnr_rx"),
	REORDERED_RX:      CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("reordered_rx"),
	DUPLICATE_RX:      CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("duplicate_rx"),
	ECN_CE_RX:         CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("ecn_ce_rx"),
	CNP_TX:            CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("cnp_tx"),
	CNP_RX:            CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("cnp_rx"),
	MIN_LATENCY_NS:    CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("min_latency_ns"),
	MAX_LATENCY_NS:    CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("max_latency_ns"),
	AVG_LATENCY_NS:    CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum("avg_latency_ns"),
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetricsRequest) ColumnNames() []CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum {
	items := []CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned.
// SetColumnNames sets the []string value in the CollectiveCommunicationsSingleCollectiveQpMetricsRequest object
func (obj *collectiveCommunicationsSingleCollectiveQpMetricsRequest) SetColumnNames(value []CollectiveCommunicationsSingleCollectiveQpMetricsRequestColumnNamesEnum) CollectiveCommunicationsSingleCollectiveQpMetricsRequest {

	items := []otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.CollectiveCommunicationsSingleCollectiveQpMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *collectiveCommunicationsSingleCollectiveQpMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsSingleCollectiveQpMetricsRequest) setDefault() {

}
