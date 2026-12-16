package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv4SourceList *****
type pimIpv4SourceList struct {
	validation
	obj          *otg.PimIpv4SourceList
	marshaller   marshalPimIpv4SourceList
	unMarshaller unMarshalPimIpv4SourceList
}

func NewPimIpv4SourceList() PimIpv4SourceList {
	obj := pimIpv4SourceList{obj: &otg.PimIpv4SourceList{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv4SourceList) msg() *otg.PimIpv4SourceList {
	return obj.obj
}

func (obj *pimIpv4SourceList) setMsg(msg *otg.PimIpv4SourceList) PimIpv4SourceList {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv4SourceList struct {
	obj *pimIpv4SourceList
}

type marshalPimIpv4SourceList interface {
	// ToProto marshals PimIpv4SourceList to protobuf object *otg.PimIpv4SourceList
	ToProto() (*otg.PimIpv4SourceList, error)
	// ToPbText marshals PimIpv4SourceList to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv4SourceList to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv4SourceList to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv4SourceList struct {
	obj *pimIpv4SourceList
}

type unMarshalPimIpv4SourceList interface {
	// FromProto unmarshals PimIpv4SourceList from protobuf object *otg.PimIpv4SourceList
	FromProto(msg *otg.PimIpv4SourceList) (PimIpv4SourceList, error)
	// FromPbText unmarshals PimIpv4SourceList from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv4SourceList from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv4SourceList from JSON text
	FromJson(value string) error
}

func (obj *pimIpv4SourceList) Marshal() marshalPimIpv4SourceList {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv4SourceList{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv4SourceList) Unmarshal() unMarshalPimIpv4SourceList {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv4SourceList{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv4SourceList) ToProto() (*otg.PimIpv4SourceList, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv4SourceList) FromProto(msg *otg.PimIpv4SourceList) (PimIpv4SourceList, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv4SourceList) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv4SourceList) FromPbText(value string) error {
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

func (m *marshalpimIpv4SourceList) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv4SourceList) FromYaml(value string) error {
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

func (m *marshalpimIpv4SourceList) ToJson() (string, error) {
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

func (m *unMarshalpimIpv4SourceList) FromJson(value string) error {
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

func (obj *pimIpv4SourceList) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv4SourceList) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv4SourceList) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv4SourceList) Clone() (PimIpv4SourceList, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv4SourceList()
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

// PimIpv4SourceList is a range of IPv4 source addresses, incrementing by one. In a Join/Prune message the mask length of a source is the full address length, 32 (RFC 7761 Section 4.9.5.1).
type PimIpv4SourceList interface {
	Validation
	// msg marshals PimIpv4SourceList to protobuf object *otg.PimIpv4SourceList
	// and doesn't set defaults
	msg() *otg.PimIpv4SourceList
	// setMsg unmarshals PimIpv4SourceList from protobuf object *otg.PimIpv4SourceList
	// and doesn't set defaults
	setMsg(*otg.PimIpv4SourceList) PimIpv4SourceList
	// provides marshal interface
	Marshal() marshalPimIpv4SourceList
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv4SourceList
	// validate validates PimIpv4SourceList
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv4SourceList, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Address returns string, set in PimIpv4SourceList.
	Address() string
	// SetAddress assigns string provided by user to PimIpv4SourceList
	SetAddress(value string) PimIpv4SourceList
	// HasAddress checks if Address has been set in PimIpv4SourceList
	HasAddress() bool
	// Count returns uint32, set in PimIpv4SourceList.
	Count() uint32
	// SetCount assigns uint32 provided by user to PimIpv4SourceList
	SetCount(value uint32) PimIpv4SourceList
	// HasCount checks if Count has been set in PimIpv4SourceList
	HasCount() bool
}

// The first source address.
// Address returns a string
func (obj *pimIpv4SourceList) Address() string {

	return *obj.obj.Address

}

// The first source address.
// Address returns a string
func (obj *pimIpv4SourceList) HasAddress() bool {
	return obj.obj.Address != nil
}

// The first source address.
// SetAddress sets the string value in the PimIpv4SourceList object
func (obj *pimIpv4SourceList) SetAddress(value string) PimIpv4SourceList {

	obj.obj.Address = &value
	return obj
}

// The number of sources.
// Count returns a uint32
func (obj *pimIpv4SourceList) Count() uint32 {

	return *obj.obj.Count

}

// The number of sources.
// Count returns a uint32
func (obj *pimIpv4SourceList) HasCount() bool {
	return obj.obj.Count != nil
}

// The number of sources.
// SetCount sets the uint32 value in the PimIpv4SourceList object
func (obj *pimIpv4SourceList) SetCount(value uint32) PimIpv4SourceList {

	obj.obj.Count = &value
	return obj
}

func (obj *pimIpv4SourceList) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Address != nil {

		err := obj.validateIpv4(obj.Address())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on PimIpv4SourceList.Address"))
		}

	}

	if obj.obj.Count != nil {

		if *obj.obj.Count < 1 || *obj.obj.Count > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4SourceList.Count <= 4294967295 but Got %d", *obj.obj.Count))
		}

	}

}

func (obj *pimIpv4SourceList) setDefault() {
	if obj.obj.Address == nil {
		obj.SetAddress("0.0.0.1")
	}
	if obj.obj.Count == nil {
		obj.SetCount(1)
	}

}
