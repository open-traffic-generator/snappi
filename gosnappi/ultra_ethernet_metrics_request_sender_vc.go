package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetMetricsRequestSenderVc *****
type ultraEthernetMetricsRequestSenderVc struct {
	validation
	obj          *otg.UltraEthernetMetricsRequestSenderVc
	marshaller   marshalUltraEthernetMetricsRequestSenderVc
	unMarshaller unMarshalUltraEthernetMetricsRequestSenderVc
}

func NewUltraEthernetMetricsRequestSenderVc() UltraEthernetMetricsRequestSenderVc {
	obj := ultraEthernetMetricsRequestSenderVc{obj: &otg.UltraEthernetMetricsRequestSenderVc{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetMetricsRequestSenderVc) msg() *otg.UltraEthernetMetricsRequestSenderVc {
	return obj.obj
}

func (obj *ultraEthernetMetricsRequestSenderVc) setMsg(msg *otg.UltraEthernetMetricsRequestSenderVc) UltraEthernetMetricsRequestSenderVc {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetMetricsRequestSenderVc struct {
	obj *ultraEthernetMetricsRequestSenderVc
}

type marshalUltraEthernetMetricsRequestSenderVc interface {
	// ToProto marshals UltraEthernetMetricsRequestSenderVc to protobuf object *otg.UltraEthernetMetricsRequestSenderVc
	ToProto() (*otg.UltraEthernetMetricsRequestSenderVc, error)
	// ToPbText marshals UltraEthernetMetricsRequestSenderVc to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetMetricsRequestSenderVc to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetMetricsRequestSenderVc to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetMetricsRequestSenderVc struct {
	obj *ultraEthernetMetricsRequestSenderVc
}

type unMarshalUltraEthernetMetricsRequestSenderVc interface {
	// FromProto unmarshals UltraEthernetMetricsRequestSenderVc from protobuf object *otg.UltraEthernetMetricsRequestSenderVc
	FromProto(msg *otg.UltraEthernetMetricsRequestSenderVc) (UltraEthernetMetricsRequestSenderVc, error)
	// FromPbText unmarshals UltraEthernetMetricsRequestSenderVc from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetMetricsRequestSenderVc from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetMetricsRequestSenderVc from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetMetricsRequestSenderVc) Marshal() marshalUltraEthernetMetricsRequestSenderVc {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetMetricsRequestSenderVc{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetMetricsRequestSenderVc) Unmarshal() unMarshalUltraEthernetMetricsRequestSenderVc {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetMetricsRequestSenderVc{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetMetricsRequestSenderVc) ToProto() (*otg.UltraEthernetMetricsRequestSenderVc, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetMetricsRequestSenderVc) FromProto(msg *otg.UltraEthernetMetricsRequestSenderVc) (UltraEthernetMetricsRequestSenderVc, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetMetricsRequestSenderVc) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestSenderVc) FromPbText(value string) error {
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

func (m *marshalultraEthernetMetricsRequestSenderVc) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestSenderVc) FromYaml(value string) error {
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

func (m *marshalultraEthernetMetricsRequestSenderVc) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestSenderVc) FromJson(value string) error {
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

func (obj *ultraEthernetMetricsRequestSenderVc) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestSenderVc) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestSenderVc) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetMetricsRequestSenderVc) Clone() (UltraEthernetMetricsRequestSenderVc, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetMetricsRequestSenderVc()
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

// UltraEthernetMetricsRequestSenderVc is request for the CBFC sender per virtual channel state.
type UltraEthernetMetricsRequestSenderVc interface {
	Validation
	// msg marshals UltraEthernetMetricsRequestSenderVc to protobuf object *otg.UltraEthernetMetricsRequestSenderVc
	// and doesn't set defaults
	msg() *otg.UltraEthernetMetricsRequestSenderVc
	// setMsg unmarshals UltraEthernetMetricsRequestSenderVc from protobuf object *otg.UltraEthernetMetricsRequestSenderVc
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetMetricsRequestSenderVc) UltraEthernetMetricsRequestSenderVc
	// provides marshal interface
	Marshal() marshalUltraEthernetMetricsRequestSenderVc
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetMetricsRequestSenderVc
	// validate validates UltraEthernetMetricsRequestSenderVc
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetMetricsRequestSenderVc, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []UltraEthernetMetricsRequestSenderVcColumnNamesEnum, set in UltraEthernetMetricsRequestSenderVc
	ColumnNames() []UltraEthernetMetricsRequestSenderVcColumnNamesEnum
	// SetColumnNames assigns []UltraEthernetMetricsRequestSenderVcColumnNamesEnum provided by user to UltraEthernetMetricsRequestSenderVc
	SetColumnNames(value []UltraEthernetMetricsRequestSenderVcColumnNamesEnum) UltraEthernetMetricsRequestSenderVc
}

type UltraEthernetMetricsRequestSenderVcColumnNamesEnum string

// Enum of ColumnNames on UltraEthernetMetricsRequestSenderVc
var UltraEthernetMetricsRequestSenderVcColumnNames = struct {
	S_P_CU                        UltraEthernetMetricsRequestSenderVcColumnNamesEnum
	RECEIVED_CF_UPDATE_COUNT      UltraEthernetMetricsRequestSenderVcColumnNamesEnum
	PORT_EXCESS_CREDIT_FREE_ERROR UltraEthernetMetricsRequestSenderVcColumnNamesEnum
	VC_STATUS                     UltraEthernetMetricsRequestSenderVcColumnNamesEnum
	EXCESS_CREDIT_FREE_ERROR      UltraEthernetMetricsRequestSenderVcColumnNamesEnum
	S_VC_CC                       UltraEthernetMetricsRequestSenderVcColumnNamesEnum
	S_VC_CF                       UltraEthernetMetricsRequestSenderVcColumnNamesEnum
}{
	S_P_CU:                        UltraEthernetMetricsRequestSenderVcColumnNamesEnum("s_p_cu"),
	RECEIVED_CF_UPDATE_COUNT:      UltraEthernetMetricsRequestSenderVcColumnNamesEnum("received_cf_update_count"),
	PORT_EXCESS_CREDIT_FREE_ERROR: UltraEthernetMetricsRequestSenderVcColumnNamesEnum("port_excess_credit_free_error"),
	VC_STATUS:                     UltraEthernetMetricsRequestSenderVcColumnNamesEnum("vc_status"),
	EXCESS_CREDIT_FREE_ERROR:      UltraEthernetMetricsRequestSenderVcColumnNamesEnum("excess_credit_free_error"),
	S_VC_CC:                       UltraEthernetMetricsRequestSenderVcColumnNamesEnum("s_vc_cc"),
	S_VC_CF:                       UltraEthernetMetricsRequestSenderVcColumnNamesEnum("s_vc_cf"),
}

func (obj *ultraEthernetMetricsRequestSenderVc) ColumnNames() []UltraEthernetMetricsRequestSenderVcColumnNamesEnum {
	items := []UltraEthernetMetricsRequestSenderVcColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, UltraEthernetMetricsRequestSenderVcColumnNamesEnum(item.String()))
	}
	return items
}

// The requested list of column names for the result set. If the list is empty then metrics for all columns will be returned. The port_name and vc_id identity columns can not be excluded.
// SetColumnNames sets the []string value in the UltraEthernetMetricsRequestSenderVc object
func (obj *ultraEthernetMetricsRequestSenderVc) SetColumnNames(value []UltraEthernetMetricsRequestSenderVcColumnNamesEnum) UltraEthernetMetricsRequestSenderVc {

	items := []otg.UltraEthernetMetricsRequestSenderVc_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.UltraEthernetMetricsRequestSenderVc_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.UltraEthernetMetricsRequestSenderVc_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *ultraEthernetMetricsRequestSenderVc) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *ultraEthernetMetricsRequestSenderVc) setDefault() {

}
