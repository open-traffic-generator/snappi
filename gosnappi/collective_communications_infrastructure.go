package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsInfrastructure *****
type collectiveCommunicationsInfrastructure struct {
	validation
	obj                  *otg.CollectiveCommunicationsInfrastructure
	marshaller           marshalCollectiveCommunicationsInfrastructure
	unMarshaller         unMarshalCollectiveCommunicationsInfrastructure
	simpleImplicitHolder CollectiveCommunicationsSimpleImplicitInfrastructure
}

func NewCollectiveCommunicationsInfrastructure() CollectiveCommunicationsInfrastructure {
	obj := collectiveCommunicationsInfrastructure{obj: &otg.CollectiveCommunicationsInfrastructure{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsInfrastructure) msg() *otg.CollectiveCommunicationsInfrastructure {
	return obj.obj
}

func (obj *collectiveCommunicationsInfrastructure) setMsg(msg *otg.CollectiveCommunicationsInfrastructure) CollectiveCommunicationsInfrastructure {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsInfrastructure struct {
	obj *collectiveCommunicationsInfrastructure
}

type marshalCollectiveCommunicationsInfrastructure interface {
	// ToProto marshals CollectiveCommunicationsInfrastructure to protobuf object *otg.CollectiveCommunicationsInfrastructure
	ToProto() (*otg.CollectiveCommunicationsInfrastructure, error)
	// ToPbText marshals CollectiveCommunicationsInfrastructure to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsInfrastructure to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsInfrastructure to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsInfrastructure struct {
	obj *collectiveCommunicationsInfrastructure
}

type unMarshalCollectiveCommunicationsInfrastructure interface {
	// FromProto unmarshals CollectiveCommunicationsInfrastructure from protobuf object *otg.CollectiveCommunicationsInfrastructure
	FromProto(msg *otg.CollectiveCommunicationsInfrastructure) (CollectiveCommunicationsInfrastructure, error)
	// FromPbText unmarshals CollectiveCommunicationsInfrastructure from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsInfrastructure from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsInfrastructure from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsInfrastructure) Marshal() marshalCollectiveCommunicationsInfrastructure {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsInfrastructure{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsInfrastructure) Unmarshal() unMarshalCollectiveCommunicationsInfrastructure {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsInfrastructure{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsInfrastructure) ToProto() (*otg.CollectiveCommunicationsInfrastructure, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsInfrastructure) FromProto(msg *otg.CollectiveCommunicationsInfrastructure) (CollectiveCommunicationsInfrastructure, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsInfrastructure) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsInfrastructure) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsInfrastructure) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsInfrastructure) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsInfrastructure) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsInfrastructure) FromJson(value string) error {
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

func (obj *collectiveCommunicationsInfrastructure) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsInfrastructure) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsInfrastructure) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsInfrastructure) Clone() (CollectiveCommunicationsInfrastructure, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsInfrastructure()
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

func (obj *collectiveCommunicationsInfrastructure) setNil() {
	obj.simpleImplicitHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsInfrastructure is the declaration of the system testbed.
type CollectiveCommunicationsInfrastructure interface {
	Validation
	// msg marshals CollectiveCommunicationsInfrastructure to protobuf object *otg.CollectiveCommunicationsInfrastructure
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsInfrastructure
	// setMsg unmarshals CollectiveCommunicationsInfrastructure from protobuf object *otg.CollectiveCommunicationsInfrastructure
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsInfrastructure) CollectiveCommunicationsInfrastructure
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsInfrastructure
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsInfrastructure
	// validate validates CollectiveCommunicationsInfrastructure
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsInfrastructure, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsInfrastructureChoiceEnum, set in CollectiveCommunicationsInfrastructure
	Choice() CollectiveCommunicationsInfrastructureChoiceEnum
	// setChoice assigns CollectiveCommunicationsInfrastructureChoiceEnum provided by user to CollectiveCommunicationsInfrastructure
	setChoice(value CollectiveCommunicationsInfrastructureChoiceEnum) CollectiveCommunicationsInfrastructure
	// HasChoice checks if Choice has been set in CollectiveCommunicationsInfrastructure
	HasChoice() bool
	// SimpleImplicit returns CollectiveCommunicationsSimpleImplicitInfrastructure, set in CollectiveCommunicationsInfrastructure.
	// CollectiveCommunicationsSimpleImplicitInfrastructure is a simple infrastructure consisting of a number of generic hosts, each with a number of XPUs, each XPU
	// connected 1:1 to a NIC.
	//
	// To set up a number of hosts, the user will declare as many devices as there are hosts. For each host, they
	// will add as many ethernets as there are XPUs in that host, with the understanding that one NIC maps to
	// one XPU. The ethernets can then be connected to declared test ports.
	//
	// Ranks are automatically mapped to the implicitly defined XPUs as per the order of definition of devices and
	// their ethernets: for each device in the order of definition, we go over each ethernet in the device, in their
	// order of definition, and assign the next rank in order (0, 1, 2 etc.) to the XPU corresponding to the ethernet.
	//
	// With this simple mapping option, the user may not declare devices for any other purpose, as they will be
	// taken to be a host.
	//
	// Specific implementations may introduce extra restrictions, such as requiring that all hosts define the same
	// number of XPUs.
	SimpleImplicit() CollectiveCommunicationsSimpleImplicitInfrastructure
	// SetSimpleImplicit assigns CollectiveCommunicationsSimpleImplicitInfrastructure provided by user to CollectiveCommunicationsInfrastructure.
	// CollectiveCommunicationsSimpleImplicitInfrastructure is a simple infrastructure consisting of a number of generic hosts, each with a number of XPUs, each XPU
	// connected 1:1 to a NIC.
	//
	// To set up a number of hosts, the user will declare as many devices as there are hosts. For each host, they
	// will add as many ethernets as there are XPUs in that host, with the understanding that one NIC maps to
	// one XPU. The ethernets can then be connected to declared test ports.
	//
	// Ranks are automatically mapped to the implicitly defined XPUs as per the order of definition of devices and
	// their ethernets: for each device in the order of definition, we go over each ethernet in the device, in their
	// order of definition, and assign the next rank in order (0, 1, 2 etc.) to the XPU corresponding to the ethernet.
	//
	// With this simple mapping option, the user may not declare devices for any other purpose, as they will be
	// taken to be a host.
	//
	// Specific implementations may introduce extra restrictions, such as requiring that all hosts define the same
	// number of XPUs.
	SetSimpleImplicit(value CollectiveCommunicationsSimpleImplicitInfrastructure) CollectiveCommunicationsInfrastructure
	// HasSimpleImplicit checks if SimpleImplicit has been set in CollectiveCommunicationsInfrastructure
	HasSimpleImplicit() bool
	setNil()
}

type CollectiveCommunicationsInfrastructureChoiceEnum string

// Enum of Choice on CollectiveCommunicationsInfrastructure
var CollectiveCommunicationsInfrastructureChoice = struct {
	SIMPLE_IMPLICIT CollectiveCommunicationsInfrastructureChoiceEnum
}{
	SIMPLE_IMPLICIT: CollectiveCommunicationsInfrastructureChoiceEnum("simple_implicit"),
}

func (obj *collectiveCommunicationsInfrastructure) Choice() CollectiveCommunicationsInfrastructureChoiceEnum {
	return CollectiveCommunicationsInfrastructureChoiceEnum(obj.obj.Choice.Enum().String())
}

// Selects how the infrastructure is specified.
// Choice returns a string
func (obj *collectiveCommunicationsInfrastructure) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *collectiveCommunicationsInfrastructure) setChoice(value CollectiveCommunicationsInfrastructureChoiceEnum) CollectiveCommunicationsInfrastructure {
	intValue, ok := otg.CollectiveCommunicationsInfrastructure_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsInfrastructureChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsInfrastructure_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.SimpleImplicit = nil
	obj.simpleImplicitHolder = nil

	if value == CollectiveCommunicationsInfrastructureChoice.SIMPLE_IMPLICIT {
		obj.obj.SimpleImplicit = NewCollectiveCommunicationsSimpleImplicitInfrastructure().msg()
	}

	return obj
}

// A simple infrastructure consisting of a number of generic hosts, each with a number of XPUs, each XPU
// connected 1:1 to a NIC. The user needs only define the hosts as OTG devices, associated NICs as OTG
// ethernets, and the test ports as OTG ports, with the rest of the connections and rank mapping being
// implicitly derived by the implementation as per the rules and parameters defined here.
// SimpleImplicit returns a CollectiveCommunicationsSimpleImplicitInfrastructure
func (obj *collectiveCommunicationsInfrastructure) SimpleImplicit() CollectiveCommunicationsSimpleImplicitInfrastructure {
	if obj.obj.SimpleImplicit == nil {
		obj.setChoice(CollectiveCommunicationsInfrastructureChoice.SIMPLE_IMPLICIT)
	}
	if obj.simpleImplicitHolder == nil {
		obj.simpleImplicitHolder = &collectiveCommunicationsSimpleImplicitInfrastructure{obj: obj.obj.SimpleImplicit}
	}
	return obj.simpleImplicitHolder
}

// A simple infrastructure consisting of a number of generic hosts, each with a number of XPUs, each XPU
// connected 1:1 to a NIC. The user needs only define the hosts as OTG devices, associated NICs as OTG
// ethernets, and the test ports as OTG ports, with the rest of the connections and rank mapping being
// implicitly derived by the implementation as per the rules and parameters defined here.
// SimpleImplicit returns a CollectiveCommunicationsSimpleImplicitInfrastructure
func (obj *collectiveCommunicationsInfrastructure) HasSimpleImplicit() bool {
	return obj.obj.SimpleImplicit != nil
}

// A simple infrastructure consisting of a number of generic hosts, each with a number of XPUs, each XPU
// connected 1:1 to a NIC. The user needs only define the hosts as OTG devices, associated NICs as OTG
// ethernets, and the test ports as OTG ports, with the rest of the connections and rank mapping being
// implicitly derived by the implementation as per the rules and parameters defined here.
// SetSimpleImplicit sets the CollectiveCommunicationsSimpleImplicitInfrastructure value in the CollectiveCommunicationsInfrastructure object
func (obj *collectiveCommunicationsInfrastructure) SetSimpleImplicit(value CollectiveCommunicationsSimpleImplicitInfrastructure) CollectiveCommunicationsInfrastructure {
	obj.setChoice(CollectiveCommunicationsInfrastructureChoice.SIMPLE_IMPLICIT)
	obj.simpleImplicitHolder = nil
	obj.obj.SimpleImplicit = value.msg()

	return obj
}

func (obj *collectiveCommunicationsInfrastructure) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.SimpleImplicit != nil {

		obj.SimpleImplicit().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsInfrastructure) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsInfrastructureChoiceEnum

	if obj.obj.SimpleImplicit != nil {
		choices_set += 1
		choice = CollectiveCommunicationsInfrastructureChoice.SIMPLE_IMPLICIT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(CollectiveCommunicationsInfrastructureChoice.SIMPLE_IMPLICIT)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsInfrastructure")
			}
		} else {
			intVal := otg.CollectiveCommunicationsInfrastructure_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsInfrastructure_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
