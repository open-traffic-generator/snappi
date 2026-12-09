package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectivePortsMetricsRequest *****
type collectiveCommunicationsSingleCollectivePortsMetricsRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest
	marshaller   marshalCollectiveCommunicationsSingleCollectivePortsMetricsRequest
	unMarshaller unMarshalCollectiveCommunicationsSingleCollectivePortsMetricsRequest
}

func NewCollectiveCommunicationsSingleCollectivePortsMetricsRequest() CollectiveCommunicationsSingleCollectivePortsMetricsRequest {
	obj := collectiveCommunicationsSingleCollectivePortsMetricsRequest{obj: &otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetricsRequest) msg() *otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest) CollectiveCommunicationsSingleCollectivePortsMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectivePortsMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectivePortsMetricsRequest
}

type marshalCollectiveCommunicationsSingleCollectivePortsMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectivePortsMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectivePortsMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectivePortsMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectivePortsMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectivePortsMetricsRequest struct {
	obj *collectiveCommunicationsSingleCollectivePortsMetricsRequest
}

type unMarshalCollectiveCommunicationsSingleCollectivePortsMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectivePortsMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest) (CollectiveCommunicationsSingleCollectivePortsMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectivePortsMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectivePortsMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectivePortsMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetricsRequest) Marshal() marshalCollectiveCommunicationsSingleCollectivePortsMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectivePortsMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectivePortsMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectivePortsMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectivePortsMetricsRequest) ToProto() (*otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectivePortsMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest) (CollectiveCommunicationsSingleCollectivePortsMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectivePortsMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectivePortsMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectivePortsMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectivePortsMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectivePortsMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectivePortsMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectivePortsMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetricsRequest) Clone() (CollectiveCommunicationsSingleCollectivePortsMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectivePortsMetricsRequest()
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

// CollectiveCommunicationsSingleCollectivePortsMetricsRequest is request for port metrics. Contains byte, frame, and congestion packet counts for each port.
type CollectiveCommunicationsSingleCollectivePortsMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectivePortsMetricsRequest to protobuf object *otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsSingleCollectivePortsMetricsRequest from protobuf object *otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest) CollectiveCommunicationsSingleCollectivePortsMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectivePortsMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectivePortsMetricsRequest
	// validate validates CollectiveCommunicationsSingleCollectivePortsMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectivePortsMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum, set in CollectiveCommunicationsSingleCollectivePortsMetricsRequest
	ColumnNames() []CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum provided by user to CollectiveCommunicationsSingleCollectivePortsMetricsRequest
	SetColumnNames(value []CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum) CollectiveCommunicationsSingleCollectivePortsMetricsRequest
}

type CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on CollectiveCommunicationsSingleCollectivePortsMetricsRequest
var CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNames = struct {
	NAME                          CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	LOCATION                      CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	RANKS                         CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	SPEED                         CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	FRAMES_TX                     CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	FRAMES_RX                     CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	BYTES_TX                      CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	BYTES_RX                      CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	PAUSE_FRAMES_RX               CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	ECN_CE_RX                     CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	CNP_TX                        CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	CNP_RX                        CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	CRC_ERRORS                    CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	ROCE_V2_QPS_CONFIGURED        CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	ROCE_V2_QPS_READY             CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	ROCE_V2_DATA_FRAMES_TX        CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	ROCE_V2_DATA_FRAMES_RX        CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	ROCE_V2_ACK_TX                CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	ROCE_V2_ACK_RX                CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	ROCE_V2_NACK_TX               CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	ROCE_V2_NACK_RX               CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	ROCE_V2_FRAME_SEQUENCE_ERRORS CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
	FRAMES_RETX                   CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum
}{
	NAME:                          CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("name"),
	LOCATION:                      CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("location"),
	RANKS:                         CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("ranks"),
	SPEED:                         CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("speed"),
	FRAMES_TX:                     CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("frames_tx"),
	FRAMES_RX:                     CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("frames_rx"),
	BYTES_TX:                      CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("bytes_tx"),
	BYTES_RX:                      CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("bytes_rx"),
	PAUSE_FRAMES_RX:               CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("pause_frames_rx"),
	ECN_CE_RX:                     CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("ecn_ce_rx"),
	CNP_TX:                        CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("cnp_tx"),
	CNP_RX:                        CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("cnp_rx"),
	CRC_ERRORS:                    CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("crc_errors"),
	ROCE_V2_QPS_CONFIGURED:        CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("roce_v2_qps_configured"),
	ROCE_V2_QPS_READY:             CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("roce_v2_qps_ready"),
	ROCE_V2_DATA_FRAMES_TX:        CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("roce_v2_data_frames_tx"),
	ROCE_V2_DATA_FRAMES_RX:        CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("roce_v2_data_frames_rx"),
	ROCE_V2_ACK_TX:                CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("roce_v2_ack_tx"),
	ROCE_V2_ACK_RX:                CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("roce_v2_ack_rx"),
	ROCE_V2_NACK_TX:               CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("roce_v2_nack_tx"),
	ROCE_V2_NACK_RX:               CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("roce_v2_nack_rx"),
	ROCE_V2_FRAME_SEQUENCE_ERRORS: CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("roce_v2_frame_sequence_errors"),
	FRAMES_RETX:                   CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum("frames_retx"),
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetricsRequest) ColumnNames() []CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum {
	items := []CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned.
// SetColumnNames sets the []string value in the CollectiveCommunicationsSingleCollectivePortsMetricsRequest object
func (obj *collectiveCommunicationsSingleCollectivePortsMetricsRequest) SetColumnNames(value []CollectiveCommunicationsSingleCollectivePortsMetricsRequestColumnNamesEnum) CollectiveCommunicationsSingleCollectivePortsMetricsRequest {

	items := []otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.CollectiveCommunicationsSingleCollectivePortsMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsSingleCollectivePortsMetricsRequest) setDefault() {

}
