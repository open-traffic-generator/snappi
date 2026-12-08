package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** Rocev2DataTraffic *****
type rocev2DataTraffic struct {
	validation
	obj          *otg.Rocev2DataTraffic
	marshaller   marshalRocev2DataTraffic
	unMarshaller unMarshalRocev2DataTraffic
	ipDscpHolder Rocev2DataTrafficPriorityValue
}

func NewRocev2DataTraffic() Rocev2DataTraffic {
	obj := rocev2DataTraffic{obj: &otg.Rocev2DataTraffic{}}
	obj.setDefault()
	return &obj
}

func (obj *rocev2DataTraffic) msg() *otg.Rocev2DataTraffic {
	return obj.obj
}

func (obj *rocev2DataTraffic) setMsg(msg *otg.Rocev2DataTraffic) Rocev2DataTraffic {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalrocev2DataTraffic struct {
	obj *rocev2DataTraffic
}

type marshalRocev2DataTraffic interface {
	// ToProto marshals Rocev2DataTraffic to protobuf object *otg.Rocev2DataTraffic
	ToProto() (*otg.Rocev2DataTraffic, error)
	// ToPbText marshals Rocev2DataTraffic to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals Rocev2DataTraffic to YAML text
	ToYaml() (string, error)
	// ToJson marshals Rocev2DataTraffic to JSON text
	ToJson() (string, error)
}

type unMarshalrocev2DataTraffic struct {
	obj *rocev2DataTraffic
}

type unMarshalRocev2DataTraffic interface {
	// FromProto unmarshals Rocev2DataTraffic from protobuf object *otg.Rocev2DataTraffic
	FromProto(msg *otg.Rocev2DataTraffic) (Rocev2DataTraffic, error)
	// FromPbText unmarshals Rocev2DataTraffic from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals Rocev2DataTraffic from YAML text
	FromYaml(value string) error
	// FromJson unmarshals Rocev2DataTraffic from JSON text
	FromJson(value string) error
}

func (obj *rocev2DataTraffic) Marshal() marshalRocev2DataTraffic {
	if obj.marshaller == nil {
		obj.marshaller = &marshalrocev2DataTraffic{obj: obj}
	}
	return obj.marshaller
}

func (obj *rocev2DataTraffic) Unmarshal() unMarshalRocev2DataTraffic {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalrocev2DataTraffic{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalrocev2DataTraffic) ToProto() (*otg.Rocev2DataTraffic, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalrocev2DataTraffic) FromProto(msg *otg.Rocev2DataTraffic) (Rocev2DataTraffic, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalrocev2DataTraffic) ToPbText() (string, error) {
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

func (m *unMarshalrocev2DataTraffic) FromPbText(value string) error {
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

func (m *marshalrocev2DataTraffic) ToYaml() (string, error) {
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

func (m *unMarshalrocev2DataTraffic) FromYaml(value string) error {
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

func (m *marshalrocev2DataTraffic) ToJson() (string, error) {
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

func (m *unMarshalrocev2DataTraffic) FromJson(value string) error {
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

func (obj *rocev2DataTraffic) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *rocev2DataTraffic) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *rocev2DataTraffic) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *rocev2DataTraffic) Clone() (Rocev2DataTraffic, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewRocev2DataTraffic()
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

func (obj *rocev2DataTraffic) setNil() {
	obj.ipDscpHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// Rocev2DataTraffic is dSCP and ECN code points for the RDMA data packets sent from this port.
type Rocev2DataTraffic interface {
	Validation
	// msg marshals Rocev2DataTraffic to protobuf object *otg.Rocev2DataTraffic
	// and doesn't set defaults
	msg() *otg.Rocev2DataTraffic
	// setMsg unmarshals Rocev2DataTraffic from protobuf object *otg.Rocev2DataTraffic
	// and doesn't set defaults
	setMsg(*otg.Rocev2DataTraffic) Rocev2DataTraffic
	// provides marshal interface
	Marshal() marshalRocev2DataTraffic
	// provides unmarshal interface
	Unmarshal() unMarshalRocev2DataTraffic
	// validate validates Rocev2DataTraffic
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (Rocev2DataTraffic, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns Rocev2DataTrafficChoiceEnum, set in Rocev2DataTraffic
	Choice() Rocev2DataTrafficChoiceEnum
	// setChoice assigns Rocev2DataTrafficChoiceEnum provided by user to Rocev2DataTraffic
	setChoice(value Rocev2DataTrafficChoiceEnum) Rocev2DataTraffic
	// HasChoice checks if Choice has been set in Rocev2DataTraffic
	HasChoice() bool
	// IpDscp returns Rocev2DataTrafficPriorityValue, set in Rocev2DataTraffic.
	// Rocev2DataTrafficPriorityValue is priority value for the RDMA data packets.
	IpDscp() Rocev2DataTrafficPriorityValue
	// SetIpDscp assigns Rocev2DataTrafficPriorityValue provided by user to Rocev2DataTraffic.
	// Rocev2DataTrafficPriorityValue is priority value for the RDMA data packets.
	SetIpDscp(value Rocev2DataTrafficPriorityValue) Rocev2DataTraffic
	// HasIpDscp checks if IpDscp has been set in Rocev2DataTraffic
	HasIpDscp() bool
	// EcnValue returns Rocev2DataTrafficEcnValueEnum, set in Rocev2DataTraffic
	EcnValue() Rocev2DataTrafficEcnValueEnum
	// SetEcnValue assigns Rocev2DataTrafficEcnValueEnum provided by user to Rocev2DataTraffic
	SetEcnValue(value Rocev2DataTrafficEcnValueEnum) Rocev2DataTraffic
	// HasEcnValue checks if EcnValue has been set in Rocev2DataTraffic
	HasEcnValue() bool
	setNil()
}

type Rocev2DataTrafficChoiceEnum string

// Enum of Choice on Rocev2DataTraffic
var Rocev2DataTrafficChoice = struct {
	IP_DSCP Rocev2DataTrafficChoiceEnum
}{
	IP_DSCP: Rocev2DataTrafficChoiceEnum("ip_dscp"),
}

func (obj *rocev2DataTraffic) Choice() Rocev2DataTrafficChoiceEnum {
	return Rocev2DataTrafficChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *rocev2DataTraffic) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *rocev2DataTraffic) setChoice(value Rocev2DataTrafficChoiceEnum) Rocev2DataTraffic {
	intValue, ok := otg.Rocev2DataTraffic_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on Rocev2DataTrafficChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.Rocev2DataTraffic_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.IpDscp = nil
	obj.ipDscpHolder = nil

	if value == Rocev2DataTrafficChoice.IP_DSCP {
		obj.obj.IpDscp = NewRocev2DataTrafficPriorityValue().msg()
	}

	return obj
}

// IP DSCP value for the RDMA data packets.
// IpDscp returns a Rocev2DataTrafficPriorityValue
func (obj *rocev2DataTraffic) IpDscp() Rocev2DataTrafficPriorityValue {
	if obj.obj.IpDscp == nil {
		obj.setChoice(Rocev2DataTrafficChoice.IP_DSCP)
	}
	if obj.ipDscpHolder == nil {
		obj.ipDscpHolder = &rocev2DataTrafficPriorityValue{obj: obj.obj.IpDscp}
	}
	return obj.ipDscpHolder
}

// IP DSCP value for the RDMA data packets.
// IpDscp returns a Rocev2DataTrafficPriorityValue
func (obj *rocev2DataTraffic) HasIpDscp() bool {
	return obj.obj.IpDscp != nil
}

// IP DSCP value for the RDMA data packets.
// SetIpDscp sets the Rocev2DataTrafficPriorityValue value in the Rocev2DataTraffic object
func (obj *rocev2DataTraffic) SetIpDscp(value Rocev2DataTrafficPriorityValue) Rocev2DataTraffic {
	obj.setChoice(Rocev2DataTrafficChoice.IP_DSCP)
	obj.ipDscpHolder = nil
	obj.obj.IpDscp = value.msg()

	return obj
}

type Rocev2DataTrafficEcnValueEnum string

// Enum of EcnValue on Rocev2DataTraffic
var Rocev2DataTrafficEcnValue = struct {
	NON_ECT Rocev2DataTrafficEcnValueEnum
	ECT_1   Rocev2DataTrafficEcnValueEnum
	ECT_0   Rocev2DataTrafficEcnValueEnum
	CE      Rocev2DataTrafficEcnValueEnum
}{
	NON_ECT: Rocev2DataTrafficEcnValueEnum("non_ect"),
	ECT_1:   Rocev2DataTrafficEcnValueEnum("ect_1"),
	ECT_0:   Rocev2DataTrafficEcnValueEnum("ect_0"),
	CE:      Rocev2DataTrafficEcnValueEnum("ce"),
}

func (obj *rocev2DataTraffic) EcnValue() Rocev2DataTrafficEcnValueEnum {
	return Rocev2DataTrafficEcnValueEnum(obj.obj.EcnValue.Enum().String())
}

// ECN code point to add in the RDMA data packets.
// EcnValue returns a string
func (obj *rocev2DataTraffic) HasEcnValue() bool {
	return obj.obj.EcnValue != nil
}

func (obj *rocev2DataTraffic) SetEcnValue(value Rocev2DataTrafficEcnValueEnum) Rocev2DataTraffic {
	intValue, ok := otg.Rocev2DataTraffic_EcnValue_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on Rocev2DataTrafficEcnValueEnum", string(value)))
		return obj
	}
	enumValue := otg.Rocev2DataTraffic_EcnValue_Enum(intValue)
	obj.obj.EcnValue = &enumValue

	return obj
}

func (obj *rocev2DataTraffic) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.IpDscp != nil {

		obj.IpDscp().validateObj(vObj, set_default)
	}

}

func (obj *rocev2DataTraffic) setDefault() {
	var choices_set int = 0
	var choice Rocev2DataTrafficChoiceEnum

	if obj.obj.IpDscp != nil {
		choices_set += 1
		choice = Rocev2DataTrafficChoice.IP_DSCP
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(Rocev2DataTrafficChoice.IP_DSCP)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in Rocev2DataTraffic")
			}
		} else {
			intVal := otg.Rocev2DataTraffic_Choice_Enum_value[string(choice)]
			enumValue := otg.Rocev2DataTraffic_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

	if obj.obj.EcnValue == nil {
		obj.SetEcnValue(Rocev2DataTrafficEcnValue.ECT_1)

	}

}
