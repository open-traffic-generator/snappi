package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv4BidirRpMetric *****
type pimIpv4BidirRpMetric struct {
	validation
	obj          *otg.PimIpv4BidirRpMetric
	marshaller   marshalPimIpv4BidirRpMetric
	unMarshaller unMarshalPimIpv4BidirRpMetric
}

func NewPimIpv4BidirRpMetric() PimIpv4BidirRpMetric {
	obj := pimIpv4BidirRpMetric{obj: &otg.PimIpv4BidirRpMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv4BidirRpMetric) msg() *otg.PimIpv4BidirRpMetric {
	return obj.obj
}

func (obj *pimIpv4BidirRpMetric) setMsg(msg *otg.PimIpv4BidirRpMetric) PimIpv4BidirRpMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv4BidirRpMetric struct {
	obj *pimIpv4BidirRpMetric
}

type marshalPimIpv4BidirRpMetric interface {
	// ToProto marshals PimIpv4BidirRpMetric to protobuf object *otg.PimIpv4BidirRpMetric
	ToProto() (*otg.PimIpv4BidirRpMetric, error)
	// ToPbText marshals PimIpv4BidirRpMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv4BidirRpMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv4BidirRpMetric to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv4BidirRpMetric struct {
	obj *pimIpv4BidirRpMetric
}

type unMarshalPimIpv4BidirRpMetric interface {
	// FromProto unmarshals PimIpv4BidirRpMetric from protobuf object *otg.PimIpv4BidirRpMetric
	FromProto(msg *otg.PimIpv4BidirRpMetric) (PimIpv4BidirRpMetric, error)
	// FromPbText unmarshals PimIpv4BidirRpMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv4BidirRpMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv4BidirRpMetric from JSON text
	FromJson(value string) error
}

func (obj *pimIpv4BidirRpMetric) Marshal() marshalPimIpv4BidirRpMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv4BidirRpMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv4BidirRpMetric) Unmarshal() unMarshalPimIpv4BidirRpMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv4BidirRpMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv4BidirRpMetric) ToProto() (*otg.PimIpv4BidirRpMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv4BidirRpMetric) FromProto(msg *otg.PimIpv4BidirRpMetric) (PimIpv4BidirRpMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv4BidirRpMetric) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv4BidirRpMetric) FromPbText(value string) error {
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

func (m *marshalpimIpv4BidirRpMetric) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv4BidirRpMetric) FromYaml(value string) error {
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

func (m *marshalpimIpv4BidirRpMetric) ToJson() (string, error) {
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

func (m *unMarshalpimIpv4BidirRpMetric) FromJson(value string) error {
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

func (obj *pimIpv4BidirRpMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv4BidirRpMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv4BidirRpMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv4BidirRpMetric) Clone() (PimIpv4BidirRpMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv4BidirRpMetric()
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

// PimIpv4BidirRpMetric is the metric of this router to one BIDIR RP Address (RFC 5015 Section 3.5), used in its DF Offer messages on the interface.
type PimIpv4BidirRpMetric interface {
	Validation
	// msg marshals PimIpv4BidirRpMetric to protobuf object *otg.PimIpv4BidirRpMetric
	// and doesn't set defaults
	msg() *otg.PimIpv4BidirRpMetric
	// setMsg unmarshals PimIpv4BidirRpMetric from protobuf object *otg.PimIpv4BidirRpMetric
	// and doesn't set defaults
	setMsg(*otg.PimIpv4BidirRpMetric) PimIpv4BidirRpMetric
	// provides marshal interface
	Marshal() marshalPimIpv4BidirRpMetric
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv4BidirRpMetric
	// validate validates PimIpv4BidirRpMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv4BidirRpMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// RpAddress returns string, set in PimIpv4BidirRpMetric.
	RpAddress() string
	// SetRpAddress assigns string provided by user to PimIpv4BidirRpMetric
	SetRpAddress(value string) PimIpv4BidirRpMetric
	// MetricPreference returns uint32, set in PimIpv4BidirRpMetric.
	MetricPreference() uint32
	// SetMetricPreference assigns uint32 provided by user to PimIpv4BidirRpMetric
	SetMetricPreference(value uint32) PimIpv4BidirRpMetric
	// HasMetricPreference checks if MetricPreference has been set in PimIpv4BidirRpMetric
	HasMetricPreference() bool
	// Metric returns uint32, set in PimIpv4BidirRpMetric.
	Metric() uint32
	// SetMetric assigns uint32 provided by user to PimIpv4BidirRpMetric
	SetMetric(value uint32) PimIpv4BidirRpMetric
	// HasMetric checks if Metric has been set in PimIpv4BidirRpMetric
	HasMetric() bool
}

// The RP Address (RPA) whose DF election this metric applies to. It is a key, not new configuration: the set of RPAs a router runs a DF election for follows from the RP addresses already given in the join_prune_ranges and source_ranges of this router, and this entry sets the metric this router offers for one of them. An implementation should report an rp_address that matches no RPA of this router, and should use its own route metric for an RPA that has no entry here.
// RpAddress returns a string
func (obj *pimIpv4BidirRpMetric) RpAddress() string {

	return *obj.obj.RpAddress

}

// The RP Address (RPA) whose DF election this metric applies to. It is a key, not new configuration: the set of RPAs a router runs a DF election for follows from the RP addresses already given in the join_prune_ranges and source_ranges of this router, and this entry sets the metric this router offers for one of them. An implementation should report an rp_address that matches no RPA of this router, and should use its own route metric for an RPA that has no entry here.
// SetRpAddress sets the string value in the PimIpv4BidirRpMetric object
func (obj *pimIpv4BidirRpMetric) SetRpAddress(value string) PimIpv4BidirRpMetric {

	obj.obj.RpAddress = &value
	return obj
}

// The Sender Metric Preference, the administrative preference of the unicast routing protocol that supplied the route to the RPA. It is a 32-bit field (RFC 5015 Section 3.7.1) and the lowest value wins. Note this is not the Assert message's Metric Preference, which is 31 bits because its top bit is the RPT flag (RFC 7761 Section 4.9.6). RFC 5015 states no default; the maximum is used so that a configured RP metric loses to any real route unless it is lowered.
// MetricPreference returns a uint32
func (obj *pimIpv4BidirRpMetric) MetricPreference() uint32 {

	return *obj.obj.MetricPreference

}

// The Sender Metric Preference, the administrative preference of the unicast routing protocol that supplied the route to the RPA. It is a 32-bit field (RFC 5015 Section 3.7.1) and the lowest value wins. Note this is not the Assert message's Metric Preference, which is 31 bits because its top bit is the RPT flag (RFC 7761 Section 4.9.6). RFC 5015 states no default; the maximum is used so that a configured RP metric loses to any real route unless it is lowered.
// MetricPreference returns a uint32
func (obj *pimIpv4BidirRpMetric) HasMetricPreference() bool {
	return obj.obj.MetricPreference != nil
}

// The Sender Metric Preference, the administrative preference of the unicast routing protocol that supplied the route to the RPA. It is a 32-bit field (RFC 5015 Section 3.7.1) and the lowest value wins. Note this is not the Assert message's Metric Preference, which is 31 bits because its top bit is the RPT flag (RFC 7761 Section 4.9.6). RFC 5015 states no default; the maximum is used so that a configured RP metric loses to any real route unless it is lowered.
// SetMetricPreference sets the uint32 value in the PimIpv4BidirRpMetric object
func (obj *pimIpv4BidirRpMetric) SetMetricPreference(value uint32) PimIpv4BidirRpMetric {

	obj.obj.MetricPreference = &value
	return obj
}

// The Sender Metric, the unicast route metric to the RPA (RFC 5015 Section 3.7.1). The lowest value wins.
// Metric returns a uint32
func (obj *pimIpv4BidirRpMetric) Metric() uint32 {

	return *obj.obj.Metric

}

// The Sender Metric, the unicast route metric to the RPA (RFC 5015 Section 3.7.1). The lowest value wins.
// Metric returns a uint32
func (obj *pimIpv4BidirRpMetric) HasMetric() bool {
	return obj.obj.Metric != nil
}

// The Sender Metric, the unicast route metric to the RPA (RFC 5015 Section 3.7.1). The lowest value wins.
// SetMetric sets the uint32 value in the PimIpv4BidirRpMetric object
func (obj *pimIpv4BidirRpMetric) SetMetric(value uint32) PimIpv4BidirRpMetric {

	obj.obj.Metric = &value
	return obj
}

func (obj *pimIpv4BidirRpMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// RpAddress is required
	if obj.obj.RpAddress == nil {
		vObj.validationErrors = append(vObj.validationErrors, "RpAddress is required field on interface PimIpv4BidirRpMetric")
	}
	if obj.obj.RpAddress != nil {

		err := obj.validateIpv4(obj.RpAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv4BidirRpMetric.RpAddress"))
		}

	}

}

func (obj *pimIpv4BidirRpMetric) setDefault() {
	if obj.obj.MetricPreference == nil {
		obj.SetMetricPreference(4294967295)
	}
	if obj.obj.Metric == nil {
		obj.SetMetric(4294967295)
	}

}
