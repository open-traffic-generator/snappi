package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** KeyValuePair *****
type keyValuePair struct {
	validation
	obj          *otg.KeyValuePair
	marshaller   marshalKeyValuePair
	unMarshaller unMarshalKeyValuePair
}

func NewKeyValuePair() KeyValuePair {
	obj := keyValuePair{obj: &otg.KeyValuePair{}}
	obj.setDefault()
	return &obj
}

func (obj *keyValuePair) msg() *otg.KeyValuePair {
	return obj.obj
}

func (obj *keyValuePair) setMsg(msg *otg.KeyValuePair) KeyValuePair {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalkeyValuePair struct {
	obj *keyValuePair
}

type marshalKeyValuePair interface {
	// ToProto marshals KeyValuePair to protobuf object *otg.KeyValuePair
	ToProto() (*otg.KeyValuePair, error)
	// ToPbText marshals KeyValuePair to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals KeyValuePair to YAML text
	ToYaml() (string, error)
	// ToJson marshals KeyValuePair to JSON text
	ToJson() (string, error)
}

type unMarshalkeyValuePair struct {
	obj *keyValuePair
}

type unMarshalKeyValuePair interface {
	// FromProto unmarshals KeyValuePair from protobuf object *otg.KeyValuePair
	FromProto(msg *otg.KeyValuePair) (KeyValuePair, error)
	// FromPbText unmarshals KeyValuePair from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals KeyValuePair from YAML text
	FromYaml(value string) error
	// FromJson unmarshals KeyValuePair from JSON text
	FromJson(value string) error
}

func (obj *keyValuePair) Marshal() marshalKeyValuePair {
	if obj.marshaller == nil {
		obj.marshaller = &marshalkeyValuePair{obj: obj}
	}
	return obj.marshaller
}

func (obj *keyValuePair) Unmarshal() unMarshalKeyValuePair {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalkeyValuePair{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalkeyValuePair) ToProto() (*otg.KeyValuePair, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalkeyValuePair) FromProto(msg *otg.KeyValuePair) (KeyValuePair, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalkeyValuePair) ToPbText() (string, error) {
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

func (m *unMarshalkeyValuePair) FromPbText(value string) error {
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

func (m *marshalkeyValuePair) ToYaml() (string, error) {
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

func (m *unMarshalkeyValuePair) FromYaml(value string) error {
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

func (m *marshalkeyValuePair) ToJson() (string, error) {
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

func (m *unMarshalkeyValuePair) FromJson(value string) error {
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

func (obj *keyValuePair) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *keyValuePair) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *keyValuePair) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *keyValuePair) Clone() (KeyValuePair, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewKeyValuePair()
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

// KeyValuePair is one key/value pair.
type KeyValuePair interface {
	Validation
	// msg marshals KeyValuePair to protobuf object *otg.KeyValuePair
	// and doesn't set defaults
	msg() *otg.KeyValuePair
	// setMsg unmarshals KeyValuePair from protobuf object *otg.KeyValuePair
	// and doesn't set defaults
	setMsg(*otg.KeyValuePair) KeyValuePair
	// provides marshal interface
	Marshal() marshalKeyValuePair
	// provides unmarshal interface
	Unmarshal() unMarshalKeyValuePair
	// validate validates KeyValuePair
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (KeyValuePair, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Key returns string, set in KeyValuePair.
	Key() string
	// SetKey assigns string provided by user to KeyValuePair
	SetKey(value string) KeyValuePair
	// Value returns string, set in KeyValuePair.
	Value() string
	// SetValue assigns string provided by user to KeyValuePair
	SetValue(value string) KeyValuePair
}

// description is TBD
// Key returns a string
func (obj *keyValuePair) Key() string {

	return *obj.obj.Key

}

// description is TBD
// SetKey sets the string value in the KeyValuePair object
func (obj *keyValuePair) SetKey(value string) KeyValuePair {

	obj.obj.Key = &value
	return obj
}

// description is TBD
// Value returns a string
func (obj *keyValuePair) Value() string {

	return *obj.obj.Value

}

// description is TBD
// SetValue sets the string value in the KeyValuePair object
func (obj *keyValuePair) SetValue(value string) KeyValuePair {

	obj.obj.Value = &value
	return obj
}

func (obj *keyValuePair) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Key is required
	if obj.obj.Key == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Key is required field on interface KeyValuePair")
	}

	// Value is required
	if obj.obj.Value == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Value is required field on interface KeyValuePair")
	}
}

func (obj *keyValuePair) setDefault() {

}
