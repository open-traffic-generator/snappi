package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetImpairmentCtlOsDrop *****
type ultraEthernetImpairmentCtlOsDrop struct {
	validation
	obj          *otg.UltraEthernetImpairmentCtlOsDrop
	marshaller   marshalUltraEthernetImpairmentCtlOsDrop
	unMarshaller unMarshalUltraEthernetImpairmentCtlOsDrop
}

func NewUltraEthernetImpairmentCtlOsDrop() UltraEthernetImpairmentCtlOsDrop {
	obj := ultraEthernetImpairmentCtlOsDrop{obj: &otg.UltraEthernetImpairmentCtlOsDrop{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetImpairmentCtlOsDrop) msg() *otg.UltraEthernetImpairmentCtlOsDrop {
	return obj.obj
}

func (obj *ultraEthernetImpairmentCtlOsDrop) setMsg(msg *otg.UltraEthernetImpairmentCtlOsDrop) UltraEthernetImpairmentCtlOsDrop {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetImpairmentCtlOsDrop struct {
	obj *ultraEthernetImpairmentCtlOsDrop
}

type marshalUltraEthernetImpairmentCtlOsDrop interface {
	// ToProto marshals UltraEthernetImpairmentCtlOsDrop to protobuf object *otg.UltraEthernetImpairmentCtlOsDrop
	ToProto() (*otg.UltraEthernetImpairmentCtlOsDrop, error)
	// ToPbText marshals UltraEthernetImpairmentCtlOsDrop to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetImpairmentCtlOsDrop to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetImpairmentCtlOsDrop to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetImpairmentCtlOsDrop struct {
	obj *ultraEthernetImpairmentCtlOsDrop
}

type unMarshalUltraEthernetImpairmentCtlOsDrop interface {
	// FromProto unmarshals UltraEthernetImpairmentCtlOsDrop from protobuf object *otg.UltraEthernetImpairmentCtlOsDrop
	FromProto(msg *otg.UltraEthernetImpairmentCtlOsDrop) (UltraEthernetImpairmentCtlOsDrop, error)
	// FromPbText unmarshals UltraEthernetImpairmentCtlOsDrop from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetImpairmentCtlOsDrop from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetImpairmentCtlOsDrop from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetImpairmentCtlOsDrop) Marshal() marshalUltraEthernetImpairmentCtlOsDrop {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetImpairmentCtlOsDrop{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetImpairmentCtlOsDrop) Unmarshal() unMarshalUltraEthernetImpairmentCtlOsDrop {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetImpairmentCtlOsDrop{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetImpairmentCtlOsDrop) ToProto() (*otg.UltraEthernetImpairmentCtlOsDrop, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetImpairmentCtlOsDrop) FromProto(msg *otg.UltraEthernetImpairmentCtlOsDrop) (UltraEthernetImpairmentCtlOsDrop, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetImpairmentCtlOsDrop) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentCtlOsDrop) FromPbText(value string) error {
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

func (m *marshalultraEthernetImpairmentCtlOsDrop) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentCtlOsDrop) FromYaml(value string) error {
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

func (m *marshalultraEthernetImpairmentCtlOsDrop) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentCtlOsDrop) FromJson(value string) error {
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

func (obj *ultraEthernetImpairmentCtlOsDrop) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentCtlOsDrop) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentCtlOsDrop) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetImpairmentCtlOsDrop) Clone() (UltraEthernetImpairmentCtlOsDrop, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetImpairmentCtlOsDrop()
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

// UltraEthernetImpairmentCtlOsDrop is parameters for the Control Ordered Set (CtlOS) Drop impairment. Selects which
// CtlOS message types are dropped while the impairment is running. If no message
// type is selected, no CtlOS is dropped. Used for both the transmit and receive
// direction CtlOS drop impairments.
type UltraEthernetImpairmentCtlOsDrop interface {
	Validation
	// msg marshals UltraEthernetImpairmentCtlOsDrop to protobuf object *otg.UltraEthernetImpairmentCtlOsDrop
	// and doesn't set defaults
	msg() *otg.UltraEthernetImpairmentCtlOsDrop
	// setMsg unmarshals UltraEthernetImpairmentCtlOsDrop from protobuf object *otg.UltraEthernetImpairmentCtlOsDrop
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetImpairmentCtlOsDrop) UltraEthernetImpairmentCtlOsDrop
	// provides marshal interface
	Marshal() marshalUltraEthernetImpairmentCtlOsDrop
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetImpairmentCtlOsDrop
	// validate validates UltraEthernetImpairmentCtlOsDrop
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetImpairmentCtlOsDrop, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// InitEcho returns bool, set in UltraEthernetImpairmentCtlOsDrop.
	InitEcho() bool
	// SetInitEcho assigns bool provided by user to UltraEthernetImpairmentCtlOsDrop
	SetInitEcho(value bool) UltraEthernetImpairmentCtlOsDrop
	// HasInitEcho checks if InitEcho has been set in UltraEthernetImpairmentCtlOsDrop
	HasInitEcho() bool
	// Init returns bool, set in UltraEthernetImpairmentCtlOsDrop.
	Init() bool
	// SetInit assigns bool provided by user to UltraEthernetImpairmentCtlOsDrop
	SetInit(value bool) UltraEthernetImpairmentCtlOsDrop
	// HasInit checks if Init has been set in UltraEthernetImpairmentCtlOsDrop
	HasInit() bool
	// Ack returns bool, set in UltraEthernetImpairmentCtlOsDrop.
	Ack() bool
	// SetAck assigns bool provided by user to UltraEthernetImpairmentCtlOsDrop
	SetAck(value bool) UltraEthernetImpairmentCtlOsDrop
	// HasAck checks if Ack has been set in UltraEthernetImpairmentCtlOsDrop
	HasAck() bool
	// Nack returns bool, set in UltraEthernetImpairmentCtlOsDrop.
	Nack() bool
	// SetNack assigns bool provided by user to UltraEthernetImpairmentCtlOsDrop
	SetNack(value bool) UltraEthernetImpairmentCtlOsDrop
	// HasNack checks if Nack has been set in UltraEthernetImpairmentCtlOsDrop
	HasNack() bool
	// Cf returns bool, set in UltraEthernetImpairmentCtlOsDrop.
	Cf() bool
	// SetCf assigns bool provided by user to UltraEthernetImpairmentCtlOsDrop
	SetCf(value bool) UltraEthernetImpairmentCtlOsDrop
	// HasCf checks if Cf has been set in UltraEthernetImpairmentCtlOsDrop
	HasCf() bool
}

// Drop LLR_INIT_ECHO Control Ordered Sets.
// InitEcho returns a bool
func (obj *ultraEthernetImpairmentCtlOsDrop) InitEcho() bool {

	return *obj.obj.InitEcho

}

// Drop LLR_INIT_ECHO Control Ordered Sets.
// InitEcho returns a bool
func (obj *ultraEthernetImpairmentCtlOsDrop) HasInitEcho() bool {
	return obj.obj.InitEcho != nil
}

// Drop LLR_INIT_ECHO Control Ordered Sets.
// SetInitEcho sets the bool value in the UltraEthernetImpairmentCtlOsDrop object
func (obj *ultraEthernetImpairmentCtlOsDrop) SetInitEcho(value bool) UltraEthernetImpairmentCtlOsDrop {

	obj.obj.InitEcho = &value
	return obj
}

// Drop LLR_INIT Control Ordered Sets.
// Init returns a bool
func (obj *ultraEthernetImpairmentCtlOsDrop) Init() bool {

	return *obj.obj.Init

}

// Drop LLR_INIT Control Ordered Sets.
// Init returns a bool
func (obj *ultraEthernetImpairmentCtlOsDrop) HasInit() bool {
	return obj.obj.Init != nil
}

// Drop LLR_INIT Control Ordered Sets.
// SetInit sets the bool value in the UltraEthernetImpairmentCtlOsDrop object
func (obj *ultraEthernetImpairmentCtlOsDrop) SetInit(value bool) UltraEthernetImpairmentCtlOsDrop {

	obj.obj.Init = &value
	return obj
}

// Drop LLR_ACK Control Ordered Sets.
// Ack returns a bool
func (obj *ultraEthernetImpairmentCtlOsDrop) Ack() bool {

	return *obj.obj.Ack

}

// Drop LLR_ACK Control Ordered Sets.
// Ack returns a bool
func (obj *ultraEthernetImpairmentCtlOsDrop) HasAck() bool {
	return obj.obj.Ack != nil
}

// Drop LLR_ACK Control Ordered Sets.
// SetAck sets the bool value in the UltraEthernetImpairmentCtlOsDrop object
func (obj *ultraEthernetImpairmentCtlOsDrop) SetAck(value bool) UltraEthernetImpairmentCtlOsDrop {

	obj.obj.Ack = &value
	return obj
}

// Drop LLR_NACK Control Ordered Sets.
// Nack returns a bool
func (obj *ultraEthernetImpairmentCtlOsDrop) Nack() bool {

	return *obj.obj.Nack

}

// Drop LLR_NACK Control Ordered Sets.
// Nack returns a bool
func (obj *ultraEthernetImpairmentCtlOsDrop) HasNack() bool {
	return obj.obj.Nack != nil
}

// Drop LLR_NACK Control Ordered Sets.
// SetNack sets the bool value in the UltraEthernetImpairmentCtlOsDrop object
func (obj *ultraEthernetImpairmentCtlOsDrop) SetNack(value bool) UltraEthernetImpairmentCtlOsDrop {

	obj.obj.Nack = &value
	return obj
}

// Drop CBFC CF_Update Control Ordered Sets.
// Cf returns a bool
func (obj *ultraEthernetImpairmentCtlOsDrop) Cf() bool {

	return *obj.obj.Cf

}

// Drop CBFC CF_Update Control Ordered Sets.
// Cf returns a bool
func (obj *ultraEthernetImpairmentCtlOsDrop) HasCf() bool {
	return obj.obj.Cf != nil
}

// Drop CBFC CF_Update Control Ordered Sets.
// SetCf sets the bool value in the UltraEthernetImpairmentCtlOsDrop object
func (obj *ultraEthernetImpairmentCtlOsDrop) SetCf(value bool) UltraEthernetImpairmentCtlOsDrop {

	obj.obj.Cf = &value
	return obj
}

func (obj *ultraEthernetImpairmentCtlOsDrop) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *ultraEthernetImpairmentCtlOsDrop) setDefault() {
	if obj.obj.InitEcho == nil {
		obj.SetInitEcho(false)
	}
	if obj.obj.Init == nil {
		obj.SetInit(false)
	}
	if obj.obj.Ack == nil {
		obj.SetAck(false)
	}
	if obj.obj.Nack == nil {
		obj.SetNack(false)
	}
	if obj.obj.Cf == nil {
		obj.SetCf(false)
	}

}
