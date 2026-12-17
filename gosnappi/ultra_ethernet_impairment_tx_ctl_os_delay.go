package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetImpairmentTxCtlOsDelay *****
type ultraEthernetImpairmentTxCtlOsDelay struct {
	validation
	obj          *otg.UltraEthernetImpairmentTxCtlOsDelay
	marshaller   marshalUltraEthernetImpairmentTxCtlOsDelay
	unMarshaller unMarshalUltraEthernetImpairmentTxCtlOsDelay
}

func NewUltraEthernetImpairmentTxCtlOsDelay() UltraEthernetImpairmentTxCtlOsDelay {
	obj := ultraEthernetImpairmentTxCtlOsDelay{obj: &otg.UltraEthernetImpairmentTxCtlOsDelay{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetImpairmentTxCtlOsDelay) msg() *otg.UltraEthernetImpairmentTxCtlOsDelay {
	return obj.obj
}

func (obj *ultraEthernetImpairmentTxCtlOsDelay) setMsg(msg *otg.UltraEthernetImpairmentTxCtlOsDelay) UltraEthernetImpairmentTxCtlOsDelay {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetImpairmentTxCtlOsDelay struct {
	obj *ultraEthernetImpairmentTxCtlOsDelay
}

type marshalUltraEthernetImpairmentTxCtlOsDelay interface {
	// ToProto marshals UltraEthernetImpairmentTxCtlOsDelay to protobuf object *otg.UltraEthernetImpairmentTxCtlOsDelay
	ToProto() (*otg.UltraEthernetImpairmentTxCtlOsDelay, error)
	// ToPbText marshals UltraEthernetImpairmentTxCtlOsDelay to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetImpairmentTxCtlOsDelay to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetImpairmentTxCtlOsDelay to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetImpairmentTxCtlOsDelay struct {
	obj *ultraEthernetImpairmentTxCtlOsDelay
}

type unMarshalUltraEthernetImpairmentTxCtlOsDelay interface {
	// FromProto unmarshals UltraEthernetImpairmentTxCtlOsDelay from protobuf object *otg.UltraEthernetImpairmentTxCtlOsDelay
	FromProto(msg *otg.UltraEthernetImpairmentTxCtlOsDelay) (UltraEthernetImpairmentTxCtlOsDelay, error)
	// FromPbText unmarshals UltraEthernetImpairmentTxCtlOsDelay from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetImpairmentTxCtlOsDelay from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetImpairmentTxCtlOsDelay from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetImpairmentTxCtlOsDelay) Marshal() marshalUltraEthernetImpairmentTxCtlOsDelay {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetImpairmentTxCtlOsDelay{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetImpairmentTxCtlOsDelay) Unmarshal() unMarshalUltraEthernetImpairmentTxCtlOsDelay {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetImpairmentTxCtlOsDelay{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetImpairmentTxCtlOsDelay) ToProto() (*otg.UltraEthernetImpairmentTxCtlOsDelay, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetImpairmentTxCtlOsDelay) FromProto(msg *otg.UltraEthernetImpairmentTxCtlOsDelay) (UltraEthernetImpairmentTxCtlOsDelay, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetImpairmentTxCtlOsDelay) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentTxCtlOsDelay) FromPbText(value string) error {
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

func (m *marshalultraEthernetImpairmentTxCtlOsDelay) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentTxCtlOsDelay) FromYaml(value string) error {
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

func (m *marshalultraEthernetImpairmentTxCtlOsDelay) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentTxCtlOsDelay) FromJson(value string) error {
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

func (obj *ultraEthernetImpairmentTxCtlOsDelay) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentTxCtlOsDelay) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentTxCtlOsDelay) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetImpairmentTxCtlOsDelay) Clone() (UltraEthernetImpairmentTxCtlOsDelay, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetImpairmentTxCtlOsDelay()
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

// UltraEthernetImpairmentTxCtlOsDelay is parameters for the Tx Control Ordered Set (CtlOS) Delay impairment.
type UltraEthernetImpairmentTxCtlOsDelay interface {
	Validation
	// msg marshals UltraEthernetImpairmentTxCtlOsDelay to protobuf object *otg.UltraEthernetImpairmentTxCtlOsDelay
	// and doesn't set defaults
	msg() *otg.UltraEthernetImpairmentTxCtlOsDelay
	// setMsg unmarshals UltraEthernetImpairmentTxCtlOsDelay from protobuf object *otg.UltraEthernetImpairmentTxCtlOsDelay
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetImpairmentTxCtlOsDelay) UltraEthernetImpairmentTxCtlOsDelay
	// provides marshal interface
	Marshal() marshalUltraEthernetImpairmentTxCtlOsDelay
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetImpairmentTxCtlOsDelay
	// validate validates UltraEthernetImpairmentTxCtlOsDelay
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetImpairmentTxCtlOsDelay, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Delay returns uint32, set in UltraEthernetImpairmentTxCtlOsDelay.
	Delay() uint32
	// SetDelay assigns uint32 provided by user to UltraEthernetImpairmentTxCtlOsDelay
	SetDelay(value uint32) UltraEthernetImpairmentTxCtlOsDelay
	// HasDelay checks if Delay has been set in UltraEthernetImpairmentTxCtlOsDelay
	HasDelay() bool
}

// The delay, in nanoseconds, applied to transmitted Control Ordered Sets.
// Delay returns a uint32
func (obj *ultraEthernetImpairmentTxCtlOsDelay) Delay() uint32 {

	return *obj.obj.Delay

}

// The delay, in nanoseconds, applied to transmitted Control Ordered Sets.
// Delay returns a uint32
func (obj *ultraEthernetImpairmentTxCtlOsDelay) HasDelay() bool {
	return obj.obj.Delay != nil
}

// The delay, in nanoseconds, applied to transmitted Control Ordered Sets.
// SetDelay sets the uint32 value in the UltraEthernetImpairmentTxCtlOsDelay object
func (obj *ultraEthernetImpairmentTxCtlOsDelay) SetDelay(value uint32) UltraEthernetImpairmentTxCtlOsDelay {

	obj.obj.Delay = &value
	return obj
}

func (obj *ultraEthernetImpairmentTxCtlOsDelay) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Delay != nil {

		if *obj.obj.Delay > 10237 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= UltraEthernetImpairmentTxCtlOsDelay.Delay <= 10237 but Got %d", *obj.obj.Delay))
		}

	}

}

func (obj *ultraEthernetImpairmentTxCtlOsDelay) setDefault() {
	if obj.obj.Delay == nil {
		obj.SetDelay(100)
	}

}
