package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetMetric *****
type ultraEthernetMetric struct {
	validation
	obj              *otg.UltraEthernetMetric
	marshaller       marshalUltraEthernetMetric
	unMarshaller     unMarshalUltraEthernetMetric
	llrCbfcHolder    UltraEthernetLlrCbfcMetric
	senderVcHolder   UltraEthernetSenderVcMetric
	receiverVcHolder UltraEthernetReceiverVcMetric
	impairmentHolder UltraEthernetImpairmentMetric
}

func NewUltraEthernetMetric() UltraEthernetMetric {
	obj := ultraEthernetMetric{obj: &otg.UltraEthernetMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetMetric) msg() *otg.UltraEthernetMetric {
	return obj.obj
}

func (obj *ultraEthernetMetric) setMsg(msg *otg.UltraEthernetMetric) UltraEthernetMetric {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetMetric struct {
	obj *ultraEthernetMetric
}

type marshalUltraEthernetMetric interface {
	// ToProto marshals UltraEthernetMetric to protobuf object *otg.UltraEthernetMetric
	ToProto() (*otg.UltraEthernetMetric, error)
	// ToPbText marshals UltraEthernetMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetMetric to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetMetric struct {
	obj *ultraEthernetMetric
}

type unMarshalUltraEthernetMetric interface {
	// FromProto unmarshals UltraEthernetMetric from protobuf object *otg.UltraEthernetMetric
	FromProto(msg *otg.UltraEthernetMetric) (UltraEthernetMetric, error)
	// FromPbText unmarshals UltraEthernetMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetMetric from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetMetric) Marshal() marshalUltraEthernetMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetMetric) Unmarshal() unMarshalUltraEthernetMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetMetric) ToProto() (*otg.UltraEthernetMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetMetric) FromProto(msg *otg.UltraEthernetMetric) (UltraEthernetMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetMetric) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetMetric) FromPbText(value string) error {
	retObj := proto.Unmarshal([]byte(value), m.obj.msg())
	if retObj != nil {
		return retObj
	}
	m.obj.setNil()
	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return retObj
}

func (m *marshalultraEthernetMetric) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetMetric) FromYaml(value string) error {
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
	m.obj.setNil()
	vErr := m.obj.validateToAndFrom()
	if vErr != nil {
		return vErr
	}
	return nil
}

func (m *marshalultraEthernetMetric) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetMetric) FromJson(value string) error {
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
	m.obj.setNil()
	err := m.obj.validateToAndFrom()
	if err != nil {
		return err
	}
	return nil
}

func (obj *ultraEthernetMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetMetric) Clone() (UltraEthernetMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetMetric()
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

func (obj *ultraEthernetMetric) setNil() {
	obj.llrCbfcHolder = nil
	obj.senderVcHolder = nil
	obj.receiverVcHolder = nil
	obj.impairmentHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// UltraEthernetMetric is ultra Ethernet statistics. A choice of the port level LLR and PHY/CtlOS counters (llr_cbfc), the CBFC sender per virtual channel state (sender_vc), the CBFC receiver per virtual channel state (receiver_vc), or the run state of an impairment (impairment).
type UltraEthernetMetric interface {
	Validation
	// msg marshals UltraEthernetMetric to protobuf object *otg.UltraEthernetMetric
	// and doesn't set defaults
	msg() *otg.UltraEthernetMetric
	// setMsg unmarshals UltraEthernetMetric from protobuf object *otg.UltraEthernetMetric
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetMetric) UltraEthernetMetric
	// provides marshal interface
	Marshal() marshalUltraEthernetMetric
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetMetric
	// validate validates UltraEthernetMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns UltraEthernetMetricChoiceEnum, set in UltraEthernetMetric
	Choice() UltraEthernetMetricChoiceEnum
	// setChoice assigns UltraEthernetMetricChoiceEnum provided by user to UltraEthernetMetric
	setChoice(value UltraEthernetMetricChoiceEnum) UltraEthernetMetric
	// HasChoice checks if Choice has been set in UltraEthernetMetric
	HasChoice() bool
	// LlrCbfc returns UltraEthernetLlrCbfcMetric, set in UltraEthernetMetric.
	// UltraEthernetLlrCbfcMetric is ultra Ethernet per port LLR, CBFC and PHY/CtlOS statistics.
	LlrCbfc() UltraEthernetLlrCbfcMetric
	// SetLlrCbfc assigns UltraEthernetLlrCbfcMetric provided by user to UltraEthernetMetric.
	// UltraEthernetLlrCbfcMetric is ultra Ethernet per port LLR, CBFC and PHY/CtlOS statistics.
	SetLlrCbfc(value UltraEthernetLlrCbfcMetric) UltraEthernetMetric
	// HasLlrCbfc checks if LlrCbfc has been set in UltraEthernetMetric
	HasLlrCbfc() bool
	// SenderVc returns UltraEthernetSenderVcMetric, set in UltraEthernetMetric.
	// UltraEthernetSenderVcMetric is cBFC sender per virtual channel (VC) state (the Port/VC State of the CBFC sender). Each row is identified by port_name and vc_id.
	SenderVc() UltraEthernetSenderVcMetric
	// SetSenderVc assigns UltraEthernetSenderVcMetric provided by user to UltraEthernetMetric.
	// UltraEthernetSenderVcMetric is cBFC sender per virtual channel (VC) state (the Port/VC State of the CBFC sender). Each row is identified by port_name and vc_id.
	SetSenderVc(value UltraEthernetSenderVcMetric) UltraEthernetMetric
	// HasSenderVc checks if SenderVc has been set in UltraEthernetMetric
	HasSenderVc() bool
	// ReceiverVc returns UltraEthernetReceiverVcMetric, set in UltraEthernetMetric.
	// UltraEthernetReceiverVcMetric is cBFC receiver per virtual channel (VC) state (the Port/VC State of the CBFC receiver). Each row is identified by port_name and vc_id.
	ReceiverVc() UltraEthernetReceiverVcMetric
	// SetReceiverVc assigns UltraEthernetReceiverVcMetric provided by user to UltraEthernetMetric.
	// UltraEthernetReceiverVcMetric is cBFC receiver per virtual channel (VC) state (the Port/VC State of the CBFC receiver). Each row is identified by port_name and vc_id.
	SetReceiverVc(value UltraEthernetReceiverVcMetric) UltraEthernetMetric
	// HasReceiverVc checks if ReceiverVc has been set in UltraEthernetMetric
	HasReceiverVc() bool
	// Impairment returns UltraEthernetImpairmentMetric, set in UltraEthernetMetric.
	// UltraEthernetImpairmentMetric is run state of one Ultra Ethernet impairment on one port. Each row is identified by port_name and impairment.
	Impairment() UltraEthernetImpairmentMetric
	// SetImpairment assigns UltraEthernetImpairmentMetric provided by user to UltraEthernetMetric.
	// UltraEthernetImpairmentMetric is run state of one Ultra Ethernet impairment on one port. Each row is identified by port_name and impairment.
	SetImpairment(value UltraEthernetImpairmentMetric) UltraEthernetMetric
	// HasImpairment checks if Impairment has been set in UltraEthernetMetric
	HasImpairment() bool
	setNil()
}

type UltraEthernetMetricChoiceEnum string

// Enum of Choice on UltraEthernetMetric
var UltraEthernetMetricChoice = struct {
	LLR_CBFC    UltraEthernetMetricChoiceEnum
	SENDER_VC   UltraEthernetMetricChoiceEnum
	RECEIVER_VC UltraEthernetMetricChoiceEnum
	IMPAIRMENT  UltraEthernetMetricChoiceEnum
}{
	LLR_CBFC:    UltraEthernetMetricChoiceEnum("llr_cbfc"),
	SENDER_VC:   UltraEthernetMetricChoiceEnum("sender_vc"),
	RECEIVER_VC: UltraEthernetMetricChoiceEnum("receiver_vc"),
	IMPAIRMENT:  UltraEthernetMetricChoiceEnum("impairment"),
}

func (obj *ultraEthernetMetric) Choice() UltraEthernetMetricChoiceEnum {
	return UltraEthernetMetricChoiceEnum(obj.obj.Choice.Enum().String())
}

// The type of Ultra Ethernet statistics carried by this metric.
// Choice returns a string
func (obj *ultraEthernetMetric) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *ultraEthernetMetric) setChoice(value UltraEthernetMetricChoiceEnum) UltraEthernetMetric {
	intValue, ok := otg.UltraEthernetMetric_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetMetricChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetMetric_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Impairment = nil
	obj.impairmentHolder = nil
	obj.obj.ReceiverVc = nil
	obj.receiverVcHolder = nil
	obj.obj.SenderVc = nil
	obj.senderVcHolder = nil
	obj.obj.LlrCbfc = nil
	obj.llrCbfcHolder = nil

	if value == UltraEthernetMetricChoice.LLR_CBFC {
		obj.obj.LlrCbfc = NewUltraEthernetLlrCbfcMetric().msg()
	}

	if value == UltraEthernetMetricChoice.SENDER_VC {
		obj.obj.SenderVc = NewUltraEthernetSenderVcMetric().msg()
	}

	if value == UltraEthernetMetricChoice.RECEIVER_VC {
		obj.obj.ReceiverVc = NewUltraEthernetReceiverVcMetric().msg()
	}

	if value == UltraEthernetMetricChoice.IMPAIRMENT {
		obj.obj.Impairment = NewUltraEthernetImpairmentMetric().msg()
	}

	return obj
}

// description is TBD
// LlrCbfc returns a UltraEthernetLlrCbfcMetric
func (obj *ultraEthernetMetric) LlrCbfc() UltraEthernetLlrCbfcMetric {
	if obj.obj.LlrCbfc == nil {
		obj.setChoice(UltraEthernetMetricChoice.LLR_CBFC)
	}
	if obj.llrCbfcHolder == nil {
		obj.llrCbfcHolder = &ultraEthernetLlrCbfcMetric{obj: obj.obj.LlrCbfc}
	}
	return obj.llrCbfcHolder
}

// description is TBD
// LlrCbfc returns a UltraEthernetLlrCbfcMetric
func (obj *ultraEthernetMetric) HasLlrCbfc() bool {
	return obj.obj.LlrCbfc != nil
}

// description is TBD
// SetLlrCbfc sets the UltraEthernetLlrCbfcMetric value in the UltraEthernetMetric object
func (obj *ultraEthernetMetric) SetLlrCbfc(value UltraEthernetLlrCbfcMetric) UltraEthernetMetric {
	obj.setChoice(UltraEthernetMetricChoice.LLR_CBFC)
	obj.llrCbfcHolder = nil
	obj.obj.LlrCbfc = value.msg()

	return obj
}

// description is TBD
// SenderVc returns a UltraEthernetSenderVcMetric
func (obj *ultraEthernetMetric) SenderVc() UltraEthernetSenderVcMetric {
	if obj.obj.SenderVc == nil {
		obj.setChoice(UltraEthernetMetricChoice.SENDER_VC)
	}
	if obj.senderVcHolder == nil {
		obj.senderVcHolder = &ultraEthernetSenderVcMetric{obj: obj.obj.SenderVc}
	}
	return obj.senderVcHolder
}

// description is TBD
// SenderVc returns a UltraEthernetSenderVcMetric
func (obj *ultraEthernetMetric) HasSenderVc() bool {
	return obj.obj.SenderVc != nil
}

// description is TBD
// SetSenderVc sets the UltraEthernetSenderVcMetric value in the UltraEthernetMetric object
func (obj *ultraEthernetMetric) SetSenderVc(value UltraEthernetSenderVcMetric) UltraEthernetMetric {
	obj.setChoice(UltraEthernetMetricChoice.SENDER_VC)
	obj.senderVcHolder = nil
	obj.obj.SenderVc = value.msg()

	return obj
}

// description is TBD
// ReceiverVc returns a UltraEthernetReceiverVcMetric
func (obj *ultraEthernetMetric) ReceiverVc() UltraEthernetReceiverVcMetric {
	if obj.obj.ReceiverVc == nil {
		obj.setChoice(UltraEthernetMetricChoice.RECEIVER_VC)
	}
	if obj.receiverVcHolder == nil {
		obj.receiverVcHolder = &ultraEthernetReceiverVcMetric{obj: obj.obj.ReceiverVc}
	}
	return obj.receiverVcHolder
}

// description is TBD
// ReceiverVc returns a UltraEthernetReceiverVcMetric
func (obj *ultraEthernetMetric) HasReceiverVc() bool {
	return obj.obj.ReceiverVc != nil
}

// description is TBD
// SetReceiverVc sets the UltraEthernetReceiverVcMetric value in the UltraEthernetMetric object
func (obj *ultraEthernetMetric) SetReceiverVc(value UltraEthernetReceiverVcMetric) UltraEthernetMetric {
	obj.setChoice(UltraEthernetMetricChoice.RECEIVER_VC)
	obj.receiverVcHolder = nil
	obj.obj.ReceiverVc = value.msg()

	return obj
}

// description is TBD
// Impairment returns a UltraEthernetImpairmentMetric
func (obj *ultraEthernetMetric) Impairment() UltraEthernetImpairmentMetric {
	if obj.obj.Impairment == nil {
		obj.setChoice(UltraEthernetMetricChoice.IMPAIRMENT)
	}
	if obj.impairmentHolder == nil {
		obj.impairmentHolder = &ultraEthernetImpairmentMetric{obj: obj.obj.Impairment}
	}
	return obj.impairmentHolder
}

// description is TBD
// Impairment returns a UltraEthernetImpairmentMetric
func (obj *ultraEthernetMetric) HasImpairment() bool {
	return obj.obj.Impairment != nil
}

// description is TBD
// SetImpairment sets the UltraEthernetImpairmentMetric value in the UltraEthernetMetric object
func (obj *ultraEthernetMetric) SetImpairment(value UltraEthernetImpairmentMetric) UltraEthernetMetric {
	obj.setChoice(UltraEthernetMetricChoice.IMPAIRMENT)
	obj.impairmentHolder = nil
	obj.obj.Impairment = value.msg()

	return obj
}

func (obj *ultraEthernetMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.LlrCbfc != nil {

		obj.LlrCbfc().validateObj(vObj, set_default)
	}

	if obj.obj.SenderVc != nil {

		obj.SenderVc().validateObj(vObj, set_default)
	}

	if obj.obj.ReceiverVc != nil {

		obj.ReceiverVc().validateObj(vObj, set_default)
	}

	if obj.obj.Impairment != nil {

		obj.Impairment().validateObj(vObj, set_default)
	}

}

func (obj *ultraEthernetMetric) setDefault() {
	var choices_set int = 0
	var choice UltraEthernetMetricChoiceEnum

	if obj.obj.LlrCbfc != nil {
		choices_set += 1
		choice = UltraEthernetMetricChoice.LLR_CBFC
	}

	if obj.obj.SenderVc != nil {
		choices_set += 1
		choice = UltraEthernetMetricChoice.SENDER_VC
	}

	if obj.obj.ReceiverVc != nil {
		choices_set += 1
		choice = UltraEthernetMetricChoice.RECEIVER_VC
	}

	if obj.obj.Impairment != nil {
		choices_set += 1
		choice = UltraEthernetMetricChoice.IMPAIRMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(UltraEthernetMetricChoice.LLR_CBFC)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in UltraEthernetMetric")
			}
		} else {
			intVal := otg.UltraEthernetMetric_Choice_Enum_value[string(choice)]
			enumValue := otg.UltraEthernetMetric_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
