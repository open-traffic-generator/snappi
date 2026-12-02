package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetMetricsRequestReceiverVcStat *****
type ultraEthernetMetricsRequestReceiverVcStat struct {
	validation
	obj          *otg.UltraEthernetMetricsRequestReceiverVcStat
	marshaller   marshalUltraEthernetMetricsRequestReceiverVcStat
	unMarshaller unMarshalUltraEthernetMetricsRequestReceiverVcStat
}

func NewUltraEthernetMetricsRequestReceiverVcStat() UltraEthernetMetricsRequestReceiverVcStat {
	obj := ultraEthernetMetricsRequestReceiverVcStat{obj: &otg.UltraEthernetMetricsRequestReceiverVcStat{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetMetricsRequestReceiverVcStat) msg() *otg.UltraEthernetMetricsRequestReceiverVcStat {
	return obj.obj
}

func (obj *ultraEthernetMetricsRequestReceiverVcStat) setMsg(msg *otg.UltraEthernetMetricsRequestReceiverVcStat) UltraEthernetMetricsRequestReceiverVcStat {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetMetricsRequestReceiverVcStat struct {
	obj *ultraEthernetMetricsRequestReceiverVcStat
}

type marshalUltraEthernetMetricsRequestReceiverVcStat interface {
	// ToProto marshals UltraEthernetMetricsRequestReceiverVcStat to protobuf object *otg.UltraEthernetMetricsRequestReceiverVcStat
	ToProto() (*otg.UltraEthernetMetricsRequestReceiverVcStat, error)
	// ToPbText marshals UltraEthernetMetricsRequestReceiverVcStat to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetMetricsRequestReceiverVcStat to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetMetricsRequestReceiverVcStat to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetMetricsRequestReceiverVcStat struct {
	obj *ultraEthernetMetricsRequestReceiverVcStat
}

type unMarshalUltraEthernetMetricsRequestReceiverVcStat interface {
	// FromProto unmarshals UltraEthernetMetricsRequestReceiverVcStat from protobuf object *otg.UltraEthernetMetricsRequestReceiverVcStat
	FromProto(msg *otg.UltraEthernetMetricsRequestReceiverVcStat) (UltraEthernetMetricsRequestReceiverVcStat, error)
	// FromPbText unmarshals UltraEthernetMetricsRequestReceiverVcStat from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetMetricsRequestReceiverVcStat from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetMetricsRequestReceiverVcStat from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetMetricsRequestReceiverVcStat) Marshal() marshalUltraEthernetMetricsRequestReceiverVcStat {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetMetricsRequestReceiverVcStat{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetMetricsRequestReceiverVcStat) Unmarshal() unMarshalUltraEthernetMetricsRequestReceiverVcStat {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetMetricsRequestReceiverVcStat{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetMetricsRequestReceiverVcStat) ToProto() (*otg.UltraEthernetMetricsRequestReceiverVcStat, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetMetricsRequestReceiverVcStat) FromProto(msg *otg.UltraEthernetMetricsRequestReceiverVcStat) (UltraEthernetMetricsRequestReceiverVcStat, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetMetricsRequestReceiverVcStat) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestReceiverVcStat) FromPbText(value string) error {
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

func (m *marshalultraEthernetMetricsRequestReceiverVcStat) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestReceiverVcStat) FromYaml(value string) error {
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

func (m *marshalultraEthernetMetricsRequestReceiverVcStat) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestReceiverVcStat) FromJson(value string) error {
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

func (obj *ultraEthernetMetricsRequestReceiverVcStat) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestReceiverVcStat) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestReceiverVcStat) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetMetricsRequestReceiverVcStat) Clone() (UltraEthernetMetricsRequestReceiverVcStat, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetMetricsRequestReceiverVcStat()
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

// UltraEthernetMetricsRequestReceiverVcStat is request for the CBFC receiver per virtual channel state.
type UltraEthernetMetricsRequestReceiverVcStat interface {
	Validation
	// msg marshals UltraEthernetMetricsRequestReceiverVcStat to protobuf object *otg.UltraEthernetMetricsRequestReceiverVcStat
	// and doesn't set defaults
	msg() *otg.UltraEthernetMetricsRequestReceiverVcStat
	// setMsg unmarshals UltraEthernetMetricsRequestReceiverVcStat from protobuf object *otg.UltraEthernetMetricsRequestReceiverVcStat
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetMetricsRequestReceiverVcStat) UltraEthernetMetricsRequestReceiverVcStat
	// provides marshal interface
	Marshal() marshalUltraEthernetMetricsRequestReceiverVcStat
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetMetricsRequestReceiverVcStat
	// validate validates UltraEthernetMetricsRequestReceiverVcStat
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetMetricsRequestReceiverVcStat, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum, set in UltraEthernetMetricsRequestReceiverVcStat
	ColumnNames() []UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum
	// SetColumnNames assigns []UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum provided by user to UltraEthernetMetricsRequestReceiverVcStat
	SetColumnNames(value []UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum) UltraEthernetMetricsRequestReceiverVcStat
}

type UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum string

// Enum of ColumnNames on UltraEthernetMetricsRequestReceiverVcStat
var UltraEthernetMetricsRequestReceiverVcStatColumnNames = struct {
	PORT_CREDIT_LIMIT_EXCEED_ERROR UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum
	VC_STATUS                      UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum
	CREDIT_LIMIT_EXCEED_ERROR      UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum
	LOST_CREDIT_ERR                UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum
	R_VC_CC                        UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum
	R_VC_CF                        UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum
	DRAIN_RATE_ACTUAL              UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum
}{
	PORT_CREDIT_LIMIT_EXCEED_ERROR: UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum("port_credit_limit_exceed_error"),
	VC_STATUS:                      UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum("vc_status"),
	CREDIT_LIMIT_EXCEED_ERROR:      UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum("credit_limit_exceed_error"),
	LOST_CREDIT_ERR:                UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum("lost_credit_err"),
	R_VC_CC:                        UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum("r_vc_cc"),
	R_VC_CF:                        UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum("r_vc_cf"),
	DRAIN_RATE_ACTUAL:              UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum("drain_rate_actual"),
}

func (obj *ultraEthernetMetricsRequestReceiverVcStat) ColumnNames() []UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum {
	items := []UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum(item.String()))
	}
	return items
}

// The requested list of column names for the result set. If the list is empty then metrics for all columns will be returned. The port_name and vc_id identity columns can not be excluded.
// SetColumnNames sets the []string value in the UltraEthernetMetricsRequestReceiverVcStat object
func (obj *ultraEthernetMetricsRequestReceiverVcStat) SetColumnNames(value []UltraEthernetMetricsRequestReceiverVcStatColumnNamesEnum) UltraEthernetMetricsRequestReceiverVcStat {

	items := []otg.UltraEthernetMetricsRequestReceiverVcStat_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.UltraEthernetMetricsRequestReceiverVcStat_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.UltraEthernetMetricsRequestReceiverVcStat_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *ultraEthernetMetricsRequestReceiverVcStat) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *ultraEthernetMetricsRequestReceiverVcStat) setDefault() {

}
