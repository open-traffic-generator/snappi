package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber *****
type ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber struct {
	validation
	obj          *otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	marshaller   marshalUltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	unMarshaller unMarshalUltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
}

func NewUltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber() UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber {
	obj := ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber{obj: &otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) msg() *otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber {
	return obj.obj
}

func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) setMsg(msg *otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber struct {
	obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
}

type marshalUltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber interface {
	// ToProto marshals UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber to protobuf object *otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	ToProto() (*otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber, error)
	// ToPbText marshals UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber struct {
	obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
}

type unMarshalUltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber interface {
	// FromProto unmarshals UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber from protobuf object *otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	FromProto(msg *otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) (UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber, error)
	// FromPbText unmarshals UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) Marshal() marshalUltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) Unmarshal() unMarshalUltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) ToProto() (*otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) FromProto(msg *otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) (UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) FromPbText(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) FromYaml(value string) error {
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

func (m *marshalultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) FromJson(value string) error {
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

func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) Clone() (UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber()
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

// UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber is parameters for the LLR ACK/NACK Incorrect Sequence Number impairment. After
// skipping skip_count transmitted LLR_ACK / LLR_NACK Control Ordered Sets, the
// sequence number of the next one of the selected type is offset by
// delta_sequence_number.
type UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber interface {
	Validation
	// msg marshals UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber to protobuf object *otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	// and doesn't set defaults
	msg() *otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	// setMsg unmarshals UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber from protobuf object *otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	// provides marshal interface
	Marshal() marshalUltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	// validate validates UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// SkipCount returns uint32, set in UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber.
	SkipCount() uint32
	// SetSkipCount assigns uint32 provided by user to UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	SetSkipCount(value uint32) UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	// HasSkipCount checks if SkipCount has been set in UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	HasSkipCount() bool
	// CtlOsType returns UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumberCtlOsTypeEnum, set in UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	CtlOsType() UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumberCtlOsTypeEnum
	// SetCtlOsType assigns UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumberCtlOsTypeEnum provided by user to UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	SetCtlOsType(value UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumberCtlOsTypeEnum) UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	// HasCtlOsType checks if CtlOsType has been set in UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	HasCtlOsType() bool
	// DeltaSequenceNumber returns int32, set in UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber.
	DeltaSequenceNumber() int32
	// SetDeltaSequenceNumber assigns int32 provided by user to UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	SetDeltaSequenceNumber(value int32) UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	// HasDeltaSequenceNumber checks if DeltaSequenceNumber has been set in UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
	HasDeltaSequenceNumber() bool
}

// The number of transmitted LLR_ACK / LLR_NACK Control Ordered Sets to send
// normally before injecting the incorrect sequence number.
// SkipCount returns a uint32
func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) SkipCount() uint32 {

	return *obj.obj.SkipCount

}

// The number of transmitted LLR_ACK / LLR_NACK Control Ordered Sets to send
// normally before injecting the incorrect sequence number.
// SkipCount returns a uint32
func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) HasSkipCount() bool {
	return obj.obj.SkipCount != nil
}

// The number of transmitted LLR_ACK / LLR_NACK Control Ordered Sets to send
// normally before injecting the incorrect sequence number.
// SetSkipCount sets the uint32 value in the UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber object
func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) SetSkipCount(value uint32) UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber {

	obj.obj.SkipCount = &value
	return obj
}

type UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumberCtlOsTypeEnum string

// Enum of CtlOsType on UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber
var UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumberCtlOsType = struct {
	ACK  UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumberCtlOsTypeEnum
	NACK UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumberCtlOsTypeEnum
}{
	ACK:  UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumberCtlOsTypeEnum("ack"),
	NACK: UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumberCtlOsTypeEnum("nack"),
}

func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) CtlOsType() UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumberCtlOsTypeEnum {
	return UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumberCtlOsTypeEnum(obj.obj.CtlOsType.Enum().String())
}

// The Control Ordered Set type whose sequence number is made incorrect.
// CtlOsType returns a string
func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) HasCtlOsType() bool {
	return obj.obj.CtlOsType != nil
}

func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) SetCtlOsType(value UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumberCtlOsTypeEnum) UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber {
	intValue, ok := otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber_CtlOsType_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumberCtlOsTypeEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber_CtlOsType_Enum(intValue)
	obj.obj.CtlOsType = &enumValue

	return obj
}

// The signed amount by which the transmitted sequence number is offset.
// DeltaSequenceNumber returns a int32
func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) DeltaSequenceNumber() int32 {

	return *obj.obj.DeltaSequenceNumber

}

// The signed amount by which the transmitted sequence number is offset.
// DeltaSequenceNumber returns a int32
func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) HasDeltaSequenceNumber() bool {
	return obj.obj.DeltaSequenceNumber != nil
}

// The signed amount by which the transmitted sequence number is offset.
// SetDeltaSequenceNumber sets the int32 value in the UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber object
func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) SetDeltaSequenceNumber(value int32) UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber {

	obj.obj.DeltaSequenceNumber = &value
	return obj
}

func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.SkipCount != nil {

		if *obj.obj.SkipCount > 524287 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber.SkipCount <= 524287 but Got %d", *obj.obj.SkipCount))
		}

	}

	if obj.obj.DeltaSequenceNumber != nil {

		if *obj.obj.DeltaSequenceNumber < -524288 || *obj.obj.DeltaSequenceNumber > 524287 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("-524288 <= UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumber.DeltaSequenceNumber <= 524287 but Got %d", *obj.obj.DeltaSequenceNumber))
		}

	}

}

func (obj *ultraEthernetImpairmentLlrAckNackIncorrectSequenceNumber) setDefault() {
	if obj.obj.SkipCount == nil {
		obj.SetSkipCount(0)
	}
	if obj.obj.CtlOsType == nil {
		obj.SetCtlOsType(UltraEthernetImpairmentLlrAckNackIncorrectSequenceNumberCtlOsType.ACK)

	}
	if obj.obj.DeltaSequenceNumber == nil {
		obj.SetDeltaSequenceNumber(1)
	}

}
