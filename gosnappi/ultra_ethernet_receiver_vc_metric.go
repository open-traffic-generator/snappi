package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetReceiverVcMetric *****
type ultraEthernetReceiverVcMetric struct {
	validation
	obj          *otg.UltraEthernetReceiverVcMetric
	marshaller   marshalUltraEthernetReceiverVcMetric
	unMarshaller unMarshalUltraEthernetReceiverVcMetric
}

func NewUltraEthernetReceiverVcMetric() UltraEthernetReceiverVcMetric {
	obj := ultraEthernetReceiverVcMetric{obj: &otg.UltraEthernetReceiverVcMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetReceiverVcMetric) msg() *otg.UltraEthernetReceiverVcMetric {
	return obj.obj
}

func (obj *ultraEthernetReceiverVcMetric) setMsg(msg *otg.UltraEthernetReceiverVcMetric) UltraEthernetReceiverVcMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetReceiverVcMetric struct {
	obj *ultraEthernetReceiverVcMetric
}

type marshalUltraEthernetReceiverVcMetric interface {
	// ToProto marshals UltraEthernetReceiverVcMetric to protobuf object *otg.UltraEthernetReceiverVcMetric
	ToProto() (*otg.UltraEthernetReceiverVcMetric, error)
	// ToPbText marshals UltraEthernetReceiverVcMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetReceiverVcMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetReceiverVcMetric to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetReceiverVcMetric struct {
	obj *ultraEthernetReceiverVcMetric
}

type unMarshalUltraEthernetReceiverVcMetric interface {
	// FromProto unmarshals UltraEthernetReceiverVcMetric from protobuf object *otg.UltraEthernetReceiverVcMetric
	FromProto(msg *otg.UltraEthernetReceiverVcMetric) (UltraEthernetReceiverVcMetric, error)
	// FromPbText unmarshals UltraEthernetReceiverVcMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetReceiverVcMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetReceiverVcMetric from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetReceiverVcMetric) Marshal() marshalUltraEthernetReceiverVcMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetReceiverVcMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetReceiverVcMetric) Unmarshal() unMarshalUltraEthernetReceiverVcMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetReceiverVcMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetReceiverVcMetric) ToProto() (*otg.UltraEthernetReceiverVcMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetReceiverVcMetric) FromProto(msg *otg.UltraEthernetReceiverVcMetric) (UltraEthernetReceiverVcMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetReceiverVcMetric) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetReceiverVcMetric) FromPbText(value string) error {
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

func (m *marshalultraEthernetReceiverVcMetric) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetReceiverVcMetric) FromYaml(value string) error {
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

func (m *marshalultraEthernetReceiverVcMetric) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetReceiverVcMetric) FromJson(value string) error {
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

func (obj *ultraEthernetReceiverVcMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetReceiverVcMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetReceiverVcMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetReceiverVcMetric) Clone() (UltraEthernetReceiverVcMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetReceiverVcMetric()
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

// UltraEthernetReceiverVcMetric is cBFC receiver per virtual channel (VC) state (the Port/VC State of the CBFC receiver). Each row is identified by port_name and vc_id.
type UltraEthernetReceiverVcMetric interface {
	Validation
	// msg marshals UltraEthernetReceiverVcMetric to protobuf object *otg.UltraEthernetReceiverVcMetric
	// and doesn't set defaults
	msg() *otg.UltraEthernetReceiverVcMetric
	// setMsg unmarshals UltraEthernetReceiverVcMetric from protobuf object *otg.UltraEthernetReceiverVcMetric
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetReceiverVcMetric) UltraEthernetReceiverVcMetric
	// provides marshal interface
	Marshal() marshalUltraEthernetReceiverVcMetric
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetReceiverVcMetric
	// validate validates UltraEthernetReceiverVcMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetReceiverVcMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// PortName returns string, set in UltraEthernetReceiverVcMetric.
	PortName() string
	// SetPortName assigns string provided by user to UltraEthernetReceiverVcMetric
	SetPortName(value string) UltraEthernetReceiverVcMetric
	// HasPortName checks if PortName has been set in UltraEthernetReceiverVcMetric
	HasPortName() bool
	// PortCreditLimitExceedError returns bool, set in UltraEthernetReceiverVcMetric.
	PortCreditLimitExceedError() bool
	// SetPortCreditLimitExceedError assigns bool provided by user to UltraEthernetReceiverVcMetric
	SetPortCreditLimitExceedError(value bool) UltraEthernetReceiverVcMetric
	// HasPortCreditLimitExceedError checks if PortCreditLimitExceedError has been set in UltraEthernetReceiverVcMetric
	HasPortCreditLimitExceedError() bool
	// VcId returns uint32, set in UltraEthernetReceiverVcMetric.
	VcId() uint32
	// SetVcId assigns uint32 provided by user to UltraEthernetReceiverVcMetric
	SetVcId(value uint32) UltraEthernetReceiverVcMetric
	// HasVcId checks if VcId has been set in UltraEthernetReceiverVcMetric
	HasVcId() bool
	// VcStatus returns string, set in UltraEthernetReceiverVcMetric.
	VcStatus() string
	// SetVcStatus assigns string provided by user to UltraEthernetReceiverVcMetric
	SetVcStatus(value string) UltraEthernetReceiverVcMetric
	// HasVcStatus checks if VcStatus has been set in UltraEthernetReceiverVcMetric
	HasVcStatus() bool
	// CreditLimitExceedError returns bool, set in UltraEthernetReceiverVcMetric.
	CreditLimitExceedError() bool
	// SetCreditLimitExceedError assigns bool provided by user to UltraEthernetReceiverVcMetric
	SetCreditLimitExceedError(value bool) UltraEthernetReceiverVcMetric
	// HasCreditLimitExceedError checks if CreditLimitExceedError has been set in UltraEthernetReceiverVcMetric
	HasCreditLimitExceedError() bool
	// LostCreditErr returns bool, set in UltraEthernetReceiverVcMetric.
	LostCreditErr() bool
	// SetLostCreditErr assigns bool provided by user to UltraEthernetReceiverVcMetric
	SetLostCreditErr(value bool) UltraEthernetReceiverVcMetric
	// HasLostCreditErr checks if LostCreditErr has been set in UltraEthernetReceiverVcMetric
	HasLostCreditErr() bool
	// RVcCc returns uint64, set in UltraEthernetReceiverVcMetric.
	RVcCc() uint64
	// SetRVcCc assigns uint64 provided by user to UltraEthernetReceiverVcMetric
	SetRVcCc(value uint64) UltraEthernetReceiverVcMetric
	// HasRVcCc checks if RVcCc has been set in UltraEthernetReceiverVcMetric
	HasRVcCc() bool
	// RVcCf returns uint64, set in UltraEthernetReceiverVcMetric.
	RVcCf() uint64
	// SetRVcCf assigns uint64 provided by user to UltraEthernetReceiverVcMetric
	SetRVcCf(value uint64) UltraEthernetReceiverVcMetric
	// HasRVcCf checks if RVcCf has been set in UltraEthernetReceiverVcMetric
	HasRVcCf() bool
	// ConsumptionRateActual returns float64, set in UltraEthernetReceiverVcMetric.
	ConsumptionRateActual() float64
	// SetConsumptionRateActual assigns float64 provided by user to UltraEthernetReceiverVcMetric
	SetConsumptionRateActual(value float64) UltraEthernetReceiverVcMetric
	// HasConsumptionRateActual checks if ConsumptionRateActual has been set in UltraEthernetReceiverVcMetric
	HasConsumptionRateActual() bool
}

// The name of the port. Together with vc_id, identifies the row.
// PortName returns a string
func (obj *ultraEthernetReceiverVcMetric) PortName() string {

	return *obj.obj.PortName

}

// The name of the port. Together with vc_id, identifies the row.
// PortName returns a string
func (obj *ultraEthernetReceiverVcMetric) HasPortName() bool {
	return obj.obj.PortName != nil
}

// The name of the port. Together with vc_id, identifies the row.
// SetPortName sets the string value in the UltraEthernetReceiverVcMetric object
func (obj *ultraEthernetReceiverVcMetric) SetPortName(value string) UltraEthernetReceiverVcMetric {

	obj.obj.PortName = &value
	return obj
}

// Indicates whether a port level credit limit exceeded condition was detected.
// PortCreditLimitExceedError returns a bool
func (obj *ultraEthernetReceiverVcMetric) PortCreditLimitExceedError() bool {

	return *obj.obj.PortCreditLimitExceedError

}

// Indicates whether a port level credit limit exceeded condition was detected.
// PortCreditLimitExceedError returns a bool
func (obj *ultraEthernetReceiverVcMetric) HasPortCreditLimitExceedError() bool {
	return obj.obj.PortCreditLimitExceedError != nil
}

// Indicates whether a port level credit limit exceeded condition was detected.
// SetPortCreditLimitExceedError sets the bool value in the UltraEthernetReceiverVcMetric object
func (obj *ultraEthernetReceiverVcMetric) SetPortCreditLimitExceedError(value bool) UltraEthernetReceiverVcMetric {

	obj.obj.PortCreditLimitExceedError = &value
	return obj
}

// The zero based VC number: the position of the VC in the CBFC receiver virtual_channels list.
// VcId returns a uint32
func (obj *ultraEthernetReceiverVcMetric) VcId() uint32 {

	return *obj.obj.VcId

}

// The zero based VC number: the position of the VC in the CBFC receiver virtual_channels list.
// VcId returns a uint32
func (obj *ultraEthernetReceiverVcMetric) HasVcId() bool {
	return obj.obj.VcId != nil
}

// The zero based VC number: the position of the VC in the CBFC receiver virtual_channels list.
// SetVcId sets the uint32 value in the UltraEthernetReceiverVcMetric object
func (obj *ultraEthernetReceiverVcMetric) SetVcId(value uint32) UltraEthernetReceiverVcMetric {

	obj.obj.VcId = &value
	return obj
}

// The operational status of the VC as reported by the implementation. The values are implementation specific and informational.
// VcStatus returns a string
func (obj *ultraEthernetReceiverVcMetric) VcStatus() string {

	return *obj.obj.VcStatus

}

// The operational status of the VC as reported by the implementation. The values are implementation specific and informational.
// VcStatus returns a string
func (obj *ultraEthernetReceiverVcMetric) HasVcStatus() bool {
	return obj.obj.VcStatus != nil
}

// The operational status of the VC as reported by the implementation. The values are implementation specific and informational.
// SetVcStatus sets the string value in the UltraEthernetReceiverVcMetric object
func (obj *ultraEthernetReceiverVcMetric) SetVcStatus(value string) UltraEthernetReceiverVcMetric {

	obj.obj.VcStatus = &value
	return obj
}

// Indicates whether a credit limit exceeded condition was detected on this VC when the credit mode is per_vc.
// CreditLimitExceedError returns a bool
func (obj *ultraEthernetReceiverVcMetric) CreditLimitExceedError() bool {

	return *obj.obj.CreditLimitExceedError

}

// Indicates whether a credit limit exceeded condition was detected on this VC when the credit mode is per_vc.
// CreditLimitExceedError returns a bool
func (obj *ultraEthernetReceiverVcMetric) HasCreditLimitExceedError() bool {
	return obj.obj.CreditLimitExceedError != nil
}

// Indicates whether a credit limit exceeded condition was detected on this VC when the credit mode is per_vc.
// SetCreditLimitExceedError sets the bool value in the UltraEthernetReceiverVcMetric object
func (obj *ultraEthernetReceiverVcMetric) SetCreditLimitExceedError(value bool) UltraEthernetReceiverVcMetric {

	obj.obj.CreditLimitExceedError = &value
	return obj
}

// Indicates that a serious lost credit error was detected on this VC: on receiving a CC_Update, LostCredits (S_VC_CC - R_VC_CC) was less than zero or greater than 2^14-1. A positive LostCredits within that range is the normal credit leak recovery path and does not set this flag.
// LostCreditErr returns a bool
func (obj *ultraEthernetReceiverVcMetric) LostCreditErr() bool {

	return *obj.obj.LostCreditErr

}

// Indicates that a serious lost credit error was detected on this VC: on receiving a CC_Update, LostCredits (S_VC_CC - R_VC_CC) was less than zero or greater than 2^14-1. A positive LostCredits within that range is the normal credit leak recovery path and does not set this flag.
// LostCreditErr returns a bool
func (obj *ultraEthernetReceiverVcMetric) HasLostCreditErr() bool {
	return obj.obj.LostCreditErr != nil
}

// Indicates that a serious lost credit error was detected on this VC: on receiving a CC_Update, LostCredits (S_VC_CC - R_VC_CC) was less than zero or greater than 2^14-1. A positive LostCredits within that range is the normal credit leak recovery path and does not set this flag.
// SetLostCreditErr sets the bool value in the UltraEthernetReceiverVcMetric object
func (obj *ultraEthernetReceiverVcMetric) SetLostCreditErr(value bool) UltraEthernetReceiverVcMetric {

	obj.obj.LostCreditErr = &value
	return obj
}

// The receiver credits consumed counter for this VC (R_VC_CC). A 20-bit cyclic counter (modulo 2^20).
// RVcCc returns a uint64
func (obj *ultraEthernetReceiverVcMetric) RVcCc() uint64 {

	return *obj.obj.RVcCc

}

// The receiver credits consumed counter for this VC (R_VC_CC). A 20-bit cyclic counter (modulo 2^20).
// RVcCc returns a uint64
func (obj *ultraEthernetReceiverVcMetric) HasRVcCc() bool {
	return obj.obj.RVcCc != nil
}

// The receiver credits consumed counter for this VC (R_VC_CC). A 20-bit cyclic counter (modulo 2^20).
// SetRVcCc sets the uint64 value in the UltraEthernetReceiverVcMetric object
func (obj *ultraEthernetReceiverVcMetric) SetRVcCc(value uint64) UltraEthernetReceiverVcMetric {

	obj.obj.RVcCc = &value
	return obj
}

// The receiver credits freed counter for this VC (R_VC_CF). A 15-bit cyclic counter (modulo 2^15).
// RVcCf returns a uint64
func (obj *ultraEthernetReceiverVcMetric) RVcCf() uint64 {

	return *obj.obj.RVcCf

}

// The receiver credits freed counter for this VC (R_VC_CF). A 15-bit cyclic counter (modulo 2^15).
// RVcCf returns a uint64
func (obj *ultraEthernetReceiverVcMetric) HasRVcCf() bool {
	return obj.obj.RVcCf != nil
}

// The receiver credits freed counter for this VC (R_VC_CF). A 15-bit cyclic counter (modulo 2^15).
// SetRVcCf sets the uint64 value in the UltraEthernetReceiverVcMetric object
func (obj *ultraEthernetReceiverVcMetric) SetRVcCf(value uint64) UltraEthernetReceiverVcMetric {

	obj.obj.RVcCf = &value
	return obj
}

// The consumption rate, in percent of the port line rate, that the receiver actually applies to this lossless VC after rounding to the implementation granularity. Reported only when the VC consumption_rate is set.
// ConsumptionRateActual returns a float64
func (obj *ultraEthernetReceiverVcMetric) ConsumptionRateActual() float64 {

	return *obj.obj.ConsumptionRateActual

}

// The consumption rate, in percent of the port line rate, that the receiver actually applies to this lossless VC after rounding to the implementation granularity. Reported only when the VC consumption_rate is set.
// ConsumptionRateActual returns a float64
func (obj *ultraEthernetReceiverVcMetric) HasConsumptionRateActual() bool {
	return obj.obj.ConsumptionRateActual != nil
}

// The consumption rate, in percent of the port line rate, that the receiver actually applies to this lossless VC after rounding to the implementation granularity. Reported only when the VC consumption_rate is set.
// SetConsumptionRateActual sets the float64 value in the UltraEthernetReceiverVcMetric object
func (obj *ultraEthernetReceiverVcMetric) SetConsumptionRateActual(value float64) UltraEthernetReceiverVcMetric {

	obj.obj.ConsumptionRateActual = &value
	return obj
}

func (obj *ultraEthernetReceiverVcMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *ultraEthernetReceiverVcMetric) setDefault() {

}
