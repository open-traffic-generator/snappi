package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetCbfcReceiverVcLossless *****
type ultraEthernetCbfcReceiverVcLossless struct {
	validation
	obj          *otg.UltraEthernetCbfcReceiverVcLossless
	marshaller   marshalUltraEthernetCbfcReceiverVcLossless
	unMarshaller unMarshalUltraEthernetCbfcReceiverVcLossless
}

func NewUltraEthernetCbfcReceiverVcLossless() UltraEthernetCbfcReceiverVcLossless {
	obj := ultraEthernetCbfcReceiverVcLossless{obj: &otg.UltraEthernetCbfcReceiverVcLossless{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetCbfcReceiverVcLossless) msg() *otg.UltraEthernetCbfcReceiverVcLossless {
	return obj.obj
}

func (obj *ultraEthernetCbfcReceiverVcLossless) setMsg(msg *otg.UltraEthernetCbfcReceiverVcLossless) UltraEthernetCbfcReceiverVcLossless {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetCbfcReceiverVcLossless struct {
	obj *ultraEthernetCbfcReceiverVcLossless
}

type marshalUltraEthernetCbfcReceiverVcLossless interface {
	// ToProto marshals UltraEthernetCbfcReceiverVcLossless to protobuf object *otg.UltraEthernetCbfcReceiverVcLossless
	ToProto() (*otg.UltraEthernetCbfcReceiverVcLossless, error)
	// ToPbText marshals UltraEthernetCbfcReceiverVcLossless to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetCbfcReceiverVcLossless to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetCbfcReceiverVcLossless to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetCbfcReceiverVcLossless struct {
	obj *ultraEthernetCbfcReceiverVcLossless
}

type unMarshalUltraEthernetCbfcReceiverVcLossless interface {
	// FromProto unmarshals UltraEthernetCbfcReceiverVcLossless from protobuf object *otg.UltraEthernetCbfcReceiverVcLossless
	FromProto(msg *otg.UltraEthernetCbfcReceiverVcLossless) (UltraEthernetCbfcReceiverVcLossless, error)
	// FromPbText unmarshals UltraEthernetCbfcReceiverVcLossless from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetCbfcReceiverVcLossless from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetCbfcReceiverVcLossless from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetCbfcReceiverVcLossless) Marshal() marshalUltraEthernetCbfcReceiverVcLossless {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetCbfcReceiverVcLossless{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetCbfcReceiverVcLossless) Unmarshal() unMarshalUltraEthernetCbfcReceiverVcLossless {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetCbfcReceiverVcLossless{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetCbfcReceiverVcLossless) ToProto() (*otg.UltraEthernetCbfcReceiverVcLossless, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetCbfcReceiverVcLossless) FromProto(msg *otg.UltraEthernetCbfcReceiverVcLossless) (UltraEthernetCbfcReceiverVcLossless, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetCbfcReceiverVcLossless) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetCbfcReceiverVcLossless) FromPbText(value string) error {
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

func (m *marshalultraEthernetCbfcReceiverVcLossless) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetCbfcReceiverVcLossless) FromYaml(value string) error {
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

func (m *marshalultraEthernetCbfcReceiverVcLossless) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetCbfcReceiverVcLossless) FromJson(value string) error {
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

func (obj *ultraEthernetCbfcReceiverVcLossless) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcReceiverVcLossless) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcReceiverVcLossless) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetCbfcReceiverVcLossless) Clone() (UltraEthernetCbfcReceiverVcLossless, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetCbfcReceiverVcLossless()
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

// UltraEthernetCbfcReceiverVcLossless is lossless receiver virtual channel settings.
type UltraEthernetCbfcReceiverVcLossless interface {
	Validation
	// msg marshals UltraEthernetCbfcReceiverVcLossless to protobuf object *otg.UltraEthernetCbfcReceiverVcLossless
	// and doesn't set defaults
	msg() *otg.UltraEthernetCbfcReceiverVcLossless
	// setMsg unmarshals UltraEthernetCbfcReceiverVcLossless from protobuf object *otg.UltraEthernetCbfcReceiverVcLossless
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetCbfcReceiverVcLossless) UltraEthernetCbfcReceiverVcLossless
	// provides marshal interface
	Marshal() marshalUltraEthernetCbfcReceiverVcLossless
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetCbfcReceiverVcLossless
	// validate validates UltraEthernetCbfcReceiverVcLossless
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetCbfcReceiverVcLossless, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// CreditLimit returns uint32, set in UltraEthernetCbfcReceiverVcLossless.
	CreditLimit() uint32
	// SetCreditLimit assigns uint32 provided by user to UltraEthernetCbfcReceiverVcLossless
	SetCreditLimit(value uint32) UltraEthernetCbfcReceiverVcLossless
	// HasCreditLimit checks if CreditLimit has been set in UltraEthernetCbfcReceiverVcLossless
	HasCreditLimit() bool
	// ConsumptionRate returns uint32, set in UltraEthernetCbfcReceiverVcLossless.
	ConsumptionRate() uint32
	// SetConsumptionRate assigns uint32 provided by user to UltraEthernetCbfcReceiverVcLossless
	SetConsumptionRate(value uint32) UltraEthernetCbfcReceiverVcLossless
	// HasConsumptionRate checks if ConsumptionRate has been set in UltraEthernetCbfcReceiverVcLossless
	HasConsumptionRate() bool
}

// The maximum number of credits allowed for this lossless VC
// (VC_CreditLimit, Table 5-14). Applies only when the credit_limit choice
// of the direction is per_vc, and is then required for every lossless VC.
// CreditLimit returns a uint32
func (obj *ultraEthernetCbfcReceiverVcLossless) CreditLimit() uint32 {

	return *obj.obj.CreditLimit

}

// The maximum number of credits allowed for this lossless VC
// (VC_CreditLimit, Table 5-14). Applies only when the credit_limit choice
// of the direction is per_vc, and is then required for every lossless VC.
// CreditLimit returns a uint32
func (obj *ultraEthernetCbfcReceiverVcLossless) HasCreditLimit() bool {
	return obj.obj.CreditLimit != nil
}

// The maximum number of credits allowed for this lossless VC
// (VC_CreditLimit, Table 5-14). Applies only when the credit_limit choice
// of the direction is per_vc, and is then required for every lossless VC.
// SetCreditLimit sets the uint32 value in the UltraEthernetCbfcReceiverVcLossless object
func (obj *ultraEthernetCbfcReceiverVcLossless) SetCreditLimit(value uint32) UltraEthernetCbfcReceiverVcLossless {

	obj.obj.CreditLimit = &value
	return obj
}

// When set, the receiver frees the buffer of this VC, and so returns credits
// to the sender, at this rate, in percent of the port line rate. Used to
// emulate a slow receiver and exercise credit exhaustion. When absent, there
// is no slow receiver emulation: the receiver frees the buffer as fast as it
// receives.
// ConsumptionRate returns a uint32
func (obj *ultraEthernetCbfcReceiverVcLossless) ConsumptionRate() uint32 {

	return *obj.obj.ConsumptionRate

}

// When set, the receiver frees the buffer of this VC, and so returns credits
// to the sender, at this rate, in percent of the port line rate. Used to
// emulate a slow receiver and exercise credit exhaustion. When absent, there
// is no slow receiver emulation: the receiver frees the buffer as fast as it
// receives.
// ConsumptionRate returns a uint32
func (obj *ultraEthernetCbfcReceiverVcLossless) HasConsumptionRate() bool {
	return obj.obj.ConsumptionRate != nil
}

// When set, the receiver frees the buffer of this VC, and so returns credits
// to the sender, at this rate, in percent of the port line rate. Used to
// emulate a slow receiver and exercise credit exhaustion. When absent, there
// is no slow receiver emulation: the receiver frees the buffer as fast as it
// receives.
// SetConsumptionRate sets the uint32 value in the UltraEthernetCbfcReceiverVcLossless object
func (obj *ultraEthernetCbfcReceiverVcLossless) SetConsumptionRate(value uint32) UltraEthernetCbfcReceiverVcLossless {

	obj.obj.ConsumptionRate = &value
	return obj
}

func (obj *ultraEthernetCbfcReceiverVcLossless) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.CreditLimit != nil {

		if *obj.obj.CreditLimit < 1 || *obj.obj.CreditLimit > 524287 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= UltraEthernetCbfcReceiverVcLossless.CreditLimit <= 524287 but Got %d", *obj.obj.CreditLimit))
		}

	}

	if obj.obj.ConsumptionRate != nil {

		if *obj.obj.ConsumptionRate < 1 || *obj.obj.ConsumptionRate > 100 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= UltraEthernetCbfcReceiverVcLossless.ConsumptionRate <= 100 but Got %d", *obj.obj.ConsumptionRate))
		}

	}

}

func (obj *ultraEthernetCbfcReceiverVcLossless) setDefault() {

}
