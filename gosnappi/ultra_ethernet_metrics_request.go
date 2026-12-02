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
	obj                  *otg.UltraEthernetMetricsRequest
	marshaller           marshalUltraEthernetMetricsRequest
	unMarshaller         unMarshalUltraEthernetMetricsRequest
	llrCbfcStatHolder    UltraEthernetMetricsRequestLlrCbfcStat
	senderVcStatHolder   UltraEthernetMetricsRequestSenderVcStat
	receiverVcStatHolder UltraEthernetMetricsRequestReceiverVcStat
	impairmentStatHolder UltraEthernetMetricsRequestImpairmentStat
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
	obj.llrCbfcStatHolder = nil
	obj.senderVcStatHolder = nil
	obj.receiverVcStatHolder = nil
	obj.impairmentStatHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// UltraEthernetMetricsRequest is the request to retrieve Ultra Ethernet (UE) per port metrics/statistics. A choice selects which statistics set to retrieve: the port level LLR and PHY/CtlOS counters (llr_cbfc_stat), the CBFC sender per virtual channel state (sender_vc_stat), the CBFC receiver per virtual channel state (receiver_vc_stat), or the run state of each impairment (impairment_stat).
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
	// LlrCbfcStat returns UltraEthernetMetricsRequestLlrCbfcStat, set in UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestLlrCbfcStat is request for the port level LLR, CBFC and PHY/CtlOS counters.
	LlrCbfcStat() UltraEthernetMetricsRequestLlrCbfcStat
	// SetLlrCbfcStat assigns UltraEthernetMetricsRequestLlrCbfcStat provided by user to UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestLlrCbfcStat is request for the port level LLR, CBFC and PHY/CtlOS counters.
	SetLlrCbfcStat(value UltraEthernetMetricsRequestLlrCbfcStat) UltraEthernetMetricsRequest
	// HasLlrCbfcStat checks if LlrCbfcStat has been set in UltraEthernetMetricsRequest
	HasLlrCbfcStat() bool
	// SenderVcStat returns UltraEthernetMetricsRequestSenderVcStat, set in UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestSenderVcStat is request for the CBFC sender per virtual channel state.
	SenderVcStat() UltraEthernetMetricsRequestSenderVcStat
	// SetSenderVcStat assigns UltraEthernetMetricsRequestSenderVcStat provided by user to UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestSenderVcStat is request for the CBFC sender per virtual channel state.
	SetSenderVcStat(value UltraEthernetMetricsRequestSenderVcStat) UltraEthernetMetricsRequest
	// HasSenderVcStat checks if SenderVcStat has been set in UltraEthernetMetricsRequest
	HasSenderVcStat() bool
	// ReceiverVcStat returns UltraEthernetMetricsRequestReceiverVcStat, set in UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestReceiverVcStat is request for the CBFC receiver per virtual channel state.
	ReceiverVcStat() UltraEthernetMetricsRequestReceiverVcStat
	// SetReceiverVcStat assigns UltraEthernetMetricsRequestReceiverVcStat provided by user to UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestReceiverVcStat is request for the CBFC receiver per virtual channel state.
	SetReceiverVcStat(value UltraEthernetMetricsRequestReceiverVcStat) UltraEthernetMetricsRequest
	// HasReceiverVcStat checks if ReceiverVcStat has been set in UltraEthernetMetricsRequest
	HasReceiverVcStat() bool
	// ImpairmentStat returns UltraEthernetMetricsRequestImpairmentStat, set in UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestImpairmentStat is request for the run state of each configured Ultra Ethernet impairment.
	ImpairmentStat() UltraEthernetMetricsRequestImpairmentStat
	// SetImpairmentStat assigns UltraEthernetMetricsRequestImpairmentStat provided by user to UltraEthernetMetricsRequest.
	// UltraEthernetMetricsRequestImpairmentStat is request for the run state of each configured Ultra Ethernet impairment.
	SetImpairmentStat(value UltraEthernetMetricsRequestImpairmentStat) UltraEthernetMetricsRequest
	// HasImpairmentStat checks if ImpairmentStat has been set in UltraEthernetMetricsRequest
	HasImpairmentStat() bool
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
	LLR_CBFC_STAT    UltraEthernetMetricsRequestChoiceEnum
	SENDER_VC_STAT   UltraEthernetMetricsRequestChoiceEnum
	RECEIVER_VC_STAT UltraEthernetMetricsRequestChoiceEnum
	IMPAIRMENT_STAT  UltraEthernetMetricsRequestChoiceEnum
}{
	LLR_CBFC_STAT:    UltraEthernetMetricsRequestChoiceEnum("llr_cbfc_stat"),
	SENDER_VC_STAT:   UltraEthernetMetricsRequestChoiceEnum("sender_vc_stat"),
	RECEIVER_VC_STAT: UltraEthernetMetricsRequestChoiceEnum("receiver_vc_stat"),
	IMPAIRMENT_STAT:  UltraEthernetMetricsRequestChoiceEnum("impairment_stat"),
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
	obj.obj.ImpairmentStat = nil
	obj.impairmentStatHolder = nil
	obj.obj.ReceiverVcStat = nil
	obj.receiverVcStatHolder = nil
	obj.obj.SenderVcStat = nil
	obj.senderVcStatHolder = nil
	obj.obj.LlrCbfcStat = nil
	obj.llrCbfcStatHolder = nil

	if value == UltraEthernetMetricsRequestChoice.LLR_CBFC_STAT {
		obj.obj.LlrCbfcStat = NewUltraEthernetMetricsRequestLlrCbfcStat().msg()
	}

	if value == UltraEthernetMetricsRequestChoice.SENDER_VC_STAT {
		obj.obj.SenderVcStat = NewUltraEthernetMetricsRequestSenderVcStat().msg()
	}

	if value == UltraEthernetMetricsRequestChoice.RECEIVER_VC_STAT {
		obj.obj.ReceiverVcStat = NewUltraEthernetMetricsRequestReceiverVcStat().msg()
	}

	if value == UltraEthernetMetricsRequestChoice.IMPAIRMENT_STAT {
		obj.obj.ImpairmentStat = NewUltraEthernetMetricsRequestImpairmentStat().msg()
	}

	return obj
}

// description is TBD
// LlrCbfcStat returns a UltraEthernetMetricsRequestLlrCbfcStat
func (obj *ultraEthernetMetricsRequest) LlrCbfcStat() UltraEthernetMetricsRequestLlrCbfcStat {
	if obj.obj.LlrCbfcStat == nil {
		obj.setChoice(UltraEthernetMetricsRequestChoice.LLR_CBFC_STAT)
	}
	if obj.llrCbfcStatHolder == nil {
		obj.llrCbfcStatHolder = &ultraEthernetMetricsRequestLlrCbfcStat{obj: obj.obj.LlrCbfcStat}
	}
	return obj.llrCbfcStatHolder
}

// description is TBD
// LlrCbfcStat returns a UltraEthernetMetricsRequestLlrCbfcStat
func (obj *ultraEthernetMetricsRequest) HasLlrCbfcStat() bool {
	return obj.obj.LlrCbfcStat != nil
}

// description is TBD
// SetLlrCbfcStat sets the UltraEthernetMetricsRequestLlrCbfcStat value in the UltraEthernetMetricsRequest object
func (obj *ultraEthernetMetricsRequest) SetLlrCbfcStat(value UltraEthernetMetricsRequestLlrCbfcStat) UltraEthernetMetricsRequest {
	obj.setChoice(UltraEthernetMetricsRequestChoice.LLR_CBFC_STAT)
	obj.llrCbfcStatHolder = nil
	obj.obj.LlrCbfcStat = value.msg()

	return obj
}

// description is TBD
// SenderVcStat returns a UltraEthernetMetricsRequestSenderVcStat
func (obj *ultraEthernetMetricsRequest) SenderVcStat() UltraEthernetMetricsRequestSenderVcStat {
	if obj.obj.SenderVcStat == nil {
		obj.setChoice(UltraEthernetMetricsRequestChoice.SENDER_VC_STAT)
	}
	if obj.senderVcStatHolder == nil {
		obj.senderVcStatHolder = &ultraEthernetMetricsRequestSenderVcStat{obj: obj.obj.SenderVcStat}
	}
	return obj.senderVcStatHolder
}

// description is TBD
// SenderVcStat returns a UltraEthernetMetricsRequestSenderVcStat
func (obj *ultraEthernetMetricsRequest) HasSenderVcStat() bool {
	return obj.obj.SenderVcStat != nil
}

// description is TBD
// SetSenderVcStat sets the UltraEthernetMetricsRequestSenderVcStat value in the UltraEthernetMetricsRequest object
func (obj *ultraEthernetMetricsRequest) SetSenderVcStat(value UltraEthernetMetricsRequestSenderVcStat) UltraEthernetMetricsRequest {
	obj.setChoice(UltraEthernetMetricsRequestChoice.SENDER_VC_STAT)
	obj.senderVcStatHolder = nil
	obj.obj.SenderVcStat = value.msg()

	return obj
}

// description is TBD
// ReceiverVcStat returns a UltraEthernetMetricsRequestReceiverVcStat
func (obj *ultraEthernetMetricsRequest) ReceiverVcStat() UltraEthernetMetricsRequestReceiverVcStat {
	if obj.obj.ReceiverVcStat == nil {
		obj.setChoice(UltraEthernetMetricsRequestChoice.RECEIVER_VC_STAT)
	}
	if obj.receiverVcStatHolder == nil {
		obj.receiverVcStatHolder = &ultraEthernetMetricsRequestReceiverVcStat{obj: obj.obj.ReceiverVcStat}
	}
	return obj.receiverVcStatHolder
}

// description is TBD
// ReceiverVcStat returns a UltraEthernetMetricsRequestReceiverVcStat
func (obj *ultraEthernetMetricsRequest) HasReceiverVcStat() bool {
	return obj.obj.ReceiverVcStat != nil
}

// description is TBD
// SetReceiverVcStat sets the UltraEthernetMetricsRequestReceiverVcStat value in the UltraEthernetMetricsRequest object
func (obj *ultraEthernetMetricsRequest) SetReceiverVcStat(value UltraEthernetMetricsRequestReceiverVcStat) UltraEthernetMetricsRequest {
	obj.setChoice(UltraEthernetMetricsRequestChoice.RECEIVER_VC_STAT)
	obj.receiverVcStatHolder = nil
	obj.obj.ReceiverVcStat = value.msg()

	return obj
}

// description is TBD
// ImpairmentStat returns a UltraEthernetMetricsRequestImpairmentStat
func (obj *ultraEthernetMetricsRequest) ImpairmentStat() UltraEthernetMetricsRequestImpairmentStat {
	if obj.obj.ImpairmentStat == nil {
		obj.setChoice(UltraEthernetMetricsRequestChoice.IMPAIRMENT_STAT)
	}
	if obj.impairmentStatHolder == nil {
		obj.impairmentStatHolder = &ultraEthernetMetricsRequestImpairmentStat{obj: obj.obj.ImpairmentStat}
	}
	return obj.impairmentStatHolder
}

// description is TBD
// ImpairmentStat returns a UltraEthernetMetricsRequestImpairmentStat
func (obj *ultraEthernetMetricsRequest) HasImpairmentStat() bool {
	return obj.obj.ImpairmentStat != nil
}

// description is TBD
// SetImpairmentStat sets the UltraEthernetMetricsRequestImpairmentStat value in the UltraEthernetMetricsRequest object
func (obj *ultraEthernetMetricsRequest) SetImpairmentStat(value UltraEthernetMetricsRequestImpairmentStat) UltraEthernetMetricsRequest {
	obj.setChoice(UltraEthernetMetricsRequestChoice.IMPAIRMENT_STAT)
	obj.impairmentStatHolder = nil
	obj.obj.ImpairmentStat = value.msg()

	return obj
}

func (obj *ultraEthernetMetricsRequest) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.LlrCbfcStat != nil {

		obj.LlrCbfcStat().validateObj(vObj, set_default)
	}

	if obj.obj.SenderVcStat != nil {

		obj.SenderVcStat().validateObj(vObj, set_default)
	}

	if obj.obj.ReceiverVcStat != nil {

		obj.ReceiverVcStat().validateObj(vObj, set_default)
	}

	if obj.obj.ImpairmentStat != nil {

		obj.ImpairmentStat().validateObj(vObj, set_default)
	}

}

func (obj *ultraEthernetMetricsRequest) setDefault() {
	var choices_set int = 0
	var choice UltraEthernetMetricsRequestChoiceEnum

	if obj.obj.LlrCbfcStat != nil {
		choices_set += 1
		choice = UltraEthernetMetricsRequestChoice.LLR_CBFC_STAT
	}

	if obj.obj.SenderVcStat != nil {
		choices_set += 1
		choice = UltraEthernetMetricsRequestChoice.SENDER_VC_STAT
	}

	if obj.obj.ReceiverVcStat != nil {
		choices_set += 1
		choice = UltraEthernetMetricsRequestChoice.RECEIVER_VC_STAT
	}

	if obj.obj.ImpairmentStat != nil {
		choices_set += 1
		choice = UltraEthernetMetricsRequestChoice.IMPAIRMENT_STAT
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(UltraEthernetMetricsRequestChoice.LLR_CBFC_STAT)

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
