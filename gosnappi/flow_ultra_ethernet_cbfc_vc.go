package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** FlowUltraEthernetCbfcVc *****
type flowUltraEthernetCbfcVc struct {
	validation
	obj          *otg.FlowUltraEthernetCbfcVc
	marshaller   marshalFlowUltraEthernetCbfcVc
	unMarshaller unMarshalFlowUltraEthernetCbfcVc
	manualHolder FlowUltraEthernetCbfcVcManual
}

func NewFlowUltraEthernetCbfcVc() FlowUltraEthernetCbfcVc {
	obj := flowUltraEthernetCbfcVc{obj: &otg.FlowUltraEthernetCbfcVc{}}
	obj.setDefault()
	return &obj
}

func (obj *flowUltraEthernetCbfcVc) msg() *otg.FlowUltraEthernetCbfcVc {
	return obj.obj
}

func (obj *flowUltraEthernetCbfcVc) setMsg(msg *otg.FlowUltraEthernetCbfcVc) FlowUltraEthernetCbfcVc {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalflowUltraEthernetCbfcVc struct {
	obj *flowUltraEthernetCbfcVc
}

type marshalFlowUltraEthernetCbfcVc interface {
	// ToProto marshals FlowUltraEthernetCbfcVc to protobuf object *otg.FlowUltraEthernetCbfcVc
	ToProto() (*otg.FlowUltraEthernetCbfcVc, error)
	// ToPbText marshals FlowUltraEthernetCbfcVc to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals FlowUltraEthernetCbfcVc to YAML text
	ToYaml() (string, error)
	// ToJson marshals FlowUltraEthernetCbfcVc to JSON text
	ToJson() (string, error)
}

type unMarshalflowUltraEthernetCbfcVc struct {
	obj *flowUltraEthernetCbfcVc
}

type unMarshalFlowUltraEthernetCbfcVc interface {
	// FromProto unmarshals FlowUltraEthernetCbfcVc from protobuf object *otg.FlowUltraEthernetCbfcVc
	FromProto(msg *otg.FlowUltraEthernetCbfcVc) (FlowUltraEthernetCbfcVc, error)
	// FromPbText unmarshals FlowUltraEthernetCbfcVc from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals FlowUltraEthernetCbfcVc from YAML text
	FromYaml(value string) error
	// FromJson unmarshals FlowUltraEthernetCbfcVc from JSON text
	FromJson(value string) error
}

func (obj *flowUltraEthernetCbfcVc) Marshal() marshalFlowUltraEthernetCbfcVc {
	if obj.marshaller == nil {
		obj.marshaller = &marshalflowUltraEthernetCbfcVc{obj: obj}
	}
	return obj.marshaller
}

func (obj *flowUltraEthernetCbfcVc) Unmarshal() unMarshalFlowUltraEthernetCbfcVc {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalflowUltraEthernetCbfcVc{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalflowUltraEthernetCbfcVc) ToProto() (*otg.FlowUltraEthernetCbfcVc, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalflowUltraEthernetCbfcVc) FromProto(msg *otg.FlowUltraEthernetCbfcVc) (FlowUltraEthernetCbfcVc, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalflowUltraEthernetCbfcVc) ToPbText() (string, error) {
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

func (m *unMarshalflowUltraEthernetCbfcVc) FromPbText(value string) error {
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

func (m *marshalflowUltraEthernetCbfcVc) ToYaml() (string, error) {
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

func (m *unMarshalflowUltraEthernetCbfcVc) FromYaml(value string) error {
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

func (m *marshalflowUltraEthernetCbfcVc) ToJson() (string, error) {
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

func (m *unMarshalflowUltraEthernetCbfcVc) FromJson(value string) error {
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

func (obj *flowUltraEthernetCbfcVc) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *flowUltraEthernetCbfcVc) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *flowUltraEthernetCbfcVc) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *flowUltraEthernetCbfcVc) Clone() (FlowUltraEthernetCbfcVc, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewFlowUltraEthernetCbfcVc()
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

func (obj *flowUltraEthernetCbfcVc) setNil() {
	obj.manualHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// FlowUltraEthernetCbfcVc is cBFC virtual channel assignment of a flow.
type FlowUltraEthernetCbfcVc interface {
	Validation
	// msg marshals FlowUltraEthernetCbfcVc to protobuf object *otg.FlowUltraEthernetCbfcVc
	// and doesn't set defaults
	msg() *otg.FlowUltraEthernetCbfcVc
	// setMsg unmarshals FlowUltraEthernetCbfcVc from protobuf object *otg.FlowUltraEthernetCbfcVc
	// and doesn't set defaults
	setMsg(*otg.FlowUltraEthernetCbfcVc) FlowUltraEthernetCbfcVc
	// provides marshal interface
	Marshal() marshalFlowUltraEthernetCbfcVc
	// provides unmarshal interface
	Unmarshal() unMarshalFlowUltraEthernetCbfcVc
	// validate validates FlowUltraEthernetCbfcVc
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (FlowUltraEthernetCbfcVc, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns FlowUltraEthernetCbfcVcChoiceEnum, set in FlowUltraEthernetCbfcVc
	Choice() FlowUltraEthernetCbfcVcChoiceEnum
	// setChoice assigns FlowUltraEthernetCbfcVcChoiceEnum provided by user to FlowUltraEthernetCbfcVc
	setChoice(value FlowUltraEthernetCbfcVcChoiceEnum) FlowUltraEthernetCbfcVc
	// HasChoice checks if Choice has been set in FlowUltraEthernetCbfcVc
	HasChoice() bool
	// getter for Auto to set choice.
	Auto()
	// getter for None to set choice.
	None()
	// Manual returns FlowUltraEthernetCbfcVcManual, set in FlowUltraEthernetCbfcVc.
	// FlowUltraEthernetCbfcVcManual is fixed CBFC virtual channel assignment.
	Manual() FlowUltraEthernetCbfcVcManual
	// SetManual assigns FlowUltraEthernetCbfcVcManual provided by user to FlowUltraEthernetCbfcVc.
	// FlowUltraEthernetCbfcVcManual is fixed CBFC virtual channel assignment.
	SetManual(value FlowUltraEthernetCbfcVcManual) FlowUltraEthernetCbfcVc
	// HasManual checks if Manual has been set in FlowUltraEthernetCbfcVc
	HasManual() bool
	setNil()
}

type FlowUltraEthernetCbfcVcChoiceEnum string

// Enum of Choice on FlowUltraEthernetCbfcVc
var FlowUltraEthernetCbfcVcChoice = struct {
	AUTO   FlowUltraEthernetCbfcVcChoiceEnum
	MANUAL FlowUltraEthernetCbfcVcChoiceEnum
	NONE   FlowUltraEthernetCbfcVcChoiceEnum
}{
	AUTO:   FlowUltraEthernetCbfcVcChoiceEnum("auto"),
	MANUAL: FlowUltraEthernetCbfcVcChoiceEnum("manual"),
	NONE:   FlowUltraEthernetCbfcVcChoiceEnum("none"),
}

func (obj *flowUltraEthernetCbfcVc) Choice() FlowUltraEthernetCbfcVcChoiceEnum {
	return FlowUltraEthernetCbfcVcChoiceEnum(obj.obj.Choice.Enum().String())
}

// getter for Auto to set choice
func (obj *flowUltraEthernetCbfcVc) Auto() {
	obj.setChoice(FlowUltraEthernetCbfcVcChoice.AUTO)
}

// getter for None to set choice
func (obj *flowUltraEthernetCbfcVc) None() {
	obj.setChoice(FlowUltraEthernetCbfcVcChoice.NONE)
}

// - auto: the VC is selected from the packet header fields using the CBFC
// sender classifier_precedence and VC mapping, as the specification
// defines.
// - manual: the frames are charged to vc_id regardless of their header
// fields. The receiver still classifies by header, so a vc_id that does
// not match the headers is a negative test.
// - none: the frames bypass CBFC and use no credits.
// Choice returns a string
func (obj *flowUltraEthernetCbfcVc) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *flowUltraEthernetCbfcVc) setChoice(value FlowUltraEthernetCbfcVcChoiceEnum) FlowUltraEthernetCbfcVc {
	intValue, ok := otg.FlowUltraEthernetCbfcVc_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on FlowUltraEthernetCbfcVcChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.FlowUltraEthernetCbfcVc_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Manual = nil
	obj.manualHolder = nil

	if value == FlowUltraEthernetCbfcVcChoice.MANUAL {
		obj.obj.Manual = NewFlowUltraEthernetCbfcVcManual().msg()
	}

	return obj
}

// description is TBD
// Manual returns a FlowUltraEthernetCbfcVcManual
func (obj *flowUltraEthernetCbfcVc) Manual() FlowUltraEthernetCbfcVcManual {
	if obj.obj.Manual == nil {
		obj.setChoice(FlowUltraEthernetCbfcVcChoice.MANUAL)
	}
	if obj.manualHolder == nil {
		obj.manualHolder = &flowUltraEthernetCbfcVcManual{obj: obj.obj.Manual}
	}
	return obj.manualHolder
}

// description is TBD
// Manual returns a FlowUltraEthernetCbfcVcManual
func (obj *flowUltraEthernetCbfcVc) HasManual() bool {
	return obj.obj.Manual != nil
}

// description is TBD
// SetManual sets the FlowUltraEthernetCbfcVcManual value in the FlowUltraEthernetCbfcVc object
func (obj *flowUltraEthernetCbfcVc) SetManual(value FlowUltraEthernetCbfcVcManual) FlowUltraEthernetCbfcVc {
	obj.setChoice(FlowUltraEthernetCbfcVcChoice.MANUAL)
	obj.manualHolder = nil
	obj.obj.Manual = value.msg()

	return obj
}

func (obj *flowUltraEthernetCbfcVc) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Manual != nil {

		obj.Manual().validateObj(vObj, set_default)
	}

}

func (obj *flowUltraEthernetCbfcVc) setDefault() {
	var choices_set int = 0
	var choice FlowUltraEthernetCbfcVcChoiceEnum

	if obj.obj.Manual != nil {
		choices_set += 1
		choice = FlowUltraEthernetCbfcVcChoice.MANUAL
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(FlowUltraEthernetCbfcVcChoice.AUTO)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in FlowUltraEthernetCbfcVc")
			}
		} else {
			intVal := otg.FlowUltraEthernetCbfcVc_Choice_Enum_value[string(choice)]
			enumValue := otg.FlowUltraEthernetCbfcVc_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
