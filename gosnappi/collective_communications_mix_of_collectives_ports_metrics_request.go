package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest *****
type collectiveCommunicationsMixOfCollectivesPortsMetricsRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
}

func NewCollectiveCommunicationsMixOfCollectivesPortsMetricsRequest() CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest {
	obj := collectiveCommunicationsMixOfCollectivesPortsMetricsRequest{obj: &otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetricsRequest) msg() *otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetricsRequest) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest) CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesPortsMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesPortsMetricsRequest
}

type marshalCollectiveCommunicationsMixOfCollectivesPortsMetricsRequest interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesPortsMetricsRequest struct {
	obj *collectiveCommunicationsMixOfCollectivesPortsMetricsRequest
}

type unMarshalCollectiveCommunicationsMixOfCollectivesPortsMetricsRequest interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest) (CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetricsRequest) Marshal() marshalCollectiveCommunicationsMixOfCollectivesPortsMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesPortsMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetricsRequest) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesPortsMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesPortsMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesPortsMetricsRequest) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesPortsMetricsRequest) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest) (CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesPortsMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesPortsMetricsRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesPortsMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesPortsMetricsRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesPortsMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesPortsMetricsRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetricsRequest) Clone() (CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesPortsMetricsRequest()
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

// CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest is request for port metrics. Contains byte, frame, and congestion packet counts for each port.
type CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest) CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
	// validate validates CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum, set in CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
	ColumnNames() []CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
	SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
}

type CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest
var CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNames = struct {
	NAME                          CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	LOCATION                      CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	RANKS                         CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	SPEED                         CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	FRAMES_TX                     CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	FRAMES_RX                     CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	BYTES_TX                      CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	BYTES_RX                      CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	PAUSE_FRAMES_RX               CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	ECN_CE_RX                     CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	CNP_TX                        CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	CNP_RX                        CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	CRC_ERRORS                    CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	ROCE_V2_QPS_CONFIGURED        CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	ROCE_V2_QPS_READY             CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	ROCE_V2_DATA_FRAMES_TX        CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	ROCE_V2_DATA_FRAMES_RX        CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	ROCE_V2_ACK_TX                CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	ROCE_V2_ACK_RX                CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	ROCE_V2_NACK_TX               CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	ROCE_V2_NACK_RX               CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	ROCE_V2_FRAME_SEQUENCE_ERRORS CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
	FRAMES_RETX                   CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum
}{
	NAME:                          CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("name"),
	LOCATION:                      CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("location"),
	RANKS:                         CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("ranks"),
	SPEED:                         CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("speed"),
	FRAMES_TX:                     CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("frames_tx"),
	FRAMES_RX:                     CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("frames_rx"),
	BYTES_TX:                      CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("bytes_tx"),
	BYTES_RX:                      CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("bytes_rx"),
	PAUSE_FRAMES_RX:               CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("pause_frames_rx"),
	ECN_CE_RX:                     CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("ecn_ce_rx"),
	CNP_TX:                        CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("cnp_tx"),
	CNP_RX:                        CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("cnp_rx"),
	CRC_ERRORS:                    CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("crc_errors"),
	ROCE_V2_QPS_CONFIGURED:        CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("roce_v2_qps_configured"),
	ROCE_V2_QPS_READY:             CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("roce_v2_qps_ready"),
	ROCE_V2_DATA_FRAMES_TX:        CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("roce_v2_data_frames_tx"),
	ROCE_V2_DATA_FRAMES_RX:        CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("roce_v2_data_frames_rx"),
	ROCE_V2_ACK_TX:                CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("roce_v2_ack_tx"),
	ROCE_V2_ACK_RX:                CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("roce_v2_ack_rx"),
	ROCE_V2_NACK_TX:               CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("roce_v2_nack_tx"),
	ROCE_V2_NACK_RX:               CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("roce_v2_nack_rx"),
	ROCE_V2_FRAME_SEQUENCE_ERRORS: CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("roce_v2_frame_sequence_errors"),
	FRAMES_RETX:                   CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum("frames_retx"),
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetricsRequest) ColumnNames() []CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum {
	items := []CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned.
// SetColumnNames sets the []string value in the CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetricsRequest) SetColumnNames(value []CollectiveCommunicationsMixOfCollectivesPortsMetricsRequestColumnNamesEnum) CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest {

	items := []otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.CollectiveCommunicationsMixOfCollectivesPortsMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetricsRequest) setDefault() {

}
