package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** FlowCfmExperimentalData *****
type flowCfmExperimentalData struct {
	validation
	obj          *otg.FlowCfmExperimentalData
	marshaller   marshalFlowCfmExperimentalData
	unMarshaller unMarshalFlowCfmExperimentalData
	tlvsHolder   FlowCfmExperimentalDataFlowCfmTlvsIter
}

func NewFlowCfmExperimentalData() FlowCfmExperimentalData {
	obj := flowCfmExperimentalData{obj: &otg.FlowCfmExperimentalData{}}
	obj.setDefault()
	return &obj
}

func (obj *flowCfmExperimentalData) msg() *otg.FlowCfmExperimentalData {
	return obj.obj
}

func (obj *flowCfmExperimentalData) setMsg(msg *otg.FlowCfmExperimentalData) FlowCfmExperimentalData {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalflowCfmExperimentalData struct {
	obj *flowCfmExperimentalData
}

type marshalFlowCfmExperimentalData interface {
	// ToProto marshals FlowCfmExperimentalData to protobuf object *otg.FlowCfmExperimentalData
	ToProto() (*otg.FlowCfmExperimentalData, error)
	// ToPbText marshals FlowCfmExperimentalData to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals FlowCfmExperimentalData to YAML text
	ToYaml() (string, error)
	// ToJson marshals FlowCfmExperimentalData to JSON text
	ToJson() (string, error)
}

type unMarshalflowCfmExperimentalData struct {
	obj *flowCfmExperimentalData
}

type unMarshalFlowCfmExperimentalData interface {
	// FromProto unmarshals FlowCfmExperimentalData from protobuf object *otg.FlowCfmExperimentalData
	FromProto(msg *otg.FlowCfmExperimentalData) (FlowCfmExperimentalData, error)
	// FromPbText unmarshals FlowCfmExperimentalData from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals FlowCfmExperimentalData from YAML text
	FromYaml(value string) error
	// FromJson unmarshals FlowCfmExperimentalData from JSON text
	FromJson(value string) error
}

func (obj *flowCfmExperimentalData) Marshal() marshalFlowCfmExperimentalData {
	if obj.marshaller == nil {
		obj.marshaller = &marshalflowCfmExperimentalData{obj: obj}
	}
	return obj.marshaller
}

func (obj *flowCfmExperimentalData) Unmarshal() unMarshalFlowCfmExperimentalData {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalflowCfmExperimentalData{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalflowCfmExperimentalData) ToProto() (*otg.FlowCfmExperimentalData, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalflowCfmExperimentalData) FromProto(msg *otg.FlowCfmExperimentalData) (FlowCfmExperimentalData, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalflowCfmExperimentalData) ToPbText() (string, error) {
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

func (m *unMarshalflowCfmExperimentalData) FromPbText(value string) error {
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

func (m *marshalflowCfmExperimentalData) ToYaml() (string, error) {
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

func (m *unMarshalflowCfmExperimentalData) FromYaml(value string) error {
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

func (m *marshalflowCfmExperimentalData) ToJson() (string, error) {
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

func (m *unMarshalflowCfmExperimentalData) FromJson(value string) error {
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

func (obj *flowCfmExperimentalData) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *flowCfmExperimentalData) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *flowCfmExperimentalData) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *flowCfmExperimentalData) Clone() (FlowCfmExperimentalData, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewFlowCfmExperimentalData()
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

func (obj *flowCfmExperimentalData) setNil() {
	obj.tlvsHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// FlowCfmExperimentalData is content of the experimental PDU body after the Sub-OpCode: the EXM / EXR Data of ITU-T G.8013/Y.1731 clauses 9.17.1 and 9.18.1, whose format and length are defined by the organization identified by the OUI and need not be TLV-encoded. Choose raw_data for octets that are not TLV-encoded, or tlvs for one or more TLVs. The implementation derives the TLV Offset in the CFM common header from the choice: 4 plus the number of raw_data octets, or 4 when TLVs start directly after the Sub-OpCode.
type FlowCfmExperimentalData interface {
	Validation
	// msg marshals FlowCfmExperimentalData to protobuf object *otg.FlowCfmExperimentalData
	// and doesn't set defaults
	msg() *otg.FlowCfmExperimentalData
	// setMsg unmarshals FlowCfmExperimentalData from protobuf object *otg.FlowCfmExperimentalData
	// and doesn't set defaults
	setMsg(*otg.FlowCfmExperimentalData) FlowCfmExperimentalData
	// provides marshal interface
	Marshal() marshalFlowCfmExperimentalData
	// provides unmarshal interface
	Unmarshal() unMarshalFlowCfmExperimentalData
	// validate validates FlowCfmExperimentalData
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (FlowCfmExperimentalData, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns FlowCfmExperimentalDataChoiceEnum, set in FlowCfmExperimentalData
	Choice() FlowCfmExperimentalDataChoiceEnum
	// setChoice assigns FlowCfmExperimentalDataChoiceEnum provided by user to FlowCfmExperimentalData
	setChoice(value FlowCfmExperimentalDataChoiceEnum) FlowCfmExperimentalData
	// HasChoice checks if Choice has been set in FlowCfmExperimentalData
	HasChoice() bool
	// RawData returns string, set in FlowCfmExperimentalData.
	RawData() string
	// SetRawData assigns string provided by user to FlowCfmExperimentalData
	SetRawData(value string) FlowCfmExperimentalData
	// HasRawData checks if RawData has been set in FlowCfmExperimentalData
	HasRawData() bool
	// Tlvs returns FlowCfmExperimentalDataFlowCfmTlvsIterIter, set in FlowCfmExperimentalData
	Tlvs() FlowCfmExperimentalDataFlowCfmTlvsIter
	setNil()
}

type FlowCfmExperimentalDataChoiceEnum string

// Enum of Choice on FlowCfmExperimentalData
var FlowCfmExperimentalDataChoice = struct {
	RAW_DATA FlowCfmExperimentalDataChoiceEnum
	TLVS     FlowCfmExperimentalDataChoiceEnum
}{
	RAW_DATA: FlowCfmExperimentalDataChoiceEnum("raw_data"),
	TLVS:     FlowCfmExperimentalDataChoiceEnum("tlvs"),
}

func (obj *flowCfmExperimentalData) Choice() FlowCfmExperimentalDataChoiceEnum {
	return FlowCfmExperimentalDataChoiceEnum(obj.obj.Choice.Enum().String())
}

// description is TBD
// Choice returns a string
func (obj *flowCfmExperimentalData) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *flowCfmExperimentalData) setChoice(value FlowCfmExperimentalDataChoiceEnum) FlowCfmExperimentalData {
	intValue, ok := otg.FlowCfmExperimentalData_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on FlowCfmExperimentalDataChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.FlowCfmExperimentalData_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Tlvs = nil
	obj.tlvsHolder = nil
	obj.obj.RawData = nil

	if value == FlowCfmExperimentalDataChoice.RAW_DATA {
		defaultValue := ""
		obj.obj.RawData = &defaultValue
	}

	if value == FlowCfmExperimentalDataChoice.TLVS {
		obj.obj.Tlvs = []*otg.FlowCfmTlvs{}
	}

	return obj
}

// Raw data octets placed between the Sub-OpCode and the End TLV, not TLV-encoded. Hex string: two characters per octet, even length, no spaces or colons, case-insensitive. The implementation sets the TLV Offset to 4 plus the number of octets here, and the offset is one octet, so at most 251 octets may be configured. When empty, no data octets are sent and the TLV Offset is 4.
// RawData returns a string
func (obj *flowCfmExperimentalData) RawData() string {

	if obj.obj.RawData == nil {
		obj.setChoice(FlowCfmExperimentalDataChoice.RAW_DATA)
	}

	return *obj.obj.RawData

}

// Raw data octets placed between the Sub-OpCode and the End TLV, not TLV-encoded. Hex string: two characters per octet, even length, no spaces or colons, case-insensitive. The implementation sets the TLV Offset to 4 plus the number of octets here, and the offset is one octet, so at most 251 octets may be configured. When empty, no data octets are sent and the TLV Offset is 4.
// RawData returns a string
func (obj *flowCfmExperimentalData) HasRawData() bool {
	return obj.obj.RawData != nil
}

// Raw data octets placed between the Sub-OpCode and the End TLV, not TLV-encoded. Hex string: two characters per octet, even length, no spaces or colons, case-insensitive. The implementation sets the TLV Offset to 4 plus the number of octets here, and the offset is one octet, so at most 251 octets may be configured. When empty, no data octets are sent and the TLV Offset is 4.
// SetRawData sets the string value in the FlowCfmExperimentalData object
func (obj *flowCfmExperimentalData) SetRawData(value string) FlowCfmExperimentalData {
	obj.setChoice(FlowCfmExperimentalDataChoice.RAW_DATA)
	obj.obj.RawData = &value
	return obj
}

// TLVs placed directly after the Sub-OpCode, so the TLV Offset stays 4. Their content and meaning are defined by the organization identified by the OUI. Note the default TLV choice is sender_id, so choose another type explicitly when needed.
// Tlvs returns a []FlowCfmTlvs
func (obj *flowCfmExperimentalData) Tlvs() FlowCfmExperimentalDataFlowCfmTlvsIter {
	if len(obj.obj.Tlvs) == 0 {
		obj.setChoice(FlowCfmExperimentalDataChoice.TLVS)
	}
	if obj.tlvsHolder == nil {
		obj.tlvsHolder = newFlowCfmExperimentalDataFlowCfmTlvsIter(&obj.obj.Tlvs).setMsg(obj)
	}
	return obj.tlvsHolder
}

type flowCfmExperimentalDataFlowCfmTlvsIter struct {
	obj              *flowCfmExperimentalData
	flowCfmTlvsSlice []FlowCfmTlvs
	fieldPtr         *[]*otg.FlowCfmTlvs
}

func newFlowCfmExperimentalDataFlowCfmTlvsIter(ptr *[]*otg.FlowCfmTlvs) FlowCfmExperimentalDataFlowCfmTlvsIter {
	return &flowCfmExperimentalDataFlowCfmTlvsIter{fieldPtr: ptr}
}

type FlowCfmExperimentalDataFlowCfmTlvsIter interface {
	setMsg(*flowCfmExperimentalData) FlowCfmExperimentalDataFlowCfmTlvsIter
	Items() []FlowCfmTlvs
	Add() FlowCfmTlvs
	Append(items ...FlowCfmTlvs) FlowCfmExperimentalDataFlowCfmTlvsIter
	Set(index int, newObj FlowCfmTlvs) FlowCfmExperimentalDataFlowCfmTlvsIter
	Clear() FlowCfmExperimentalDataFlowCfmTlvsIter
	clearHolderSlice() FlowCfmExperimentalDataFlowCfmTlvsIter
	appendHolderSlice(item FlowCfmTlvs) FlowCfmExperimentalDataFlowCfmTlvsIter
}

func (obj *flowCfmExperimentalDataFlowCfmTlvsIter) setMsg(msg *flowCfmExperimentalData) FlowCfmExperimentalDataFlowCfmTlvsIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&flowCfmTlvs{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *flowCfmExperimentalDataFlowCfmTlvsIter) Items() []FlowCfmTlvs {
	return obj.flowCfmTlvsSlice
}

func (obj *flowCfmExperimentalDataFlowCfmTlvsIter) Add() FlowCfmTlvs {
	newObj := &otg.FlowCfmTlvs{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &flowCfmTlvs{obj: newObj}
	newLibObj.setDefault()
	obj.flowCfmTlvsSlice = append(obj.flowCfmTlvsSlice, newLibObj)
	return newLibObj
}

func (obj *flowCfmExperimentalDataFlowCfmTlvsIter) Append(items ...FlowCfmTlvs) FlowCfmExperimentalDataFlowCfmTlvsIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.flowCfmTlvsSlice = append(obj.flowCfmTlvsSlice, item)
	}
	return obj
}

func (obj *flowCfmExperimentalDataFlowCfmTlvsIter) Set(index int, newObj FlowCfmTlvs) FlowCfmExperimentalDataFlowCfmTlvsIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.flowCfmTlvsSlice[index] = newObj
	return obj
}
func (obj *flowCfmExperimentalDataFlowCfmTlvsIter) Clear() FlowCfmExperimentalDataFlowCfmTlvsIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.FlowCfmTlvs{}
		obj.flowCfmTlvsSlice = []FlowCfmTlvs{}
	}
	return obj
}
func (obj *flowCfmExperimentalDataFlowCfmTlvsIter) clearHolderSlice() FlowCfmExperimentalDataFlowCfmTlvsIter {
	if len(obj.flowCfmTlvsSlice) > 0 {
		obj.flowCfmTlvsSlice = []FlowCfmTlvs{}
	}
	return obj
}
func (obj *flowCfmExperimentalDataFlowCfmTlvsIter) appendHolderSlice(item FlowCfmTlvs) FlowCfmExperimentalDataFlowCfmTlvsIter {
	obj.flowCfmTlvsSlice = append(obj.flowCfmTlvsSlice, item)
	return obj
}

func (obj *flowCfmExperimentalData) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.RawData != nil {

		err := obj.validateHex(obj.RawData())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on FlowCfmExperimentalData.RawData"))
		}

	}

	if len(obj.obj.Tlvs) != 0 {

		if set_default {
			obj.Tlvs().clearHolderSlice()
			for _, item := range obj.obj.Tlvs {
				obj.Tlvs().appendHolderSlice(&flowCfmTlvs{obj: item})
			}
		}
		for _, item := range obj.Tlvs().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *flowCfmExperimentalData) setDefault() {
	var choices_set int = 0
	var choice FlowCfmExperimentalDataChoiceEnum

	if obj.obj.RawData != nil {
		choices_set += 1
		choice = FlowCfmExperimentalDataChoice.RAW_DATA
	}

	if len(obj.obj.Tlvs) > 0 {
		choices_set += 1
		choice = FlowCfmExperimentalDataChoice.TLVS
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(FlowCfmExperimentalDataChoice.RAW_DATA)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in FlowCfmExperimentalData")
			}
		} else {
			intVal := otg.FlowCfmExperimentalData_Choice_Enum_value[string(choice)]
			enumValue := otg.FlowCfmExperimentalData_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
