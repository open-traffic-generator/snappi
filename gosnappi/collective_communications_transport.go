package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsTransport *****
type collectiveCommunicationsTransport struct {
	validation
	obj          *otg.CollectiveCommunicationsTransport
	marshaller   marshalCollectiveCommunicationsTransport
	unMarshaller unMarshalCollectiveCommunicationsTransport
	rocev2Holder CollectiveCommunicationsRocev2TransportSettings
}

func NewCollectiveCommunicationsTransport() CollectiveCommunicationsTransport {
	obj := collectiveCommunicationsTransport{obj: &otg.CollectiveCommunicationsTransport{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsTransport) msg() *otg.CollectiveCommunicationsTransport {
	return obj.obj
}

func (obj *collectiveCommunicationsTransport) setMsg(msg *otg.CollectiveCommunicationsTransport) CollectiveCommunicationsTransport {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsTransport struct {
	obj *collectiveCommunicationsTransport
}

type marshalCollectiveCommunicationsTransport interface {
	// ToProto marshals CollectiveCommunicationsTransport to protobuf object *otg.CollectiveCommunicationsTransport
	ToProto() (*otg.CollectiveCommunicationsTransport, error)
	// ToPbText marshals CollectiveCommunicationsTransport to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsTransport to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsTransport to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsTransport struct {
	obj *collectiveCommunicationsTransport
}

type unMarshalCollectiveCommunicationsTransport interface {
	// FromProto unmarshals CollectiveCommunicationsTransport from protobuf object *otg.CollectiveCommunicationsTransport
	FromProto(msg *otg.CollectiveCommunicationsTransport) (CollectiveCommunicationsTransport, error)
	// FromPbText unmarshals CollectiveCommunicationsTransport from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsTransport from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsTransport from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsTransport) Marshal() marshalCollectiveCommunicationsTransport {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsTransport{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsTransport) Unmarshal() unMarshalCollectiveCommunicationsTransport {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsTransport{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsTransport) ToProto() (*otg.CollectiveCommunicationsTransport, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsTransport) FromProto(msg *otg.CollectiveCommunicationsTransport) (CollectiveCommunicationsTransport, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsTransport) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsTransport) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsTransport) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsTransport) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsTransport) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsTransport) FromJson(value string) error {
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

func (obj *collectiveCommunicationsTransport) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsTransport) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsTransport) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsTransport) Clone() (CollectiveCommunicationsTransport, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsTransport()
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

func (obj *collectiveCommunicationsTransport) setNil() {
	obj.rocev2Holder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsTransport is selects the network transport used to carry the workload's traffic and provides additional settings for that transport, if any.
type CollectiveCommunicationsTransport interface {
	Validation
	// msg marshals CollectiveCommunicationsTransport to protobuf object *otg.CollectiveCommunicationsTransport
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsTransport
	// setMsg unmarshals CollectiveCommunicationsTransport from protobuf object *otg.CollectiveCommunicationsTransport
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsTransport) CollectiveCommunicationsTransport
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsTransport
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsTransport
	// validate validates CollectiveCommunicationsTransport
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsTransport, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsTransportChoiceEnum, set in CollectiveCommunicationsTransport
	Choice() CollectiveCommunicationsTransportChoiceEnum
	// setChoice assigns CollectiveCommunicationsTransportChoiceEnum provided by user to CollectiveCommunicationsTransport
	setChoice(value CollectiveCommunicationsTransportChoiceEnum) CollectiveCommunicationsTransport
	// HasChoice checks if Choice has been set in CollectiveCommunicationsTransport
	HasChoice() bool
	// Rocev2 returns CollectiveCommunicationsRocev2TransportSettings, set in CollectiveCommunicationsTransport.
	// CollectiveCommunicationsRocev2TransportSettings is workload-level RoCEv2 transport settings, applied uniformly across every rank pair using this transport.
	Rocev2() CollectiveCommunicationsRocev2TransportSettings
	// SetRocev2 assigns CollectiveCommunicationsRocev2TransportSettings provided by user to CollectiveCommunicationsTransport.
	// CollectiveCommunicationsRocev2TransportSettings is workload-level RoCEv2 transport settings, applied uniformly across every rank pair using this transport.
	SetRocev2(value CollectiveCommunicationsRocev2TransportSettings) CollectiveCommunicationsTransport
	// HasRocev2 checks if Rocev2 has been set in CollectiveCommunicationsTransport
	HasRocev2() bool
	setNil()
}

type CollectiveCommunicationsTransportChoiceEnum string

// Enum of Choice on CollectiveCommunicationsTransport
var CollectiveCommunicationsTransportChoice = struct {
	ROCEV2 CollectiveCommunicationsTransportChoiceEnum
}{
	ROCEV2: CollectiveCommunicationsTransportChoiceEnum("rocev2"),
}

func (obj *collectiveCommunicationsTransport) Choice() CollectiveCommunicationsTransportChoiceEnum {
	return CollectiveCommunicationsTransportChoiceEnum(obj.obj.Choice.Enum().String())
}

// Selects the network transport.
// Choice returns a string
func (obj *collectiveCommunicationsTransport) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *collectiveCommunicationsTransport) setChoice(value CollectiveCommunicationsTransportChoiceEnum) CollectiveCommunicationsTransport {
	intValue, ok := otg.CollectiveCommunicationsTransport_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsTransportChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsTransport_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Rocev2 = nil
	obj.rocev2Holder = nil

	if value == CollectiveCommunicationsTransportChoice.ROCEV2 {
		obj.obj.Rocev2 = NewCollectiveCommunicationsRocev2TransportSettings().msg()
	}

	return obj
}

// RoCEv2 transport settings.
// Rocev2 returns a CollectiveCommunicationsRocev2TransportSettings
func (obj *collectiveCommunicationsTransport) Rocev2() CollectiveCommunicationsRocev2TransportSettings {
	if obj.obj.Rocev2 == nil {
		obj.setChoice(CollectiveCommunicationsTransportChoice.ROCEV2)
	}
	if obj.rocev2Holder == nil {
		obj.rocev2Holder = &collectiveCommunicationsRocev2TransportSettings{obj: obj.obj.Rocev2}
	}
	return obj.rocev2Holder
}

// RoCEv2 transport settings.
// Rocev2 returns a CollectiveCommunicationsRocev2TransportSettings
func (obj *collectiveCommunicationsTransport) HasRocev2() bool {
	return obj.obj.Rocev2 != nil
}

// RoCEv2 transport settings.
// SetRocev2 sets the CollectiveCommunicationsRocev2TransportSettings value in the CollectiveCommunicationsTransport object
func (obj *collectiveCommunicationsTransport) SetRocev2(value CollectiveCommunicationsRocev2TransportSettings) CollectiveCommunicationsTransport {
	obj.setChoice(CollectiveCommunicationsTransportChoice.ROCEV2)
	obj.rocev2Holder = nil
	obj.obj.Rocev2 = value.msg()

	return obj
}

func (obj *collectiveCommunicationsTransport) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Rocev2 != nil {

		obj.Rocev2().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsTransport) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsTransportChoiceEnum

	if obj.obj.Rocev2 != nil {
		choices_set += 1
		choice = CollectiveCommunicationsTransportChoice.ROCEV2
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(CollectiveCommunicationsTransportChoice.ROCEV2)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsTransport")
			}
		} else {
			intVal := otg.CollectiveCommunicationsTransport_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsTransport_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
