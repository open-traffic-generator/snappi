package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** Rocev2DataTrafficPriorityValue *****
type rocev2DataTrafficPriorityValue struct {
	validation
	obj          *otg.Rocev2DataTrafficPriorityValue
	marshaller   marshalRocev2DataTrafficPriorityValue
	unMarshaller unMarshalRocev2DataTrafficPriorityValue
}

func NewRocev2DataTrafficPriorityValue() Rocev2DataTrafficPriorityValue {
	obj := rocev2DataTrafficPriorityValue{obj: &otg.Rocev2DataTrafficPriorityValue{}}
	obj.setDefault()
	return &obj
}

func (obj *rocev2DataTrafficPriorityValue) msg() *otg.Rocev2DataTrafficPriorityValue {
	return obj.obj
}

func (obj *rocev2DataTrafficPriorityValue) setMsg(msg *otg.Rocev2DataTrafficPriorityValue) Rocev2DataTrafficPriorityValue {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalrocev2DataTrafficPriorityValue struct {
	obj *rocev2DataTrafficPriorityValue
}

type marshalRocev2DataTrafficPriorityValue interface {
	// ToProto marshals Rocev2DataTrafficPriorityValue to protobuf object *otg.Rocev2DataTrafficPriorityValue
	ToProto() (*otg.Rocev2DataTrafficPriorityValue, error)
	// ToPbText marshals Rocev2DataTrafficPriorityValue to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals Rocev2DataTrafficPriorityValue to YAML text
	ToYaml() (string, error)
	// ToJson marshals Rocev2DataTrafficPriorityValue to JSON text
	ToJson() (string, error)
}

type unMarshalrocev2DataTrafficPriorityValue struct {
	obj *rocev2DataTrafficPriorityValue
}

type unMarshalRocev2DataTrafficPriorityValue interface {
	// FromProto unmarshals Rocev2DataTrafficPriorityValue from protobuf object *otg.Rocev2DataTrafficPriorityValue
	FromProto(msg *otg.Rocev2DataTrafficPriorityValue) (Rocev2DataTrafficPriorityValue, error)
	// FromPbText unmarshals Rocev2DataTrafficPriorityValue from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals Rocev2DataTrafficPriorityValue from YAML text
	FromYaml(value string) error
	// FromJson unmarshals Rocev2DataTrafficPriorityValue from JSON text
	FromJson(value string) error
}

func (obj *rocev2DataTrafficPriorityValue) Marshal() marshalRocev2DataTrafficPriorityValue {
	if obj.marshaller == nil {
		obj.marshaller = &marshalrocev2DataTrafficPriorityValue{obj: obj}
	}
	return obj.marshaller
}

func (obj *rocev2DataTrafficPriorityValue) Unmarshal() unMarshalRocev2DataTrafficPriorityValue {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalrocev2DataTrafficPriorityValue{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalrocev2DataTrafficPriorityValue) ToProto() (*otg.Rocev2DataTrafficPriorityValue, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalrocev2DataTrafficPriorityValue) FromProto(msg *otg.Rocev2DataTrafficPriorityValue) (Rocev2DataTrafficPriorityValue, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalrocev2DataTrafficPriorityValue) ToPbText() (string, error) {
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

func (m *unMarshalrocev2DataTrafficPriorityValue) FromPbText(value string) error {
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

func (m *marshalrocev2DataTrafficPriorityValue) ToYaml() (string, error) {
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

func (m *unMarshalrocev2DataTrafficPriorityValue) FromYaml(value string) error {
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

func (m *marshalrocev2DataTrafficPriorityValue) ToJson() (string, error) {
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

func (m *unMarshalrocev2DataTrafficPriorityValue) FromJson(value string) error {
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

func (obj *rocev2DataTrafficPriorityValue) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *rocev2DataTrafficPriorityValue) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *rocev2DataTrafficPriorityValue) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *rocev2DataTrafficPriorityValue) Clone() (Rocev2DataTrafficPriorityValue, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewRocev2DataTrafficPriorityValue()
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

// Rocev2DataTrafficPriorityValue is priority value for the RDMA data packets.
type Rocev2DataTrafficPriorityValue interface {
	Validation
	// msg marshals Rocev2DataTrafficPriorityValue to protobuf object *otg.Rocev2DataTrafficPriorityValue
	// and doesn't set defaults
	msg() *otg.Rocev2DataTrafficPriorityValue
	// setMsg unmarshals Rocev2DataTrafficPriorityValue from protobuf object *otg.Rocev2DataTrafficPriorityValue
	// and doesn't set defaults
	setMsg(*otg.Rocev2DataTrafficPriorityValue) Rocev2DataTrafficPriorityValue
	// provides marshal interface
	Marshal() marshalRocev2DataTrafficPriorityValue
	// provides unmarshal interface
	Unmarshal() unMarshalRocev2DataTrafficPriorityValue
	// validate validates Rocev2DataTrafficPriorityValue
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (Rocev2DataTrafficPriorityValue, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Value returns uint32, set in Rocev2DataTrafficPriorityValue.
	Value() uint32
	// SetValue assigns uint32 provided by user to Rocev2DataTrafficPriorityValue
	SetValue(value uint32) Rocev2DataTrafficPriorityValue
	// HasValue checks if Value has been set in Rocev2DataTrafficPriorityValue
	HasValue() bool
}

// IP DSCP value for the RDMA data packets.
// Value returns a uint32
func (obj *rocev2DataTrafficPriorityValue) Value() uint32 {

	return *obj.obj.Value

}

// IP DSCP value for the RDMA data packets.
// Value returns a uint32
func (obj *rocev2DataTrafficPriorityValue) HasValue() bool {
	return obj.obj.Value != nil
}

// IP DSCP value for the RDMA data packets.
// SetValue sets the uint32 value in the Rocev2DataTrafficPriorityValue object
func (obj *rocev2DataTrafficPriorityValue) SetValue(value uint32) Rocev2DataTrafficPriorityValue {

	obj.obj.Value = &value
	return obj
}

func (obj *rocev2DataTrafficPriorityValue) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Value != nil {

		if *obj.obj.Value > 63 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= Rocev2DataTrafficPriorityValue.Value <= 63 but Got %d", *obj.obj.Value))
		}

	}

}

func (obj *rocev2DataTrafficPriorityValue) setDefault() {
	if obj.obj.Value == nil {
		obj.SetValue(24)
	}

}
