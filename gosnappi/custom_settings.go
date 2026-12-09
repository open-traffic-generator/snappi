package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CustomSettings *****
type customSettings struct {
	validation
	obj          *otg.CustomSettings
	marshaller   marshalCustomSettings
	unMarshaller unMarshalCustomSettings
	itemsHolder  CustomSettingsKeyValuePairIter
}

func NewCustomSettings() CustomSettings {
	obj := customSettings{obj: &otg.CustomSettings{}}
	obj.setDefault()
	return &obj
}

func (obj *customSettings) msg() *otg.CustomSettings {
	return obj.obj
}

func (obj *customSettings) setMsg(msg *otg.CustomSettings) CustomSettings {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcustomSettings struct {
	obj *customSettings
}

type marshalCustomSettings interface {
	// ToProto marshals CustomSettings to protobuf object *otg.CustomSettings
	ToProto() (*otg.CustomSettings, error)
	// ToPbText marshals CustomSettings to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CustomSettings to YAML text
	ToYaml() (string, error)
	// ToJson marshals CustomSettings to JSON text
	ToJson() (string, error)
}

type unMarshalcustomSettings struct {
	obj *customSettings
}

type unMarshalCustomSettings interface {
	// FromProto unmarshals CustomSettings from protobuf object *otg.CustomSettings
	FromProto(msg *otg.CustomSettings) (CustomSettings, error)
	// FromPbText unmarshals CustomSettings from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CustomSettings from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CustomSettings from JSON text
	FromJson(value string) error
}

func (obj *customSettings) Marshal() marshalCustomSettings {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcustomSettings{obj: obj}
	}
	return obj.marshaller
}

func (obj *customSettings) Unmarshal() unMarshalCustomSettings {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcustomSettings{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcustomSettings) ToProto() (*otg.CustomSettings, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcustomSettings) FromProto(msg *otg.CustomSettings) (CustomSettings, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcustomSettings) ToPbText() (string, error) {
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

func (m *unMarshalcustomSettings) FromPbText(value string) error {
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

func (m *marshalcustomSettings) ToYaml() (string, error) {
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

func (m *unMarshalcustomSettings) FromYaml(value string) error {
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

func (m *marshalcustomSettings) ToJson() (string, error) {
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

func (m *unMarshalcustomSettings) FromJson(value string) error {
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

func (obj *customSettings) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *customSettings) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *customSettings) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *customSettings) Clone() (CustomSettings, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCustomSettings()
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

func (obj *customSettings) setNil() {
	obj.itemsHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CustomSettings is a list of implementation-specific settings, as key/value pairs. Values are strings for simplicity; a setting of any other type is carried in its string form, and the implementation that supports the key defines how to parse it.
// It is recommended that keys have the form "<implementation id>.<property>", where the implementation prefix is a reverse domain name owned by the  implementation author/publisher, e.g. "com.example.app.custom_setting". This prevents key collisions. But implementations are free to handle  keys that don't conform to this style, e.g. keys with a different or missing implementation id.
// Each implementation is expected to document, outside of the model, the settings it supports. An implementation should ignore keys with unrecognized implementation ids, but should return an error for unrecognized keys with a matching implementation id.
// Implementations should return an error for duplicate keys unless it intentionally accepts duplicate keys.
type CustomSettings interface {
	Validation
	// msg marshals CustomSettings to protobuf object *otg.CustomSettings
	// and doesn't set defaults
	msg() *otg.CustomSettings
	// setMsg unmarshals CustomSettings from protobuf object *otg.CustomSettings
	// and doesn't set defaults
	setMsg(*otg.CustomSettings) CustomSettings
	// provides marshal interface
	Marshal() marshalCustomSettings
	// provides unmarshal interface
	Unmarshal() unMarshalCustomSettings
	// validate validates CustomSettings
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CustomSettings, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Items returns CustomSettingsKeyValuePairIterIter, set in CustomSettings
	Items() CustomSettingsKeyValuePairIter
	setNil()
}

// description is TBD
// Items returns a []KeyValuePair
func (obj *customSettings) Items() CustomSettingsKeyValuePairIter {
	if len(obj.obj.Items) == 0 {
		obj.obj.Items = []*otg.KeyValuePair{}
	}
	if obj.itemsHolder == nil {
		obj.itemsHolder = newCustomSettingsKeyValuePairIter(&obj.obj.Items).setMsg(obj)
	}
	return obj.itemsHolder
}

type customSettingsKeyValuePairIter struct {
	obj               *customSettings
	keyValuePairSlice []KeyValuePair
	fieldPtr          *[]*otg.KeyValuePair
}

func newCustomSettingsKeyValuePairIter(ptr *[]*otg.KeyValuePair) CustomSettingsKeyValuePairIter {
	return &customSettingsKeyValuePairIter{fieldPtr: ptr}
}

type CustomSettingsKeyValuePairIter interface {
	setMsg(*customSettings) CustomSettingsKeyValuePairIter
	Items() []KeyValuePair
	Add() KeyValuePair
	Append(items ...KeyValuePair) CustomSettingsKeyValuePairIter
	Set(index int, newObj KeyValuePair) CustomSettingsKeyValuePairIter
	Clear() CustomSettingsKeyValuePairIter
	clearHolderSlice() CustomSettingsKeyValuePairIter
	appendHolderSlice(item KeyValuePair) CustomSettingsKeyValuePairIter
}

func (obj *customSettingsKeyValuePairIter) setMsg(msg *customSettings) CustomSettingsKeyValuePairIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&keyValuePair{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *customSettingsKeyValuePairIter) Items() []KeyValuePair {
	return obj.keyValuePairSlice
}

func (obj *customSettingsKeyValuePairIter) Add() KeyValuePair {
	newObj := &otg.KeyValuePair{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &keyValuePair{obj: newObj}
	newLibObj.setDefault()
	obj.keyValuePairSlice = append(obj.keyValuePairSlice, newLibObj)
	return newLibObj
}

func (obj *customSettingsKeyValuePairIter) Append(items ...KeyValuePair) CustomSettingsKeyValuePairIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.keyValuePairSlice = append(obj.keyValuePairSlice, item)
	}
	return obj
}

func (obj *customSettingsKeyValuePairIter) Set(index int, newObj KeyValuePair) CustomSettingsKeyValuePairIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.keyValuePairSlice[index] = newObj
	return obj
}
func (obj *customSettingsKeyValuePairIter) Clear() CustomSettingsKeyValuePairIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.KeyValuePair{}
		obj.keyValuePairSlice = []KeyValuePair{}
	}
	return obj
}
func (obj *customSettingsKeyValuePairIter) clearHolderSlice() CustomSettingsKeyValuePairIter {
	if len(obj.keyValuePairSlice) > 0 {
		obj.keyValuePairSlice = []KeyValuePair{}
	}
	return obj
}
func (obj *customSettingsKeyValuePairIter) appendHolderSlice(item KeyValuePair) CustomSettingsKeyValuePairIter {
	obj.keyValuePairSlice = append(obj.keyValuePairSlice, item)
	return obj
}

func (obj *customSettings) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if len(obj.obj.Items) != 0 {

		if set_default {
			obj.Items().clearHolderSlice()
			for _, item := range obj.obj.Items {
				obj.Items().appendHolderSlice(&keyValuePair{obj: item})
			}
		}
		for _, item := range obj.Items().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *customSettings) setDefault() {

}
