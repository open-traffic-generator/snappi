package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetLlrInitData *****
type ultraEthernetLlrInitData struct {
	validation
	obj          *otg.UltraEthernetLlrInitData
	marshaller   marshalUltraEthernetLlrInitData
	unMarshaller unMarshalUltraEthernetLlrInitData
}

func NewUltraEthernetLlrInitData() UltraEthernetLlrInitData {
	obj := ultraEthernetLlrInitData{obj: &otg.UltraEthernetLlrInitData{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetLlrInitData) msg() *otg.UltraEthernetLlrInitData {
	return obj.obj
}

func (obj *ultraEthernetLlrInitData) setMsg(msg *otg.UltraEthernetLlrInitData) UltraEthernetLlrInitData {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetLlrInitData struct {
	obj *ultraEthernetLlrInitData
}

type marshalUltraEthernetLlrInitData interface {
	// ToProto marshals UltraEthernetLlrInitData to protobuf object *otg.UltraEthernetLlrInitData
	ToProto() (*otg.UltraEthernetLlrInitData, error)
	// ToPbText marshals UltraEthernetLlrInitData to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetLlrInitData to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetLlrInitData to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetLlrInitData struct {
	obj *ultraEthernetLlrInitData
}

type unMarshalUltraEthernetLlrInitData interface {
	// FromProto unmarshals UltraEthernetLlrInitData from protobuf object *otg.UltraEthernetLlrInitData
	FromProto(msg *otg.UltraEthernetLlrInitData) (UltraEthernetLlrInitData, error)
	// FromPbText unmarshals UltraEthernetLlrInitData from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetLlrInitData from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetLlrInitData from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetLlrInitData) Marshal() marshalUltraEthernetLlrInitData {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetLlrInitData{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetLlrInitData) Unmarshal() unMarshalUltraEthernetLlrInitData {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetLlrInitData{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetLlrInitData) ToProto() (*otg.UltraEthernetLlrInitData, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetLlrInitData) FromProto(msg *otg.UltraEthernetLlrInitData) (UltraEthernetLlrInitData, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetLlrInitData) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetLlrInitData) FromPbText(value string) error {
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

func (m *marshalultraEthernetLlrInitData) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetLlrInitData) FromYaml(value string) error {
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

func (m *marshalultraEthernetLlrInitData) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetLlrInitData) FromJson(value string) error {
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

func (obj *ultraEthernetLlrInitData) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetLlrInitData) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetLlrInitData) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetLlrInitData) Clone() (UltraEthernetLlrInitData, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetLlrInitData()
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

// UltraEthernetLlrInitData is the 16-bit init_data of the LLR_INIT CtlOS. Its use by the sender is optional
// and opaque to the receiver, which echoes it back.
type UltraEthernetLlrInitData interface {
	Validation
	// msg marshals UltraEthernetLlrInitData to protobuf object *otg.UltraEthernetLlrInitData
	// and doesn't set defaults
	msg() *otg.UltraEthernetLlrInitData
	// setMsg unmarshals UltraEthernetLlrInitData from protobuf object *otg.UltraEthernetLlrInitData
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetLlrInitData) UltraEthernetLlrInitData
	// provides marshal interface
	Marshal() marshalUltraEthernetLlrInitData
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetLlrInitData
	// validate validates UltraEthernetLlrInitData
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetLlrInitData, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns UltraEthernetLlrInitDataChoiceEnum, set in UltraEthernetLlrInitData
	Choice() UltraEthernetLlrInitDataChoiceEnum
	// setChoice assigns UltraEthernetLlrInitDataChoiceEnum provided by user to UltraEthernetLlrInitData
	setChoice(value UltraEthernetLlrInitDataChoiceEnum) UltraEthernetLlrInitData
	// HasChoice checks if Choice has been set in UltraEthernetLlrInitData
	HasChoice() bool
	// getter for Timestamp to set choice.
	Timestamp()
	// Value returns uint32, set in UltraEthernetLlrInitData.
	Value() uint32
	// SetValue assigns uint32 provided by user to UltraEthernetLlrInitData
	SetValue(value uint32) UltraEthernetLlrInitData
	// HasValue checks if Value has been set in UltraEthernetLlrInitData
	HasValue() bool
}

type UltraEthernetLlrInitDataChoiceEnum string

// Enum of Choice on UltraEthernetLlrInitData
var UltraEthernetLlrInitDataChoice = struct {
	TIMESTAMP UltraEthernetLlrInitDataChoiceEnum
	VALUE     UltraEthernetLlrInitDataChoiceEnum
}{
	TIMESTAMP: UltraEthernetLlrInitDataChoiceEnum("timestamp"),
	VALUE:     UltraEthernetLlrInitDataChoiceEnum("value"),
}

func (obj *ultraEthernetLlrInitData) Choice() UltraEthernetLlrInitDataChoiceEnum {
	return UltraEthernetLlrInitDataChoiceEnum(obj.obj.Choice.Enum().String())
}

// getter for Timestamp to set choice
func (obj *ultraEthernetLlrInitData) Timestamp() {
	obj.setChoice(UltraEthernetLlrInitDataChoice.TIMESTAMP)
}

// - timestamp: the sender places a timestamp in init_data and uses the echo
// to measure the link round trip time (round_trip_time_ns).
// - value: the sender places a fixed value in init_data; the round trip
// time is not measured.
// Choice returns a string
func (obj *ultraEthernetLlrInitData) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *ultraEthernetLlrInitData) setChoice(value UltraEthernetLlrInitDataChoiceEnum) UltraEthernetLlrInitData {
	intValue, ok := otg.UltraEthernetLlrInitData_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetLlrInitDataChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetLlrInitData_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Value = nil

	if value == UltraEthernetLlrInitDataChoice.VALUE {
		defaultValue := uint32(0)
		obj.obj.Value = &defaultValue
	}

	return obj
}

// The fixed 16-bit init_data value.
// Value returns a uint32
func (obj *ultraEthernetLlrInitData) Value() uint32 {

	if obj.obj.Value == nil {
		obj.setChoice(UltraEthernetLlrInitDataChoice.VALUE)
	}

	return *obj.obj.Value

}

// The fixed 16-bit init_data value.
// Value returns a uint32
func (obj *ultraEthernetLlrInitData) HasValue() bool {
	return obj.obj.Value != nil
}

// The fixed 16-bit init_data value.
// SetValue sets the uint32 value in the UltraEthernetLlrInitData object
func (obj *ultraEthernetLlrInitData) SetValue(value uint32) UltraEthernetLlrInitData {
	obj.setChoice(UltraEthernetLlrInitDataChoice.VALUE)
	obj.obj.Value = &value
	return obj
}

func (obj *ultraEthernetLlrInitData) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Value != nil {

		if *obj.obj.Value > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= UltraEthernetLlrInitData.Value <= 65535 but Got %d", *obj.obj.Value))
		}

	}

}

func (obj *ultraEthernetLlrInitData) setDefault() {
	var choices_set int = 0
	var choice UltraEthernetLlrInitDataChoiceEnum

	if obj.obj.Value != nil {
		choices_set += 1
		choice = UltraEthernetLlrInitDataChoice.VALUE
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(UltraEthernetLlrInitDataChoice.TIMESTAMP)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in UltraEthernetLlrInitData")
			}
		} else {
			intVal := otg.UltraEthernetLlrInitData_Choice_Enum_value[string(choice)]
			enumValue := otg.UltraEthernetLlrInitData_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
