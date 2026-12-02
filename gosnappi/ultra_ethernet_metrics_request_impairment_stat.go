package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetMetricsRequestImpairmentStat *****
type ultraEthernetMetricsRequestImpairmentStat struct {
	validation
	obj          *otg.UltraEthernetMetricsRequestImpairmentStat
	marshaller   marshalUltraEthernetMetricsRequestImpairmentStat
	unMarshaller unMarshalUltraEthernetMetricsRequestImpairmentStat
}

func NewUltraEthernetMetricsRequestImpairmentStat() UltraEthernetMetricsRequestImpairmentStat {
	obj := ultraEthernetMetricsRequestImpairmentStat{obj: &otg.UltraEthernetMetricsRequestImpairmentStat{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetMetricsRequestImpairmentStat) msg() *otg.UltraEthernetMetricsRequestImpairmentStat {
	return obj.obj
}

func (obj *ultraEthernetMetricsRequestImpairmentStat) setMsg(msg *otg.UltraEthernetMetricsRequestImpairmentStat) UltraEthernetMetricsRequestImpairmentStat {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetMetricsRequestImpairmentStat struct {
	obj *ultraEthernetMetricsRequestImpairmentStat
}

type marshalUltraEthernetMetricsRequestImpairmentStat interface {
	// ToProto marshals UltraEthernetMetricsRequestImpairmentStat to protobuf object *otg.UltraEthernetMetricsRequestImpairmentStat
	ToProto() (*otg.UltraEthernetMetricsRequestImpairmentStat, error)
	// ToPbText marshals UltraEthernetMetricsRequestImpairmentStat to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetMetricsRequestImpairmentStat to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetMetricsRequestImpairmentStat to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetMetricsRequestImpairmentStat struct {
	obj *ultraEthernetMetricsRequestImpairmentStat
}

type unMarshalUltraEthernetMetricsRequestImpairmentStat interface {
	// FromProto unmarshals UltraEthernetMetricsRequestImpairmentStat from protobuf object *otg.UltraEthernetMetricsRequestImpairmentStat
	FromProto(msg *otg.UltraEthernetMetricsRequestImpairmentStat) (UltraEthernetMetricsRequestImpairmentStat, error)
	// FromPbText unmarshals UltraEthernetMetricsRequestImpairmentStat from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetMetricsRequestImpairmentStat from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetMetricsRequestImpairmentStat from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetMetricsRequestImpairmentStat) Marshal() marshalUltraEthernetMetricsRequestImpairmentStat {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetMetricsRequestImpairmentStat{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetMetricsRequestImpairmentStat) Unmarshal() unMarshalUltraEthernetMetricsRequestImpairmentStat {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetMetricsRequestImpairmentStat{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetMetricsRequestImpairmentStat) ToProto() (*otg.UltraEthernetMetricsRequestImpairmentStat, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetMetricsRequestImpairmentStat) FromProto(msg *otg.UltraEthernetMetricsRequestImpairmentStat) (UltraEthernetMetricsRequestImpairmentStat, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetMetricsRequestImpairmentStat) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestImpairmentStat) FromPbText(value string) error {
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

func (m *marshalultraEthernetMetricsRequestImpairmentStat) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestImpairmentStat) FromYaml(value string) error {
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

func (m *marshalultraEthernetMetricsRequestImpairmentStat) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestImpairmentStat) FromJson(value string) error {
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

func (obj *ultraEthernetMetricsRequestImpairmentStat) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestImpairmentStat) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestImpairmentStat) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetMetricsRequestImpairmentStat) Clone() (UltraEthernetMetricsRequestImpairmentStat, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetMetricsRequestImpairmentStat()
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

// UltraEthernetMetricsRequestImpairmentStat is request for the run state of each configured Ultra Ethernet impairment.
type UltraEthernetMetricsRequestImpairmentStat interface {
	Validation
	// msg marshals UltraEthernetMetricsRequestImpairmentStat to protobuf object *otg.UltraEthernetMetricsRequestImpairmentStat
	// and doesn't set defaults
	msg() *otg.UltraEthernetMetricsRequestImpairmentStat
	// setMsg unmarshals UltraEthernetMetricsRequestImpairmentStat from protobuf object *otg.UltraEthernetMetricsRequestImpairmentStat
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetMetricsRequestImpairmentStat) UltraEthernetMetricsRequestImpairmentStat
	// provides marshal interface
	Marshal() marshalUltraEthernetMetricsRequestImpairmentStat
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetMetricsRequestImpairmentStat
	// validate validates UltraEthernetMetricsRequestImpairmentStat
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetMetricsRequestImpairmentStat, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []UltraEthernetMetricsRequestImpairmentStatColumnNamesEnum, set in UltraEthernetMetricsRequestImpairmentStat
	ColumnNames() []UltraEthernetMetricsRequestImpairmentStatColumnNamesEnum
	// SetColumnNames assigns []UltraEthernetMetricsRequestImpairmentStatColumnNamesEnum provided by user to UltraEthernetMetricsRequestImpairmentStat
	SetColumnNames(value []UltraEthernetMetricsRequestImpairmentStatColumnNamesEnum) UltraEthernetMetricsRequestImpairmentStat
}

type UltraEthernetMetricsRequestImpairmentStatColumnNamesEnum string

// Enum of ColumnNames on UltraEthernetMetricsRequestImpairmentStat
var UltraEthernetMetricsRequestImpairmentStatColumnNames = struct {
	STATE UltraEthernetMetricsRequestImpairmentStatColumnNamesEnum
}{
	STATE: UltraEthernetMetricsRequestImpairmentStatColumnNamesEnum("state"),
}

func (obj *ultraEthernetMetricsRequestImpairmentStat) ColumnNames() []UltraEthernetMetricsRequestImpairmentStatColumnNamesEnum {
	items := []UltraEthernetMetricsRequestImpairmentStatColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, UltraEthernetMetricsRequestImpairmentStatColumnNamesEnum(item.String()))
	}
	return items
}

// The requested list of column names for the result set. If the list is empty then metrics for all columns will be returned. The port_name and impairment identity columns can not be excluded.
// SetColumnNames sets the []string value in the UltraEthernetMetricsRequestImpairmentStat object
func (obj *ultraEthernetMetricsRequestImpairmentStat) SetColumnNames(value []UltraEthernetMetricsRequestImpairmentStatColumnNamesEnum) UltraEthernetMetricsRequestImpairmentStat {

	items := []otg.UltraEthernetMetricsRequestImpairmentStat_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.UltraEthernetMetricsRequestImpairmentStat_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.UltraEthernetMetricsRequestImpairmentStat_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *ultraEthernetMetricsRequestImpairmentStat) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *ultraEthernetMetricsRequestImpairmentStat) setDefault() {

}
