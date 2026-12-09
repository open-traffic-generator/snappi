package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsStateStoppedSuccess *****
type collectiveCommunicationsStateStoppedSuccess struct {
	validation
	obj          *otg.CollectiveCommunicationsStateStoppedSuccess
	marshaller   marshalCollectiveCommunicationsStateStoppedSuccess
	unMarshaller unMarshalCollectiveCommunicationsStateStoppedSuccess
}

func NewCollectiveCommunicationsStateStoppedSuccess() CollectiveCommunicationsStateStoppedSuccess {
	obj := collectiveCommunicationsStateStoppedSuccess{obj: &otg.CollectiveCommunicationsStateStoppedSuccess{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsStateStoppedSuccess) msg() *otg.CollectiveCommunicationsStateStoppedSuccess {
	return obj.obj
}

func (obj *collectiveCommunicationsStateStoppedSuccess) setMsg(msg *otg.CollectiveCommunicationsStateStoppedSuccess) CollectiveCommunicationsStateStoppedSuccess {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsStateStoppedSuccess struct {
	obj *collectiveCommunicationsStateStoppedSuccess
}

type marshalCollectiveCommunicationsStateStoppedSuccess interface {
	// ToProto marshals CollectiveCommunicationsStateStoppedSuccess to protobuf object *otg.CollectiveCommunicationsStateStoppedSuccess
	ToProto() (*otg.CollectiveCommunicationsStateStoppedSuccess, error)
	// ToPbText marshals CollectiveCommunicationsStateStoppedSuccess to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsStateStoppedSuccess to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsStateStoppedSuccess to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsStateStoppedSuccess struct {
	obj *collectiveCommunicationsStateStoppedSuccess
}

type unMarshalCollectiveCommunicationsStateStoppedSuccess interface {
	// FromProto unmarshals CollectiveCommunicationsStateStoppedSuccess from protobuf object *otg.CollectiveCommunicationsStateStoppedSuccess
	FromProto(msg *otg.CollectiveCommunicationsStateStoppedSuccess) (CollectiveCommunicationsStateStoppedSuccess, error)
	// FromPbText unmarshals CollectiveCommunicationsStateStoppedSuccess from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsStateStoppedSuccess from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsStateStoppedSuccess from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsStateStoppedSuccess) Marshal() marshalCollectiveCommunicationsStateStoppedSuccess {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsStateStoppedSuccess{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsStateStoppedSuccess) Unmarshal() unMarshalCollectiveCommunicationsStateStoppedSuccess {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsStateStoppedSuccess{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsStateStoppedSuccess) ToProto() (*otg.CollectiveCommunicationsStateStoppedSuccess, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsStateStoppedSuccess) FromProto(msg *otg.CollectiveCommunicationsStateStoppedSuccess) (CollectiveCommunicationsStateStoppedSuccess, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsStateStoppedSuccess) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsStateStoppedSuccess) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsStateStoppedSuccess) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsStateStoppedSuccess) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsStateStoppedSuccess) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsStateStoppedSuccess) FromJson(value string) error {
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

func (obj *collectiveCommunicationsStateStoppedSuccess) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsStateStoppedSuccess) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsStateStoppedSuccess) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsStateStoppedSuccess) Clone() (CollectiveCommunicationsStateStoppedSuccess, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsStateStoppedSuccess()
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

// CollectiveCommunicationsStateStoppedSuccess is status associated with a run that was successful and complete
type CollectiveCommunicationsStateStoppedSuccess interface {
	Validation
	// msg marshals CollectiveCommunicationsStateStoppedSuccess to protobuf object *otg.CollectiveCommunicationsStateStoppedSuccess
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsStateStoppedSuccess
	// setMsg unmarshals CollectiveCommunicationsStateStoppedSuccess from protobuf object *otg.CollectiveCommunicationsStateStoppedSuccess
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsStateStoppedSuccess) CollectiveCommunicationsStateStoppedSuccess
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsStateStoppedSuccess
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsStateStoppedSuccess
	// validate validates CollectiveCommunicationsStateStoppedSuccess
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsStateStoppedSuccess, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Warnings returns []string, set in CollectiveCommunicationsStateStoppedSuccess.
	Warnings() []string
	// SetWarnings assigns []string provided by user to CollectiveCommunicationsStateStoppedSuccess
	SetWarnings(value []string) CollectiveCommunicationsStateStoppedSuccess
}

// A list of any system specific warnings that have occurred while
// executing the request.
// Warnings returns a []string
func (obj *collectiveCommunicationsStateStoppedSuccess) Warnings() []string {
	if obj.obj.Warnings == nil {
		obj.obj.Warnings = make([]string, 0)
	}
	return obj.obj.Warnings
}

// A list of any system specific warnings that have occurred while
// executing the request.
// SetWarnings sets the []string value in the CollectiveCommunicationsStateStoppedSuccess object
func (obj *collectiveCommunicationsStateStoppedSuccess) SetWarnings(value []string) CollectiveCommunicationsStateStoppedSuccess {

	if obj.obj.Warnings == nil {
		obj.obj.Warnings = make([]string, 0)
	}
	obj.obj.Warnings = value

	return obj
}

func (obj *collectiveCommunicationsStateStoppedSuccess) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsStateStoppedSuccess) setDefault() {

}
