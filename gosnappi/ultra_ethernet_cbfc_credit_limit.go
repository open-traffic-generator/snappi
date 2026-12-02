package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetCbfcCreditLimit *****
type ultraEthernetCbfcCreditLimit struct {
	validation
	obj           *otg.UltraEthernetCbfcCreditLimit
	marshaller    marshalUltraEthernetCbfcCreditLimit
	unMarshaller  unMarshalUltraEthernetCbfcCreditLimit
	perPortHolder UltraEthernetCbfcCreditLimitPerPort
}

func NewUltraEthernetCbfcCreditLimit() UltraEthernetCbfcCreditLimit {
	obj := ultraEthernetCbfcCreditLimit{obj: &otg.UltraEthernetCbfcCreditLimit{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetCbfcCreditLimit) msg() *otg.UltraEthernetCbfcCreditLimit {
	return obj.obj
}

func (obj *ultraEthernetCbfcCreditLimit) setMsg(msg *otg.UltraEthernetCbfcCreditLimit) UltraEthernetCbfcCreditLimit {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetCbfcCreditLimit struct {
	obj *ultraEthernetCbfcCreditLimit
}

type marshalUltraEthernetCbfcCreditLimit interface {
	// ToProto marshals UltraEthernetCbfcCreditLimit to protobuf object *otg.UltraEthernetCbfcCreditLimit
	ToProto() (*otg.UltraEthernetCbfcCreditLimit, error)
	// ToPbText marshals UltraEthernetCbfcCreditLimit to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetCbfcCreditLimit to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetCbfcCreditLimit to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetCbfcCreditLimit struct {
	obj *ultraEthernetCbfcCreditLimit
}

type unMarshalUltraEthernetCbfcCreditLimit interface {
	// FromProto unmarshals UltraEthernetCbfcCreditLimit from protobuf object *otg.UltraEthernetCbfcCreditLimit
	FromProto(msg *otg.UltraEthernetCbfcCreditLimit) (UltraEthernetCbfcCreditLimit, error)
	// FromPbText unmarshals UltraEthernetCbfcCreditLimit from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetCbfcCreditLimit from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetCbfcCreditLimit from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetCbfcCreditLimit) Marshal() marshalUltraEthernetCbfcCreditLimit {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetCbfcCreditLimit{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetCbfcCreditLimit) Unmarshal() unMarshalUltraEthernetCbfcCreditLimit {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetCbfcCreditLimit{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetCbfcCreditLimit) ToProto() (*otg.UltraEthernetCbfcCreditLimit, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetCbfcCreditLimit) FromProto(msg *otg.UltraEthernetCbfcCreditLimit) (UltraEthernetCbfcCreditLimit, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetCbfcCreditLimit) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetCbfcCreditLimit) FromPbText(value string) error {
	retObj := proto.Unmarshal([]byte(value), m.obj.msg())
	if retObj != nil {
		return retObj
	}
	m.obj.setNil()
	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return retObj
}

func (m *marshalultraEthernetCbfcCreditLimit) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetCbfcCreditLimit) FromYaml(value string) error {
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
	m.obj.setNil()
	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return nil
}

func (m *marshalultraEthernetCbfcCreditLimit) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetCbfcCreditLimit) FromJson(value string) error {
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
	m.obj.setNil()
	err := m.obj.validateToAndFrom()
	if err != nil {
		return err
	}
	return nil
}

func (obj *ultraEthernetCbfcCreditLimit) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcCreditLimit) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcCreditLimit) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetCbfcCreditLimit) Clone() (UltraEthernetCbfcCreditLimit, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetCbfcCreditLimit()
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

func (obj *ultraEthernetCbfcCreditLimit) setNil() {
	obj.perPortHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// UltraEthernetCbfcCreditLimit is the method used to set CBFC credit limits.
type UltraEthernetCbfcCreditLimit interface {
	Validation
	// msg marshals UltraEthernetCbfcCreditLimit to protobuf object *otg.UltraEthernetCbfcCreditLimit
	// and doesn't set defaults
	msg() *otg.UltraEthernetCbfcCreditLimit
	// setMsg unmarshals UltraEthernetCbfcCreditLimit from protobuf object *otg.UltraEthernetCbfcCreditLimit
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetCbfcCreditLimit) UltraEthernetCbfcCreditLimit
	// provides marshal interface
	Marshal() marshalUltraEthernetCbfcCreditLimit
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetCbfcCreditLimit
	// validate validates UltraEthernetCbfcCreditLimit
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetCbfcCreditLimit, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns UltraEthernetCbfcCreditLimitChoiceEnum, set in UltraEthernetCbfcCreditLimit
	Choice() UltraEthernetCbfcCreditLimitChoiceEnum
	// setChoice assigns UltraEthernetCbfcCreditLimitChoiceEnum provided by user to UltraEthernetCbfcCreditLimit
	setChoice(value UltraEthernetCbfcCreditLimitChoiceEnum) UltraEthernetCbfcCreditLimit
	// HasChoice checks if Choice has been set in UltraEthernetCbfcCreditLimit
	HasChoice() bool
	// getter for PerVc to set choice.
	PerVc()
	// PerPort returns UltraEthernetCbfcCreditLimitPerPort, set in UltraEthernetCbfcCreditLimit.
	// UltraEthernetCbfcCreditLimitPerPort is port based credit limit. The sender distributes total_credits among the
	// lossless VCs.
	PerPort() UltraEthernetCbfcCreditLimitPerPort
	// SetPerPort assigns UltraEthernetCbfcCreditLimitPerPort provided by user to UltraEthernetCbfcCreditLimit.
	// UltraEthernetCbfcCreditLimitPerPort is port based credit limit. The sender distributes total_credits among the
	// lossless VCs.
	SetPerPort(value UltraEthernetCbfcCreditLimitPerPort) UltraEthernetCbfcCreditLimit
	// HasPerPort checks if PerPort has been set in UltraEthernetCbfcCreditLimit
	HasPerPort() bool
	setNil()
}

type UltraEthernetCbfcCreditLimitChoiceEnum string

// Enum of Choice on UltraEthernetCbfcCreditLimit
var UltraEthernetCbfcCreditLimitChoice = struct {
	PER_PORT UltraEthernetCbfcCreditLimitChoiceEnum
	PER_VC   UltraEthernetCbfcCreditLimitChoiceEnum
}{
	PER_PORT: UltraEthernetCbfcCreditLimitChoiceEnum("per_port"),
	PER_VC:   UltraEthernetCbfcCreditLimitChoiceEnum("per_vc"),
}

func (obj *ultraEthernetCbfcCreditLimit) Choice() UltraEthernetCbfcCreditLimitChoiceEnum {
	return UltraEthernetCbfcCreditLimitChoiceEnum(obj.obj.Choice.Enum().String())
}

// getter for PerVc to set choice
func (obj *ultraEthernetCbfcCreditLimit) PerVc() {
	obj.setChoice(UltraEthernetCbfcCreditLimitChoice.PER_VC)
}

// - per_port: a single total credit limit (total_credits) is set and the
// sender distributes it among the lossless VCs.
// - per_vc: an individual credit limit is set on each lossless VC (see the
// VC credit_limit); TotalCredits is then zero.
// Choice returns a string
func (obj *ultraEthernetCbfcCreditLimit) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *ultraEthernetCbfcCreditLimit) setChoice(value UltraEthernetCbfcCreditLimitChoiceEnum) UltraEthernetCbfcCreditLimit {
	intValue, ok := otg.UltraEthernetCbfcCreditLimit_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetCbfcCreditLimitChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetCbfcCreditLimit_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.PerPort = nil
	obj.perPortHolder = nil

	if value == UltraEthernetCbfcCreditLimitChoice.PER_PORT {
		obj.obj.PerPort = NewUltraEthernetCbfcCreditLimitPerPort().msg()
	}

	return obj
}

// description is TBD
// PerPort returns a UltraEthernetCbfcCreditLimitPerPort
func (obj *ultraEthernetCbfcCreditLimit) PerPort() UltraEthernetCbfcCreditLimitPerPort {
	if obj.obj.PerPort == nil {
		obj.setChoice(UltraEthernetCbfcCreditLimitChoice.PER_PORT)
	}
	if obj.perPortHolder == nil {
		obj.perPortHolder = &ultraEthernetCbfcCreditLimitPerPort{obj: obj.obj.PerPort}
	}
	return obj.perPortHolder
}

// description is TBD
// PerPort returns a UltraEthernetCbfcCreditLimitPerPort
func (obj *ultraEthernetCbfcCreditLimit) HasPerPort() bool {
	return obj.obj.PerPort != nil
}

// description is TBD
// SetPerPort sets the UltraEthernetCbfcCreditLimitPerPort value in the UltraEthernetCbfcCreditLimit object
func (obj *ultraEthernetCbfcCreditLimit) SetPerPort(value UltraEthernetCbfcCreditLimitPerPort) UltraEthernetCbfcCreditLimit {
	obj.setChoice(UltraEthernetCbfcCreditLimitChoice.PER_PORT)
	obj.perPortHolder = nil
	obj.obj.PerPort = value.msg()

	return obj
}

func (obj *ultraEthernetCbfcCreditLimit) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.PerPort != nil {

		obj.PerPort().validateObj(vObj, set_default)
	}

}

func (obj *ultraEthernetCbfcCreditLimit) setDefault() {
	var choices_set int = 0
	var choice UltraEthernetCbfcCreditLimitChoiceEnum

	if obj.obj.PerPort != nil {
		choices_set += 1
		choice = UltraEthernetCbfcCreditLimitChoice.PER_PORT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(UltraEthernetCbfcCreditLimitChoice.PER_PORT)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in UltraEthernetCbfcCreditLimit")
			}
		} else {
			intVal := otg.UltraEthernetCbfcCreditLimit_Choice_Enum_value[string(choice)]
			enumValue := otg.UltraEthernetCbfcCreditLimit_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
