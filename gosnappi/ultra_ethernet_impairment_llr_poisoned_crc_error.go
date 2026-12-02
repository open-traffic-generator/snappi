package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetImpairmentLlrPoisonedCrcError *****
type ultraEthernetImpairmentLlrPoisonedCrcError struct {
	validation
	obj          *otg.UltraEthernetImpairmentLlrPoisonedCrcError
	marshaller   marshalUltraEthernetImpairmentLlrPoisonedCrcError
	unMarshaller unMarshalUltraEthernetImpairmentLlrPoisonedCrcError
}

func NewUltraEthernetImpairmentLlrPoisonedCrcError() UltraEthernetImpairmentLlrPoisonedCrcError {
	obj := ultraEthernetImpairmentLlrPoisonedCrcError{obj: &otg.UltraEthernetImpairmentLlrPoisonedCrcError{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetImpairmentLlrPoisonedCrcError) msg() *otg.UltraEthernetImpairmentLlrPoisonedCrcError {
	return obj.obj
}

func (obj *ultraEthernetImpairmentLlrPoisonedCrcError) setMsg(msg *otg.UltraEthernetImpairmentLlrPoisonedCrcError) UltraEthernetImpairmentLlrPoisonedCrcError {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetImpairmentLlrPoisonedCrcError struct {
	obj *ultraEthernetImpairmentLlrPoisonedCrcError
}

type marshalUltraEthernetImpairmentLlrPoisonedCrcError interface {
	// ToProto marshals UltraEthernetImpairmentLlrPoisonedCrcError to protobuf object *otg.UltraEthernetImpairmentLlrPoisonedCrcError
	ToProto() (*otg.UltraEthernetImpairmentLlrPoisonedCrcError, error)
	// ToPbText marshals UltraEthernetImpairmentLlrPoisonedCrcError to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetImpairmentLlrPoisonedCrcError to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetImpairmentLlrPoisonedCrcError to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetImpairmentLlrPoisonedCrcError struct {
	obj *ultraEthernetImpairmentLlrPoisonedCrcError
}

type unMarshalUltraEthernetImpairmentLlrPoisonedCrcError interface {
	// FromProto unmarshals UltraEthernetImpairmentLlrPoisonedCrcError from protobuf object *otg.UltraEthernetImpairmentLlrPoisonedCrcError
	FromProto(msg *otg.UltraEthernetImpairmentLlrPoisonedCrcError) (UltraEthernetImpairmentLlrPoisonedCrcError, error)
	// FromPbText unmarshals UltraEthernetImpairmentLlrPoisonedCrcError from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetImpairmentLlrPoisonedCrcError from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetImpairmentLlrPoisonedCrcError from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetImpairmentLlrPoisonedCrcError) Marshal() marshalUltraEthernetImpairmentLlrPoisonedCrcError {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetImpairmentLlrPoisonedCrcError{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetImpairmentLlrPoisonedCrcError) Unmarshal() unMarshalUltraEthernetImpairmentLlrPoisonedCrcError {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetImpairmentLlrPoisonedCrcError{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetImpairmentLlrPoisonedCrcError) ToProto() (*otg.UltraEthernetImpairmentLlrPoisonedCrcError, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetImpairmentLlrPoisonedCrcError) FromProto(msg *otg.UltraEthernetImpairmentLlrPoisonedCrcError) (UltraEthernetImpairmentLlrPoisonedCrcError, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetImpairmentLlrPoisonedCrcError) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrPoisonedCrcError) FromPbText(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrPoisonedCrcError) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrPoisonedCrcError) FromYaml(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrPoisonedCrcError) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrPoisonedCrcError) FromJson(value string) error {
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

func (obj *ultraEthernetImpairmentLlrPoisonedCrcError) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrPoisonedCrcError) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrPoisonedCrcError) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetImpairmentLlrPoisonedCrcError) Clone() (UltraEthernetImpairmentLlrPoisonedCrcError, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetImpairmentLlrPoisonedCrcError()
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

// UltraEthernetImpairmentLlrPoisonedCrcError is parameters for the LLR Poisoned CRC Error impairment. After skipping
// skip_count LLR-eligible frames, a poisoned (stomped) CRC is injected into the
// next transmitted frame.
type UltraEthernetImpairmentLlrPoisonedCrcError interface {
	Validation
	// msg marshals UltraEthernetImpairmentLlrPoisonedCrcError to protobuf object *otg.UltraEthernetImpairmentLlrPoisonedCrcError
	// and doesn't set defaults
	msg() *otg.UltraEthernetImpairmentLlrPoisonedCrcError
	// setMsg unmarshals UltraEthernetImpairmentLlrPoisonedCrcError from protobuf object *otg.UltraEthernetImpairmentLlrPoisonedCrcError
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetImpairmentLlrPoisonedCrcError) UltraEthernetImpairmentLlrPoisonedCrcError
	// provides marshal interface
	Marshal() marshalUltraEthernetImpairmentLlrPoisonedCrcError
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetImpairmentLlrPoisonedCrcError
	// validate validates UltraEthernetImpairmentLlrPoisonedCrcError
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetImpairmentLlrPoisonedCrcError, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// SkipCount returns uint32, set in UltraEthernetImpairmentLlrPoisonedCrcError.
	SkipCount() uint32
	// SetSkipCount assigns uint32 provided by user to UltraEthernetImpairmentLlrPoisonedCrcError
	SetSkipCount(value uint32) UltraEthernetImpairmentLlrPoisonedCrcError
	// HasSkipCount checks if SkipCount has been set in UltraEthernetImpairmentLlrPoisonedCrcError
	HasSkipCount() bool
}

// The number of LLR-eligible frames to transmit normally before injecting the
// poisoned CRC.
// SkipCount returns a uint32
func (obj *ultraEthernetImpairmentLlrPoisonedCrcError) SkipCount() uint32 {

	return *obj.obj.SkipCount

}

// The number of LLR-eligible frames to transmit normally before injecting the
// poisoned CRC.
// SkipCount returns a uint32
func (obj *ultraEthernetImpairmentLlrPoisonedCrcError) HasSkipCount() bool {
	return obj.obj.SkipCount != nil
}

// The number of LLR-eligible frames to transmit normally before injecting the
// poisoned CRC.
// SetSkipCount sets the uint32 value in the UltraEthernetImpairmentLlrPoisonedCrcError object
func (obj *ultraEthernetImpairmentLlrPoisonedCrcError) SetSkipCount(value uint32) UltraEthernetImpairmentLlrPoisonedCrcError {

	obj.obj.SkipCount = &value
	return obj
}

func (obj *ultraEthernetImpairmentLlrPoisonedCrcError) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.SkipCount != nil {

		if *obj.obj.SkipCount > 524287 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= UltraEthernetImpairmentLlrPoisonedCrcError.SkipCount <= 524287 but Got %d", *obj.obj.SkipCount))
		}

	}

}

func (obj *ultraEthernetImpairmentLlrPoisonedCrcError) setDefault() {
	if obj.obj.SkipCount == nil {
		obj.SetSkipCount(0)
	}

}
