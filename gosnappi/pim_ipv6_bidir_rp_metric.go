package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv6BidirRpMetric *****
type pimIpv6BidirRpMetric struct {
	validation
	obj          *otg.PimIpv6BidirRpMetric
	marshaller   marshalPimIpv6BidirRpMetric
	unMarshaller unMarshalPimIpv6BidirRpMetric
}

func NewPimIpv6BidirRpMetric() PimIpv6BidirRpMetric {
	obj := pimIpv6BidirRpMetric{obj: &otg.PimIpv6BidirRpMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv6BidirRpMetric) msg() *otg.PimIpv6BidirRpMetric {
	return obj.obj
}

func (obj *pimIpv6BidirRpMetric) setMsg(msg *otg.PimIpv6BidirRpMetric) PimIpv6BidirRpMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv6BidirRpMetric struct {
	obj *pimIpv6BidirRpMetric
}

type marshalPimIpv6BidirRpMetric interface {
	// ToProto marshals PimIpv6BidirRpMetric to protobuf object *otg.PimIpv6BidirRpMetric
	ToProto() (*otg.PimIpv6BidirRpMetric, error)
	// ToPbText marshals PimIpv6BidirRpMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv6BidirRpMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv6BidirRpMetric to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv6BidirRpMetric struct {
	obj *pimIpv6BidirRpMetric
}

type unMarshalPimIpv6BidirRpMetric interface {
	// FromProto unmarshals PimIpv6BidirRpMetric from protobuf object *otg.PimIpv6BidirRpMetric
	FromProto(msg *otg.PimIpv6BidirRpMetric) (PimIpv6BidirRpMetric, error)
	// FromPbText unmarshals PimIpv6BidirRpMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv6BidirRpMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv6BidirRpMetric from JSON text
	FromJson(value string) error
}

func (obj *pimIpv6BidirRpMetric) Marshal() marshalPimIpv6BidirRpMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv6BidirRpMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv6BidirRpMetric) Unmarshal() unMarshalPimIpv6BidirRpMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv6BidirRpMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv6BidirRpMetric) ToProto() (*otg.PimIpv6BidirRpMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv6BidirRpMetric) FromProto(msg *otg.PimIpv6BidirRpMetric) (PimIpv6BidirRpMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv6BidirRpMetric) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv6BidirRpMetric) FromPbText(value string) error {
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

func (m *marshalpimIpv6BidirRpMetric) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv6BidirRpMetric) FromYaml(value string) error {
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

func (m *marshalpimIpv6BidirRpMetric) ToJson() (string, error) {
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

func (m *unMarshalpimIpv6BidirRpMetric) FromJson(value string) error {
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

func (obj *pimIpv6BidirRpMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv6BidirRpMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv6BidirRpMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv6BidirRpMetric) Clone() (PimIpv6BidirRpMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv6BidirRpMetric()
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

// PimIpv6BidirRpMetric is the metric of this router to one BIDIR RP Address (RFC 5015 Section 3.5), used in its DF Offer messages on the interface.
type PimIpv6BidirRpMetric interface {
	Validation
	// msg marshals PimIpv6BidirRpMetric to protobuf object *otg.PimIpv6BidirRpMetric
	// and doesn't set defaults
	msg() *otg.PimIpv6BidirRpMetric
	// setMsg unmarshals PimIpv6BidirRpMetric from protobuf object *otg.PimIpv6BidirRpMetric
	// and doesn't set defaults
	setMsg(*otg.PimIpv6BidirRpMetric) PimIpv6BidirRpMetric
	// provides marshal interface
	Marshal() marshalPimIpv6BidirRpMetric
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv6BidirRpMetric
	// validate validates PimIpv6BidirRpMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv6BidirRpMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// RpAddress returns string, set in PimIpv6BidirRpMetric.
	RpAddress() string
	// SetRpAddress assigns string provided by user to PimIpv6BidirRpMetric
	SetRpAddress(value string) PimIpv6BidirRpMetric
	// MetricPreference returns uint32, set in PimIpv6BidirRpMetric.
	MetricPreference() uint32
	// SetMetricPreference assigns uint32 provided by user to PimIpv6BidirRpMetric
	SetMetricPreference(value uint32) PimIpv6BidirRpMetric
	// HasMetricPreference checks if MetricPreference has been set in PimIpv6BidirRpMetric
	HasMetricPreference() bool
	// Metric returns uint32, set in PimIpv6BidirRpMetric.
	Metric() uint32
	// SetMetric assigns uint32 provided by user to PimIpv6BidirRpMetric
	SetMetric(value uint32) PimIpv6BidirRpMetric
	// HasMetric checks if Metric has been set in PimIpv6BidirRpMetric
	HasMetric() bool
}

// The RP Address (RPA) whose DF election this metric applies to. It is a key, not new configuration: the set of RPAs a router runs a DF election for follows from the RP addresses already given in the join_prune_ranges and source_ranges of this router, and this entry sets the metric this router offers for one of them. An implementation should report an rp_address that matches no RPA of this router, and should use its own route metric for an RPA that has no entry here.
// RpAddress returns a string
func (obj *pimIpv6BidirRpMetric) RpAddress() string {

	return *obj.obj.RpAddress

}

// The RP Address (RPA) whose DF election this metric applies to. It is a key, not new configuration: the set of RPAs a router runs a DF election for follows from the RP addresses already given in the join_prune_ranges and source_ranges of this router, and this entry sets the metric this router offers for one of them. An implementation should report an rp_address that matches no RPA of this router, and should use its own route metric for an RPA that has no entry here.
// SetRpAddress sets the string value in the PimIpv6BidirRpMetric object
func (obj *pimIpv6BidirRpMetric) SetRpAddress(value string) PimIpv6BidirRpMetric {

	obj.obj.RpAddress = &value
	return obj
}

// The Sender Metric Preference, the administrative preference of the unicast routing protocol that supplied the route to the RPA. It is a 32-bit field (RFC 5015 Section 3.7.1) and the lowest value wins. Note this is not the Assert message's Metric Preference, which is 31 bits because its top bit is the RPT flag (RFC 7761 Section 4.9.6). RFC 5015 states no default; the maximum is used so that a configured RP metric loses to any real route unless it is lowered.
// MetricPreference returns a uint32
func (obj *pimIpv6BidirRpMetric) MetricPreference() uint32 {

	return *obj.obj.MetricPreference

}

// The Sender Metric Preference, the administrative preference of the unicast routing protocol that supplied the route to the RPA. It is a 32-bit field (RFC 5015 Section 3.7.1) and the lowest value wins. Note this is not the Assert message's Metric Preference, which is 31 bits because its top bit is the RPT flag (RFC 7761 Section 4.9.6). RFC 5015 states no default; the maximum is used so that a configured RP metric loses to any real route unless it is lowered.
// MetricPreference returns a uint32
func (obj *pimIpv6BidirRpMetric) HasMetricPreference() bool {
	return obj.obj.MetricPreference != nil
}

// The Sender Metric Preference, the administrative preference of the unicast routing protocol that supplied the route to the RPA. It is a 32-bit field (RFC 5015 Section 3.7.1) and the lowest value wins. Note this is not the Assert message's Metric Preference, which is 31 bits because its top bit is the RPT flag (RFC 7761 Section 4.9.6). RFC 5015 states no default; the maximum is used so that a configured RP metric loses to any real route unless it is lowered.
// SetMetricPreference sets the uint32 value in the PimIpv6BidirRpMetric object
func (obj *pimIpv6BidirRpMetric) SetMetricPreference(value uint32) PimIpv6BidirRpMetric {

	obj.obj.MetricPreference = &value
	return obj
}

// The Sender Metric, the unicast route metric to the RPA (RFC 5015 Section 3.7.1). The lowest value wins.
// Metric returns a uint32
func (obj *pimIpv6BidirRpMetric) Metric() uint32 {

	return *obj.obj.Metric

}

// The Sender Metric, the unicast route metric to the RPA (RFC 5015 Section 3.7.1). The lowest value wins.
// Metric returns a uint32
func (obj *pimIpv6BidirRpMetric) HasMetric() bool {
	return obj.obj.Metric != nil
}

// The Sender Metric, the unicast route metric to the RPA (RFC 5015 Section 3.7.1). The lowest value wins.
// SetMetric sets the uint32 value in the PimIpv6BidirRpMetric object
func (obj *pimIpv6BidirRpMetric) SetMetric(value uint32) PimIpv6BidirRpMetric {

	obj.obj.Metric = &value
	return obj
}

func (obj *pimIpv6BidirRpMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// RpAddress is required
	if obj.obj.RpAddress == nil {
		vObj.validationErrors = append(vObj.validationErrors, "RpAddress is required field on interface PimIpv6BidirRpMetric")
	}
	if obj.obj.RpAddress != nil {

		err := obj.validateIpv6(obj.RpAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv6BidirRpMetric.RpAddress"))
		}

	}

}

func (obj *pimIpv6BidirRpMetric) setDefault() {
	if obj.obj.MetricPreference == nil {
		obj.SetMetricPreference(4294967295)
	}
	if obj.obj.Metric == nil {
		obj.SetMetric(4294967295)
	}

}
