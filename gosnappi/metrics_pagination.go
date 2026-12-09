package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** MetricsPagination *****
type metricsPagination struct {
	validation
	obj          *otg.MetricsPagination
	marshaller   marshalMetricsPagination
	unMarshaller unMarshalMetricsPagination
}

func NewMetricsPagination() MetricsPagination {
	obj := metricsPagination{obj: &otg.MetricsPagination{}}
	obj.setDefault()
	return &obj
}

func (obj *metricsPagination) msg() *otg.MetricsPagination {
	return obj.obj
}

func (obj *metricsPagination) setMsg(msg *otg.MetricsPagination) MetricsPagination {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalmetricsPagination struct {
	obj *metricsPagination
}

type marshalMetricsPagination interface {
	// ToProto marshals MetricsPagination to protobuf object *otg.MetricsPagination
	ToProto() (*otg.MetricsPagination, error)
	// ToPbText marshals MetricsPagination to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals MetricsPagination to YAML text
	ToYaml() (string, error)
	// ToJson marshals MetricsPagination to JSON text
	ToJson() (string, error)
}

type unMarshalmetricsPagination struct {
	obj *metricsPagination
}

type unMarshalMetricsPagination interface {
	// FromProto unmarshals MetricsPagination from protobuf object *otg.MetricsPagination
	FromProto(msg *otg.MetricsPagination) (MetricsPagination, error)
	// FromPbText unmarshals MetricsPagination from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals MetricsPagination from YAML text
	FromYaml(value string) error
	// FromJson unmarshals MetricsPagination from JSON text
	FromJson(value string) error
}

func (obj *metricsPagination) Marshal() marshalMetricsPagination {
	if obj.marshaller == nil {
		obj.marshaller = &marshalmetricsPagination{obj: obj}
	}
	return obj.marshaller
}

func (obj *metricsPagination) Unmarshal() unMarshalMetricsPagination {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalmetricsPagination{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalmetricsPagination) ToProto() (*otg.MetricsPagination, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalmetricsPagination) FromProto(msg *otg.MetricsPagination) (MetricsPagination, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalmetricsPagination) ToPbText() (string, error) {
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

func (m *unMarshalmetricsPagination) FromPbText(value string) error {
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

func (m *marshalmetricsPagination) ToYaml() (string, error) {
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

func (m *unMarshalmetricsPagination) FromYaml(value string) error {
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

func (m *marshalmetricsPagination) ToJson() (string, error) {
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

func (m *unMarshalmetricsPagination) FromJson(value string) error {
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

func (obj *metricsPagination) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *metricsPagination) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *metricsPagination) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *metricsPagination) Clone() (MetricsPagination, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewMetricsPagination()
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

// MetricsPagination is controls which slice of result rows is returned for a metrics request. If omitted, all rows are returned. A row is one entry of the metrics  list selected by the request's choice. The order of rows is deterministic  by index. An implementation that does not support pagination returns an  error when this object is provided.
type MetricsPagination interface {
	Validation
	// msg marshals MetricsPagination to protobuf object *otg.MetricsPagination
	// and doesn't set defaults
	msg() *otg.MetricsPagination
	// setMsg unmarshals MetricsPagination from protobuf object *otg.MetricsPagination
	// and doesn't set defaults
	setMsg(*otg.MetricsPagination) MetricsPagination
	// provides marshal interface
	Marshal() marshalMetricsPagination
	// provides unmarshal interface
	Unmarshal() unMarshalMetricsPagination
	// validate validates MetricsPagination
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (MetricsPagination, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint32, set in MetricsPagination.
	Start() uint32
	// SetStart assigns uint32 provided by user to MetricsPagination
	SetStart(value uint32) MetricsPagination
	// HasStart checks if Start has been set in MetricsPagination
	HasStart() bool
	// Count returns uint32, set in MetricsPagination.
	Count() uint32
	// SetCount assigns uint32 provided by user to MetricsPagination
	SetCount(value uint32) MetricsPagination
}

// Zero-based index of the first row to return from the full result set.
// Start returns a uint32
func (obj *metricsPagination) Start() uint32 {

	return *obj.obj.Start

}

// Zero-based index of the first row to return from the full result set.
// Start returns a uint32
func (obj *metricsPagination) HasStart() bool {
	return obj.obj.Start != nil
}

// Zero-based index of the first row to return from the full result set.
// SetStart sets the uint32 value in the MetricsPagination object
func (obj *metricsPagination) SetStart(value uint32) MetricsPagination {

	obj.obj.Start = &value
	return obj
}

// Maximum number of rows to return starting at `start`.
// Count returns a uint32
func (obj *metricsPagination) Count() uint32 {

	return *obj.obj.Count

}

// Maximum number of rows to return starting at `start`.
// SetCount sets the uint32 value in the MetricsPagination object
func (obj *metricsPagination) SetCount(value uint32) MetricsPagination {

	obj.obj.Count = &value
	return obj
}

func (obj *metricsPagination) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Count is required
	if obj.obj.Count == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Count is required field on interface MetricsPagination")
	}
	if obj.obj.Count != nil {

		if *obj.obj.Count < 1 || *obj.obj.Count > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= MetricsPagination.Count <= 4294967295 but Got %d", *obj.obj.Count))
		}

	}

}

func (obj *metricsPagination) setDefault() {
	if obj.obj.Start == nil {
		obj.SetStart(0)
	}

}
