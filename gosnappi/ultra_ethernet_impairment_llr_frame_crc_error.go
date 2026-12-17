package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetImpairmentLlrFrameCrcError *****
type ultraEthernetImpairmentLlrFrameCrcError struct {
	validation
	obj          *otg.UltraEthernetImpairmentLlrFrameCrcError
	marshaller   marshalUltraEthernetImpairmentLlrFrameCrcError
	unMarshaller unMarshalUltraEthernetImpairmentLlrFrameCrcError
}

func NewUltraEthernetImpairmentLlrFrameCrcError() UltraEthernetImpairmentLlrFrameCrcError {
	obj := ultraEthernetImpairmentLlrFrameCrcError{obj: &otg.UltraEthernetImpairmentLlrFrameCrcError{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetImpairmentLlrFrameCrcError) msg() *otg.UltraEthernetImpairmentLlrFrameCrcError {
	return obj.obj
}

func (obj *ultraEthernetImpairmentLlrFrameCrcError) setMsg(msg *otg.UltraEthernetImpairmentLlrFrameCrcError) UltraEthernetImpairmentLlrFrameCrcError {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetImpairmentLlrFrameCrcError struct {
	obj *ultraEthernetImpairmentLlrFrameCrcError
}

type marshalUltraEthernetImpairmentLlrFrameCrcError interface {
	// ToProto marshals UltraEthernetImpairmentLlrFrameCrcError to protobuf object *otg.UltraEthernetImpairmentLlrFrameCrcError
	ToProto() (*otg.UltraEthernetImpairmentLlrFrameCrcError, error)
	// ToPbText marshals UltraEthernetImpairmentLlrFrameCrcError to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetImpairmentLlrFrameCrcError to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetImpairmentLlrFrameCrcError to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetImpairmentLlrFrameCrcError struct {
	obj *ultraEthernetImpairmentLlrFrameCrcError
}

type unMarshalUltraEthernetImpairmentLlrFrameCrcError interface {
	// FromProto unmarshals UltraEthernetImpairmentLlrFrameCrcError from protobuf object *otg.UltraEthernetImpairmentLlrFrameCrcError
	FromProto(msg *otg.UltraEthernetImpairmentLlrFrameCrcError) (UltraEthernetImpairmentLlrFrameCrcError, error)
	// FromPbText unmarshals UltraEthernetImpairmentLlrFrameCrcError from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetImpairmentLlrFrameCrcError from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetImpairmentLlrFrameCrcError from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetImpairmentLlrFrameCrcError) Marshal() marshalUltraEthernetImpairmentLlrFrameCrcError {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetImpairmentLlrFrameCrcError{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetImpairmentLlrFrameCrcError) Unmarshal() unMarshalUltraEthernetImpairmentLlrFrameCrcError {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetImpairmentLlrFrameCrcError{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetImpairmentLlrFrameCrcError) ToProto() (*otg.UltraEthernetImpairmentLlrFrameCrcError, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetImpairmentLlrFrameCrcError) FromProto(msg *otg.UltraEthernetImpairmentLlrFrameCrcError) (UltraEthernetImpairmentLlrFrameCrcError, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetImpairmentLlrFrameCrcError) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrFrameCrcError) FromPbText(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrFrameCrcError) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrFrameCrcError) FromYaml(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrFrameCrcError) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrFrameCrcError) FromJson(value string) error {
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

func (obj *ultraEthernetImpairmentLlrFrameCrcError) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrFrameCrcError) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrFrameCrcError) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetImpairmentLlrFrameCrcError) Clone() (UltraEthernetImpairmentLlrFrameCrcError, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetImpairmentLlrFrameCrcError()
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

// UltraEthernetImpairmentLlrFrameCrcError is parameters for the LLR Frame CRC Error impairment. After skipping skip_count
// LLR-eligible frames, a CRC error is injected into the next transmitted frame.
type UltraEthernetImpairmentLlrFrameCrcError interface {
	Validation
	// msg marshals UltraEthernetImpairmentLlrFrameCrcError to protobuf object *otg.UltraEthernetImpairmentLlrFrameCrcError
	// and doesn't set defaults
	msg() *otg.UltraEthernetImpairmentLlrFrameCrcError
	// setMsg unmarshals UltraEthernetImpairmentLlrFrameCrcError from protobuf object *otg.UltraEthernetImpairmentLlrFrameCrcError
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetImpairmentLlrFrameCrcError) UltraEthernetImpairmentLlrFrameCrcError
	// provides marshal interface
	Marshal() marshalUltraEthernetImpairmentLlrFrameCrcError
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetImpairmentLlrFrameCrcError
	// validate validates UltraEthernetImpairmentLlrFrameCrcError
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetImpairmentLlrFrameCrcError, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// SkipCount returns uint32, set in UltraEthernetImpairmentLlrFrameCrcError.
	SkipCount() uint32
	// SetSkipCount assigns uint32 provided by user to UltraEthernetImpairmentLlrFrameCrcError
	SetSkipCount(value uint32) UltraEthernetImpairmentLlrFrameCrcError
	// HasSkipCount checks if SkipCount has been set in UltraEthernetImpairmentLlrFrameCrcError
	HasSkipCount() bool
}

// The number of LLR-eligible frames to transmit normally before injecting the
// CRC error.
// SkipCount returns a uint32
func (obj *ultraEthernetImpairmentLlrFrameCrcError) SkipCount() uint32 {

	return *obj.obj.SkipCount

}

// The number of LLR-eligible frames to transmit normally before injecting the
// CRC error.
// SkipCount returns a uint32
func (obj *ultraEthernetImpairmentLlrFrameCrcError) HasSkipCount() bool {
	return obj.obj.SkipCount != nil
}

// The number of LLR-eligible frames to transmit normally before injecting the
// CRC error.
// SetSkipCount sets the uint32 value in the UltraEthernetImpairmentLlrFrameCrcError object
func (obj *ultraEthernetImpairmentLlrFrameCrcError) SetSkipCount(value uint32) UltraEthernetImpairmentLlrFrameCrcError {

	obj.obj.SkipCount = &value
	return obj
}

func (obj *ultraEthernetImpairmentLlrFrameCrcError) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.SkipCount != nil {

		if *obj.obj.SkipCount > 524287 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= UltraEthernetImpairmentLlrFrameCrcError.SkipCount <= 524287 but Got %d", *obj.obj.SkipCount))
		}

	}

}

func (obj *ultraEthernetImpairmentLlrFrameCrcError) setDefault() {
	if obj.obj.SkipCount == nil {
		obj.SetSkipCount(0)
	}

}
