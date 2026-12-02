package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetCbfcCreditLimitPerPort *****
type ultraEthernetCbfcCreditLimitPerPort struct {
	validation
	obj          *otg.UltraEthernetCbfcCreditLimitPerPort
	marshaller   marshalUltraEthernetCbfcCreditLimitPerPort
	unMarshaller unMarshalUltraEthernetCbfcCreditLimitPerPort
}

func NewUltraEthernetCbfcCreditLimitPerPort() UltraEthernetCbfcCreditLimitPerPort {
	obj := ultraEthernetCbfcCreditLimitPerPort{obj: &otg.UltraEthernetCbfcCreditLimitPerPort{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetCbfcCreditLimitPerPort) msg() *otg.UltraEthernetCbfcCreditLimitPerPort {
	return obj.obj
}

func (obj *ultraEthernetCbfcCreditLimitPerPort) setMsg(msg *otg.UltraEthernetCbfcCreditLimitPerPort) UltraEthernetCbfcCreditLimitPerPort {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetCbfcCreditLimitPerPort struct {
	obj *ultraEthernetCbfcCreditLimitPerPort
}

type marshalUltraEthernetCbfcCreditLimitPerPort interface {
	// ToProto marshals UltraEthernetCbfcCreditLimitPerPort to protobuf object *otg.UltraEthernetCbfcCreditLimitPerPort
	ToProto() (*otg.UltraEthernetCbfcCreditLimitPerPort, error)
	// ToPbText marshals UltraEthernetCbfcCreditLimitPerPort to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetCbfcCreditLimitPerPort to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetCbfcCreditLimitPerPort to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetCbfcCreditLimitPerPort struct {
	obj *ultraEthernetCbfcCreditLimitPerPort
}

type unMarshalUltraEthernetCbfcCreditLimitPerPort interface {
	// FromProto unmarshals UltraEthernetCbfcCreditLimitPerPort from protobuf object *otg.UltraEthernetCbfcCreditLimitPerPort
	FromProto(msg *otg.UltraEthernetCbfcCreditLimitPerPort) (UltraEthernetCbfcCreditLimitPerPort, error)
	// FromPbText unmarshals UltraEthernetCbfcCreditLimitPerPort from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetCbfcCreditLimitPerPort from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetCbfcCreditLimitPerPort from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetCbfcCreditLimitPerPort) Marshal() marshalUltraEthernetCbfcCreditLimitPerPort {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetCbfcCreditLimitPerPort{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetCbfcCreditLimitPerPort) Unmarshal() unMarshalUltraEthernetCbfcCreditLimitPerPort {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetCbfcCreditLimitPerPort{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetCbfcCreditLimitPerPort) ToProto() (*otg.UltraEthernetCbfcCreditLimitPerPort, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetCbfcCreditLimitPerPort) FromProto(msg *otg.UltraEthernetCbfcCreditLimitPerPort) (UltraEthernetCbfcCreditLimitPerPort, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetCbfcCreditLimitPerPort) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetCbfcCreditLimitPerPort) FromPbText(value string) error {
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

func (m *marshalultraEthernetCbfcCreditLimitPerPort) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetCbfcCreditLimitPerPort) FromYaml(value string) error {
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

func (m *marshalultraEthernetCbfcCreditLimitPerPort) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetCbfcCreditLimitPerPort) FromJson(value string) error {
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

func (obj *ultraEthernetCbfcCreditLimitPerPort) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcCreditLimitPerPort) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcCreditLimitPerPort) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetCbfcCreditLimitPerPort) Clone() (UltraEthernetCbfcCreditLimitPerPort, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetCbfcCreditLimitPerPort()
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

// UltraEthernetCbfcCreditLimitPerPort is port based credit limit. The sender distributes total_credits among the
// lossless VCs.
type UltraEthernetCbfcCreditLimitPerPort interface {
	Validation
	// msg marshals UltraEthernetCbfcCreditLimitPerPort to protobuf object *otg.UltraEthernetCbfcCreditLimitPerPort
	// and doesn't set defaults
	msg() *otg.UltraEthernetCbfcCreditLimitPerPort
	// setMsg unmarshals UltraEthernetCbfcCreditLimitPerPort from protobuf object *otg.UltraEthernetCbfcCreditLimitPerPort
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetCbfcCreditLimitPerPort) UltraEthernetCbfcCreditLimitPerPort
	// provides marshal interface
	Marshal() marshalUltraEthernetCbfcCreditLimitPerPort
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetCbfcCreditLimitPerPort
	// validate validates UltraEthernetCbfcCreditLimitPerPort
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetCbfcCreditLimitPerPort, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// TotalCredits returns uint32, set in UltraEthernetCbfcCreditLimitPerPort.
	TotalCredits() uint32
	// SetTotalCredits assigns uint32 provided by user to UltraEthernetCbfcCreditLimitPerPort
	SetTotalCredits(value uint32) UltraEthernetCbfcCreditLimitPerPort
	// HasTotalCredits checks if TotalCredits has been set in UltraEthernetCbfcCreditLimitPerPort
	HasTotalCredits() bool
}

// The total number of credits available at the receiver, based on the
// receiver's buffer size. The sender's and
// receiver's total_credits must be equal.
// TotalCredits returns a uint32
func (obj *ultraEthernetCbfcCreditLimitPerPort) TotalCredits() uint32 {

	return *obj.obj.TotalCredits

}

// The total number of credits available at the receiver, based on the
// receiver's buffer size. The sender's and
// receiver's total_credits must be equal.
// TotalCredits returns a uint32
func (obj *ultraEthernetCbfcCreditLimitPerPort) HasTotalCredits() bool {
	return obj.obj.TotalCredits != nil
}

// The total number of credits available at the receiver, based on the
// receiver's buffer size. The sender's and
// receiver's total_credits must be equal.
// SetTotalCredits sets the uint32 value in the UltraEthernetCbfcCreditLimitPerPort object
func (obj *ultraEthernetCbfcCreditLimitPerPort) SetTotalCredits(value uint32) UltraEthernetCbfcCreditLimitPerPort {

	obj.obj.TotalCredits = &value
	return obj
}

func (obj *ultraEthernetCbfcCreditLimitPerPort) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.TotalCredits != nil {

		if *obj.obj.TotalCredits < 1 || *obj.obj.TotalCredits > 524287 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= UltraEthernetCbfcCreditLimitPerPort.TotalCredits <= 524287 but Got %d", *obj.obj.TotalCredits))
		}

	}

}

func (obj *ultraEthernetCbfcCreditLimitPerPort) setDefault() {
	if obj.obj.TotalCredits == nil {
		obj.SetTotalCredits(524287)
	}

}
