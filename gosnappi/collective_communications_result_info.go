package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsResultInfo *****
type collectiveCommunicationsResultInfo struct {
	validation
	obj          *otg.CollectiveCommunicationsResultInfo
	marshaller   marshalCollectiveCommunicationsResultInfo
	unMarshaller unMarshalCollectiveCommunicationsResultInfo
}

func NewCollectiveCommunicationsResultInfo() CollectiveCommunicationsResultInfo {
	obj := collectiveCommunicationsResultInfo{obj: &otg.CollectiveCommunicationsResultInfo{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsResultInfo) msg() *otg.CollectiveCommunicationsResultInfo {
	return obj.obj
}

func (obj *collectiveCommunicationsResultInfo) setMsg(msg *otg.CollectiveCommunicationsResultInfo) CollectiveCommunicationsResultInfo {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsResultInfo struct {
	obj *collectiveCommunicationsResultInfo
}

type marshalCollectiveCommunicationsResultInfo interface {
	// ToProto marshals CollectiveCommunicationsResultInfo to protobuf object *otg.CollectiveCommunicationsResultInfo
	ToProto() (*otg.CollectiveCommunicationsResultInfo, error)
	// ToPbText marshals CollectiveCommunicationsResultInfo to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsResultInfo to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsResultInfo to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsResultInfo struct {
	obj *collectiveCommunicationsResultInfo
}

type unMarshalCollectiveCommunicationsResultInfo interface {
	// FromProto unmarshals CollectiveCommunicationsResultInfo from protobuf object *otg.CollectiveCommunicationsResultInfo
	FromProto(msg *otg.CollectiveCommunicationsResultInfo) (CollectiveCommunicationsResultInfo, error)
	// FromPbText unmarshals CollectiveCommunicationsResultInfo from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsResultInfo from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsResultInfo from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsResultInfo) Marshal() marshalCollectiveCommunicationsResultInfo {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsResultInfo{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsResultInfo) Unmarshal() unMarshalCollectiveCommunicationsResultInfo {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsResultInfo{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsResultInfo) ToProto() (*otg.CollectiveCommunicationsResultInfo, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsResultInfo) FromProto(msg *otg.CollectiveCommunicationsResultInfo) (CollectiveCommunicationsResultInfo, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsResultInfo) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsResultInfo) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsResultInfo) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsResultInfo) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsResultInfo) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsResultInfo) FromJson(value string) error {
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

func (obj *collectiveCommunicationsResultInfo) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsResultInfo) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsResultInfo) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsResultInfo) Clone() (CollectiveCommunicationsResultInfo, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsResultInfo()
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

// CollectiveCommunicationsResultInfo is general information about the collective benchmark Result
type CollectiveCommunicationsResultInfo interface {
	Validation
	// msg marshals CollectiveCommunicationsResultInfo to protobuf object *otg.CollectiveCommunicationsResultInfo
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsResultInfo
	// setMsg unmarshals CollectiveCommunicationsResultInfo from protobuf object *otg.CollectiveCommunicationsResultInfo
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsResultInfo) CollectiveCommunicationsResultInfo
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsResultInfo
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsResultInfo
	// validate validates CollectiveCommunicationsResultInfo
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsResultInfo, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Tags returns []string, set in CollectiveCommunicationsResultInfo.
	Tags() []string
	// SetTags assigns []string provided by user to CollectiveCommunicationsResultInfo
	SetTags(value []string) CollectiveCommunicationsResultInfo
	// Description returns string, set in CollectiveCommunicationsResultInfo.
	Description() string
	// SetDescription assigns string provided by user to CollectiveCommunicationsResultInfo
	SetDescription(value string) CollectiveCommunicationsResultInfo
	// HasDescription checks if Description has been set in CollectiveCommunicationsResultInfo
	HasDescription() bool
}

// The list of tags associated with the collective benchmark.
// List of tags associated with this object.
// Tags returns a []string
func (obj *collectiveCommunicationsResultInfo) Tags() []string {
	if obj.obj.Tags == nil {
		obj.obj.Tags = make([]string, 0)
	}
	return obj.obj.Tags
}

// The list of tags associated with the collective benchmark.
// List of tags associated with this object.
// SetTags sets the []string value in the CollectiveCommunicationsResultInfo object
func (obj *collectiveCommunicationsResultInfo) SetTags(value []string) CollectiveCommunicationsResultInfo {

	if obj.obj.Tags == nil {
		obj.obj.Tags = make([]string, 0)
	}
	obj.obj.Tags = value

	return obj
}

// A detailed description of the collective benchmark.
// A detailed description of the object.
// Description returns a string
func (obj *collectiveCommunicationsResultInfo) Description() string {

	return *obj.obj.Description

}

// A detailed description of the collective benchmark.
// A detailed description of the object.
// Description returns a string
func (obj *collectiveCommunicationsResultInfo) HasDescription() bool {
	return obj.obj.Description != nil
}

// A detailed description of the collective benchmark.
// A detailed description of the object.
// SetDescription sets the string value in the CollectiveCommunicationsResultInfo object
func (obj *collectiveCommunicationsResultInfo) SetDescription(value string) CollectiveCommunicationsResultInfo {

	obj.obj.Description = &value
	return obj
}

func (obj *collectiveCommunicationsResultInfo) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsResultInfo) setDefault() {
	if obj.obj.Tags == nil {
		obj.SetTags([]string{})
	}

}
