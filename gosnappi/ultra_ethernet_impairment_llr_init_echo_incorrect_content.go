package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetImpairmentLlrInitEchoIncorrectContent *****
type ultraEthernetImpairmentLlrInitEchoIncorrectContent struct {
	validation
	obj          *otg.UltraEthernetImpairmentLlrInitEchoIncorrectContent
	marshaller   marshalUltraEthernetImpairmentLlrInitEchoIncorrectContent
	unMarshaller unMarshalUltraEthernetImpairmentLlrInitEchoIncorrectContent
}

func NewUltraEthernetImpairmentLlrInitEchoIncorrectContent() UltraEthernetImpairmentLlrInitEchoIncorrectContent {
	obj := ultraEthernetImpairmentLlrInitEchoIncorrectContent{obj: &otg.UltraEthernetImpairmentLlrInitEchoIncorrectContent{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) msg() *otg.UltraEthernetImpairmentLlrInitEchoIncorrectContent {
	return obj.obj
}

func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) setMsg(msg *otg.UltraEthernetImpairmentLlrInitEchoIncorrectContent) UltraEthernetImpairmentLlrInitEchoIncorrectContent {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetImpairmentLlrInitEchoIncorrectContent struct {
	obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent
}

type marshalUltraEthernetImpairmentLlrInitEchoIncorrectContent interface {
	// ToProto marshals UltraEthernetImpairmentLlrInitEchoIncorrectContent to protobuf object *otg.UltraEthernetImpairmentLlrInitEchoIncorrectContent
	ToProto() (*otg.UltraEthernetImpairmentLlrInitEchoIncorrectContent, error)
	// ToPbText marshals UltraEthernetImpairmentLlrInitEchoIncorrectContent to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetImpairmentLlrInitEchoIncorrectContent to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetImpairmentLlrInitEchoIncorrectContent to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetImpairmentLlrInitEchoIncorrectContent struct {
	obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent
}

type unMarshalUltraEthernetImpairmentLlrInitEchoIncorrectContent interface {
	// FromProto unmarshals UltraEthernetImpairmentLlrInitEchoIncorrectContent from protobuf object *otg.UltraEthernetImpairmentLlrInitEchoIncorrectContent
	FromProto(msg *otg.UltraEthernetImpairmentLlrInitEchoIncorrectContent) (UltraEthernetImpairmentLlrInitEchoIncorrectContent, error)
	// FromPbText unmarshals UltraEthernetImpairmentLlrInitEchoIncorrectContent from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetImpairmentLlrInitEchoIncorrectContent from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetImpairmentLlrInitEchoIncorrectContent from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) Marshal() marshalUltraEthernetImpairmentLlrInitEchoIncorrectContent {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetImpairmentLlrInitEchoIncorrectContent{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) Unmarshal() unMarshalUltraEthernetImpairmentLlrInitEchoIncorrectContent {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetImpairmentLlrInitEchoIncorrectContent{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetImpairmentLlrInitEchoIncorrectContent) ToProto() (*otg.UltraEthernetImpairmentLlrInitEchoIncorrectContent, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetImpairmentLlrInitEchoIncorrectContent) FromProto(msg *otg.UltraEthernetImpairmentLlrInitEchoIncorrectContent) (UltraEthernetImpairmentLlrInitEchoIncorrectContent, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetImpairmentLlrInitEchoIncorrectContent) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrInitEchoIncorrectContent) FromPbText(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrInitEchoIncorrectContent) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrInitEchoIncorrectContent) FromYaml(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrInitEchoIncorrectContent) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrInitEchoIncorrectContent) FromJson(value string) error {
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

func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) Clone() (UltraEthernetImpairmentLlrInitEchoIncorrectContent, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetImpairmentLlrInitEchoIncorrectContent()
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

// UltraEthernetImpairmentLlrInitEchoIncorrectContent is parameters for the LLR INIT_ECHO Incorrect Content impairment. Selects which
// field(s) of the transmitted LLR_INIT_ECHO Control Ordered Set carry incorrect
// content.
type UltraEthernetImpairmentLlrInitEchoIncorrectContent interface {
	Validation
	// msg marshals UltraEthernetImpairmentLlrInitEchoIncorrectContent to protobuf object *otg.UltraEthernetImpairmentLlrInitEchoIncorrectContent
	// and doesn't set defaults
	msg() *otg.UltraEthernetImpairmentLlrInitEchoIncorrectContent
	// setMsg unmarshals UltraEthernetImpairmentLlrInitEchoIncorrectContent from protobuf object *otg.UltraEthernetImpairmentLlrInitEchoIncorrectContent
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetImpairmentLlrInitEchoIncorrectContent) UltraEthernetImpairmentLlrInitEchoIncorrectContent
	// provides marshal interface
	Marshal() marshalUltraEthernetImpairmentLlrInitEchoIncorrectContent
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetImpairmentLlrInitEchoIncorrectContent
	// validate validates UltraEthernetImpairmentLlrInitEchoIncorrectContent
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetImpairmentLlrInitEchoIncorrectContent, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// IncorrectSequenceNumber returns bool, set in UltraEthernetImpairmentLlrInitEchoIncorrectContent.
	IncorrectSequenceNumber() bool
	// SetIncorrectSequenceNumber assigns bool provided by user to UltraEthernetImpairmentLlrInitEchoIncorrectContent
	SetIncorrectSequenceNumber(value bool) UltraEthernetImpairmentLlrInitEchoIncorrectContent
	// HasIncorrectSequenceNumber checks if IncorrectSequenceNumber has been set in UltraEthernetImpairmentLlrInitEchoIncorrectContent
	HasIncorrectSequenceNumber() bool
	// IncorrectDataValue returns bool, set in UltraEthernetImpairmentLlrInitEchoIncorrectContent.
	IncorrectDataValue() bool
	// SetIncorrectDataValue assigns bool provided by user to UltraEthernetImpairmentLlrInitEchoIncorrectContent
	SetIncorrectDataValue(value bool) UltraEthernetImpairmentLlrInitEchoIncorrectContent
	// HasIncorrectDataValue checks if IncorrectDataValue has been set in UltraEthernetImpairmentLlrInitEchoIncorrectContent
	HasIncorrectDataValue() bool
}

// Transmit an incorrect sequence number in the LLR_INIT_ECHO.
// IncorrectSequenceNumber returns a bool
func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) IncorrectSequenceNumber() bool {

	return *obj.obj.IncorrectSequenceNumber

}

// Transmit an incorrect sequence number in the LLR_INIT_ECHO.
// IncorrectSequenceNumber returns a bool
func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) HasIncorrectSequenceNumber() bool {
	return obj.obj.IncorrectSequenceNumber != nil
}

// Transmit an incorrect sequence number in the LLR_INIT_ECHO.
// SetIncorrectSequenceNumber sets the bool value in the UltraEthernetImpairmentLlrInitEchoIncorrectContent object
func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) SetIncorrectSequenceNumber(value bool) UltraEthernetImpairmentLlrInitEchoIncorrectContent {

	obj.obj.IncorrectSequenceNumber = &value
	return obj
}

// Transmit an incorrect data value in the LLR_INIT_ECHO.
// IncorrectDataValue returns a bool
func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) IncorrectDataValue() bool {

	return *obj.obj.IncorrectDataValue

}

// Transmit an incorrect data value in the LLR_INIT_ECHO.
// IncorrectDataValue returns a bool
func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) HasIncorrectDataValue() bool {
	return obj.obj.IncorrectDataValue != nil
}

// Transmit an incorrect data value in the LLR_INIT_ECHO.
// SetIncorrectDataValue sets the bool value in the UltraEthernetImpairmentLlrInitEchoIncorrectContent object
func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) SetIncorrectDataValue(value bool) UltraEthernetImpairmentLlrInitEchoIncorrectContent {

	obj.obj.IncorrectDataValue = &value
	return obj
}

func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *ultraEthernetImpairmentLlrInitEchoIncorrectContent) setDefault() {
	if obj.obj.IncorrectSequenceNumber == nil {
		obj.SetIncorrectSequenceNumber(true)
	}
	if obj.obj.IncorrectDataValue == nil {
		obj.SetIncorrectDataValue(true)
	}

}
