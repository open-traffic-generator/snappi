package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetCbfcVcMapping *****
type ultraEthernetCbfcVcMapping struct {
	validation
	obj              *otg.UltraEthernetCbfcVcMapping
	marshaller       marshalUltraEthernetCbfcVcMapping
	unMarshaller     unMarshalUltraEthernetCbfcVcMapping
	vlanPcpDeiHolder UltraEthernetCbfcVcMappingVlanPcpDei
	ipv4DscpHolder   UltraEthernetCbfcVcMappingDscp
	ipv6DscpHolder   UltraEthernetCbfcVcMappingDscp
	esunCosHolder    UltraEthernetCbfcVcMappingEsunCos
}

func NewUltraEthernetCbfcVcMapping() UltraEthernetCbfcVcMapping {
	obj := ultraEthernetCbfcVcMapping{obj: &otg.UltraEthernetCbfcVcMapping{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetCbfcVcMapping) msg() *otg.UltraEthernetCbfcVcMapping {
	return obj.obj
}

func (obj *ultraEthernetCbfcVcMapping) setMsg(msg *otg.UltraEthernetCbfcVcMapping) UltraEthernetCbfcVcMapping {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetCbfcVcMapping struct {
	obj *ultraEthernetCbfcVcMapping
}

type marshalUltraEthernetCbfcVcMapping interface {
	// ToProto marshals UltraEthernetCbfcVcMapping to protobuf object *otg.UltraEthernetCbfcVcMapping
	ToProto() (*otg.UltraEthernetCbfcVcMapping, error)
	// ToPbText marshals UltraEthernetCbfcVcMapping to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetCbfcVcMapping to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetCbfcVcMapping to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetCbfcVcMapping struct {
	obj *ultraEthernetCbfcVcMapping
}

type unMarshalUltraEthernetCbfcVcMapping interface {
	// FromProto unmarshals UltraEthernetCbfcVcMapping from protobuf object *otg.UltraEthernetCbfcVcMapping
	FromProto(msg *otg.UltraEthernetCbfcVcMapping) (UltraEthernetCbfcVcMapping, error)
	// FromPbText unmarshals UltraEthernetCbfcVcMapping from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetCbfcVcMapping from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetCbfcVcMapping from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetCbfcVcMapping) Marshal() marshalUltraEthernetCbfcVcMapping {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetCbfcVcMapping{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetCbfcVcMapping) Unmarshal() unMarshalUltraEthernetCbfcVcMapping {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetCbfcVcMapping{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetCbfcVcMapping) ToProto() (*otg.UltraEthernetCbfcVcMapping, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetCbfcVcMapping) FromProto(msg *otg.UltraEthernetCbfcVcMapping) (UltraEthernetCbfcVcMapping, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetCbfcVcMapping) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetCbfcVcMapping) FromPbText(value string) error {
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

func (m *marshalultraEthernetCbfcVcMapping) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetCbfcVcMapping) FromYaml(value string) error {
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

func (m *marshalultraEthernetCbfcVcMapping) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetCbfcVcMapping) FromJson(value string) error {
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

func (obj *ultraEthernetCbfcVcMapping) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcVcMapping) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcVcMapping) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetCbfcVcMapping) Clone() (UltraEthernetCbfcVcMapping, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetCbfcVcMapping()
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

func (obj *ultraEthernetCbfcVcMapping) setNil() {
	obj.vlanPcpDeiHolder = nil
	obj.ipv4DscpHolder = nil
	obj.ipv6DscpHolder = nil
	obj.esunCosHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// UltraEthernetCbfcVcMapping is the per virtual channel classifier values. Which classifier(s) are active for
// the link is selected by the CBFC sender/receiver mapping and priority; this
// object supplies the packet field values assigned to this VC for each classifier.
// A given value may be assigned to at most one VC, because sender and receiver
// must assign the same VC to any given packet.
type UltraEthernetCbfcVcMapping interface {
	Validation
	// msg marshals UltraEthernetCbfcVcMapping to protobuf object *otg.UltraEthernetCbfcVcMapping
	// and doesn't set defaults
	msg() *otg.UltraEthernetCbfcVcMapping
	// setMsg unmarshals UltraEthernetCbfcVcMapping from protobuf object *otg.UltraEthernetCbfcVcMapping
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetCbfcVcMapping) UltraEthernetCbfcVcMapping
	// provides marshal interface
	Marshal() marshalUltraEthernetCbfcVcMapping
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetCbfcVcMapping
	// validate validates UltraEthernetCbfcVcMapping
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetCbfcVcMapping, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// VlanPcpDei returns UltraEthernetCbfcVcMappingVlanPcpDei, set in UltraEthernetCbfcVcMapping.
	// UltraEthernetCbfcVcMappingVlanPcpDei is vLAN PCP/DEI values that classify packets into this virtual channel.
	VlanPcpDei() UltraEthernetCbfcVcMappingVlanPcpDei
	// SetVlanPcpDei assigns UltraEthernetCbfcVcMappingVlanPcpDei provided by user to UltraEthernetCbfcVcMapping.
	// UltraEthernetCbfcVcMappingVlanPcpDei is vLAN PCP/DEI values that classify packets into this virtual channel.
	SetVlanPcpDei(value UltraEthernetCbfcVcMappingVlanPcpDei) UltraEthernetCbfcVcMapping
	// HasVlanPcpDei checks if VlanPcpDei has been set in UltraEthernetCbfcVcMapping
	HasVlanPcpDei() bool
	// Ipv4Dscp returns UltraEthernetCbfcVcMappingDscp, set in UltraEthernetCbfcVcMapping.
	// UltraEthernetCbfcVcMappingDscp is iPv4/IPv6 DSCP values that classify packets into this virtual channel.
	Ipv4Dscp() UltraEthernetCbfcVcMappingDscp
	// SetIpv4Dscp assigns UltraEthernetCbfcVcMappingDscp provided by user to UltraEthernetCbfcVcMapping.
	// UltraEthernetCbfcVcMappingDscp is iPv4/IPv6 DSCP values that classify packets into this virtual channel.
	SetIpv4Dscp(value UltraEthernetCbfcVcMappingDscp) UltraEthernetCbfcVcMapping
	// HasIpv4Dscp checks if Ipv4Dscp has been set in UltraEthernetCbfcVcMapping
	HasIpv4Dscp() bool
	// Ipv6Dscp returns UltraEthernetCbfcVcMappingDscp, set in UltraEthernetCbfcVcMapping.
	// UltraEthernetCbfcVcMappingDscp is iPv4/IPv6 DSCP values that classify packets into this virtual channel.
	Ipv6Dscp() UltraEthernetCbfcVcMappingDscp
	// SetIpv6Dscp assigns UltraEthernetCbfcVcMappingDscp provided by user to UltraEthernetCbfcVcMapping.
	// UltraEthernetCbfcVcMappingDscp is iPv4/IPv6 DSCP values that classify packets into this virtual channel.
	SetIpv6Dscp(value UltraEthernetCbfcVcMappingDscp) UltraEthernetCbfcVcMapping
	// HasIpv6Dscp checks if Ipv6Dscp has been set in UltraEthernetCbfcVcMapping
	HasIpv6Dscp() bool
	// EsunCos returns UltraEthernetCbfcVcMappingEsunCos, set in UltraEthernetCbfcVcMapping.
	// UltraEthernetCbfcVcMappingEsunCos is eSUN CoS values that classify packets into this virtual channel.
	EsunCos() UltraEthernetCbfcVcMappingEsunCos
	// SetEsunCos assigns UltraEthernetCbfcVcMappingEsunCos provided by user to UltraEthernetCbfcVcMapping.
	// UltraEthernetCbfcVcMappingEsunCos is eSUN CoS values that classify packets into this virtual channel.
	SetEsunCos(value UltraEthernetCbfcVcMappingEsunCos) UltraEthernetCbfcVcMapping
	// HasEsunCos checks if EsunCos has been set in UltraEthernetCbfcVcMapping
	HasEsunCos() bool
	setNil()
}

// The mac.vlan.pcp_dei values mapped to this VC.
// VlanPcpDei returns a UltraEthernetCbfcVcMappingVlanPcpDei
func (obj *ultraEthernetCbfcVcMapping) VlanPcpDei() UltraEthernetCbfcVcMappingVlanPcpDei {
	if obj.obj.VlanPcpDei == nil {
		obj.obj.VlanPcpDei = NewUltraEthernetCbfcVcMappingVlanPcpDei().msg()
	}
	if obj.vlanPcpDeiHolder == nil {
		obj.vlanPcpDeiHolder = &ultraEthernetCbfcVcMappingVlanPcpDei{obj: obj.obj.VlanPcpDei}
	}
	return obj.vlanPcpDeiHolder
}

// The mac.vlan.pcp_dei values mapped to this VC.
// VlanPcpDei returns a UltraEthernetCbfcVcMappingVlanPcpDei
func (obj *ultraEthernetCbfcVcMapping) HasVlanPcpDei() bool {
	return obj.obj.VlanPcpDei != nil
}

// The mac.vlan.pcp_dei values mapped to this VC.
// SetVlanPcpDei sets the UltraEthernetCbfcVcMappingVlanPcpDei value in the UltraEthernetCbfcVcMapping object
func (obj *ultraEthernetCbfcVcMapping) SetVlanPcpDei(value UltraEthernetCbfcVcMappingVlanPcpDei) UltraEthernetCbfcVcMapping {

	obj.vlanPcpDeiHolder = nil
	obj.obj.VlanPcpDei = value.msg()

	return obj
}

// The IPv4 ip.dscp values mapped to this VC.
// Ipv4Dscp returns a UltraEthernetCbfcVcMappingDscp
func (obj *ultraEthernetCbfcVcMapping) Ipv4Dscp() UltraEthernetCbfcVcMappingDscp {
	if obj.obj.Ipv4Dscp == nil {
		obj.obj.Ipv4Dscp = NewUltraEthernetCbfcVcMappingDscp().msg()
	}
	if obj.ipv4DscpHolder == nil {
		obj.ipv4DscpHolder = &ultraEthernetCbfcVcMappingDscp{obj: obj.obj.Ipv4Dscp}
	}
	return obj.ipv4DscpHolder
}

// The IPv4 ip.dscp values mapped to this VC.
// Ipv4Dscp returns a UltraEthernetCbfcVcMappingDscp
func (obj *ultraEthernetCbfcVcMapping) HasIpv4Dscp() bool {
	return obj.obj.Ipv4Dscp != nil
}

// The IPv4 ip.dscp values mapped to this VC.
// SetIpv4Dscp sets the UltraEthernetCbfcVcMappingDscp value in the UltraEthernetCbfcVcMapping object
func (obj *ultraEthernetCbfcVcMapping) SetIpv4Dscp(value UltraEthernetCbfcVcMappingDscp) UltraEthernetCbfcVcMapping {

	obj.ipv4DscpHolder = nil
	obj.obj.Ipv4Dscp = value.msg()

	return obj
}

// The IPv6 ip.dscp values mapped to this VC.
// Ipv6Dscp returns a UltraEthernetCbfcVcMappingDscp
func (obj *ultraEthernetCbfcVcMapping) Ipv6Dscp() UltraEthernetCbfcVcMappingDscp {
	if obj.obj.Ipv6Dscp == nil {
		obj.obj.Ipv6Dscp = NewUltraEthernetCbfcVcMappingDscp().msg()
	}
	if obj.ipv6DscpHolder == nil {
		obj.ipv6DscpHolder = &ultraEthernetCbfcVcMappingDscp{obj: obj.obj.Ipv6Dscp}
	}
	return obj.ipv6DscpHolder
}

// The IPv6 ip.dscp values mapped to this VC.
// Ipv6Dscp returns a UltraEthernetCbfcVcMappingDscp
func (obj *ultraEthernetCbfcVcMapping) HasIpv6Dscp() bool {
	return obj.obj.Ipv6Dscp != nil
}

// The IPv6 ip.dscp values mapped to this VC.
// SetIpv6Dscp sets the UltraEthernetCbfcVcMappingDscp value in the UltraEthernetCbfcVcMapping object
func (obj *ultraEthernetCbfcVcMapping) SetIpv6Dscp(value UltraEthernetCbfcVcMappingDscp) UltraEthernetCbfcVcMapping {

	obj.ipv6DscpHolder = nil
	obj.obj.Ipv6Dscp = value.msg()

	return obj
}

// The ESUN CoS values mapped to this VC.
// EsunCos returns a UltraEthernetCbfcVcMappingEsunCos
func (obj *ultraEthernetCbfcVcMapping) EsunCos() UltraEthernetCbfcVcMappingEsunCos {
	if obj.obj.EsunCos == nil {
		obj.obj.EsunCos = NewUltraEthernetCbfcVcMappingEsunCos().msg()
	}
	if obj.esunCosHolder == nil {
		obj.esunCosHolder = &ultraEthernetCbfcVcMappingEsunCos{obj: obj.obj.EsunCos}
	}
	return obj.esunCosHolder
}

// The ESUN CoS values mapped to this VC.
// EsunCos returns a UltraEthernetCbfcVcMappingEsunCos
func (obj *ultraEthernetCbfcVcMapping) HasEsunCos() bool {
	return obj.obj.EsunCos != nil
}

// The ESUN CoS values mapped to this VC.
// SetEsunCos sets the UltraEthernetCbfcVcMappingEsunCos value in the UltraEthernetCbfcVcMapping object
func (obj *ultraEthernetCbfcVcMapping) SetEsunCos(value UltraEthernetCbfcVcMappingEsunCos) UltraEthernetCbfcVcMapping {

	obj.esunCosHolder = nil
	obj.obj.EsunCos = value.msg()

	return obj
}

func (obj *ultraEthernetCbfcVcMapping) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.VlanPcpDei != nil {

		obj.VlanPcpDei().validateObj(vObj, set_default)
	}

	if obj.obj.Ipv4Dscp != nil {

		obj.Ipv4Dscp().validateObj(vObj, set_default)
	}

	if obj.obj.Ipv6Dscp != nil {

		obj.Ipv6Dscp().validateObj(vObj, set_default)
	}

	if obj.obj.EsunCos != nil {

		obj.EsunCos().validateObj(vObj, set_default)
	}

}

func (obj *ultraEthernetCbfcVcMapping) setDefault() {

}
