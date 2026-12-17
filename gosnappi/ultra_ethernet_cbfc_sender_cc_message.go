package gosnappi

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetCbfcSenderCcMessage *****
type ultraEthernetCbfcSenderCcMessage struct {
	validation
	obj          *otg.UltraEthernetCbfcSenderCcMessage
	marshaller   marshalUltraEthernetCbfcSenderCcMessage
	unMarshaller unMarshalUltraEthernetCbfcSenderCcMessage
}

func NewUltraEthernetCbfcSenderCcMessage() UltraEthernetCbfcSenderCcMessage {
	obj := ultraEthernetCbfcSenderCcMessage{obj: &otg.UltraEthernetCbfcSenderCcMessage{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetCbfcSenderCcMessage) msg() *otg.UltraEthernetCbfcSenderCcMessage {
	return obj.obj
}

func (obj *ultraEthernetCbfcSenderCcMessage) setMsg(msg *otg.UltraEthernetCbfcSenderCcMessage) UltraEthernetCbfcSenderCcMessage {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetCbfcSenderCcMessage struct {
	obj *ultraEthernetCbfcSenderCcMessage
}

type marshalUltraEthernetCbfcSenderCcMessage interface {
	// ToProto marshals UltraEthernetCbfcSenderCcMessage to protobuf object *otg.UltraEthernetCbfcSenderCcMessage
	ToProto() (*otg.UltraEthernetCbfcSenderCcMessage, error)
	// ToPbText marshals UltraEthernetCbfcSenderCcMessage to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetCbfcSenderCcMessage to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetCbfcSenderCcMessage to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetCbfcSenderCcMessage struct {
	obj *ultraEthernetCbfcSenderCcMessage
}

type unMarshalUltraEthernetCbfcSenderCcMessage interface {
	// FromProto unmarshals UltraEthernetCbfcSenderCcMessage from protobuf object *otg.UltraEthernetCbfcSenderCcMessage
	FromProto(msg *otg.UltraEthernetCbfcSenderCcMessage) (UltraEthernetCbfcSenderCcMessage, error)
	// FromPbText unmarshals UltraEthernetCbfcSenderCcMessage from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetCbfcSenderCcMessage from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetCbfcSenderCcMessage from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetCbfcSenderCcMessage) Marshal() marshalUltraEthernetCbfcSenderCcMessage {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetCbfcSenderCcMessage{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetCbfcSenderCcMessage) Unmarshal() unMarshalUltraEthernetCbfcSenderCcMessage {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetCbfcSenderCcMessage{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetCbfcSenderCcMessage) ToProto() (*otg.UltraEthernetCbfcSenderCcMessage, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetCbfcSenderCcMessage) FromProto(msg *otg.UltraEthernetCbfcSenderCcMessage) (UltraEthernetCbfcSenderCcMessage, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetCbfcSenderCcMessage) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetCbfcSenderCcMessage) FromPbText(value string) error {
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

func (m *marshalultraEthernetCbfcSenderCcMessage) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetCbfcSenderCcMessage) FromYaml(value string) error {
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

func (m *marshalultraEthernetCbfcSenderCcMessage) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetCbfcSenderCcMessage) FromJson(value string) error {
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

func (obj *ultraEthernetCbfcSenderCcMessage) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcSenderCcMessage) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcSenderCcMessage) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetCbfcSenderCcMessage) Clone() (UltraEthernetCbfcSenderCcMessage, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetCbfcSenderCcMessage()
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

// UltraEthernetCbfcSenderCcMessage is cBFC CC_Update (credit consumed) message configuration. CC_Update messages are
// periodically generated by the sender to recover credits that may have leaked
// due to packet drops from link errors.
type UltraEthernetCbfcSenderCcMessage interface {
	Validation
	// msg marshals UltraEthernetCbfcSenderCcMessage to protobuf object *otg.UltraEthernetCbfcSenderCcMessage
	// and doesn't set defaults
	msg() *otg.UltraEthernetCbfcSenderCcMessage
	// setMsg unmarshals UltraEthernetCbfcSenderCcMessage from protobuf object *otg.UltraEthernetCbfcSenderCcMessage
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetCbfcSenderCcMessage) UltraEthernetCbfcSenderCcMessage
	// provides marshal interface
	Marshal() marshalUltraEthernetCbfcSenderCcMessage
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetCbfcSenderCcMessage
	// validate validates UltraEthernetCbfcSenderCcMessage
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetCbfcSenderCcMessage, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Generation returns UltraEthernetCbfcSenderCcMessageGenerationEnum, set in UltraEthernetCbfcSenderCcMessage
	Generation() UltraEthernetCbfcSenderCcMessageGenerationEnum
	// SetGeneration assigns UltraEthernetCbfcSenderCcMessageGenerationEnum provided by user to UltraEthernetCbfcSenderCcMessage
	SetGeneration(value UltraEthernetCbfcSenderCcMessageGenerationEnum) UltraEthernetCbfcSenderCcMessage
	// HasGeneration checks if Generation has been set in UltraEthernetCbfcSenderCcMessage
	HasGeneration() bool
	// Timer returns uint32, set in UltraEthernetCbfcSenderCcMessage.
	Timer() uint32
	// SetTimer assigns uint32 provided by user to UltraEthernetCbfcSenderCcMessage
	SetTimer(value uint32) UltraEthernetCbfcSenderCcMessage
	// HasTimer checks if Timer has been set in UltraEthernetCbfcSenderCcMessage
	HasTimer() bool
	// CompanyId returns string, set in UltraEthernetCbfcSenderCcMessage.
	CompanyId() string
	// SetCompanyId assigns string provided by user to UltraEthernetCbfcSenderCcMessage
	SetCompanyId(value string) UltraEthernetCbfcSenderCcMessage
	// HasCompanyId checks if CompanyId has been set in UltraEthernetCbfcSenderCcMessage
	HasCompanyId() bool
	// SourceAddress returns string, set in UltraEthernetCbfcSenderCcMessage.
	SourceAddress() string
	// SetSourceAddress assigns string provided by user to UltraEthernetCbfcSenderCcMessage
	SetSourceAddress(value string) UltraEthernetCbfcSenderCcMessage
	// HasSourceAddress checks if SourceAddress has been set in UltraEthernetCbfcSenderCcMessage
	HasSourceAddress() bool
	// DestinationAddress returns string, set in UltraEthernetCbfcSenderCcMessage.
	DestinationAddress() string
	// SetDestinationAddress assigns string provided by user to UltraEthernetCbfcSenderCcMessage
	SetDestinationAddress(value string) UltraEthernetCbfcSenderCcMessage
	// HasDestinationAddress checks if DestinationAddress has been set in UltraEthernetCbfcSenderCcMessage
	HasDestinationAddress() bool
	// LlrEligible returns bool, set in UltraEthernetCbfcSenderCcMessage.
	LlrEligible() bool
	// SetLlrEligible assigns bool provided by user to UltraEthernetCbfcSenderCcMessage
	SetLlrEligible(value bool) UltraEthernetCbfcSenderCcMessage
	// HasLlrEligible checks if LlrEligible has been set in UltraEthernetCbfcSenderCcMessage
	HasLlrEligible() bool
}

type UltraEthernetCbfcSenderCcMessageGenerationEnum string

// Enum of Generation on UltraEthernetCbfcSenderCcMessage
var UltraEthernetCbfcSenderCcMessageGeneration = struct {
	AUTO     UltraEthernetCbfcSenderCcMessageGenerationEnum
	VC_0_15  UltraEthernetCbfcSenderCcMessageGenerationEnum
	VC_16_31 UltraEthernetCbfcSenderCcMessageGenerationEnum
	ALL      UltraEthernetCbfcSenderCcMessageGenerationEnum
	NONE     UltraEthernetCbfcSenderCcMessageGenerationEnum
}{
	AUTO:     UltraEthernetCbfcSenderCcMessageGenerationEnum("auto"),
	VC_0_15:  UltraEthernetCbfcSenderCcMessageGenerationEnum("vc_0_15"),
	VC_16_31: UltraEthernetCbfcSenderCcMessageGenerationEnum("vc_16_31"),
	ALL:      UltraEthernetCbfcSenderCcMessageGenerationEnum("all"),
	NONE:     UltraEthernetCbfcSenderCcMessageGenerationEnum("none"),
}

func (obj *ultraEthernetCbfcSenderCcMessage) Generation() UltraEthernetCbfcSenderCcMessageGenerationEnum {
	return UltraEthernetCbfcSenderCcMessageGenerationEnum(obj.obj.Generation.Enum().String())
}

// Which CC_Update packets the sender generates every timer interval.
// Message type 0x01 carries S_VC_CC for VC 0 to 15, message type 0x02
// carries S_VC_CC for VC 16 to 31.
//
// - auto: generate each message type that covers at least one lossless VC.
// This is the specification behavior: CC_Update packets MUST be
// generated periodically to cover all lossless VCs.
// - vc_0_15: generate only message type 0x01.
// - vc_16_31: generate only message type 0x02.
// - all: generate both message types.
// - none: generate no CC_Update. Not specification compliant when any VC
// is lossless; intended for negative tests of credit leak recovery.
// Generation returns a string
func (obj *ultraEthernetCbfcSenderCcMessage) HasGeneration() bool {
	return obj.obj.Generation != nil
}

func (obj *ultraEthernetCbfcSenderCcMessage) SetGeneration(value UltraEthernetCbfcSenderCcMessageGenerationEnum) UltraEthernetCbfcSenderCcMessage {
	intValue, ok := otg.UltraEthernetCbfcSenderCcMessage_Generation_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetCbfcSenderCcMessageGenerationEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetCbfcSenderCcMessage_Generation_Enum(intValue)
	obj.obj.Generation = &enumValue

	return obj
}

// The time interval, in microseconds, between generation of successive
// CC_Update messages.
// Timer returns a uint32
func (obj *ultraEthernetCbfcSenderCcMessage) Timer() uint32 {

	return *obj.obj.Timer

}

// The time interval, in microseconds, between generation of successive
// CC_Update messages.
// Timer returns a uint32
func (obj *ultraEthernetCbfcSenderCcMessage) HasTimer() bool {
	return obj.obj.Timer != nil
}

// The time interval, in microseconds, between generation of successive
// CC_Update messages.
// SetTimer sets the uint32 value in the UltraEthernetCbfcSenderCcMessage object
func (obj *ultraEthernetCbfcSenderCcMessage) SetTimer(value uint32) UltraEthernetCbfcSenderCcMessage {

	obj.obj.Timer = &value
	return obj
}

// The 24-bit UEC Company ID (CID) placed in the CC_Update message, as a
// 6 character hexadecimal string. The UEC CID is FA7ACB.
// CompanyId returns a string
func (obj *ultraEthernetCbfcSenderCcMessage) CompanyId() string {

	return *obj.obj.CompanyId

}

// The 24-bit UEC Company ID (CID) placed in the CC_Update message, as a
// 6 character hexadecimal string. The UEC CID is FA7ACB.
// CompanyId returns a string
func (obj *ultraEthernetCbfcSenderCcMessage) HasCompanyId() bool {
	return obj.obj.CompanyId != nil
}

// The 24-bit UEC Company ID (CID) placed in the CC_Update message, as a
// 6 character hexadecimal string. The UEC CID is FA7ACB.
// SetCompanyId sets the string value in the UltraEthernetCbfcSenderCcMessage object
func (obj *ultraEthernetCbfcSenderCcMessage) SetCompanyId(value string) UltraEthernetCbfcSenderCcMessage {

	obj.obj.CompanyId = &value
	return obj
}

// The MAC source address of the CC_Update message. When unset, the MAC
// address of the transmitting port is used.
// SourceAddress returns a string
func (obj *ultraEthernetCbfcSenderCcMessage) SourceAddress() string {

	return *obj.obj.SourceAddress

}

// The MAC source address of the CC_Update message. When unset, the MAC
// address of the transmitting port is used.
// SourceAddress returns a string
func (obj *ultraEthernetCbfcSenderCcMessage) HasSourceAddress() bool {
	return obj.obj.SourceAddress != nil
}

// The MAC source address of the CC_Update message. When unset, the MAC
// address of the transmitting port is used.
// SetSourceAddress sets the string value in the UltraEthernetCbfcSenderCcMessage object
func (obj *ultraEthernetCbfcSenderCcMessage) SetSourceAddress(value string) UltraEthernetCbfcSenderCcMessage {

	obj.obj.SourceAddress = &value
	return obj
}

// The MAC destination address of the CC_Update message. The specification
// uses the reserved address 01:80:C2:00:00:01 or the individual address of
// the destination station.
// DestinationAddress returns a string
func (obj *ultraEthernetCbfcSenderCcMessage) DestinationAddress() string {

	return *obj.obj.DestinationAddress

}

// The MAC destination address of the CC_Update message. The specification
// uses the reserved address 01:80:C2:00:00:01 or the individual address of
// the destination station.
// DestinationAddress returns a string
func (obj *ultraEthernetCbfcSenderCcMessage) HasDestinationAddress() bool {
	return obj.obj.DestinationAddress != nil
}

// The MAC destination address of the CC_Update message. The specification
// uses the reserved address 01:80:C2:00:00:01 or the individual address of
// the destination station.
// SetDestinationAddress sets the string value in the UltraEthernetCbfcSenderCcMessage object
func (obj *ultraEthernetCbfcSenderCcMessage) SetDestinationAddress(value string) UltraEthernetCbfcSenderCcMessage {

	obj.obj.DestinationAddress = &value
	return obj
}

// Marks CC_Update packets as LLR-eligible on a port that also runs LLR.
// The specification requires CC_Update packets to be LLR-eligible (Section
// 5.2.9); false is intended for negative tests.
// LlrEligible returns a bool
func (obj *ultraEthernetCbfcSenderCcMessage) LlrEligible() bool {

	return *obj.obj.LlrEligible

}

// Marks CC_Update packets as LLR-eligible on a port that also runs LLR.
// The specification requires CC_Update packets to be LLR-eligible (Section
// 5.2.9); false is intended for negative tests.
// LlrEligible returns a bool
func (obj *ultraEthernetCbfcSenderCcMessage) HasLlrEligible() bool {
	return obj.obj.LlrEligible != nil
}

// Marks CC_Update packets as LLR-eligible on a port that also runs LLR.
// The specification requires CC_Update packets to be LLR-eligible (Section
// 5.2.9); false is intended for negative tests.
// SetLlrEligible sets the bool value in the UltraEthernetCbfcSenderCcMessage object
func (obj *ultraEthernetCbfcSenderCcMessage) SetLlrEligible(value bool) UltraEthernetCbfcSenderCcMessage {

	obj.obj.LlrEligible = &value
	return obj
}

func (obj *ultraEthernetCbfcSenderCcMessage) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Timer != nil {

		if *obj.obj.Timer < 1 || *obj.obj.Timer > 25000 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= UltraEthernetCbfcSenderCcMessage.Timer <= 25000 but Got %d", *obj.obj.Timer))
		}

	}

	if obj.obj.CompanyId != nil {

		if !regexp.MustCompile(`^[0-9a-fA-F]{6}$`).MatchString(*obj.obj.CompanyId) {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf(
					"UltraEthernetCbfcSenderCcMessage.CompanyId should adhere to this regex pattern '%s', but Got %s", `^[0-9a-fA-F]{6}$`, *obj.obj.CompanyId))
		}

	}

	if obj.obj.SourceAddress != nil {

		err := obj.validateMac(obj.SourceAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on UltraEthernetCbfcSenderCcMessage.SourceAddress"))
		}

	}

	if obj.obj.DestinationAddress != nil {

		err := obj.validateMac(obj.DestinationAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on UltraEthernetCbfcSenderCcMessage.DestinationAddress"))
		}

	}

}

func (obj *ultraEthernetCbfcSenderCcMessage) setDefault() {
	if obj.obj.Generation == nil {
		obj.SetGeneration(UltraEthernetCbfcSenderCcMessageGeneration.AUTO)

	}
	if obj.obj.Timer == nil {
		obj.SetTimer(10)
	}
	if obj.obj.CompanyId == nil {
		obj.SetCompanyId("FA7ACB")
	}
	if obj.obj.DestinationAddress == nil {
		obj.SetDestinationAddress("01:80:C2:00:00:01")
	}
	if obj.obj.LlrEligible == nil {
		obj.SetLlrEligible(true)
	}

}
