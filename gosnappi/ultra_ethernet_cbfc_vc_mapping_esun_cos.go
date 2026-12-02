package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetCbfcVcMappingEsunCos *****
type ultraEthernetCbfcVcMappingEsunCos struct {
	validation
	obj          *otg.UltraEthernetCbfcVcMappingEsunCos
	marshaller   marshalUltraEthernetCbfcVcMappingEsunCos
	unMarshaller unMarshalUltraEthernetCbfcVcMappingEsunCos
}

func NewUltraEthernetCbfcVcMappingEsunCos() UltraEthernetCbfcVcMappingEsunCos {
	obj := ultraEthernetCbfcVcMappingEsunCos{obj: &otg.UltraEthernetCbfcVcMappingEsunCos{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetCbfcVcMappingEsunCos) msg() *otg.UltraEthernetCbfcVcMappingEsunCos {
	return obj.obj
}

func (obj *ultraEthernetCbfcVcMappingEsunCos) setMsg(msg *otg.UltraEthernetCbfcVcMappingEsunCos) UltraEthernetCbfcVcMappingEsunCos {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetCbfcVcMappingEsunCos struct {
	obj *ultraEthernetCbfcVcMappingEsunCos
}

type marshalUltraEthernetCbfcVcMappingEsunCos interface {
	// ToProto marshals UltraEthernetCbfcVcMappingEsunCos to protobuf object *otg.UltraEthernetCbfcVcMappingEsunCos
	ToProto() (*otg.UltraEthernetCbfcVcMappingEsunCos, error)
	// ToPbText marshals UltraEthernetCbfcVcMappingEsunCos to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetCbfcVcMappingEsunCos to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetCbfcVcMappingEsunCos to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetCbfcVcMappingEsunCos struct {
	obj *ultraEthernetCbfcVcMappingEsunCos
}

type unMarshalUltraEthernetCbfcVcMappingEsunCos interface {
	// FromProto unmarshals UltraEthernetCbfcVcMappingEsunCos from protobuf object *otg.UltraEthernetCbfcVcMappingEsunCos
	FromProto(msg *otg.UltraEthernetCbfcVcMappingEsunCos) (UltraEthernetCbfcVcMappingEsunCos, error)
	// FromPbText unmarshals UltraEthernetCbfcVcMappingEsunCos from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetCbfcVcMappingEsunCos from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetCbfcVcMappingEsunCos from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetCbfcVcMappingEsunCos) Marshal() marshalUltraEthernetCbfcVcMappingEsunCos {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetCbfcVcMappingEsunCos{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetCbfcVcMappingEsunCos) Unmarshal() unMarshalUltraEthernetCbfcVcMappingEsunCos {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetCbfcVcMappingEsunCos{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetCbfcVcMappingEsunCos) ToProto() (*otg.UltraEthernetCbfcVcMappingEsunCos, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetCbfcVcMappingEsunCos) FromProto(msg *otg.UltraEthernetCbfcVcMappingEsunCos) (UltraEthernetCbfcVcMappingEsunCos, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetCbfcVcMappingEsunCos) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetCbfcVcMappingEsunCos) FromPbText(value string) error {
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

func (m *marshalultraEthernetCbfcVcMappingEsunCos) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetCbfcVcMappingEsunCos) FromYaml(value string) error {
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

func (m *marshalultraEthernetCbfcVcMappingEsunCos) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetCbfcVcMappingEsunCos) FromJson(value string) error {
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

func (obj *ultraEthernetCbfcVcMappingEsunCos) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcVcMappingEsunCos) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcVcMappingEsunCos) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetCbfcVcMappingEsunCos) Clone() (UltraEthernetCbfcVcMappingEsunCos, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetCbfcVcMappingEsunCos()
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

// UltraEthernetCbfcVcMappingEsunCos is eSUN CoS values that classify packets into this virtual channel.
type UltraEthernetCbfcVcMappingEsunCos interface {
	Validation
	// msg marshals UltraEthernetCbfcVcMappingEsunCos to protobuf object *otg.UltraEthernetCbfcVcMappingEsunCos
	// and doesn't set defaults
	msg() *otg.UltraEthernetCbfcVcMappingEsunCos
	// setMsg unmarshals UltraEthernetCbfcVcMappingEsunCos from protobuf object *otg.UltraEthernetCbfcVcMappingEsunCos
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetCbfcVcMappingEsunCos) UltraEthernetCbfcVcMappingEsunCos
	// provides marshal interface
	Marshal() marshalUltraEthernetCbfcVcMappingEsunCos
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetCbfcVcMappingEsunCos
	// validate validates UltraEthernetCbfcVcMappingEsunCos
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetCbfcVcMappingEsunCos, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Values returns []uint32, set in UltraEthernetCbfcVcMappingEsunCos.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to UltraEthernetCbfcVcMappingEsunCos
	SetValues(value []uint32) UltraEthernetCbfcVcMappingEsunCos
}

// The ESUN CoS values mapped to this VC. Valid values are 0 to 7.
// Values returns a []uint32
func (obj *ultraEthernetCbfcVcMappingEsunCos) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	return obj.obj.Values
}

// The ESUN CoS values mapped to this VC. Valid values are 0 to 7.
// SetValues sets the []uint32 value in the UltraEthernetCbfcVcMappingEsunCos object
func (obj *ultraEthernetCbfcVcMappingEsunCos) SetValues(value []uint32) UltraEthernetCbfcVcMappingEsunCos {

	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

func (obj *ultraEthernetCbfcVcMappingEsunCos) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Values != nil {

		for _, item := range obj.obj.Values {
			if item > 7 {
				vObj.validationErrors = append(
					vObj.validationErrors,
					fmt.Sprintf("min(uint32) <= UltraEthernetCbfcVcMappingEsunCos.Values <= 7 but Got %d", item))
			}

		}

	}

}

func (obj *ultraEthernetCbfcVcMappingEsunCos) setDefault() {

}
