package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsCustomQpNegotiation *****
type collectiveCommunicationsCustomQpNegotiation struct {
	validation
	obj                  *otg.CollectiveCommunicationsCustomQpNegotiation
	marshaller           marshalCollectiveCommunicationsCustomQpNegotiation
	unMarshaller         unMarshalCollectiveCommunicationsCustomQpNegotiation
	customSettingsHolder CustomSettings
}

func NewCollectiveCommunicationsCustomQpNegotiation() CollectiveCommunicationsCustomQpNegotiation {
	obj := collectiveCommunicationsCustomQpNegotiation{obj: &otg.CollectiveCommunicationsCustomQpNegotiation{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsCustomQpNegotiation) msg() *otg.CollectiveCommunicationsCustomQpNegotiation {
	return obj.obj
}

func (obj *collectiveCommunicationsCustomQpNegotiation) setMsg(msg *otg.CollectiveCommunicationsCustomQpNegotiation) CollectiveCommunicationsCustomQpNegotiation {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsCustomQpNegotiation struct {
	obj *collectiveCommunicationsCustomQpNegotiation
}

type marshalCollectiveCommunicationsCustomQpNegotiation interface {
	// ToProto marshals CollectiveCommunicationsCustomQpNegotiation to protobuf object *otg.CollectiveCommunicationsCustomQpNegotiation
	ToProto() (*otg.CollectiveCommunicationsCustomQpNegotiation, error)
	// ToPbText marshals CollectiveCommunicationsCustomQpNegotiation to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsCustomQpNegotiation to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsCustomQpNegotiation to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsCustomQpNegotiation struct {
	obj *collectiveCommunicationsCustomQpNegotiation
}

type unMarshalCollectiveCommunicationsCustomQpNegotiation interface {
	// FromProto unmarshals CollectiveCommunicationsCustomQpNegotiation from protobuf object *otg.CollectiveCommunicationsCustomQpNegotiation
	FromProto(msg *otg.CollectiveCommunicationsCustomQpNegotiation) (CollectiveCommunicationsCustomQpNegotiation, error)
	// FromPbText unmarshals CollectiveCommunicationsCustomQpNegotiation from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsCustomQpNegotiation from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsCustomQpNegotiation from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsCustomQpNegotiation) Marshal() marshalCollectiveCommunicationsCustomQpNegotiation {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsCustomQpNegotiation{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsCustomQpNegotiation) Unmarshal() unMarshalCollectiveCommunicationsCustomQpNegotiation {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsCustomQpNegotiation{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsCustomQpNegotiation) ToProto() (*otg.CollectiveCommunicationsCustomQpNegotiation, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsCustomQpNegotiation) FromProto(msg *otg.CollectiveCommunicationsCustomQpNegotiation) (CollectiveCommunicationsCustomQpNegotiation, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsCustomQpNegotiation) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsCustomQpNegotiation) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsCustomQpNegotiation) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsCustomQpNegotiation) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsCustomQpNegotiation) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsCustomQpNegotiation) FromJson(value string) error {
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

func (obj *collectiveCommunicationsCustomQpNegotiation) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsCustomQpNegotiation) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsCustomQpNegotiation) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsCustomQpNegotiation) Clone() (CollectiveCommunicationsCustomQpNegotiation, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsCustomQpNegotiation()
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

func (obj *collectiveCommunicationsCustomQpNegotiation) setNil() {
	obj.customSettingsHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsCustomQpNegotiation is vendor/Implementation-specific queue pair negotiation method.
type CollectiveCommunicationsCustomQpNegotiation interface {
	Validation
	// msg marshals CollectiveCommunicationsCustomQpNegotiation to protobuf object *otg.CollectiveCommunicationsCustomQpNegotiation
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsCustomQpNegotiation
	// setMsg unmarshals CollectiveCommunicationsCustomQpNegotiation from protobuf object *otg.CollectiveCommunicationsCustomQpNegotiation
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsCustomQpNegotiation) CollectiveCommunicationsCustomQpNegotiation
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsCustomQpNegotiation
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsCustomQpNegotiation
	// validate validates CollectiveCommunicationsCustomQpNegotiation
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsCustomQpNegotiation, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// NegotiationType returns string, set in CollectiveCommunicationsCustomQpNegotiation.
	NegotiationType() string
	// SetNegotiationType assigns string provided by user to CollectiveCommunicationsCustomQpNegotiation
	SetNegotiationType(value string) CollectiveCommunicationsCustomQpNegotiation
	// CustomSettings returns CustomSettings, set in CollectiveCommunicationsCustomQpNegotiation.
	// CustomSettings is a list of implementation-specific settings, as key/value pairs. Values are strings for simplicity; a setting of any other type is carried in its string form, and the implementation that supports the key defines how to parse it.
	// It is recommended that keys have the form "<implementation id>.<property>", where the implementation prefix is a reverse domain name owned by the  implementation author/publisher, e.g. "com.example.app.custom_setting". This prevents key collisions. But implementations are free to handle  keys that don't conform to this style, e.g. keys with a different or missing implementation id.
	// Each implementation is expected to document, outside of the model, the settings it supports. An implementation should ignore keys with unrecognized implementation ids, but should return an error for unrecognized keys with a matching implementation id.
	// Implementations should return an error for duplicate keys unless it intentionally accepts duplicate keys.
	CustomSettings() CustomSettings
	// SetCustomSettings assigns CustomSettings provided by user to CollectiveCommunicationsCustomQpNegotiation.
	// CustomSettings is a list of implementation-specific settings, as key/value pairs. Values are strings for simplicity; a setting of any other type is carried in its string form, and the implementation that supports the key defines how to parse it.
	// It is recommended that keys have the form "<implementation id>.<property>", where the implementation prefix is a reverse domain name owned by the  implementation author/publisher, e.g. "com.example.app.custom_setting". This prevents key collisions. But implementations are free to handle  keys that don't conform to this style, e.g. keys with a different or missing implementation id.
	// Each implementation is expected to document, outside of the model, the settings it supports. An implementation should ignore keys with unrecognized implementation ids, but should return an error for unrecognized keys with a matching implementation id.
	// Implementations should return an error for duplicate keys unless it intentionally accepts duplicate keys.
	SetCustomSettings(value CustomSettings) CollectiveCommunicationsCustomQpNegotiation
	// HasCustomSettings checks if CustomSettings has been set in CollectiveCommunicationsCustomQpNegotiation
	HasCustomSettings() bool
	setNil()
}

// Name of the custom QP negotiation method. Used by the implementation to determine which custom_settings apply.
// NegotiationType returns a string
func (obj *collectiveCommunicationsCustomQpNegotiation) NegotiationType() string {

	return *obj.obj.NegotiationType

}

// Name of the custom QP negotiation method. Used by the implementation to determine which custom_settings apply.
// SetNegotiationType sets the string value in the CollectiveCommunicationsCustomQpNegotiation object
func (obj *collectiveCommunicationsCustomQpNegotiation) SetNegotiationType(value string) CollectiveCommunicationsCustomQpNegotiation {

	obj.obj.NegotiationType = &value
	return obj
}

// Custom properties for the specified Vendor/Implementation and negotiation_type to control qp negotiations, keyed as described under CustomSettings
// CustomSettings returns a CustomSettings
func (obj *collectiveCommunicationsCustomQpNegotiation) CustomSettings() CustomSettings {
	if obj.obj.CustomSettings == nil {
		obj.obj.CustomSettings = NewCustomSettings().msg()
	}
	if obj.customSettingsHolder == nil {
		obj.customSettingsHolder = &customSettings{obj: obj.obj.CustomSettings}
	}
	return obj.customSettingsHolder
}

// Custom properties for the specified Vendor/Implementation and negotiation_type to control qp negotiations, keyed as described under CustomSettings
// CustomSettings returns a CustomSettings
func (obj *collectiveCommunicationsCustomQpNegotiation) HasCustomSettings() bool {
	return obj.obj.CustomSettings != nil
}

// Custom properties for the specified Vendor/Implementation and negotiation_type to control qp negotiations, keyed as described under CustomSettings
// SetCustomSettings sets the CustomSettings value in the CollectiveCommunicationsCustomQpNegotiation object
func (obj *collectiveCommunicationsCustomQpNegotiation) SetCustomSettings(value CustomSettings) CollectiveCommunicationsCustomQpNegotiation {

	obj.customSettingsHolder = nil
	obj.obj.CustomSettings = value.msg()

	return obj
}

func (obj *collectiveCommunicationsCustomQpNegotiation) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// NegotiationType is required
	if obj.obj.NegotiationType == nil {
		vObj.validationErrors = append(vObj.validationErrors, "NegotiationType is required field on interface CollectiveCommunicationsCustomQpNegotiation")
	}

	if obj.obj.CustomSettings != nil {

		obj.CustomSettings().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsCustomQpNegotiation) setDefault() {

}
