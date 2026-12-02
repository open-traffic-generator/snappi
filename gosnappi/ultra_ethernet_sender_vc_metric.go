package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetSenderVcMetric *****
type ultraEthernetSenderVcMetric struct {
	validation
	obj          *otg.UltraEthernetSenderVcMetric
	marshaller   marshalUltraEthernetSenderVcMetric
	unMarshaller unMarshalUltraEthernetSenderVcMetric
}

func NewUltraEthernetSenderVcMetric() UltraEthernetSenderVcMetric {
	obj := ultraEthernetSenderVcMetric{obj: &otg.UltraEthernetSenderVcMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetSenderVcMetric) msg() *otg.UltraEthernetSenderVcMetric {
	return obj.obj
}

func (obj *ultraEthernetSenderVcMetric) setMsg(msg *otg.UltraEthernetSenderVcMetric) UltraEthernetSenderVcMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetSenderVcMetric struct {
	obj *ultraEthernetSenderVcMetric
}

type marshalUltraEthernetSenderVcMetric interface {
	// ToProto marshals UltraEthernetSenderVcMetric to protobuf object *otg.UltraEthernetSenderVcMetric
	ToProto() (*otg.UltraEthernetSenderVcMetric, error)
	// ToPbText marshals UltraEthernetSenderVcMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetSenderVcMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetSenderVcMetric to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetSenderVcMetric struct {
	obj *ultraEthernetSenderVcMetric
}

type unMarshalUltraEthernetSenderVcMetric interface {
	// FromProto unmarshals UltraEthernetSenderVcMetric from protobuf object *otg.UltraEthernetSenderVcMetric
	FromProto(msg *otg.UltraEthernetSenderVcMetric) (UltraEthernetSenderVcMetric, error)
	// FromPbText unmarshals UltraEthernetSenderVcMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetSenderVcMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetSenderVcMetric from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetSenderVcMetric) Marshal() marshalUltraEthernetSenderVcMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetSenderVcMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetSenderVcMetric) Unmarshal() unMarshalUltraEthernetSenderVcMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetSenderVcMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetSenderVcMetric) ToProto() (*otg.UltraEthernetSenderVcMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetSenderVcMetric) FromProto(msg *otg.UltraEthernetSenderVcMetric) (UltraEthernetSenderVcMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetSenderVcMetric) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetSenderVcMetric) FromPbText(value string) error {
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

func (m *marshalultraEthernetSenderVcMetric) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetSenderVcMetric) FromYaml(value string) error {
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

func (m *marshalultraEthernetSenderVcMetric) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetSenderVcMetric) FromJson(value string) error {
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

func (obj *ultraEthernetSenderVcMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetSenderVcMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetSenderVcMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetSenderVcMetric) Clone() (UltraEthernetSenderVcMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetSenderVcMetric()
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

// UltraEthernetSenderVcMetric is cBFC sender per virtual channel (VC) state (the Port/VC State of the CBFC sender). Each row is identified by port_name and vc_id.
type UltraEthernetSenderVcMetric interface {
	Validation
	// msg marshals UltraEthernetSenderVcMetric to protobuf object *otg.UltraEthernetSenderVcMetric
	// and doesn't set defaults
	msg() *otg.UltraEthernetSenderVcMetric
	// setMsg unmarshals UltraEthernetSenderVcMetric from protobuf object *otg.UltraEthernetSenderVcMetric
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetSenderVcMetric) UltraEthernetSenderVcMetric
	// provides marshal interface
	Marshal() marshalUltraEthernetSenderVcMetric
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetSenderVcMetric
	// validate validates UltraEthernetSenderVcMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetSenderVcMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// PortName returns string, set in UltraEthernetSenderVcMetric.
	PortName() string
	// SetPortName assigns string provided by user to UltraEthernetSenderVcMetric
	SetPortName(value string) UltraEthernetSenderVcMetric
	// HasPortName checks if PortName has been set in UltraEthernetSenderVcMetric
	HasPortName() bool
	// SPCu returns uint64, set in UltraEthernetSenderVcMetric.
	SPCu() uint64
	// SetSPCu assigns uint64 provided by user to UltraEthernetSenderVcMetric
	SetSPCu(value uint64) UltraEthernetSenderVcMetric
	// HasSPCu checks if SPCu has been set in UltraEthernetSenderVcMetric
	HasSPCu() bool
	// ReceivedCfUpdateCount returns uint64, set in UltraEthernetSenderVcMetric.
	ReceivedCfUpdateCount() uint64
	// SetReceivedCfUpdateCount assigns uint64 provided by user to UltraEthernetSenderVcMetric
	SetReceivedCfUpdateCount(value uint64) UltraEthernetSenderVcMetric
	// HasReceivedCfUpdateCount checks if ReceivedCfUpdateCount has been set in UltraEthernetSenderVcMetric
	HasReceivedCfUpdateCount() bool
	// PortExcessCreditFreeError returns bool, set in UltraEthernetSenderVcMetric.
	PortExcessCreditFreeError() bool
	// SetPortExcessCreditFreeError assigns bool provided by user to UltraEthernetSenderVcMetric
	SetPortExcessCreditFreeError(value bool) UltraEthernetSenderVcMetric
	// HasPortExcessCreditFreeError checks if PortExcessCreditFreeError has been set in UltraEthernetSenderVcMetric
	HasPortExcessCreditFreeError() bool
	// VcId returns uint32, set in UltraEthernetSenderVcMetric.
	VcId() uint32
	// SetVcId assigns uint32 provided by user to UltraEthernetSenderVcMetric
	SetVcId(value uint32) UltraEthernetSenderVcMetric
	// HasVcId checks if VcId has been set in UltraEthernetSenderVcMetric
	HasVcId() bool
	// VcState returns UltraEthernetSenderVcMetricVcStateEnum, set in UltraEthernetSenderVcMetric
	VcState() UltraEthernetSenderVcMetricVcStateEnum
	// SetVcState assigns UltraEthernetSenderVcMetricVcStateEnum provided by user to UltraEthernetSenderVcMetric
	SetVcState(value UltraEthernetSenderVcMetricVcStateEnum) UltraEthernetSenderVcMetric
	// HasVcState checks if VcState has been set in UltraEthernetSenderVcMetric
	HasVcState() bool
	// ExcessCreditFreeError returns bool, set in UltraEthernetSenderVcMetric.
	ExcessCreditFreeError() bool
	// SetExcessCreditFreeError assigns bool provided by user to UltraEthernetSenderVcMetric
	SetExcessCreditFreeError(value bool) UltraEthernetSenderVcMetric
	// HasExcessCreditFreeError checks if ExcessCreditFreeError has been set in UltraEthernetSenderVcMetric
	HasExcessCreditFreeError() bool
	// SVcCc returns uint64, set in UltraEthernetSenderVcMetric.
	SVcCc() uint64
	// SetSVcCc assigns uint64 provided by user to UltraEthernetSenderVcMetric
	SetSVcCc(value uint64) UltraEthernetSenderVcMetric
	// HasSVcCc checks if SVcCc has been set in UltraEthernetSenderVcMetric
	HasSVcCc() bool
	// SVcCf returns uint64, set in UltraEthernetSenderVcMetric.
	SVcCf() uint64
	// SetSVcCf assigns uint64 provided by user to UltraEthernetSenderVcMetric
	SetSVcCf(value uint64) UltraEthernetSenderVcMetric
	// HasSVcCf checks if SVcCf has been set in UltraEthernetSenderVcMetric
	HasSVcCf() bool
}

// The name of the port. Together with vc_id, identifies the row.
// PortName returns a string
func (obj *ultraEthernetSenderVcMetric) PortName() string {

	return *obj.obj.PortName

}

// The name of the port. Together with vc_id, identifies the row.
// PortName returns a string
func (obj *ultraEthernetSenderVcMetric) HasPortName() bool {
	return obj.obj.PortName != nil
}

// The name of the port. Together with vc_id, identifies the row.
// SetPortName sets the string value in the UltraEthernetSenderVcMetric object
func (obj *ultraEthernetSenderVcMetric) SetPortName(value string) UltraEthernetSenderVcMetric {

	obj.obj.PortName = &value
	return obj
}

// The sender port credits in use (S_P_CU) - a port level value repeated for each VC row of the port.
// SPCu returns a uint64
func (obj *ultraEthernetSenderVcMetric) SPCu() uint64 {

	return *obj.obj.SPCu

}

// The sender port credits in use (S_P_CU) - a port level value repeated for each VC row of the port.
// SPCu returns a uint64
func (obj *ultraEthernetSenderVcMetric) HasSPCu() bool {
	return obj.obj.SPCu != nil
}

// The sender port credits in use (S_P_CU) - a port level value repeated for each VC row of the port.
// SetSPCu sets the uint64 value in the UltraEthernetSenderVcMetric object
func (obj *ultraEthernetSenderVcMetric) SetSPCu(value uint64) UltraEthernetSenderVcMetric {

	obj.obj.SPCu = &value
	return obj
}

// The number of CF_Update messages received by the sender - a port level value repeated for each VC row of the port.
// ReceivedCfUpdateCount returns a uint64
func (obj *ultraEthernetSenderVcMetric) ReceivedCfUpdateCount() uint64 {

	return *obj.obj.ReceivedCfUpdateCount

}

// The number of CF_Update messages received by the sender - a port level value repeated for each VC row of the port.
// ReceivedCfUpdateCount returns a uint64
func (obj *ultraEthernetSenderVcMetric) HasReceivedCfUpdateCount() bool {
	return obj.obj.ReceivedCfUpdateCount != nil
}

// The number of CF_Update messages received by the sender - a port level value repeated for each VC row of the port.
// SetReceivedCfUpdateCount sets the uint64 value in the UltraEthernetSenderVcMetric object
func (obj *ultraEthernetSenderVcMetric) SetReceivedCfUpdateCount(value uint64) UltraEthernetSenderVcMetric {

	obj.obj.ReceivedCfUpdateCount = &value
	return obj
}

// Indicates whether a port level excess credit freed condition was detected.
// PortExcessCreditFreeError returns a bool
func (obj *ultraEthernetSenderVcMetric) PortExcessCreditFreeError() bool {

	return *obj.obj.PortExcessCreditFreeError

}

// Indicates whether a port level excess credit freed condition was detected.
// PortExcessCreditFreeError returns a bool
func (obj *ultraEthernetSenderVcMetric) HasPortExcessCreditFreeError() bool {
	return obj.obj.PortExcessCreditFreeError != nil
}

// Indicates whether a port level excess credit freed condition was detected.
// SetPortExcessCreditFreeError sets the bool value in the UltraEthernetSenderVcMetric object
func (obj *ultraEthernetSenderVcMetric) SetPortExcessCreditFreeError(value bool) UltraEthernetSenderVcMetric {

	obj.obj.PortExcessCreditFreeError = &value
	return obj
}

// The zero based VC number.
// VcId returns a uint32
func (obj *ultraEthernetSenderVcMetric) VcId() uint32 {

	return *obj.obj.VcId

}

// The zero based VC number.
// VcId returns a uint32
func (obj *ultraEthernetSenderVcMetric) HasVcId() bool {
	return obj.obj.VcId != nil
}

// The zero based VC number.
// SetVcId sets the uint32 value in the UltraEthernetSenderVcMetric object
func (obj *ultraEthernetSenderVcMetric) SetVcId(value uint32) UltraEthernetSenderVcMetric {

	obj.obj.VcId = &value
	return obj
}

type UltraEthernetSenderVcMetricVcStateEnum string

// Enum of VcState on UltraEthernetSenderVcMetric
var UltraEthernetSenderVcMetricVcState = struct {
	BEST_EFFORT UltraEthernetSenderVcMetricVcStateEnum
	LOSSLESS    UltraEthernetSenderVcMetricVcStateEnum
}{
	BEST_EFFORT: UltraEthernetSenderVcMetricVcStateEnum("best_effort"),
	LOSSLESS:    UltraEthernetSenderVcMetricVcStateEnum("lossless"),
}

func (obj *ultraEthernetSenderVcMetric) VcState() UltraEthernetSenderVcMetricVcStateEnum {
	return UltraEthernetSenderVcMetricVcStateEnum(obj.obj.VcState.Enum().String())
}

// The current operational state of the VC.
// VcState returns a string
func (obj *ultraEthernetSenderVcMetric) HasVcState() bool {
	return obj.obj.VcState != nil
}

func (obj *ultraEthernetSenderVcMetric) SetVcState(value UltraEthernetSenderVcMetricVcStateEnum) UltraEthernetSenderVcMetric {
	intValue, ok := otg.UltraEthernetSenderVcMetric_VcState_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetSenderVcMetricVcStateEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetSenderVcMetric_VcState_Enum(intValue)
	obj.obj.VcState = &enumValue

	return obj
}

// Indicates whether an excess credit freed condition was detected on this VC when the credit mode is per_vc.
// ExcessCreditFreeError returns a bool
func (obj *ultraEthernetSenderVcMetric) ExcessCreditFreeError() bool {

	return *obj.obj.ExcessCreditFreeError

}

// Indicates whether an excess credit freed condition was detected on this VC when the credit mode is per_vc.
// ExcessCreditFreeError returns a bool
func (obj *ultraEthernetSenderVcMetric) HasExcessCreditFreeError() bool {
	return obj.obj.ExcessCreditFreeError != nil
}

// Indicates whether an excess credit freed condition was detected on this VC when the credit mode is per_vc.
// SetExcessCreditFreeError sets the bool value in the UltraEthernetSenderVcMetric object
func (obj *ultraEthernetSenderVcMetric) SetExcessCreditFreeError(value bool) UltraEthernetSenderVcMetric {

	obj.obj.ExcessCreditFreeError = &value
	return obj
}

// The sender credits consumed counter for this VC (S_VC_CC). A 20-bit cyclic counter (modulo 2^20).
// SVcCc returns a uint64
func (obj *ultraEthernetSenderVcMetric) SVcCc() uint64 {

	return *obj.obj.SVcCc

}

// The sender credits consumed counter for this VC (S_VC_CC). A 20-bit cyclic counter (modulo 2^20).
// SVcCc returns a uint64
func (obj *ultraEthernetSenderVcMetric) HasSVcCc() bool {
	return obj.obj.SVcCc != nil
}

// The sender credits consumed counter for this VC (S_VC_CC). A 20-bit cyclic counter (modulo 2^20).
// SetSVcCc sets the uint64 value in the UltraEthernetSenderVcMetric object
func (obj *ultraEthernetSenderVcMetric) SetSVcCc(value uint64) UltraEthernetSenderVcMetric {

	obj.obj.SVcCc = &value
	return obj
}

// The sender credits freed counter for this VC (S_VC_CF). A 15-bit cyclic counter (modulo 2^15).
// SVcCf returns a uint64
func (obj *ultraEthernetSenderVcMetric) SVcCf() uint64 {

	return *obj.obj.SVcCf

}

// The sender credits freed counter for this VC (S_VC_CF). A 15-bit cyclic counter (modulo 2^15).
// SVcCf returns a uint64
func (obj *ultraEthernetSenderVcMetric) HasSVcCf() bool {
	return obj.obj.SVcCf != nil
}

// The sender credits freed counter for this VC (S_VC_CF). A 15-bit cyclic counter (modulo 2^15).
// SetSVcCf sets the uint64 value in the UltraEthernetSenderVcMetric object
func (obj *ultraEthernetSenderVcMetric) SetSVcCf(value uint64) UltraEthernetSenderVcMetric {

	obj.obj.SVcCf = &value
	return obj
}

func (obj *ultraEthernetSenderVcMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *ultraEthernetSenderVcMetric) setDefault() {

}
