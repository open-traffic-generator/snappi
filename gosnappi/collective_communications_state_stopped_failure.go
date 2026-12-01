package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsStateStoppedFailure *****
type collectiveCommunicationsStateStoppedFailure struct {
	validation
	obj          *otg.CollectiveCommunicationsStateStoppedFailure
	marshaller   marshalCollectiveCommunicationsStateStoppedFailure
	unMarshaller unMarshalCollectiveCommunicationsStateStoppedFailure
}

func NewCollectiveCommunicationsStateStoppedFailure() CollectiveCommunicationsStateStoppedFailure {
	obj := collectiveCommunicationsStateStoppedFailure{obj: &otg.CollectiveCommunicationsStateStoppedFailure{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsStateStoppedFailure) msg() *otg.CollectiveCommunicationsStateStoppedFailure {
	return obj.obj
}

func (obj *collectiveCommunicationsStateStoppedFailure) setMsg(msg *otg.CollectiveCommunicationsStateStoppedFailure) CollectiveCommunicationsStateStoppedFailure {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsStateStoppedFailure struct {
	obj *collectiveCommunicationsStateStoppedFailure
}

type marshalCollectiveCommunicationsStateStoppedFailure interface {
	// ToProto marshals CollectiveCommunicationsStateStoppedFailure to protobuf object *otg.CollectiveCommunicationsStateStoppedFailure
	ToProto() (*otg.CollectiveCommunicationsStateStoppedFailure, error)
	// ToPbText marshals CollectiveCommunicationsStateStoppedFailure to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsStateStoppedFailure to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsStateStoppedFailure to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsStateStoppedFailure struct {
	obj *collectiveCommunicationsStateStoppedFailure
}

type unMarshalCollectiveCommunicationsStateStoppedFailure interface {
	// FromProto unmarshals CollectiveCommunicationsStateStoppedFailure from protobuf object *otg.CollectiveCommunicationsStateStoppedFailure
	FromProto(msg *otg.CollectiveCommunicationsStateStoppedFailure) (CollectiveCommunicationsStateStoppedFailure, error)
	// FromPbText unmarshals CollectiveCommunicationsStateStoppedFailure from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsStateStoppedFailure from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsStateStoppedFailure from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsStateStoppedFailure) Marshal() marshalCollectiveCommunicationsStateStoppedFailure {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsStateStoppedFailure{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsStateStoppedFailure) Unmarshal() unMarshalCollectiveCommunicationsStateStoppedFailure {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsStateStoppedFailure{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsStateStoppedFailure) ToProto() (*otg.CollectiveCommunicationsStateStoppedFailure, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsStateStoppedFailure) FromProto(msg *otg.CollectiveCommunicationsStateStoppedFailure) (CollectiveCommunicationsStateStoppedFailure, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsStateStoppedFailure) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsStateStoppedFailure) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsStateStoppedFailure) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsStateStoppedFailure) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsStateStoppedFailure) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsStateStoppedFailure) FromJson(value string) error {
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

func (obj *collectiveCommunicationsStateStoppedFailure) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsStateStoppedFailure) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsStateStoppedFailure) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsStateStoppedFailure) Clone() (CollectiveCommunicationsStateStoppedFailure, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsStateStoppedFailure()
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

// CollectiveCommunicationsStateStoppedFailure is status associated with a run that failed
type CollectiveCommunicationsStateStoppedFailure interface {
	Validation
	// msg marshals CollectiveCommunicationsStateStoppedFailure to protobuf object *otg.CollectiveCommunicationsStateStoppedFailure
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsStateStoppedFailure
	// setMsg unmarshals CollectiveCommunicationsStateStoppedFailure from protobuf object *otg.CollectiveCommunicationsStateStoppedFailure
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsStateStoppedFailure) CollectiveCommunicationsStateStoppedFailure
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsStateStoppedFailure
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsStateStoppedFailure
	// validate validates CollectiveCommunicationsStateStoppedFailure
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsStateStoppedFailure, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Code returns int32, set in CollectiveCommunicationsStateStoppedFailure.
	Code() int32
	// SetCode assigns int32 provided by user to CollectiveCommunicationsStateStoppedFailure
	SetCode(value int32) CollectiveCommunicationsStateStoppedFailure
	// HasCode checks if Code has been set in CollectiveCommunicationsStateStoppedFailure
	HasCode() bool
	// Kind returns CollectiveCommunicationsStateStoppedFailureKindEnum, set in CollectiveCommunicationsStateStoppedFailure
	Kind() CollectiveCommunicationsStateStoppedFailureKindEnum
	// SetKind assigns CollectiveCommunicationsStateStoppedFailureKindEnum provided by user to CollectiveCommunicationsStateStoppedFailure
	SetKind(value CollectiveCommunicationsStateStoppedFailureKindEnum) CollectiveCommunicationsStateStoppedFailure
	// HasKind checks if Kind has been set in CollectiveCommunicationsStateStoppedFailure
	HasKind() bool
	// Errors returns []string, set in CollectiveCommunicationsStateStoppedFailure.
	Errors() []string
	// SetErrors assigns []string provided by user to CollectiveCommunicationsStateStoppedFailure
	SetErrors(value []string) CollectiveCommunicationsStateStoppedFailure
}

// Numeric status code based on the underlying transport being used.
// The API server MUST set this code explicitly based on following references:
// - HTTP 4xx errors: https://datatracker.ietf.org/doc/html/rfc9110#section-15.5
// - HTTP 5xx errors: https://datatracker.ietf.org/doc/html/rfc9110#section-15.6
// - gRPC errors: https://grpc.github.io/grpc/core/md_doc_statuscodes.html
// Code returns a int32
func (obj *collectiveCommunicationsStateStoppedFailure) Code() int32 {

	return *obj.obj.Code

}

// Numeric status code based on the underlying transport being used.
// The API server MUST set this code explicitly based on following references:
// - HTTP 4xx errors: https://datatracker.ietf.org/doc/html/rfc9110#section-15.5
// - HTTP 5xx errors: https://datatracker.ietf.org/doc/html/rfc9110#section-15.6
// - gRPC errors: https://grpc.github.io/grpc/core/md_doc_statuscodes.html
// Code returns a int32
func (obj *collectiveCommunicationsStateStoppedFailure) HasCode() bool {
	return obj.obj.Code != nil
}

// Numeric status code based on the underlying transport being used.
// The API server MUST set this code explicitly based on following references:
// - HTTP 4xx errors: https://datatracker.ietf.org/doc/html/rfc9110#section-15.5
// - HTTP 5xx errors: https://datatracker.ietf.org/doc/html/rfc9110#section-15.6
// - gRPC errors: https://grpc.github.io/grpc/core/md_doc_statuscodes.html
// SetCode sets the int32 value in the CollectiveCommunicationsStateStoppedFailure object
func (obj *collectiveCommunicationsStateStoppedFailure) SetCode(value int32) CollectiveCommunicationsStateStoppedFailure {

	obj.obj.Code = &value
	return obj
}

type CollectiveCommunicationsStateStoppedFailureKindEnum string

// Enum of Kind on CollectiveCommunicationsStateStoppedFailure
var CollectiveCommunicationsStateStoppedFailureKind = struct {
	VALIDATION CollectiveCommunicationsStateStoppedFailureKindEnum
	INTERNAL   CollectiveCommunicationsStateStoppedFailureKindEnum
}{
	VALIDATION: CollectiveCommunicationsStateStoppedFailureKindEnum("validation"),
	INTERNAL:   CollectiveCommunicationsStateStoppedFailureKindEnum("internal"),
}

func (obj *collectiveCommunicationsStateStoppedFailure) Kind() CollectiveCommunicationsStateStoppedFailureKindEnum {
	return CollectiveCommunicationsStateStoppedFailureKindEnum(obj.obj.Kind.Enum().String())
}

// Classification of error originating from within API server that may not be mapped to the value in `code`.
// Absence of this field may indicate that the error did not originate from within API server.
// Kind returns a string
func (obj *collectiveCommunicationsStateStoppedFailure) HasKind() bool {
	return obj.obj.Kind != nil
}

func (obj *collectiveCommunicationsStateStoppedFailure) SetKind(value CollectiveCommunicationsStateStoppedFailureKindEnum) CollectiveCommunicationsStateStoppedFailure {
	intValue, ok := otg.CollectiveCommunicationsStateStoppedFailure_Kind_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsStateStoppedFailureKindEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsStateStoppedFailure_Kind_Enum(intValue)
	obj.obj.Kind = &enumValue

	return obj
}

// List of error messages generated while executing the request.
// Errors returns a []string
func (obj *collectiveCommunicationsStateStoppedFailure) Errors() []string {
	if obj.obj.Errors == nil {
		obj.obj.Errors = make([]string, 0)
	}
	return obj.obj.Errors
}

// List of error messages generated while executing the request.
// SetErrors sets the []string value in the CollectiveCommunicationsStateStoppedFailure object
func (obj *collectiveCommunicationsStateStoppedFailure) SetErrors(value []string) CollectiveCommunicationsStateStoppedFailure {

	if obj.obj.Errors == nil {
		obj.obj.Errors = make([]string, 0)
	}
	obj.obj.Errors = value

	return obj
}

func (obj *collectiveCommunicationsStateStoppedFailure) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsStateStoppedFailure) setDefault() {

}
