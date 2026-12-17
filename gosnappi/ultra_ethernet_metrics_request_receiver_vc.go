package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetMetricsRequestReceiverVc *****
type ultraEthernetMetricsRequestReceiverVc struct {
	validation
	obj          *otg.UltraEthernetMetricsRequestReceiverVc
	marshaller   marshalUltraEthernetMetricsRequestReceiverVc
	unMarshaller unMarshalUltraEthernetMetricsRequestReceiverVc
}

func NewUltraEthernetMetricsRequestReceiverVc() UltraEthernetMetricsRequestReceiverVc {
	obj := ultraEthernetMetricsRequestReceiverVc{obj: &otg.UltraEthernetMetricsRequestReceiverVc{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetMetricsRequestReceiverVc) msg() *otg.UltraEthernetMetricsRequestReceiverVc {
	return obj.obj
}

func (obj *ultraEthernetMetricsRequestReceiverVc) setMsg(msg *otg.UltraEthernetMetricsRequestReceiverVc) UltraEthernetMetricsRequestReceiverVc {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetMetricsRequestReceiverVc struct {
	obj *ultraEthernetMetricsRequestReceiverVc
}

type marshalUltraEthernetMetricsRequestReceiverVc interface {
	// ToProto marshals UltraEthernetMetricsRequestReceiverVc to protobuf object *otg.UltraEthernetMetricsRequestReceiverVc
	ToProto() (*otg.UltraEthernetMetricsRequestReceiverVc, error)
	// ToPbText marshals UltraEthernetMetricsRequestReceiverVc to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetMetricsRequestReceiverVc to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetMetricsRequestReceiverVc to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetMetricsRequestReceiverVc struct {
	obj *ultraEthernetMetricsRequestReceiverVc
}

type unMarshalUltraEthernetMetricsRequestReceiverVc interface {
	// FromProto unmarshals UltraEthernetMetricsRequestReceiverVc from protobuf object *otg.UltraEthernetMetricsRequestReceiverVc
	FromProto(msg *otg.UltraEthernetMetricsRequestReceiverVc) (UltraEthernetMetricsRequestReceiverVc, error)
	// FromPbText unmarshals UltraEthernetMetricsRequestReceiverVc from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetMetricsRequestReceiverVc from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetMetricsRequestReceiverVc from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetMetricsRequestReceiverVc) Marshal() marshalUltraEthernetMetricsRequestReceiverVc {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetMetricsRequestReceiverVc{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetMetricsRequestReceiverVc) Unmarshal() unMarshalUltraEthernetMetricsRequestReceiverVc {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetMetricsRequestReceiverVc{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetMetricsRequestReceiverVc) ToProto() (*otg.UltraEthernetMetricsRequestReceiverVc, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetMetricsRequestReceiverVc) FromProto(msg *otg.UltraEthernetMetricsRequestReceiverVc) (UltraEthernetMetricsRequestReceiverVc, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetMetricsRequestReceiverVc) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestReceiverVc) FromPbText(value string) error {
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

func (m *marshalultraEthernetMetricsRequestReceiverVc) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestReceiverVc) FromYaml(value string) error {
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

func (m *marshalultraEthernetMetricsRequestReceiverVc) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestReceiverVc) FromJson(value string) error {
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

func (obj *ultraEthernetMetricsRequestReceiverVc) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestReceiverVc) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestReceiverVc) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetMetricsRequestReceiverVc) Clone() (UltraEthernetMetricsRequestReceiverVc, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetMetricsRequestReceiverVc()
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

// UltraEthernetMetricsRequestReceiverVc is request for the CBFC receiver per virtual channel state.
type UltraEthernetMetricsRequestReceiverVc interface {
	Validation
	// msg marshals UltraEthernetMetricsRequestReceiverVc to protobuf object *otg.UltraEthernetMetricsRequestReceiverVc
	// and doesn't set defaults
	msg() *otg.UltraEthernetMetricsRequestReceiverVc
	// setMsg unmarshals UltraEthernetMetricsRequestReceiverVc from protobuf object *otg.UltraEthernetMetricsRequestReceiverVc
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetMetricsRequestReceiverVc) UltraEthernetMetricsRequestReceiverVc
	// provides marshal interface
	Marshal() marshalUltraEthernetMetricsRequestReceiverVc
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetMetricsRequestReceiverVc
	// validate validates UltraEthernetMetricsRequestReceiverVc
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetMetricsRequestReceiverVc, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []UltraEthernetMetricsRequestReceiverVcColumnNamesEnum, set in UltraEthernetMetricsRequestReceiverVc
	ColumnNames() []UltraEthernetMetricsRequestReceiverVcColumnNamesEnum
	// SetColumnNames assigns []UltraEthernetMetricsRequestReceiverVcColumnNamesEnum provided by user to UltraEthernetMetricsRequestReceiverVc
	SetColumnNames(value []UltraEthernetMetricsRequestReceiverVcColumnNamesEnum) UltraEthernetMetricsRequestReceiverVc
}

type UltraEthernetMetricsRequestReceiverVcColumnNamesEnum string

// Enum of ColumnNames on UltraEthernetMetricsRequestReceiverVc
var UltraEthernetMetricsRequestReceiverVcColumnNames = struct {
	PORT_CREDIT_LIMIT_EXCEED_ERROR UltraEthernetMetricsRequestReceiverVcColumnNamesEnum
	VC_STATUS                      UltraEthernetMetricsRequestReceiverVcColumnNamesEnum
	CREDIT_LIMIT_EXCEED_ERROR      UltraEthernetMetricsRequestReceiverVcColumnNamesEnum
	LOST_CREDIT_ERR                UltraEthernetMetricsRequestReceiverVcColumnNamesEnum
	R_VC_CC                        UltraEthernetMetricsRequestReceiverVcColumnNamesEnum
	R_VC_CF                        UltraEthernetMetricsRequestReceiverVcColumnNamesEnum
	CONSUMPTION_RATE_ACTUAL        UltraEthernetMetricsRequestReceiverVcColumnNamesEnum
}{
	PORT_CREDIT_LIMIT_EXCEED_ERROR: UltraEthernetMetricsRequestReceiverVcColumnNamesEnum("port_credit_limit_exceed_error"),
	VC_STATUS:                      UltraEthernetMetricsRequestReceiverVcColumnNamesEnum("vc_status"),
	CREDIT_LIMIT_EXCEED_ERROR:      UltraEthernetMetricsRequestReceiverVcColumnNamesEnum("credit_limit_exceed_error"),
	LOST_CREDIT_ERR:                UltraEthernetMetricsRequestReceiverVcColumnNamesEnum("lost_credit_err"),
	R_VC_CC:                        UltraEthernetMetricsRequestReceiverVcColumnNamesEnum("r_vc_cc"),
	R_VC_CF:                        UltraEthernetMetricsRequestReceiverVcColumnNamesEnum("r_vc_cf"),
	CONSUMPTION_RATE_ACTUAL:        UltraEthernetMetricsRequestReceiverVcColumnNamesEnum("consumption_rate_actual"),
}

func (obj *ultraEthernetMetricsRequestReceiverVc) ColumnNames() []UltraEthernetMetricsRequestReceiverVcColumnNamesEnum {
	items := []UltraEthernetMetricsRequestReceiverVcColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, UltraEthernetMetricsRequestReceiverVcColumnNamesEnum(item.String()))
	}
	return items
}

// The requested list of column names for the result set. If the list is empty then metrics for all columns will be returned. The port_name and vc_id identity columns can not be excluded.
// SetColumnNames sets the []string value in the UltraEthernetMetricsRequestReceiverVc object
func (obj *ultraEthernetMetricsRequestReceiverVc) SetColumnNames(value []UltraEthernetMetricsRequestReceiverVcColumnNamesEnum) UltraEthernetMetricsRequestReceiverVc {

	items := []otg.UltraEthernetMetricsRequestReceiverVc_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.UltraEthernetMetricsRequestReceiverVc_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.UltraEthernetMetricsRequestReceiverVc_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *ultraEthernetMetricsRequestReceiverVc) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *ultraEthernetMetricsRequestReceiverVc) setDefault() {

}
