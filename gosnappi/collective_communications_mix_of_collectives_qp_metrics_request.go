package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesQpMetricsRequest *****
type collectiveCommunicationsMixOfCollectivesQpMetricsRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesQpMetricsRequest
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesQpMetricsRequest
}

func NewCollectiveCommunicationsMixOfCollectivesQpMetricsRequest() CollectiveCommunicationsMixOfCollectivesQpMetricsRequest {
	obj := collectiveCommunicationsMixOfCollectivesQpMetricsRequest{obj: &otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetricsRequest) msg() *otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest) CollectiveCommunicationsMixOfCollectivesQpMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesQpMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesQpMetricsRequest
}

type marshalCollectiveCommunicationsMixOfCollectivesQpMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesQpMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesQpMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesQpMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesQpMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesQpMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesQpMetricsRequest
}

type unMarshalCollectiveCommunicationsMixOfCollectivesQpMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesQpMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest) (CollectiveCommunicationsMixOfCollectivesQpMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesQpMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesQpMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesQpMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetricsRequest) Marshal() marshalCollectiveCommunicationsMixOfCollectivesQpMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesQpMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesQpMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesQpMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesQpMetricsRequest) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesQpMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest) (CollectiveCommunicationsMixOfCollectivesQpMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesQpMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesQpMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesQpMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesQpMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesQpMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesQpMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesQpMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetricsRequest) Clone() (CollectiveCommunicationsMixOfCollectivesQpMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesQpMetricsRequest()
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

// CollectiveCommunicationsMixOfCollectivesQpMetricsRequest is request for queue-pair (QP) metrics. Contains detailed message statistics for each queue-pair used in the collective.
type CollectiveCommunicationsMixOfCollectivesQpMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesQpMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesQpMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest) CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesQpMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesQpMetricsRequest
	// validate validates CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesQpMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum, set in CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
	ColumnNames() []CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum provided by user to CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
	SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
}

type CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on CollectiveCommunicationsMixOfCollectivesQpMetricsRequest
var CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNames = struct {
	WORKLOAD_SET      CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	WORKLOAD          CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	OPERATION         CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	PROCESS_GROUP     CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	DATA_SIZE_BYTES   CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	COLLECTIVE        CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	SRC_QP_ID         CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	DST_QP_ID         CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	SOURCE_RANK       CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	DESTINATION_RANK  CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	MESSAGES_SENT     CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	MESSAGES_RECEIVED CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	MESSAGES_FAILED   CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	BYTES_TX          CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	BYTES_RX          CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	FRAMES_TX         CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	FRAMES_RX         CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	FRAMES_DELTA      CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	FRAMES_SEQ_ERROR  CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	FRAMES_RE_TX      CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	ACK_TX            CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	ACK_RX            CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	NACK_TX           CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	NACK_RX           CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	NACK_RNR_RX       CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	REORDERED_RX      CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	DUPLICATE_RX      CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	ECN_CE_RX         CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	CNP_TX            CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	CNP_RX            CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	MIN_LATENCY_NS    CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	AVG_LATENCY_NS    CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
	MAX_LATENCY_NS    CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum
}{
	WORKLOAD_SET:      CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("workload_set"),
	WORKLOAD:          CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("workload"),
	OPERATION:         CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("operation"),
	PROCESS_GROUP:     CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("process_group"),
	DATA_SIZE_BYTES:   CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("data_size_bytes"),
	COLLECTIVE:        CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("collective"),
	SRC_QP_ID:         CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("src_qp_id"),
	DST_QP_ID:         CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("dst_qp_id"),
	SOURCE_RANK:       CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("source_rank"),
	DESTINATION_RANK:  CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("destination_rank"),
	MESSAGES_SENT:     CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("messages_sent"),
	MESSAGES_RECEIVED: CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("messages_received"),
	MESSAGES_FAILED:   CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("messages_failed"),
	BYTES_TX:          CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("bytes_tx"),
	BYTES_RX:          CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("bytes_rx"),
	FRAMES_TX:         CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("frames_tx"),
	FRAMES_RX:         CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("frames_rx"),
	FRAMES_DELTA:      CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("frames_delta"),
	FRAMES_SEQ_ERROR:  CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("frames_seq_error"),
	FRAMES_RE_TX:      CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("frames_re_tx"),
	ACK_TX:            CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("ack_tx"),
	ACK_RX:            CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("ack_rx"),
	NACK_TX:           CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("nack_tx"),
	NACK_RX:           CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("nack_rx"),
	NACK_RNR_RX:       CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("nack_rnr_rx"),
	REORDERED_RX:      CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("reordered_rx"),
	DUPLICATE_RX:      CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("duplicate_rx"),
	ECN_CE_RX:         CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("ecn_ce_rx"),
	CNP_TX:            CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("cnp_tx"),
	CNP_RX:            CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("cnp_rx"),
	MIN_LATENCY_NS:    CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("min_latency_ns"),
	AVG_LATENCY_NS:    CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("avg_latency_ns"),
	MAX_LATENCY_NS:    CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum("max_latency_ns"),
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetricsRequest) ColumnNames() []CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum {
	items := []CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned.
// SetColumnNames sets the []string value in the CollectiveCommunicationsMixOfCollectivesQpMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesQpMetricsRequest) SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesQpMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesQpMetricsRequest {

	items := []otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.CollectiveCommunicationsMixOfCollectivesQpMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesQpMetricsRequest) setDefault() {

}
