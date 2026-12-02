package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetMetricsRequestSenderVcStat *****
type ultraEthernetMetricsRequestSenderVcStat struct {
	validation
	obj          *otg.UltraEthernetMetricsRequestSenderVcStat
	marshaller   marshalUltraEthernetMetricsRequestSenderVcStat
	unMarshaller unMarshalUltraEthernetMetricsRequestSenderVcStat
}

func NewUltraEthernetMetricsRequestSenderVcStat() UltraEthernetMetricsRequestSenderVcStat {
	obj := ultraEthernetMetricsRequestSenderVcStat{obj: &otg.UltraEthernetMetricsRequestSenderVcStat{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetMetricsRequestSenderVcStat) msg() *otg.UltraEthernetMetricsRequestSenderVcStat {
	return obj.obj
}

func (obj *ultraEthernetMetricsRequestSenderVcStat) setMsg(msg *otg.UltraEthernetMetricsRequestSenderVcStat) UltraEthernetMetricsRequestSenderVcStat {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetMetricsRequestSenderVcStat struct {
	obj *ultraEthernetMetricsRequestSenderVcStat
}

type marshalUltraEthernetMetricsRequestSenderVcStat interface {
	// ToProto marshals UltraEthernetMetricsRequestSenderVcStat to protobuf object *otg.UltraEthernetMetricsRequestSenderVcStat
	ToProto() (*otg.UltraEthernetMetricsRequestSenderVcStat, error)
	// ToPbText marshals UltraEthernetMetricsRequestSenderVcStat to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetMetricsRequestSenderVcStat to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetMetricsRequestSenderVcStat to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetMetricsRequestSenderVcStat struct {
	obj *ultraEthernetMetricsRequestSenderVcStat
}

type unMarshalUltraEthernetMetricsRequestSenderVcStat interface {
	// FromProto unmarshals UltraEthernetMetricsRequestSenderVcStat from protobuf object *otg.UltraEthernetMetricsRequestSenderVcStat
	FromProto(msg *otg.UltraEthernetMetricsRequestSenderVcStat) (UltraEthernetMetricsRequestSenderVcStat, error)
	// FromPbText unmarshals UltraEthernetMetricsRequestSenderVcStat from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetMetricsRequestSenderVcStat from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetMetricsRequestSenderVcStat from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetMetricsRequestSenderVcStat) Marshal() marshalUltraEthernetMetricsRequestSenderVcStat {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetMetricsRequestSenderVcStat{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetMetricsRequestSenderVcStat) Unmarshal() unMarshalUltraEthernetMetricsRequestSenderVcStat {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetMetricsRequestSenderVcStat{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetMetricsRequestSenderVcStat) ToProto() (*otg.UltraEthernetMetricsRequestSenderVcStat, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetMetricsRequestSenderVcStat) FromProto(msg *otg.UltraEthernetMetricsRequestSenderVcStat) (UltraEthernetMetricsRequestSenderVcStat, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetMetricsRequestSenderVcStat) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestSenderVcStat) FromPbText(value string) error {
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

func (m *marshalultraEthernetMetricsRequestSenderVcStat) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestSenderVcStat) FromYaml(value string) error {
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

func (m *marshalultraEthernetMetricsRequestSenderVcStat) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequestSenderVcStat) FromJson(value string) error {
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

func (obj *ultraEthernetMetricsRequestSenderVcStat) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestSenderVcStat) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequestSenderVcStat) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetMetricsRequestSenderVcStat) Clone() (UltraEthernetMetricsRequestSenderVcStat, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetMetricsRequestSenderVcStat()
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

// UltraEthernetMetricsRequestSenderVcStat is request for the CBFC sender per virtual channel state.
type UltraEthernetMetricsRequestSenderVcStat interface {
	Validation
	// msg marshals UltraEthernetMetricsRequestSenderVcStat to protobuf object *otg.UltraEthernetMetricsRequestSenderVcStat
	// and doesn't set defaults
	msg() *otg.UltraEthernetMetricsRequestSenderVcStat
	// setMsg unmarshals UltraEthernetMetricsRequestSenderVcStat from protobuf object *otg.UltraEthernetMetricsRequestSenderVcStat
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetMetricsRequestSenderVcStat) UltraEthernetMetricsRequestSenderVcStat
	// provides marshal interface
	Marshal() marshalUltraEthernetMetricsRequestSenderVcStat
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetMetricsRequestSenderVcStat
	// validate validates UltraEthernetMetricsRequestSenderVcStat
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetMetricsRequestSenderVcStat, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// ColumnNames returns []UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum, set in UltraEthernetMetricsRequestSenderVcStat
	ColumnNames() []UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum
	// SetColumnNames assigns []UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum provided by user to UltraEthernetMetricsRequestSenderVcStat
	SetColumnNames(value []UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum) UltraEthernetMetricsRequestSenderVcStat
}

type UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum string

// Enum of ColumnNames on UltraEthernetMetricsRequestSenderVcStat
var UltraEthernetMetricsRequestSenderVcStatColumnNames = struct {
	S_P_CU                        UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum
	RECEIVED_CF_UPDATE_COUNT      UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum
	PORT_EXCESS_CREDIT_FREE_ERROR UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum
	VC_STATUS                     UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum
	EXCESS_CREDIT_FREE_ERROR      UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum
	S_VC_CC                       UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum
	S_VC_CF                       UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum
}{
	S_P_CU:                        UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum("s_p_cu"),
	RECEIVED_CF_UPDATE_COUNT:      UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum("received_cf_update_count"),
	PORT_EXCESS_CREDIT_FREE_ERROR: UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum("port_excess_credit_free_error"),
	VC_STATUS:                     UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum("vc_status"),
	EXCESS_CREDIT_FREE_ERROR:      UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum("excess_credit_free_error"),
	S_VC_CC:                       UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum("s_vc_cc"),
	S_VC_CF:                       UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum("s_vc_cf"),
}

func (obj *ultraEthernetMetricsRequestSenderVcStat) ColumnNames() []UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum {
	items := []UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum(item.String()))
	}
	return items
}

// The requested list of column names for the result set. If the list is empty then metrics for all columns will be returned. The port_name and vc_id identity columns can not be excluded.
// SetColumnNames sets the []string value in the UltraEthernetMetricsRequestSenderVcStat object
func (obj *ultraEthernetMetricsRequestSenderVcStat) SetColumnNames(value []UltraEthernetMetricsRequestSenderVcStatColumnNamesEnum) UltraEthernetMetricsRequestSenderVcStat {

	items := []otg.UltraEthernetMetricsRequestSenderVcStat_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.UltraEthernetMetricsRequestSenderVcStat_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.UltraEthernetMetricsRequestSenderVcStat_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *ultraEthernetMetricsRequestSenderVcStat) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *ultraEthernetMetricsRequestSenderVcStat) setDefault() {

}
