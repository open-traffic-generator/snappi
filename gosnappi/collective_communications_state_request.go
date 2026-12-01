package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsStateRequest *****
type collectiveCommunicationsStateRequest struct {
	validation
	obj          *otg.CollectiveCommunicationsStateRequest
	marshaller   marshalCollectiveCommunicationsStateRequest
	unMarshaller unMarshalCollectiveCommunicationsStateRequest
}

func NewCollectiveCommunicationsStateRequest() CollectiveCommunicationsStateRequest {
	obj := collectiveCommunicationsStateRequest{obj: &otg.CollectiveCommunicationsStateRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsStateRequest) msg() *otg.CollectiveCommunicationsStateRequest {
	return obj.obj
}

func (obj *collectiveCommunicationsStateRequest) setMsg(msg *otg.CollectiveCommunicationsStateRequest) CollectiveCommunicationsStateRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsStateRequest struct {
	obj *collectiveCommunicationsStateRequest
}

type marshalCollectiveCommunicationsStateRequest interface {
	// ToProto marshals CollectiveCommunicationsStateRequest to protobuf object *otg.CollectiveCommunicationsStateRequest
	ToProto() (*otg.CollectiveCommunicationsStateRequest, error)
	// ToPbText marshals CollectiveCommunicationsStateRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsStateRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsStateRequest to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsStateRequest struct {
	obj *collectiveCommunicationsStateRequest
}

type unMarshalCollectiveCommunicationsStateRequest interface {
	// FromProto unmarshals CollectiveCommunicationsStateRequest from protobuf object *otg.CollectiveCommunicationsStateRequest
	FromProto(msg *otg.CollectiveCommunicationsStateRequest) (CollectiveCommunicationsStateRequest, error)
	// FromPbText unmarshals CollectiveCommunicationsStateRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsStateRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsStateRequest from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsStateRequest) Marshal() marshalCollectiveCommunicationsStateRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsStateRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsStateRequest) Unmarshal() unMarshalCollectiveCommunicationsStateRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsStateRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsStateRequest) ToProto() (*otg.CollectiveCommunicationsStateRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsStateRequest) FromProto(msg *otg.CollectiveCommunicationsStateRequest) (CollectiveCommunicationsStateRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsStateRequest) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsStateRequest) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsStateRequest) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsStateRequest) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsStateRequest) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsStateRequest) FromJson(value string) error {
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

func (obj *collectiveCommunicationsStateRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsStateRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsStateRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsStateRequest) Clone() (CollectiveCommunicationsStateRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsStateRequest()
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

// CollectiveCommunicationsStateRequest is the request to retrieve execution/run states of the configured collective benchmark.
type CollectiveCommunicationsStateRequest interface {
	Validation
	// msg marshals CollectiveCommunicationsStateRequest to protobuf object *otg.CollectiveCommunicationsStateRequest
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsStateRequest
	// setMsg unmarshals CollectiveCommunicationsStateRequest from protobuf object *otg.CollectiveCommunicationsStateRequest
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsStateRequest) CollectiveCommunicationsStateRequest
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsStateRequest
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsStateRequest
	// validate validates CollectiveCommunicationsStateRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsStateRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsStateRequestChoiceEnum, set in CollectiveCommunicationsStateRequest
	Choice() CollectiveCommunicationsStateRequestChoiceEnum
	// setChoice assigns CollectiveCommunicationsStateRequestChoiceEnum provided by user to CollectiveCommunicationsStateRequest
	setChoice(value CollectiveCommunicationsStateRequestChoiceEnum) CollectiveCommunicationsStateRequest
	// getter for Execution to set choice.
	Execution()
}

type CollectiveCommunicationsStateRequestChoiceEnum string

// Enum of Choice on CollectiveCommunicationsStateRequest
var CollectiveCommunicationsStateRequestChoice = struct {
	EXECUTION CollectiveCommunicationsStateRequestChoiceEnum
}{
	EXECUTION: CollectiveCommunicationsStateRequestChoiceEnum("execution"),
}

func (obj *collectiveCommunicationsStateRequest) Choice() CollectiveCommunicationsStateRequestChoiceEnum {
	return CollectiveCommunicationsStateRequestChoiceEnum(obj.obj.Choice.Enum().String())
}

// getter for Execution to set choice
func (obj *collectiveCommunicationsStateRequest) Execution() {
	obj.setChoice(CollectiveCommunicationsStateRequestChoice.EXECUTION)
}

func (obj *collectiveCommunicationsStateRequest) setChoice(value CollectiveCommunicationsStateRequestChoiceEnum) CollectiveCommunicationsStateRequest {
	intValue, ok := otg.CollectiveCommunicationsStateRequest_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsStateRequestChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsStateRequest_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue

	return obj
}

func (obj *collectiveCommunicationsStateRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsStateRequest")
	}
}

func (obj *collectiveCommunicationsStateRequest) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsStateRequestChoiceEnum
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsStateRequest")
			}
		} else {
			intVal := otg.CollectiveCommunicationsStateRequest_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsStateRequest_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
