package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetMetricsRequestImpairment *****
type ultraEthernetMetricsRequestImpairment struct {
	validation
	obj          *otg.UltraEthernetMetricsRequestImpairment
	marshaller   marshalUltraEthernetMetricsRequestImpairment
	unMarshaller unMarshalUltraEthernetMetricsRequestImpairment
}

func NewUltraEthernetMetricsRequestImpairment() UltraEthernetMetricsRequestImpairment {
	obj := ultraEthernetMetricsRequestImpairment{obj: &otg.UltraEthernetMetricsRequestImpairment{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetMetricsRequestImpairment) msg() *otg.UltraEthernetMetricsRequestImpairment {
	return obj.obj
}

func (obj *ultraEthernetMetricsRequestImpairment) setMsg(msg *otg.UltraEthernetMetricsRequestImpairment) UltraEthernetMetricsRequestImpairment {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetMetricsRequestImpairment struct {
	obj *ultraEthernetMetricsRequestImpairment
}

type marshalUltraEthernetMetricsRequestImpairment interface {
	// ToProto marshals UltraEthernetMetricsRequestImpairment to protobuf object *otg.UltraEthernetMetricsRequestImpairment
	ToProto() (*otg.UltraEthernetMetricsRequestImpairment, error)
	// ToPbText marshals UltraEthernetMetricsRequestImpairment to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetMetricsRequestImpairment to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetMetricsRequestImpairment to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetMetricsRequestImpairment struct {
	obj *ultraEthernetMetricsRequestImpairment
}

type unMarshalUltraEthernetMetricsRequestImpairment interface {
	// FromProto unmarshals UltraEthernetMetricsRequestImpairment from protobuf object *otg.UltraEthernetMetricsRequestImpairment
	FromProto(msg *otg.UltraEthernetMetricsRequestImpairment) (UltraEthernetMetricsRequestImpairment, error)
	// FromPbText unmarshals UltraEthernetMetricsRequestImpairment from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetMetricsRequestImpairment from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetMetricsRequestImpairment from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetMetricsRequestImpairment) Marshal() marshalUltraEthernetMetricsRequestImpairment {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetMetricsRequestImpairment{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetMetricsRequestImpairment) Unmarshal() unMarshalUltraEthernetMetricsRequestImpairment {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetMetricsRequestImpairment{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetMetricsRequestImpairment) ToProto() (*otg.UltraEthernetMetricsRequestImpairment, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetMetricsRequestImpairment) FromProto(msg *otg.UltraEthernetMetricsRequestImpairment) (UltraEthernetMetricsRequestImpairment, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetMetricsRequestImpairment) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestImpairment) FromPbText(value string) error {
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

func (m *marshalultraEthernetMetricsRequestImpairment) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestImpairment) FromYaml(value string) error {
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

func (m *marshalultraEthernetMetricsRequestImpairment) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestImpairment) FromJson(value string) error {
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

func (obj *ultraEthernetMetricsRequestImpairment) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestImpairment) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestImpairment) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetMetricsRequestImpairment) Clone() (UltraEthernetMetricsRequestImpairment, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetMetricsRequestImpairment()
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

// UltraEthernetMetricsRequestImpairment is request for the run state of each configured Ultra Ethernet impairment.
type UltraEthernetMetricsRequestImpairment interface {
	Validation
	// msg marshals UltraEthernetMetricsRequestImpairment to protobuf object *otg.UltraEthernetMetricsRequestImpairment
	// and doesn't set defaults
	msg() *otg.UltraEthernetMetricsRequestImpairment
	// setMsg unmarshals UltraEthernetMetricsRequestImpairment from protobuf object *otg.UltraEthernetMetricsRequestImpairment
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetMetricsRequestImpairment) UltraEthernetMetricsRequestImpairment
	// provides marshal interface
	Marshal() marshalUltraEthernetMetricsRequestImpairment
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetMetricsRequestImpairment
	// validate validates UltraEthernetMetricsRequestImpairment
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetMetricsRequestImpairment, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []UltraEthernetMetricsRequestImpairmentColumnNamesEnum, set in UltraEthernetMetricsRequestImpairment
	ColumnNames() []UltraEthernetMetricsRequestImpairmentColumnNamesEnum
	// SetColumnNames assigns []UltraEthernetMetricsRequestImpairmentColumnNamesEnum provided by user to UltraEthernetMetricsRequestImpairment
	SetColumnNames(value []UltraEthernetMetricsRequestImpairmentColumnNamesEnum) UltraEthernetMetricsRequestImpairment
}

type UltraEthernetMetricsRequestImpairmentColumnNamesEnum string

// Enum of ColumnNames on UltraEthernetMetricsRequestImpairment
var UltraEthernetMetricsRequestImpairmentColumnNames = struct {
	STATE UltraEthernetMetricsRequestImpairmentColumnNamesEnum
}{
	STATE: UltraEthernetMetricsRequestImpairmentColumnNamesEnum("state"),
}

func (obj *ultraEthernetMetricsRequestImpairment) ColumnNames() []UltraEthernetMetricsRequestImpairmentColumnNamesEnum {
	items := []UltraEthernetMetricsRequestImpairmentColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, UltraEthernetMetricsRequestImpairmentColumnNamesEnum(item.String()))
	}
	return items
}

// The requested list of column names for the result set. If the list is empty then metrics for all columns will be returned. The port_name and impairment identity columns can not be excluded.
// SetColumnNames sets the []string value in the UltraEthernetMetricsRequestImpairment object
func (obj *ultraEthernetMetricsRequestImpairment) SetColumnNames(value []UltraEthernetMetricsRequestImpairmentColumnNamesEnum) UltraEthernetMetricsRequestImpairment {

	items := []otg.UltraEthernetMetricsRequestImpairment_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.UltraEthernetMetricsRequestImpairment_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.UltraEthernetMetricsRequestImpairment_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *ultraEthernetMetricsRequestImpairment) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *ultraEthernetMetricsRequestImpairment) setDefault() {

}
