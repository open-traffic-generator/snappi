package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** MetricsPaginationResponse *****
type metricsPaginationResponse struct {
	validation
	obj          *otg.MetricsPaginationResponse
	marshaller   marshalMetricsPaginationResponse
	unMarshaller unMarshalMetricsPaginationResponse
}

func NewMetricsPaginationResponse() MetricsPaginationResponse {
	obj := metricsPaginationResponse{obj: &otg.MetricsPaginationResponse{}}
	obj.setDefault()
	return &obj
}

func (obj *metricsPaginationResponse) msg() *otg.MetricsPaginationResponse {
	return obj.obj
}

func (obj *metricsPaginationResponse) setMsg(msg *otg.MetricsPaginationResponse) MetricsPaginationResponse {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalmetricsPaginationResponse struct {
	obj *metricsPaginationResponse
}

type marshalMetricsPaginationResponse interface {
	// ToProto marshals MetricsPaginationResponse to protobuf object *otg.MetricsPaginationResponse
	ToProto() (*otg.MetricsPaginationResponse, error)
	// ToPbText marshals MetricsPaginationResponse to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals MetricsPaginationResponse to YAML text
	ToYaml() (string, error)
	// ToJson marshals MetricsPaginationResponse to JSON text
	ToJson() (string, error)
}

type unMarshalmetricsPaginationResponse struct {
	obj *metricsPaginationResponse
}

type unMarshalMetricsPaginationResponse interface {
	// FromProto unmarshals MetricsPaginationResponse from protobuf object *otg.MetricsPaginationResponse
	FromProto(msg *otg.MetricsPaginationResponse) (MetricsPaginationResponse, error)
	// FromPbText unmarshals MetricsPaginationResponse from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals MetricsPaginationResponse from YAML text
	FromYaml(value string) error
	// FromJson unmarshals MetricsPaginationResponse from JSON text
	FromJson(value string) error
}

func (obj *metricsPaginationResponse) Marshal() marshalMetricsPaginationResponse {
	if obj.marshaller == nil {
		obj.marshaller = &marshalmetricsPaginationResponse{obj: obj}
	}
	return obj.marshaller
}

func (obj *metricsPaginationResponse) Unmarshal() unMarshalMetricsPaginationResponse {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalmetricsPaginationResponse{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalmetricsPaginationResponse) ToProto() (*otg.MetricsPaginationResponse, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalmetricsPaginationResponse) FromProto(msg *otg.MetricsPaginationResponse) (MetricsPaginationResponse, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalmetricsPaginationResponse) ToPbText() (string, error) {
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

func (m *unMarshalmetricsPaginationResponse) FromPbText(value string) error {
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

func (m *marshalmetricsPaginationResponse) ToYaml() (string, error) {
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

func (m *unMarshalmetricsPaginationResponse) FromYaml(value string) error {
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

func (m *marshalmetricsPaginationResponse) ToJson() (string, error) {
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

func (m *unMarshalmetricsPaginationResponse) FromJson(value string) error {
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

func (obj *metricsPaginationResponse) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *metricsPaginationResponse) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *metricsPaginationResponse) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *metricsPaginationResponse) Clone() (MetricsPaginationResponse, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewMetricsPaginationResponse()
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

// MetricsPaginationResponse is metadata describing the rows returned for a metrics request and how they relate to the full result set.
type MetricsPaginationResponse interface {
	Validation
	// msg marshals MetricsPaginationResponse to protobuf object *otg.MetricsPaginationResponse
	// and doesn't set defaults
	msg() *otg.MetricsPaginationResponse
	// setMsg unmarshals MetricsPaginationResponse from protobuf object *otg.MetricsPaginationResponse
	// and doesn't set defaults
	setMsg(*otg.MetricsPaginationResponse) MetricsPaginationResponse
	// provides marshal interface
	Marshal() marshalMetricsPaginationResponse
	// provides unmarshal interface
	Unmarshal() unMarshalMetricsPaginationResponse
	// validate validates MetricsPaginationResponse
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (MetricsPaginationResponse, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// NumberOfRowsReturned returns uint32, set in MetricsPaginationResponse.
	NumberOfRowsReturned() uint32
	// SetNumberOfRowsReturned assigns uint32 provided by user to MetricsPaginationResponse
	SetNumberOfRowsReturned(value uint32) MetricsPaginationResponse
	// TotalRows returns uint32, set in MetricsPaginationResponse.
	TotalRows() uint32
	// SetTotalRows assigns uint32 provided by user to MetricsPaginationResponse
	SetTotalRows(value uint32) MetricsPaginationResponse
	// StartIndex returns uint32, set in MetricsPaginationResponse.
	StartIndex() uint32
	// SetStartIndex assigns uint32 provided by user to MetricsPaginationResponse
	SetStartIndex(value uint32) MetricsPaginationResponse
}

// The number of rows returned in this response.
// NumberOfRowsReturned returns a uint32
func (obj *metricsPaginationResponse) NumberOfRowsReturned() uint32 {

	return *obj.obj.NumberOfRowsReturned

}

// The number of rows returned in this response.
// SetNumberOfRowsReturned sets the uint32 value in the MetricsPaginationResponse object
func (obj *metricsPaginationResponse) SetNumberOfRowsReturned(value uint32) MetricsPaginationResponse {

	obj.obj.NumberOfRowsReturned = &value
	return obj
}

// The total number of rows available for the request across all pages, before pagination is applied.
// TotalRows returns a uint32
func (obj *metricsPaginationResponse) TotalRows() uint32 {

	return *obj.obj.TotalRows

}

// The total number of rows available for the request across all pages, before pagination is applied.
// SetTotalRows sets the uint32 value in the MetricsPaginationResponse object
func (obj *metricsPaginationResponse) SetTotalRows(value uint32) MetricsPaginationResponse {

	obj.obj.TotalRows = &value
	return obj
}

// The zero-based index of the first returned row within the full result set.
// StartIndex returns a uint32
func (obj *metricsPaginationResponse) StartIndex() uint32 {

	return *obj.obj.StartIndex

}

// The zero-based index of the first returned row within the full result set.
// SetStartIndex sets the uint32 value in the MetricsPaginationResponse object
func (obj *metricsPaginationResponse) SetStartIndex(value uint32) MetricsPaginationResponse {

	obj.obj.StartIndex = &value
	return obj
}

func (obj *metricsPaginationResponse) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// NumberOfRowsReturned is required
	if obj.obj.NumberOfRowsReturned == nil {
		vObj.validationErrors = append(vObj.validationErrors, "NumberOfRowsReturned is required field on interface MetricsPaginationResponse")
	}

	// TotalRows is required
	if obj.obj.TotalRows == nil {
		vObj.validationErrors = append(vObj.validationErrors, "TotalRows is required field on interface MetricsPaginationResponse")
	}

	// StartIndex is required
	if obj.obj.StartIndex == nil {
		vObj.validationErrors = append(vObj.validationErrors, "StartIndex is required field on interface MetricsPaginationResponse")
	}
}

func (obj *metricsPaginationResponse) setDefault() {

}
