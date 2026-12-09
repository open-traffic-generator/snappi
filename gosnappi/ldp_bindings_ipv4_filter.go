package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** LdpBindingsIpv4Filter *****
type ldpBindingsIpv4Filter struct {
	validation
	obj          *otg.LdpBindingsIpv4Filter
	marshaller   marshalLdpBindingsIpv4Filter
	unMarshaller unMarshalLdpBindingsIpv4Filter
}

func NewLdpBindingsIpv4Filter() LdpBindingsIpv4Filter {
	obj := ldpBindingsIpv4Filter{obj: &otg.LdpBindingsIpv4Filter{}}
	obj.setDefault()
	return &obj
}

func (obj *ldpBindingsIpv4Filter) msg() *otg.LdpBindingsIpv4Filter {
	return obj.obj
}

func (obj *ldpBindingsIpv4Filter) setMsg(msg *otg.LdpBindingsIpv4Filter) LdpBindingsIpv4Filter {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalldpBindingsIpv4Filter struct {
	obj *ldpBindingsIpv4Filter
}

type marshalLdpBindingsIpv4Filter interface {
	// ToProto marshals LdpBindingsIpv4Filter to protobuf object *otg.LdpBindingsIpv4Filter
	ToProto() (*otg.LdpBindingsIpv4Filter, error)
	// ToPbText marshals LdpBindingsIpv4Filter to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals LdpBindingsIpv4Filter to YAML text
	ToYaml() (string, error)
	// ToJson marshals LdpBindingsIpv4Filter to JSON text
	ToJson() (string, error)
}

type unMarshalldpBindingsIpv4Filter struct {
	obj *ldpBindingsIpv4Filter
}

type unMarshalLdpBindingsIpv4Filter interface {
	// FromProto unmarshals LdpBindingsIpv4Filter from protobuf object *otg.LdpBindingsIpv4Filter
	FromProto(msg *otg.LdpBindingsIpv4Filter) (LdpBindingsIpv4Filter, error)
	// FromPbText unmarshals LdpBindingsIpv4Filter from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals LdpBindingsIpv4Filter from YAML text
	FromYaml(value string) error
	// FromJson unmarshals LdpBindingsIpv4Filter from JSON text
	FromJson(value string) error
}

func (obj *ldpBindingsIpv4Filter) Marshal() marshalLdpBindingsIpv4Filter {
	if obj.marshaller == nil {
		obj.marshaller = &marshalldpBindingsIpv4Filter{obj: obj}
	}
	return obj.marshaller
}

func (obj *ldpBindingsIpv4Filter) Unmarshal() unMarshalLdpBindingsIpv4Filter {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalldpBindingsIpv4Filter{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalldpBindingsIpv4Filter) ToProto() (*otg.LdpBindingsIpv4Filter, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalldpBindingsIpv4Filter) FromProto(msg *otg.LdpBindingsIpv4Filter) (LdpBindingsIpv4Filter, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalldpBindingsIpv4Filter) ToPbText() (string, error) {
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

func (m *unMarshalldpBindingsIpv4Filter) FromPbText(value string) error {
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

func (m *marshalldpBindingsIpv4Filter) ToYaml() (string, error) {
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

func (m *unMarshalldpBindingsIpv4Filter) FromYaml(value string) error {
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

func (m *marshalldpBindingsIpv4Filter) ToJson() (string, error) {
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

func (m *unMarshalldpBindingsIpv4Filter) FromJson(value string) error {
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

func (obj *ldpBindingsIpv4Filter) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ldpBindingsIpv4Filter) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ldpBindingsIpv4Filter) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ldpBindingsIpv4Filter) Clone() (LdpBindingsIpv4Filter, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewLdpBindingsIpv4Filter()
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

// LdpBindingsIpv4Filter is a FEC prefix filter, in the same shape as BgpPrefix.Ipv4Unicast.Filter.
type LdpBindingsIpv4Filter interface {
	Validation
	// msg marshals LdpBindingsIpv4Filter to protobuf object *otg.LdpBindingsIpv4Filter
	// and doesn't set defaults
	msg() *otg.LdpBindingsIpv4Filter
	// setMsg unmarshals LdpBindingsIpv4Filter from protobuf object *otg.LdpBindingsIpv4Filter
	// and doesn't set defaults
	setMsg(*otg.LdpBindingsIpv4Filter) LdpBindingsIpv4Filter
	// provides marshal interface
	Marshal() marshalLdpBindingsIpv4Filter
	// provides unmarshal interface
	Unmarshal() unMarshalLdpBindingsIpv4Filter
	// validate validates LdpBindingsIpv4Filter
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (LdpBindingsIpv4Filter, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Addresses returns []string, set in LdpBindingsIpv4Filter.
	Addresses() []string
	// SetAddresses assigns []string provided by user to LdpBindingsIpv4Filter
	SetAddresses(value []string) LdpBindingsIpv4Filter
	// PrefixLength returns uint32, set in LdpBindingsIpv4Filter.
	PrefixLength() uint32
	// SetPrefixLength assigns uint32 provided by user to LdpBindingsIpv4Filter
	SetPrefixLength(value uint32) LdpBindingsIpv4Filter
	// HasPrefixLength checks if PrefixLength has been set in LdpBindingsIpv4Filter
	HasPrefixLength() bool
}

// The FEC prefixes to match. If empty, every prefix matches.
// Addresses returns a []string
func (obj *ldpBindingsIpv4Filter) Addresses() []string {
	if obj.obj.Addresses == nil {
		obj.obj.Addresses = make([]string, 0)
	}
	return obj.obj.Addresses
}

// The FEC prefixes to match. If empty, every prefix matches.
// SetAddresses sets the []string value in the LdpBindingsIpv4Filter object
func (obj *ldpBindingsIpv4Filter) SetAddresses(value []string) LdpBindingsIpv4Filter {

	if obj.obj.Addresses == nil {
		obj.obj.Addresses = make([]string, 0)
	}
	obj.obj.Addresses = value

	return obj
}

// The prefix length to match. If absent, every length matches.
// PrefixLength returns a uint32
func (obj *ldpBindingsIpv4Filter) PrefixLength() uint32 {

	return *obj.obj.PrefixLength

}

// The prefix length to match. If absent, every length matches.
// PrefixLength returns a uint32
func (obj *ldpBindingsIpv4Filter) HasPrefixLength() bool {
	return obj.obj.PrefixLength != nil
}

// The prefix length to match. If absent, every length matches.
// SetPrefixLength sets the uint32 value in the LdpBindingsIpv4Filter object
func (obj *ldpBindingsIpv4Filter) SetPrefixLength(value uint32) LdpBindingsIpv4Filter {

	obj.obj.PrefixLength = &value
	return obj
}

func (obj *ldpBindingsIpv4Filter) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Addresses != nil {

		err := obj.validateIpv4Slice(obj.Addresses())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on LdpBindingsIpv4Filter.Addresses"))
		}

	}

	if obj.obj.PrefixLength != nil {

		if *obj.obj.PrefixLength > 32 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= LdpBindingsIpv4Filter.PrefixLength <= 32 but Got %d", *obj.obj.PrefixLength))
		}

	}

}

func (obj *ldpBindingsIpv4Filter) setDefault() {

}
