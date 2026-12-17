package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetMetricsRequest *****
type ultraEthernetMetricsRequest struct {
	validation
	obj              *otg.UltraEthernetMetricsRequest
	marshaller       marshalUltraEthernetMetricsRequest
	unMarshaller     unMarshalUltraEthernetMetricsRequest
	llrCbfcHolder    UltraEthernetMetricsRequestLlrCbfc
	senderVcHolder   UltraEthernetMetricsRequestSenderVc
	receiverVcHolder UltraEthernetMetricsRequestReceiverVc
	impairmentHolder UltraEthernetMetricsRequestImpairment
}

func NewUltraEthernetMetricsRequest() UltraEthernetMetricsRequest {
	obj := ultraEthernetMetricsRequest{obj: &otg.UltraEthernetMetricsRequest{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetMetricsRequest) msg() *otg.UltraEthernetMetricsRequest {
	return obj.obj
}

func (obj *ultraEthernetMetricsRequest) setMsg(msg *otg.UltraEthernetMetricsRequest) UltraEthernetMetricsRequest {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetMetricsRequest struct {
	obj *ultraEthernetMetricsRequest
}

type marshalUltraEthernetMetricsRequest interface {
	// ToProto marshals UltraEthernetMetricsRequest to protobuf object *otg.UltraEthernetMetricsRequest
	ToProto() (*otg.UltraEthernetMetricsRequest, error)
	// ToPbText marshals UltraEthernetMetricsRequest to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetMetricsRequest to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetMetricsRequest to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetMetricsRequest struct {
	obj *ultraEthernetMetricsRequest
}

type unMarshalUltraEthernetMetricsRequest interface {
	// FromProto unmarshals UltraEthernetMetricsRequest from protobuf object *otg.UltraEthernetMetricsRequest
	FromProto(msg *otg.UltraEthernetMetricsRequest) (UltraEthernetMetricsRequest, error)
	// FromPbText unmarshals UltraEthernetMetricsRequest from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetMetricsRequest from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetMetricsRequest from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetMetricsRequest) Marshal() marshalUltraEthernetMetricsRequest {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetMetricsRequest{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetMetricsRequest) Unmarshal() unMarshalUltraEthernetMetricsRequest {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetMetricsRequest{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetMetricsRequest) ToProto() (*otg.UltraEthernetMetricsRequest, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetMetricsRequest) FromProto(msg *otg.UltraEthernetMetricsRequest) (UltraEthernetMetricsRequest, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetMetricsRequest) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequest) FromPbText(value string) error {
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

func (m *marshalultraEthernetMetricsRequest) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequest) FromYaml(value string) error {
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

func (m *marshalultraEthernetMetricsRequest) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetMetricsRequest) FromJson(value string) error {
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

func (obj *ultraEthernetMetricsRequest) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequest) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetMetricsRequest) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetMetricsRequest) Clone() (UltraEthernetMetricsRequest, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetMetricsRequest()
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

func (obj *ultraEthernetMetricsRequest) setNil() {
	obj.llrCbfcHolder = nil
	obj.senderVcHolder = nil
	obj.receiverVcHolder = nil
	obj.impairmentHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// UltraEthernetMetricsRequest is the request to retrieve Ultra Ethernet (UE) per port metrics/statistics. A choice selects which statistics set to retrieve: the port level LLR and PHY/CtlOS counters (llr_cbfc), the CBFC sender per virtual channel state (sender_vc), the CBFC receiver per virtual channel state (receiver_vc), or the run state of each impairment (impairment). sender_vc and receiver_vc return one row per virtual channel, identified by port_name and vc_id, with the port level values repeated on each row of the port; a port has at most 32 virtual channels. When pagination is used, the rows of one port can span more than one page.
type UltraEthernetMetricsRequest interface {
	Validation
	// msg marshals UltraEthernetMetricsRequest to protobuf object *otg.UltraEthernetMetricsRequest
	// and doesn't set defaults
	msg() *otg.UltraEthernetMetricsRequest
	// setMsg unmarshals UltraEthernetMetricsRequest from protobuf object *otg.UltraEthernetMetricsRequest
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetMetricsRequest) UltraEthernetMetricsRequest
	// provides marshal interface
	Marshal() marshalUltraEthernetMetricsRequest
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetMetricsRequest
	// validate validates UltraEthernetMetricsRequest
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetMetricsRequest, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// PortNames returns []string, set in UltraEthernetMetricsRequest.
	PortNames() []string
	// SetPortNames assigns []string provided by user to UltraEthernetMetricsRequest
	SetPortNames(value []string) UltraEthernetMetricsRequest
	// Choice returns UltraEthernetMetricsRequestChoiceEnum, set in UltraEthernetMetricsRequest
	Choice() UltraEthernetMetricsRequestChoiceEnum
	// setChoice assigns UltraEthernetMetricsRequestChoiceEnum provided by user to UltraEthernetMetricsRequest
	setChoice(value UltraEthernetMetricsRequestChoiceEnum) UltraEthernetMetricsRequest
	// HasChoice checks if Choice has been set in UltraEthernetMetricsRequest
	HasChoice() bool
	// LlrCbfc returns UltraEthernetMetricsRequestLlrCbfc, set in UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestLlrCbfc is request for the port level LLR, CBFC and PHY/CtlOS counters.
	LlrCbfc() UltraEthernetMetricsRequestLlrCbfc
	// SetLlrCbfc assigns UltraEthernetMetricsRequestLlrCbfc provided by user to UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestLlrCbfc is request for the port level LLR, CBFC and PHY/CtlOS counters.
	SetLlrCbfc(value UltraEthernetMetricsRequestLlrCbfc) UltraEthernetMetricsRequest
	// HasLlrCbfc checks if LlrCbfc has been set in UltraEthernetMetricsRequest
	HasLlrCbfc() bool
	// SenderVc returns UltraEthernetMetricsRequestSenderVc, set in UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestSenderVc is request for the CBFC sender per virtual channel state.
	SenderVc() UltraEthernetMetricsRequestSenderVc
	// SetSenderVc assigns UltraEthernetMetricsRequestSenderVc provided by user to UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestSenderVc is request for the CBFC sender per virtual channel state.
	SetSenderVc(value UltraEthernetMetricsRequestSenderVc) UltraEthernetMetricsRequest
	// HasSenderVc checks if SenderVc has been set in UltraEthernetMetricsRequest
	HasSenderVc() bool
	// ReceiverVc returns UltraEthernetMetricsRequestReceiverVc, set in UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestReceiverVc is request for the CBFC receiver per virtual channel state.
	ReceiverVc() UltraEthernetMetricsRequestReceiverVc
	// SetReceiverVc assigns UltraEthernetMetricsRequestReceiverVc provided by user to UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestReceiverVc is request for the CBFC receiver per virtual channel state.
	SetReceiverVc(value UltraEthernetMetricsRequestReceiverVc) UltraEthernetMetricsRequest
	// HasReceiverVc checks if ReceiverVc has been set in UltraEthernetMetricsRequest
	HasReceiverVc() bool
	// Impairment returns UltraEthernetMetricsRequestImpairment, set in UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestImpairment is request for the run state of each configured Ultra Ethernet impairment.
	Impairment() UltraEthernetMetricsRequestImpairment
	// SetImpairment assigns UltraEthernetMetricsRequestImpairment provided by user to UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestImpairment is request for the run state of each configured Ultra Ethernet impairment.
	SetImpairment(value UltraEthernetMetricsRequestImpairment) UltraEthernetMetricsRequest
	// HasImpairment checks if Impairment has been set in UltraEthernetMetricsRequest
	HasImpairment() bool
	setNil()
}

// The names of the ports to return Ultra Ethernet results for. An empty list will return results for all ports that have Ultra Ethernet configured.
//
// x-constraint:
// - /components/schemas/Port/properties/name
//
// PortNames returns a []string
func (obj *ultraEthernetMetricsRequest) PortNames() []string {
	if obj.obj.PortNames == nil {
		obj.obj.PortNames = make([]string, 0)
	}
	return obj.obj.PortNames
}

// The names of the ports to return Ultra Ethernet results for. An empty list will return results for all ports that have Ultra Ethernet configured.
//
// x-constraint:
// - /components/schemas/Port/properties/name
//
// SetPortNames sets the []string value in the UltraEthernetMetricsRequest object
func (obj *ultraEthernetMetricsRequest) SetPortNames(value []string) UltraEthernetMetricsRequest {

	if obj.obj.PortNames == nil {
		obj.obj.PortNames = make([]string, 0)
	}
	obj.obj.PortNames = value

	return obj
}

type UltraEthernetMetricsRequestChoiceEnum string

// Enum of Choice on UltraEthernetMetricsRequest
var UltraEthernetMetricsRequestChoice = struct {
	LLR_CBFC    UltraEthernetMetricsRequestChoiceEnum
	SENDER_VC   UltraEthernetMetricsRequestChoiceEnum
	RECEIVER_VC UltraEthernetMetricsRequestChoiceEnum
	IMPAIRMENT  UltraEthernetMetricsRequestChoiceEnum
}{
	LLR_CBFC:    UltraEthernetMetricsRequestChoiceEnum("llr_cbfc"),
	SENDER_VC:   UltraEthernetMetricsRequestChoiceEnum("sender_vc"),
	RECEIVER_VC: UltraEthernetMetricsRequestChoiceEnum("receiver_vc"),
	IMPAIRMENT:  UltraEthernetMetricsRequestChoiceEnum("impairment"),
}

func (obj *ultraEthernetMetricsRequest) Choice() UltraEthernetMetricsRequestChoiceEnum {
	return UltraEthernetMetricsRequestChoiceEnum(obj.obj.Choice.Enum().String())
}

// The statistics set to retrieve.
// Choice returns a string
func (obj *ultraEthernetMetricsRequest) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *ultraEthernetMetricsRequest) setChoice(value UltraEthernetMetricsRequestChoiceEnum) UltraEthernetMetricsRequest {
	intValue, ok := otg.UltraEthernetMetricsRequest_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetMetricsRequestChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetMetricsRequest_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Impairment = nil
	obj.impairmentHolder = nil
	obj.obj.ReceiverVc = nil
	obj.receiverVcHolder = nil
	obj.obj.SenderVc = nil
	obj.senderVcHolder = nil
	obj.obj.LlrCbfc = nil
	obj.llrCbfcHolder = nil

	if value == UltraEthernetMetricsRequestChoice.LLR_CBFC {
		obj.obj.LlrCbfc = NewUltraEthernetMetricsRequestLlrCbfc().msg()
	}

	if value == UltraEthernetMetricsRequestChoice.SENDER_VC {
		obj.obj.SenderVc = NewUltraEthernetMetricsRequestSenderVc().msg()
	}

	if value == UltraEthernetMetricsRequestChoice.RECEIVER_VC {
		obj.obj.ReceiverVc = NewUltraEthernetMetricsRequestReceiverVc().msg()
	}

	if value == UltraEthernetMetricsRequestChoice.IMPAIRMENT {
		obj.obj.Impairment = NewUltraEthernetMetricsRequestImpairment().msg()
	}

	return obj
}

// description is TBD
// LlrCbfc returns a UltraEthernetMetricsRequestLlrCbfc
func (obj *ultraEthernetMetricsRequest) LlrCbfc() UltraEthernetMetricsRequestLlrCbfc {
	if obj.obj.LlrCbfc == nil {
		obj.setChoice(UltraEthernetMetricsRequestChoice.LLR_CBFC)
	}
	if obj.llrCbfcHolder == nil {
		obj.llrCbfcHolder = &ultraEthernetMetricsRequestLlrCbfc{obj: obj.obj.LlrCbfc}
	}
	return obj.llrCbfcHolder
}

// description is TBD
// LlrCbfc returns a UltraEthernetMetricsRequestLlrCbfc
func (obj *ultraEthernetMetricsRequest) HasLlrCbfc() bool {
	return obj.obj.LlrCbfc != nil
}

// description is TBD
// SetLlrCbfc sets the UltraEthernetMetricsRequestLlrCbfc value in the UltraEthernetMetricsRequest object
func (obj *ultraEthernetMetricsRequest) SetLlrCbfc(value UltraEthernetMetricsRequestLlrCbfc) UltraEthernetMetricsRequest {
	obj.setChoice(UltraEthernetMetricsRequestChoice.LLR_CBFC)
	obj.llrCbfcHolder = nil
	obj.obj.LlrCbfc = value.msg()

	return obj
}

// description is TBD
// SenderVc returns a UltraEthernetMetricsRequestSenderVc
func (obj *ultraEthernetMetricsRequest) SenderVc() UltraEthernetMetricsRequestSenderVc {
	if obj.obj.SenderVc == nil {
		obj.setChoice(UltraEthernetMetricsRequestChoice.SENDER_VC)
	}
	if obj.senderVcHolder == nil {
		obj.senderVcHolder = &ultraEthernetMetricsRequestSenderVc{obj: obj.obj.SenderVc}
	}
	return obj.senderVcHolder
}

// description is TBD
// SenderVc returns a UltraEthernetMetricsRequestSenderVc
func (obj *ultraEthernetMetricsRequest) HasSenderVc() bool {
	return obj.obj.SenderVc != nil
}

// description is TBD
// SetSenderVc sets the UltraEthernetMetricsRequestSenderVc value in the UltraEthernetMetricsRequest object
func (obj *ultraEthernetMetricsRequest) SetSenderVc(value UltraEthernetMetricsRequestSenderVc) UltraEthernetMetricsRequest {
	obj.setChoice(UltraEthernetMetricsRequestChoice.SENDER_VC)
	obj.senderVcHolder = nil
	obj.obj.SenderVc = value.msg()

	return obj
}

// description is TBD
// ReceiverVc returns a UltraEthernetMetricsRequestReceiverVc
func (obj *ultraEthernetMetricsRequest) ReceiverVc() UltraEthernetMetricsRequestReceiverVc {
	if obj.obj.ReceiverVc == nil {
		obj.setChoice(UltraEthernetMetricsRequestChoice.RECEIVER_VC)
	}
	if obj.receiverVcHolder == nil {
		obj.receiverVcHolder = &ultraEthernetMetricsRequestReceiverVc{obj: obj.obj.ReceiverVc}
	}
	return obj.receiverVcHolder
}

// description is TBD
// ReceiverVc returns a UltraEthernetMetricsRequestReceiverVc
func (obj *ultraEthernetMetricsRequest) HasReceiverVc() bool {
	return obj.obj.ReceiverVc != nil
}

// description is TBD
// SetReceiverVc sets the UltraEthernetMetricsRequestReceiverVc value in the UltraEthernetMetricsRequest object
func (obj *ultraEthernetMetricsRequest) SetReceiverVc(value UltraEthernetMetricsRequestReceiverVc) UltraEthernetMetricsRequest {
	obj.setChoice(UltraEthernetMetricsRequestChoice.RECEIVER_VC)
	obj.receiverVcHolder = nil
	obj.obj.ReceiverVc = value.msg()

	return obj
}

// description is TBD
// Impairment returns a UltraEthernetMetricsRequestImpairment
func (obj *ultraEthernetMetricsRequest) Impairment() UltraEthernetMetricsRequestImpairment {
	if obj.obj.Impairment == nil {
		obj.setChoice(UltraEthernetMetricsRequestChoice.IMPAIRMENT)
	}
	if obj.impairmentHolder == nil {
		obj.impairmentHolder = &ultraEthernetMetricsRequestImpairment{obj: obj.obj.Impairment}
	}
	return obj.impairmentHolder
}

// description is TBD
// Impairment returns a UltraEthernetMetricsRequestImpairment
func (obj *ultraEthernetMetricsRequest) HasImpairment() bool {
	return obj.obj.Impairment != nil
}

// description is TBD
// SetImpairment sets the UltraEthernetMetricsRequestImpairment value in the UltraEthernetMetricsRequest object
func (obj *ultraEthernetMetricsRequest) SetImpairment(value UltraEthernetMetricsRequestImpairment) UltraEthernetMetricsRequest {
	obj.setChoice(UltraEthernetMetricsRequestChoice.IMPAIRMENT)
	obj.impairmentHolder = nil
	obj.obj.Impairment = value.msg()

	return obj
}

func (obj *ultraEthernetMetricsRequest) validateObj(vObj *validation, set_default bool) {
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

func (obj *ultraEthernetMetricsRequest) setDefault() {
	var choices_set int = 0
	var choice UltraEthernetMetricsRequestChoiceEnum

	if obj.obj.LlrCbfc != nil {
		choices_set += 1
		choice = UltraEthernetMetricsRequestChoice.LLR_CBFC
	}

	if obj.obj.SenderVc != nil {
		choices_set += 1
		choice = UltraEthernetMetricsRequestChoice.SENDER_VC
	}

	if obj.obj.ReceiverVc != nil {
		choices_set += 1
		choice = UltraEthernetMetricsRequestChoice.RECEIVER_VC
	}

	if obj.obj.Impairment != nil {
		choices_set += 1
		choice = UltraEthernetMetricsRequestChoice.IMPAIRMENT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(UltraEthernetMetricsRequestChoice.LLR_CBFC)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in UltraEthernetMetricsRequest")
			}
		} else {
			intVal := otg.UltraEthernetMetricsRequest_Choice_Enum_value[string(choice)]
			enumValue := otg.UltraEthernetMetricsRequest_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
