package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimMetricsRequest *****
type pimMetricsRequest struct {
	validation
	obj          *otg.PimMetricsRequest
	marshaller   marshalPimMetricsRequest
	unMarshaller unMarshalPimMetricsRequest
}

func NewPimMetricsRequest() PimMetricsRequest {
	obj := pimMetricsRequest{obj: &otg.PimMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *pimMetricsRequest) msg() *otg.PimMetricsRequest {
	return obj.obj
}

func (obj *pimMetricsRequest) setMsg(msg *otg.PimMetricsRequest) PimMetricsRequest {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimMetricsRequest struct {
	obj *pimMetricsRequest
}

type marshalPimMetricsRequest interface {
	// ToProto marshals PimMetricsRequest to protobuf object *otg.PimMetricsRequest
	ToProto() (*otg.PimMetricsRequest, error)
	// ToPbText marshals PimMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalpimMetricsRequest struct {
	obj *pimMetricsRequest
}

type unMarshalPimMetricsRequest interface {
	// FromProto unmarshals PimMetricsRequest from protobuf object *otg.PimMetricsRequest
	FromProto(msg *otg.PimMetricsRequest) (PimMetricsRequest, error)
	// FromPbText unmarshals PimMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *pimMetricsRequest) Marshal() marshalPimMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimMetricsRequest) Unmarshal() unMarshalPimMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimMetricsRequest) ToProto() (*otg.PimMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimMetricsRequest) FromProto(msg *otg.PimMetricsRequest) (PimMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalpimMetricsRequest) FromPbText(value string) error {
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

func (m *marshalpimMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalpimMetricsRequest) FromYaml(value string) error {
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

func (m *marshalpimMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalpimMetricsRequest) FromJson(value string) error {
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

func (obj *pimMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimMetricsRequest) Clone() (PimMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimMetricsRequest()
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

// PimMetricsRequest is the request to retrieve PIM per interface metrics/statistics.
type PimMetricsRequest interface {
	Validation
	// msg marshals PimMetricsRequest to protobuf object *otg.PimMetricsRequest
	// and doesn't set defaults
	msg() *otg.PimMetricsRequest
	// setMsg unmarshals PimMetricsRequest from protobuf object *otg.PimMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.PimMetricsRequest) PimMetricsRequest
	// provides marshal interface
	Marshal() marshalPimMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalPimMetricsRequest
	// validate validates PimMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// InterfaceNames returns []string, set in PimMetricsRequest.
	InterfaceNames() []string
	// SetInterfaceNames assigns []string provided by user to PimMetricsRequest
	SetInterfaceNames(value []string) PimMetricsRequest
	// ColumnNames returns []PimMetricsRequestColumnNamesEnum, set in PimMetricsRequest
	ColumnNames() []PimMetricsRequestColumnNamesEnum
	// SetColumnNames assigns []PimMetricsRequestColumnNamesEnum provided by user to PimMetricsRequest
	SetColumnNames(value []PimMetricsRequestColumnNamesEnum) PimMetricsRequest
}

// The names of PIM interfaces for which results are requested. An empty list will return results for all PIM IPv4 and IPv6 interfaces.
//
// x-constraint:
// - /components/schemas/Pim.Ipv4Interface/properties/name
// - /components/schemas/Pim.Ipv6Interface/properties/name
//
// InterfaceNames returns a []string
func (obj *pimMetricsRequest) InterfaceNames() []string {
	if obj.obj.InterfaceNames == nil {
		obj.obj.InterfaceNames = make([]string, 0)
	}
	return obj.obj.InterfaceNames
}

// The names of PIM interfaces for which results are requested. An empty list will return results for all PIM IPv4 and IPv6 interfaces.
//
// x-constraint:
// - /components/schemas/Pim.Ipv4Interface/properties/name
// - /components/schemas/Pim.Ipv6Interface/properties/name
//
// SetInterfaceNames sets the []string value in the PimMetricsRequest object
func (obj *pimMetricsRequest) SetInterfaceNames(value []string) PimMetricsRequest {

	if obj.obj.InterfaceNames == nil {
		obj.obj.InterfaceNames = make([]string, 0)
	}
	obj.obj.InterfaceNames = value

	return obj
}

type PimMetricsRequestColumnNamesEnum string

// Enum of ColumnNames on PimMetricsRequest
var PimMetricsRequestColumnNames = struct {
	NEIGHBORS_UP                         PimMetricsRequestColumnNamesEnum
	NEIGHBORS_FLAP                       PimMetricsRequestColumnNamesEnum
	HELLOS_SENT                          PimMetricsRequestColumnNamesEnum
	HELLOS_RECEIVED                      PimMetricsRequestColumnNamesEnum
	REGISTERS_SENT                       PimMetricsRequestColumnNamesEnum
	REGISTERS_RECEIVED                   PimMetricsRequestColumnNamesEnum
	NULL_REGISTERS_SENT                  PimMetricsRequestColumnNamesEnum
	NULL_REGISTERS_RECEIVED              PimMetricsRequestColumnNamesEnum
	REGISTER_STOPS_SENT                  PimMetricsRequestColumnNamesEnum
	REGISTER_STOPS_RECEIVED              PimMetricsRequestColumnNamesEnum
	JOINS_STAR_G_SENT                    PimMetricsRequestColumnNamesEnum
	JOINS_STAR_G_RECEIVED                PimMetricsRequestColumnNamesEnum
	PRUNES_STAR_G_SENT                   PimMetricsRequestColumnNamesEnum
	PRUNES_STAR_G_RECEIVED               PimMetricsRequestColumnNamesEnum
	JOINS_SOURCE_GROUP_SENT              PimMetricsRequestColumnNamesEnum
	JOINS_SOURCE_GROUP_RECEIVED          PimMetricsRequestColumnNamesEnum
	PRUNES_SOURCE_GROUP_SENT             PimMetricsRequestColumnNamesEnum
	PRUNES_SOURCE_GROUP_RECEIVED         PimMetricsRequestColumnNamesEnum
	JOINS_SOURCE_GROUP_RPT_SENT          PimMetricsRequestColumnNamesEnum
	JOINS_SOURCE_GROUP_RPT_RECEIVED      PimMetricsRequestColumnNamesEnum
	PRUNES_SOURCE_GROUP_RPT_SENT         PimMetricsRequestColumnNamesEnum
	PRUNES_SOURCE_GROUP_RPT_RECEIVED     PimMetricsRequestColumnNamesEnum
	BOOTSTRAP_MESSAGES_SENT              PimMetricsRequestColumnNamesEnum
	BOOTSTRAP_MESSAGES_RECEIVED          PimMetricsRequestColumnNamesEnum
	CANDIDATE_RP_ADVERTISEMENTS_SENT     PimMetricsRequestColumnNamesEnum
	CANDIDATE_RP_ADVERTISEMENTS_RECEIVED PimMetricsRequestColumnNamesEnum
	CANDIDATE_RP_WITHDRAWALS_SENT        PimMetricsRequestColumnNamesEnum
	CANDIDATE_RP_WITHDRAWALS_RECEIVED    PimMetricsRequestColumnNamesEnum
	DF_OFFERS_SENT                       PimMetricsRequestColumnNamesEnum
	DF_OFFERS_RECEIVED                   PimMetricsRequestColumnNamesEnum
	DF_WINNERS_SENT                      PimMetricsRequestColumnNamesEnum
	DF_WINNERS_RECEIVED                  PimMetricsRequestColumnNamesEnum
	DF_PASSES_SENT                       PimMetricsRequestColumnNamesEnum
	DF_PASSES_RECEIVED                   PimMetricsRequestColumnNamesEnum
	DF_BACKOFFS_SENT                     PimMetricsRequestColumnNamesEnum
	DF_BACKOFFS_RECEIVED                 PimMetricsRequestColumnNamesEnum
}{
	NEIGHBORS_UP:                         PimMetricsRequestColumnNamesEnum("neighbors_up"),
	NEIGHBORS_FLAP:                       PimMetricsRequestColumnNamesEnum("neighbors_flap"),
	HELLOS_SENT:                          PimMetricsRequestColumnNamesEnum("hellos_sent"),
	HELLOS_RECEIVED:                      PimMetricsRequestColumnNamesEnum("hellos_received"),
	REGISTERS_SENT:                       PimMetricsRequestColumnNamesEnum("registers_sent"),
	REGISTERS_RECEIVED:                   PimMetricsRequestColumnNamesEnum("registers_received"),
	NULL_REGISTERS_SENT:                  PimMetricsRequestColumnNamesEnum("null_registers_sent"),
	NULL_REGISTERS_RECEIVED:              PimMetricsRequestColumnNamesEnum("null_registers_received"),
	REGISTER_STOPS_SENT:                  PimMetricsRequestColumnNamesEnum("register_stops_sent"),
	REGISTER_STOPS_RECEIVED:              PimMetricsRequestColumnNamesEnum("register_stops_received"),
	JOINS_STAR_G_SENT:                    PimMetricsRequestColumnNamesEnum("joins_star_g_sent"),
	JOINS_STAR_G_RECEIVED:                PimMetricsRequestColumnNamesEnum("joins_star_g_received"),
	PRUNES_STAR_G_SENT:                   PimMetricsRequestColumnNamesEnum("prunes_star_g_sent"),
	PRUNES_STAR_G_RECEIVED:               PimMetricsRequestColumnNamesEnum("prunes_star_g_received"),
	JOINS_SOURCE_GROUP_SENT:              PimMetricsRequestColumnNamesEnum("joins_source_group_sent"),
	JOINS_SOURCE_GROUP_RECEIVED:          PimMetricsRequestColumnNamesEnum("joins_source_group_received"),
	PRUNES_SOURCE_GROUP_SENT:             PimMetricsRequestColumnNamesEnum("prunes_source_group_sent"),
	PRUNES_SOURCE_GROUP_RECEIVED:         PimMetricsRequestColumnNamesEnum("prunes_source_group_received"),
	JOINS_SOURCE_GROUP_RPT_SENT:          PimMetricsRequestColumnNamesEnum("joins_source_group_rpt_sent"),
	JOINS_SOURCE_GROUP_RPT_RECEIVED:      PimMetricsRequestColumnNamesEnum("joins_source_group_rpt_received"),
	PRUNES_SOURCE_GROUP_RPT_SENT:         PimMetricsRequestColumnNamesEnum("prunes_source_group_rpt_sent"),
	PRUNES_SOURCE_GROUP_RPT_RECEIVED:     PimMetricsRequestColumnNamesEnum("prunes_source_group_rpt_received"),
	BOOTSTRAP_MESSAGES_SENT:              PimMetricsRequestColumnNamesEnum("bootstrap_messages_sent"),
	BOOTSTRAP_MESSAGES_RECEIVED:          PimMetricsRequestColumnNamesEnum("bootstrap_messages_received"),
	CANDIDATE_RP_ADVERTISEMENTS_SENT:     PimMetricsRequestColumnNamesEnum("candidate_rp_advertisements_sent"),
	CANDIDATE_RP_ADVERTISEMENTS_RECEIVED: PimMetricsRequestColumnNamesEnum("candidate_rp_advertisements_received"),
	CANDIDATE_RP_WITHDRAWALS_SENT:        PimMetricsRequestColumnNamesEnum("candidate_rp_withdrawals_sent"),
	CANDIDATE_RP_WITHDRAWALS_RECEIVED:    PimMetricsRequestColumnNamesEnum("candidate_rp_withdrawals_received"),
	DF_OFFERS_SENT:                       PimMetricsRequestColumnNamesEnum("df_offers_sent"),
	DF_OFFERS_RECEIVED:                   PimMetricsRequestColumnNamesEnum("df_offers_received"),
	DF_WINNERS_SENT:                      PimMetricsRequestColumnNamesEnum("df_winners_sent"),
	DF_WINNERS_RECEIVED:                  PimMetricsRequestColumnNamesEnum("df_winners_received"),
	DF_PASSES_SENT:                       PimMetricsRequestColumnNamesEnum("df_passes_sent"),
	DF_PASSES_RECEIVED:                   PimMetricsRequestColumnNamesEnum("df_passes_received"),
	DF_BACKOFFS_SENT:                     PimMetricsRequestColumnNamesEnum("df_backoffs_sent"),
	DF_BACKOFFS_RECEIVED:                 PimMetricsRequestColumnNamesEnum("df_backoffs_received"),
}

func (obj *pimMetricsRequest) ColumnNames() []PimMetricsRequestColumnNamesEnum {
	items := []PimMetricsRequestColumnNamesEnum{}
	for _, item := range obj.obj.ColumnNames {
		items = append(items, PimMetricsRequestColumnNamesEnum(item.String()))
	}
	return items
}

// The list of column names that the returned result set will contain. If the list is empty then all columns will be returned. The name of the PIM interface cannot be excluded.
// SetColumnNames sets the []string value in the PimMetricsRequest object
func (obj *pimMetricsRequest) SetColumnNames(value []PimMetricsRequestColumnNamesEnum) PimMetricsRequest {

	items := []otg.PimMetricsRequest_ColumnNames_Enum{}
	for _, item := range value {
		intValue := otg.PimMetricsRequest_ColumnNames_Enum_value[string(item)]
		items = append(items, otg.PimMetricsRequest_ColumnNames_Enum(intValue))
	}
	obj.obj.ColumnNames = items
	return obj
}

func (obj *pimMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *pimMetricsRequest) setDefault() {

}
