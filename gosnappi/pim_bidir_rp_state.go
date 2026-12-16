package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimBidirRpState *****
type pimBidirRpState struct {
	validation
	obj          *otg.PimBidirRpState
	marshaller   marshalPimBidirRpState
	unMarshaller unMarshalPimBidirRpState
}

func NewPimBidirRpState() PimBidirRpState {
	obj := pimBidirRpState{obj: &otg.PimBidirRpState{}}
	obj.setDefault()
	return &obj
}

func (obj *pimBidirRpState) msg() *otg.PimBidirRpState {
	return obj.obj
}

func (obj *pimBidirRpState) setMsg(msg *otg.PimBidirRpState) PimBidirRpState {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimBidirRpState struct {
	obj *pimBidirRpState
}

type marshalPimBidirRpState interface {
	// ToProto marshals PimBidirRpState to protobuf object *otg.PimBidirRpState
	ToProto() (*otg.PimBidirRpState, error)
	// ToPbText marshals PimBidirRpState to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimBidirRpState to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimBidirRpState to JSON text
	ToJson() (string, error)
}

type unMarshalpimBidirRpState struct {
	obj *pimBidirRpState
}

type unMarshalPimBidirRpState interface {
	// FromProto unmarshals PimBidirRpState from protobuf object *otg.PimBidirRpState
	FromProto(msg *otg.PimBidirRpState) (PimBidirRpState, error)
	// FromPbText unmarshals PimBidirRpState from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimBidirRpState from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimBidirRpState from JSON text
	FromJson(value string) error
}

func (obj *pimBidirRpState) Marshal() marshalPimBidirRpState {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimBidirRpState{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimBidirRpState) Unmarshal() unMarshalPimBidirRpState {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimBidirRpState{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimBidirRpState) ToProto() (*otg.PimBidirRpState, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimBidirRpState) FromProto(msg *otg.PimBidirRpState) (PimBidirRpState, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimBidirRpState) ToPbText() (string, error) {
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

func (m *unMarshalpimBidirRpState) FromPbText(value string) error {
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

func (m *marshalpimBidirRpState) ToYaml() (string, error) {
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

func (m *unMarshalpimBidirRpState) FromYaml(value string) error {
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

func (m *marshalpimBidirRpState) ToJson() (string, error) {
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

func (m *unMarshalpimBidirRpState) FromJson(value string) error {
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

func (obj *pimBidirRpState) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimBidirRpState) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimBidirRpState) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimBidirRpState) Clone() (PimBidirRpState, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimBidirRpState()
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

// PimBidirRpState is the Designated Forwarder (DF) of the link for one BIDIR RP Address.
type PimBidirRpState interface {
	Validation
	// msg marshals PimBidirRpState to protobuf object *otg.PimBidirRpState
	// and doesn't set defaults
	msg() *otg.PimBidirRpState
	// setMsg unmarshals PimBidirRpState from protobuf object *otg.PimBidirRpState
	// and doesn't set defaults
	setMsg(*otg.PimBidirRpState) PimBidirRpState
	// provides marshal interface
	Marshal() marshalPimBidirRpState
	// provides unmarshal interface
	Unmarshal() unMarshalPimBidirRpState
	// validate validates PimBidirRpState
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimBidirRpState, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// RpAddress returns string, set in PimBidirRpState.
	RpAddress() string
	// SetRpAddress assigns string provided by user to PimBidirRpState
	SetRpAddress(value string) PimBidirRpState
	// HasRpAddress checks if RpAddress has been set in PimBidirRpState
	HasRpAddress() bool
	// DfAddress returns string, set in PimBidirRpState.
	DfAddress() string
	// SetDfAddress assigns string provided by user to PimBidirRpState
	SetDfAddress(value string) PimBidirRpState
	// HasDfAddress checks if DfAddress has been set in PimBidirRpState
	HasDfAddress() bool
	// DfStatus returns PimBidirRpStateDfStatusEnum, set in PimBidirRpState
	DfStatus() PimBidirRpStateDfStatusEnum
	// SetDfStatus assigns PimBidirRpStateDfStatusEnum provided by user to PimBidirRpState
	SetDfStatus(value PimBidirRpStateDfStatusEnum) PimBidirRpState
	// HasDfStatus checks if DfStatus has been set in PimBidirRpState
	HasDfStatus() bool
	// MetricPreference returns uint32, set in PimBidirRpState.
	MetricPreference() uint32
	// SetMetricPreference assigns uint32 provided by user to PimBidirRpState
	SetMetricPreference(value uint32) PimBidirRpState
	// HasMetricPreference checks if MetricPreference has been set in PimBidirRpState
	HasMetricPreference() bool
	// Metric returns uint32, set in PimBidirRpState.
	Metric() uint32
	// SetMetric assigns uint32 provided by user to PimBidirRpState
	SetMetric(value uint32) PimBidirRpState
	// HasMetric checks if Metric has been set in PimBidirRpState
	HasMetric() bool
}

// The IPv4 or IPv6 BIDIR RP Address.
// RpAddress returns a string
func (obj *pimBidirRpState) RpAddress() string {

	return *obj.obj.RpAddress

}

// The IPv4 or IPv6 BIDIR RP Address.
// RpAddress returns a string
func (obj *pimBidirRpState) HasRpAddress() bool {
	return obj.obj.RpAddress != nil
}

// The IPv4 or IPv6 BIDIR RP Address.
// SetRpAddress sets the string value in the PimBidirRpState object
func (obj *pimBidirRpState) SetRpAddress(value string) PimBidirRpState {

	obj.obj.RpAddress = &value
	return obj
}

// The address of the router that won the DF election for the RP Address.
// DfAddress returns a string
func (obj *pimBidirRpState) DfAddress() string {

	return *obj.obj.DfAddress

}

// The address of the router that won the DF election for the RP Address.
// DfAddress returns a string
func (obj *pimBidirRpState) HasDfAddress() bool {
	return obj.obj.DfAddress != nil
}

// The address of the router that won the DF election for the RP Address.
// SetDfAddress sets the string value in the PimBidirRpState object
func (obj *pimBidirRpState) SetDfAddress(value string) PimBidirRpState {

	obj.obj.DfAddress = &value
	return obj
}

type PimBidirRpStateDfStatusEnum string

// Enum of DfStatus on PimBidirRpState
var PimBidirRpStateDfStatus = struct {
	SELF  PimBidirRpStateDfStatusEnum
	OTHER PimBidirRpStateDfStatusEnum
}{
	SELF:  PimBidirRpStateDfStatusEnum("self"),
	OTHER: PimBidirRpStateDfStatusEnum("other"),
}

func (obj *pimBidirRpState) DfStatus() PimBidirRpStateDfStatusEnum {
	return PimBidirRpStateDfStatusEnum(obj.obj.DfStatus.Enum().String())
}

// self - this interface is the DF. other - another router is the DF.
// DfStatus returns a string
func (obj *pimBidirRpState) HasDfStatus() bool {
	return obj.obj.DfStatus != nil
}

func (obj *pimBidirRpState) SetDfStatus(value PimBidirRpStateDfStatusEnum) PimBidirRpState {
	intValue, ok := otg.PimBidirRpState_DfStatus_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PimBidirRpStateDfStatusEnum", string(value)))
		return obj
	}
	enumValue := otg.PimBidirRpState_DfStatus_Enum(intValue)
	obj.obj.DfStatus = &enumValue

	return obj
}

// The Sender Metric Preference of the DF winner (RFC 5015 Section 3.7.1).
// MetricPreference returns a uint32
func (obj *pimBidirRpState) MetricPreference() uint32 {

	return *obj.obj.MetricPreference

}

// The Sender Metric Preference of the DF winner (RFC 5015 Section 3.7.1).
// MetricPreference returns a uint32
func (obj *pimBidirRpState) HasMetricPreference() bool {
	return obj.obj.MetricPreference != nil
}

// The Sender Metric Preference of the DF winner (RFC 5015 Section 3.7.1).
// SetMetricPreference sets the uint32 value in the PimBidirRpState object
func (obj *pimBidirRpState) SetMetricPreference(value uint32) PimBidirRpState {

	obj.obj.MetricPreference = &value
	return obj
}

// The Sender Metric of the DF winner (RFC 5015 Section 3.7.1).
// Metric returns a uint32
func (obj *pimBidirRpState) Metric() uint32 {

	return *obj.obj.Metric

}

// The Sender Metric of the DF winner (RFC 5015 Section 3.7.1).
// Metric returns a uint32
func (obj *pimBidirRpState) HasMetric() bool {
	return obj.obj.Metric != nil
}

// The Sender Metric of the DF winner (RFC 5015 Section 3.7.1).
// SetMetric sets the uint32 value in the PimBidirRpState object
func (obj *pimBidirRpState) SetMetric(value uint32) PimBidirRpState {

	obj.obj.Metric = &value
	return obj
}

func (obj *pimBidirRpState) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *pimBidirRpState) setDefault() {

}
