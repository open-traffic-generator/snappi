package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv6SourceList *****
type pimIpv6SourceList struct {
	validation
	obj          *otg.PimIpv6SourceList
	marshaller   marshalPimIpv6SourceList
	unMarshaller unMarshalPimIpv6SourceList
}

func NewPimIpv6SourceList() PimIpv6SourceList {
	obj := pimIpv6SourceList{obj: &otg.PimIpv6SourceList{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv6SourceList) msg() *otg.PimIpv6SourceList {
	return obj.obj
}

func (obj *pimIpv6SourceList) setMsg(msg *otg.PimIpv6SourceList) PimIpv6SourceList {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv6SourceList struct {
	obj *pimIpv6SourceList
}

type marshalPimIpv6SourceList interface {
	// ToProto marshals PimIpv6SourceList to protobuf object *otg.PimIpv6SourceList
	ToProto() (*otg.PimIpv6SourceList, error)
	// ToPbText marshals PimIpv6SourceList to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv6SourceList to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv6SourceList to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv6SourceList struct {
	obj *pimIpv6SourceList
}

type unMarshalPimIpv6SourceList interface {
	// FromProto unmarshals PimIpv6SourceList from protobuf object *otg.PimIpv6SourceList
	FromProto(msg *otg.PimIpv6SourceList) (PimIpv6SourceList, error)
	// FromPbText unmarshals PimIpv6SourceList from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv6SourceList from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv6SourceList from JSON text
	FromJson(value string) error
}

func (obj *pimIpv6SourceList) Marshal() marshalPimIpv6SourceList {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv6SourceList{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv6SourceList) Unmarshal() unMarshalPimIpv6SourceList {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv6SourceList{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv6SourceList) ToProto() (*otg.PimIpv6SourceList, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv6SourceList) FromProto(msg *otg.PimIpv6SourceList) (PimIpv6SourceList, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv6SourceList) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv6SourceList) FromPbText(value string) error {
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

func (m *marshalpimIpv6SourceList) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv6SourceList) FromYaml(value string) error {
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

func (m *marshalpimIpv6SourceList) ToJson() (string, error) {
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

func (m *unMarshalpimIpv6SourceList) FromJson(value string) error {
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

func (obj *pimIpv6SourceList) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv6SourceList) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv6SourceList) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv6SourceList) Clone() (PimIpv6SourceList, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv6SourceList()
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

// PimIpv6SourceList is a range of IPv6 source addresses, incrementing by one. In a Join/Prune message the mask length of a source is the full address length, 128 (RFC 7761 Section 4.9.5.1).
type PimIpv6SourceList interface {
	Validation
	// msg marshals PimIpv6SourceList to protobuf object *otg.PimIpv6SourceList
	// and doesn't set defaults
	msg() *otg.PimIpv6SourceList
	// setMsg unmarshals PimIpv6SourceList from protobuf object *otg.PimIpv6SourceList
	// and doesn't set defaults
	setMsg(*otg.PimIpv6SourceList) PimIpv6SourceList
	// provides marshal interface
	Marshal() marshalPimIpv6SourceList
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv6SourceList
	// validate validates PimIpv6SourceList
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv6SourceList, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Address returns string, set in PimIpv6SourceList.
	Address() string
	// SetAddress assigns string provided by user to PimIpv6SourceList
	SetAddress(value string) PimIpv6SourceList
	// HasAddress checks if Address has been set in PimIpv6SourceList
	HasAddress() bool
	// Count returns uint32, set in PimIpv6SourceList.
	Count() uint32
	// SetCount assigns uint32 provided by user to PimIpv6SourceList
	SetCount(value uint32) PimIpv6SourceList
	// HasCount checks if Count has been set in PimIpv6SourceList
	HasCount() bool
}

// The first source address.
// Address returns a string
func (obj *pimIpv6SourceList) Address() string {

	return *obj.obj.Address

}

// The first source address.
// Address returns a string
func (obj *pimIpv6SourceList) HasAddress() bool {
	return obj.obj.Address != nil
}

// The first source address.
// SetAddress sets the string value in the PimIpv6SourceList object
func (obj *pimIpv6SourceList) SetAddress(value string) PimIpv6SourceList {

	obj.obj.Address = &value
	return obj
}

// The number of sources.
// Count returns a uint32
func (obj *pimIpv6SourceList) Count() uint32 {

	return *obj.obj.Count

}

// The number of sources.
// Count returns a uint32
func (obj *pimIpv6SourceList) HasCount() bool {
	return obj.obj.Count != nil
}

// The number of sources.
// SetCount sets the uint32 value in the PimIpv6SourceList object
func (obj *pimIpv6SourceList) SetCount(value uint32) PimIpv6SourceList {

	obj.obj.Count = &value
	return obj
}

func (obj *pimIpv6SourceList) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Address != nil {

		err := obj.validateIpv6(obj.Address())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv6SourceList.Address"))
		}

	}

	if obj.obj.Count != nil {

		if *obj.obj.Count < 1 || *obj.obj.Count > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6SourceList.Count <= 4294967295 but Got %d", *obj.obj.Count))
		}

	}

}

func (obj *pimIpv6SourceList) setDefault() {
	if obj.obj.Address == nil {
		obj.SetAddress("2001::1")
	}
	if obj.obj.Count == nil {
		obj.SetCount(1)
	}

}
