package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsBackgroundTraffic *****
type collectiveCommunicationsBackgroundTraffic struct {
	validation
	obj                      *otg.CollectiveCommunicationsBackgroundTraffic
	marshaller               marshalCollectiveCommunicationsBackgroundTraffic
	unMarshaller             unMarshalCollectiveCommunicationsBackgroundTraffic
	lineRatePercentageHolder CollectiveCommunicationsBackgroundTrafficLineRatePercentage
}

func NewCollectiveCommunicationsBackgroundTraffic() CollectiveCommunicationsBackgroundTraffic {
	obj := collectiveCommunicationsBackgroundTraffic{obj: &otg.CollectiveCommunicationsBackgroundTraffic{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsBackgroundTraffic) msg() *otg.CollectiveCommunicationsBackgroundTraffic {
	return obj.obj
}

func (obj *collectiveCommunicationsBackgroundTraffic) setMsg(msg *otg.CollectiveCommunicationsBackgroundTraffic) CollectiveCommunicationsBackgroundTraffic {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsBackgroundTraffic struct {
	obj *collectiveCommunicationsBackgroundTraffic
}

type marshalCollectiveCommunicationsBackgroundTraffic interface {
	// ToProto marshals CollectiveCommunicationsBackgroundTraffic to protobuf object *otg.CollectiveCommunicationsBackgroundTraffic
	ToProto() (*otg.CollectiveCommunicationsBackgroundTraffic, error)
	// ToPbText marshals CollectiveCommunicationsBackgroundTraffic to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsBackgroundTraffic to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsBackgroundTraffic to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsBackgroundTraffic struct {
	obj *collectiveCommunicationsBackgroundTraffic
}

type unMarshalCollectiveCommunicationsBackgroundTraffic interface {
	// FromProto unmarshals CollectiveCommunicationsBackgroundTraffic from protobuf object *otg.CollectiveCommunicationsBackgroundTraffic
	FromProto(msg *otg.CollectiveCommunicationsBackgroundTraffic) (CollectiveCommunicationsBackgroundTraffic, error)
	// FromPbText unmarshals CollectiveCommunicationsBackgroundTraffic from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsBackgroundTraffic from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsBackgroundTraffic from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsBackgroundTraffic) Marshal() marshalCollectiveCommunicationsBackgroundTraffic {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsBackgroundTraffic{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsBackgroundTraffic) Unmarshal() unMarshalCollectiveCommunicationsBackgroundTraffic {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsBackgroundTraffic{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsBackgroundTraffic) ToProto() (*otg.CollectiveCommunicationsBackgroundTraffic, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsBackgroundTraffic) FromProto(msg *otg.CollectiveCommunicationsBackgroundTraffic) (CollectiveCommunicationsBackgroundTraffic, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsBackgroundTraffic) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsBackgroundTraffic) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsBackgroundTraffic) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsBackgroundTraffic) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsBackgroundTraffic) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsBackgroundTraffic) FromJson(value string) error {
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

func (obj *collectiveCommunicationsBackgroundTraffic) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsBackgroundTraffic) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsBackgroundTraffic) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsBackgroundTraffic) Clone() (CollectiveCommunicationsBackgroundTraffic, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsBackgroundTraffic()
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

func (obj *collectiveCommunicationsBackgroundTraffic) setNil() {
	obj.lineRatePercentageHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsBackgroundTraffic is specification for generating background traffic.
type CollectiveCommunicationsBackgroundTraffic interface {
	Validation
	// msg marshals CollectiveCommunicationsBackgroundTraffic to protobuf object *otg.CollectiveCommunicationsBackgroundTraffic
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsBackgroundTraffic
	// setMsg unmarshals CollectiveCommunicationsBackgroundTraffic from protobuf object *otg.CollectiveCommunicationsBackgroundTraffic
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsBackgroundTraffic) CollectiveCommunicationsBackgroundTraffic
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsBackgroundTraffic
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsBackgroundTraffic
	// validate validates CollectiveCommunicationsBackgroundTraffic
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsBackgroundTraffic, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsBackgroundTrafficChoiceEnum, set in CollectiveCommunicationsBackgroundTraffic
	Choice() CollectiveCommunicationsBackgroundTrafficChoiceEnum
	// setChoice assigns CollectiveCommunicationsBackgroundTrafficChoiceEnum provided by user to CollectiveCommunicationsBackgroundTraffic
	setChoice(value CollectiveCommunicationsBackgroundTrafficChoiceEnum) CollectiveCommunicationsBackgroundTraffic
	// Flows returns []string, set in CollectiveCommunicationsBackgroundTraffic.
	Flows() []string
	// SetFlows assigns []string provided by user to CollectiveCommunicationsBackgroundTraffic
	SetFlows(value []string) CollectiveCommunicationsBackgroundTraffic
	// LineRatePercentage returns CollectiveCommunicationsBackgroundTrafficLineRatePercentage, set in CollectiveCommunicationsBackgroundTraffic.
	// CollectiveCommunicationsBackgroundTrafficLineRatePercentage is specification for generating background traffic such that a given percentage of the line rate is consumed.
	// The server will automatically set up flows timed and sized appropriately to achieve the target line rate usage percentage.
	LineRatePercentage() CollectiveCommunicationsBackgroundTrafficLineRatePercentage
	// SetLineRatePercentage assigns CollectiveCommunicationsBackgroundTrafficLineRatePercentage provided by user to CollectiveCommunicationsBackgroundTraffic.
	// CollectiveCommunicationsBackgroundTrafficLineRatePercentage is specification for generating background traffic such that a given percentage of the line rate is consumed.
	// The server will automatically set up flows timed and sized appropriately to achieve the target line rate usage percentage.
	SetLineRatePercentage(value CollectiveCommunicationsBackgroundTrafficLineRatePercentage) CollectiveCommunicationsBackgroundTraffic
	// HasLineRatePercentage checks if LineRatePercentage has been set in CollectiveCommunicationsBackgroundTraffic
	HasLineRatePercentage() bool
	setNil()
}

type CollectiveCommunicationsBackgroundTrafficChoiceEnum string

// Enum of Choice on CollectiveCommunicationsBackgroundTraffic
var CollectiveCommunicationsBackgroundTrafficChoice = struct {
	FLOWS                CollectiveCommunicationsBackgroundTrafficChoiceEnum
	LINE_RATE_PERCENTAGE CollectiveCommunicationsBackgroundTrafficChoiceEnum
}{
	FLOWS:                CollectiveCommunicationsBackgroundTrafficChoiceEnum("flows"),
	LINE_RATE_PERCENTAGE: CollectiveCommunicationsBackgroundTrafficChoiceEnum("line_rate_percentage"),
}

func (obj *collectiveCommunicationsBackgroundTraffic) Choice() CollectiveCommunicationsBackgroundTrafficChoiceEnum {
	return CollectiveCommunicationsBackgroundTrafficChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *collectiveCommunicationsBackgroundTraffic) setChoice(value CollectiveCommunicationsBackgroundTrafficChoiceEnum) CollectiveCommunicationsBackgroundTraffic {
	intValue, ok := otg.CollectiveCommunicationsBackgroundTraffic_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsBackgroundTrafficChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsBackgroundTraffic_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.LineRatePercentage = nil
	obj.lineRatePercentageHolder = nil
	obj.obj.Flows = nil

	if value == CollectiveCommunicationsBackgroundTrafficChoice.LINE_RATE_PERCENTAGE {
		obj.obj.LineRatePercentage = NewCollectiveCommunicationsBackgroundTrafficLineRatePercentage().msg()
	}

	return obj
}

// The names of the flows (configured in Config.flows) to activate.
//
// x-constraint:
// - /components/schemas/Flow/properties/name
//
// Flows returns a []string
func (obj *collectiveCommunicationsBackgroundTraffic) Flows() []string {
	if obj.obj.Flows == nil {

		obj.setChoice(CollectiveCommunicationsBackgroundTrafficChoice.FLOWS)

	}
	return obj.obj.Flows
}

// The names of the flows (configured in Config.flows) to activate.
//
// x-constraint:
// - /components/schemas/Flow/properties/name
//
// SetFlows sets the []string value in the CollectiveCommunicationsBackgroundTraffic object
func (obj *collectiveCommunicationsBackgroundTraffic) SetFlows(value []string) CollectiveCommunicationsBackgroundTraffic {
	obj.setChoice(CollectiveCommunicationsBackgroundTrafficChoice.FLOWS)
	if obj.obj.Flows == nil {
		obj.obj.Flows = make([]string, 0)
	}
	obj.obj.Flows = value

	return obj
}

// Traffic is generated such that a given percentage of the line rate is consumed.
// LineRatePercentage returns a CollectiveCommunicationsBackgroundTrafficLineRatePercentage
func (obj *collectiveCommunicationsBackgroundTraffic) LineRatePercentage() CollectiveCommunicationsBackgroundTrafficLineRatePercentage {
	if obj.obj.LineRatePercentage == nil {
		obj.setChoice(CollectiveCommunicationsBackgroundTrafficChoice.LINE_RATE_PERCENTAGE)
	}
	if obj.lineRatePercentageHolder == nil {
		obj.lineRatePercentageHolder = &collectiveCommunicationsBackgroundTrafficLineRatePercentage{obj: obj.obj.LineRatePercentage}
	}
	return obj.lineRatePercentageHolder
}

// Traffic is generated such that a given percentage of the line rate is consumed.
// LineRatePercentage returns a CollectiveCommunicationsBackgroundTrafficLineRatePercentage
func (obj *collectiveCommunicationsBackgroundTraffic) HasLineRatePercentage() bool {
	return obj.obj.LineRatePercentage != nil
}

// Traffic is generated such that a given percentage of the line rate is consumed.
// SetLineRatePercentage sets the CollectiveCommunicationsBackgroundTrafficLineRatePercentage value in the CollectiveCommunicationsBackgroundTraffic object
func (obj *collectiveCommunicationsBackgroundTraffic) SetLineRatePercentage(value CollectiveCommunicationsBackgroundTrafficLineRatePercentage) CollectiveCommunicationsBackgroundTraffic {
	obj.setChoice(CollectiveCommunicationsBackgroundTrafficChoice.LINE_RATE_PERCENTAGE)
	obj.lineRatePercentageHolder = nil
	obj.obj.LineRatePercentage = value.msg()

	return obj
}

func (obj *collectiveCommunicationsBackgroundTraffic) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsBackgroundTraffic")
	}

	if obj.obj.LineRatePercentage != nil {

		obj.LineRatePercentage().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsBackgroundTraffic) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsBackgroundTrafficChoiceEnum

	if len(obj.obj.Flows) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsBackgroundTrafficChoice.FLOWS
	}

	if obj.obj.LineRatePercentage != nil {
		choices_set += 1
		choice = CollectiveCommunicationsBackgroundTrafficChoice.LINE_RATE_PERCENTAGE
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsBackgroundTraffic")
			}
		} else {
			intVal := otg.CollectiveCommunicationsBackgroundTraffic_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsBackgroundTraffic_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
