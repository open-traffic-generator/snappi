package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesRepeatCount *****
type collectiveCommunicationsMixOfCollectivesRepeatCount struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesRepeatCount
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesRepeatCount
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesRepeatCount
}

func NewCollectiveCommunicationsMixOfCollectivesRepeatCount() CollectiveCommunicationsMixOfCollectivesRepeatCount {
	obj := collectiveCommunicationsMixOfCollectivesRepeatCount{obj: &otg.CollectiveCommunicationsMixOfCollectivesRepeatCount{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) msg() *otg.CollectiveCommunicationsMixOfCollectivesRepeatCount {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesRepeatCount) CollectiveCommunicationsMixOfCollectivesRepeatCount {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesRepeatCount struct {
	obj *collectiveCommunicationsMixOfCollectivesRepeatCount
}

type marshalCollectiveCommunicationsMixOfCollectivesRepeatCount interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesRepeatCount to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesRepeatCount
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesRepeatCount, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesRepeatCount to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesRepeatCount to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesRepeatCount to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesRepeatCount struct {
	obj *collectiveCommunicationsMixOfCollectivesRepeatCount
}

type unMarshalCollectiveCommunicationsMixOfCollectivesRepeatCount interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesRepeatCount from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesRepeatCount
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesRepeatCount) (CollectiveCommunicationsMixOfCollectivesRepeatCount, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesRepeatCount from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesRepeatCount from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesRepeatCount from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) Marshal() marshalCollectiveCommunicationsMixOfCollectivesRepeatCount {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesRepeatCount{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesRepeatCount {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesRepeatCount{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesRepeatCount) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesRepeatCount, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesRepeatCount) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesRepeatCount) (CollectiveCommunicationsMixOfCollectivesRepeatCount, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesRepeatCount) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesRepeatCount) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesRepeatCount) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesRepeatCount) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesRepeatCount) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesRepeatCount) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) Clone() (CollectiveCommunicationsMixOfCollectivesRepeatCount, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesRepeatCount()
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

// CollectiveCommunicationsMixOfCollectivesRepeatCount is a description for how many times to execute an operation.
type CollectiveCommunicationsMixOfCollectivesRepeatCount interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesRepeatCount to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesRepeatCount
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesRepeatCount
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesRepeatCount from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesRepeatCount
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesRepeatCount) CollectiveCommunicationsMixOfCollectivesRepeatCount
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesRepeatCount
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesRepeatCount
	// validate validates CollectiveCommunicationsMixOfCollectivesRepeatCount
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesRepeatCount, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsMixOfCollectivesRepeatCountChoiceEnum, set in CollectiveCommunicationsMixOfCollectivesRepeatCount
	Choice() CollectiveCommunicationsMixOfCollectivesRepeatCountChoiceEnum
	// setChoice assigns CollectiveCommunicationsMixOfCollectivesRepeatCountChoiceEnum provided by user to CollectiveCommunicationsMixOfCollectivesRepeatCount
	setChoice(value CollectiveCommunicationsMixOfCollectivesRepeatCountChoiceEnum) CollectiveCommunicationsMixOfCollectivesRepeatCount
	// HasChoice checks if Choice has been set in CollectiveCommunicationsMixOfCollectivesRepeatCount
	HasChoice() bool
	// ExactCount returns uint32, set in CollectiveCommunicationsMixOfCollectivesRepeatCount.
	ExactCount() uint32
	// SetExactCount assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesRepeatCount
	SetExactCount(value uint32) CollectiveCommunicationsMixOfCollectivesRepeatCount
	// HasExactCount checks if ExactCount has been set in CollectiveCommunicationsMixOfCollectivesRepeatCount
	HasExactCount() bool
	// FillTime returns float64, set in CollectiveCommunicationsMixOfCollectivesRepeatCount.
	FillTime() float64
	// SetFillTime assigns float64 provided by user to CollectiveCommunicationsMixOfCollectivesRepeatCount
	SetFillTime(value float64) CollectiveCommunicationsMixOfCollectivesRepeatCount
	// HasFillTime checks if FillTime has been set in CollectiveCommunicationsMixOfCollectivesRepeatCount
	HasFillTime() bool
}

type CollectiveCommunicationsMixOfCollectivesRepeatCountChoiceEnum string

// Enum of Choice on CollectiveCommunicationsMixOfCollectivesRepeatCount
var CollectiveCommunicationsMixOfCollectivesRepeatCountChoice = struct {
	EXACT_COUNT CollectiveCommunicationsMixOfCollectivesRepeatCountChoiceEnum
	FILL_TIME   CollectiveCommunicationsMixOfCollectivesRepeatCountChoiceEnum
}{
	EXACT_COUNT: CollectiveCommunicationsMixOfCollectivesRepeatCountChoiceEnum("exact_count"),
	FILL_TIME:   CollectiveCommunicationsMixOfCollectivesRepeatCountChoiceEnum("fill_time"),
}

func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) Choice() CollectiveCommunicationsMixOfCollectivesRepeatCountChoiceEnum {
	return CollectiveCommunicationsMixOfCollectivesRepeatCountChoiceEnum(obj.obj.Choice.Enum().String())
}

// Selects the way in which the repeat count is specified.
// Choice returns a string
func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) setChoice(value CollectiveCommunicationsMixOfCollectivesRepeatCountChoiceEnum) CollectiveCommunicationsMixOfCollectivesRepeatCount {
	intValue, ok := otg.CollectiveCommunicationsMixOfCollectivesRepeatCount_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsMixOfCollectivesRepeatCountChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsMixOfCollectivesRepeatCount_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.FillTime = nil
	obj.obj.ExactCount = nil

	if value == CollectiveCommunicationsMixOfCollectivesRepeatCountChoice.EXACT_COUNT {
		defaultValue := uint32(1)
		obj.obj.ExactCount = &defaultValue
	}

	if value == CollectiveCommunicationsMixOfCollectivesRepeatCountChoice.FILL_TIME {
		defaultValue := float64(0)
		obj.obj.FillTime = &defaultValue
	}

	return obj
}

// The exact number of repeats
// ExactCount returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) ExactCount() uint32 {

	if obj.obj.ExactCount == nil {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesRepeatCountChoice.EXACT_COUNT)
	}

	return *obj.obj.ExactCount

}

// The exact number of repeats
// ExactCount returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) HasExactCount() bool {
	return obj.obj.ExactCount != nil
}

// The exact number of repeats
// SetExactCount sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesRepeatCount object
func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) SetExactCount(value uint32) CollectiveCommunicationsMixOfCollectivesRepeatCount {
	obj.setChoice(CollectiveCommunicationsMixOfCollectivesRepeatCountChoice.EXACT_COUNT)
	obj.obj.ExactCount = &value
	return obj
}

// The amount of time to fill, in seconds. The total time taken may be slightly longer, to give the last repeat time to finish in full.
// FillTime returns a float64
func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) FillTime() float64 {

	if obj.obj.FillTime == nil {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesRepeatCountChoice.FILL_TIME)
	}

	return *obj.obj.FillTime

}

// The amount of time to fill, in seconds. The total time taken may be slightly longer, to give the last repeat time to finish in full.
// FillTime returns a float64
func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) HasFillTime() bool {
	return obj.obj.FillTime != nil
}

// The amount of time to fill, in seconds. The total time taken may be slightly longer, to give the last repeat time to finish in full.
// SetFillTime sets the float64 value in the CollectiveCommunicationsMixOfCollectivesRepeatCount object
func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) SetFillTime(value float64) CollectiveCommunicationsMixOfCollectivesRepeatCount {
	obj.setChoice(CollectiveCommunicationsMixOfCollectivesRepeatCountChoice.FILL_TIME)
	obj.obj.FillTime = &value
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.ExactCount != nil {

		if *obj.obj.ExactCount < 1 || *obj.obj.ExactCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= CollectiveCommunicationsMixOfCollectivesRepeatCount.ExactCount <= 4294967295 but Got %d", *obj.obj.ExactCount))
		}

	}

	if obj.obj.FillTime != nil {

		if *obj.obj.FillTime < 0 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= CollectiveCommunicationsMixOfCollectivesRepeatCount.FillTime <= max(float64) but Got %f", *obj.obj.FillTime))
		}

	}

}

func (obj *collectiveCommunicationsMixOfCollectivesRepeatCount) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsMixOfCollectivesRepeatCountChoiceEnum

	if obj.obj.ExactCount != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesRepeatCountChoice.EXACT_COUNT
	}

	if obj.obj.FillTime != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesRepeatCountChoice.FILL_TIME
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(CollectiveCommunicationsMixOfCollectivesRepeatCountChoice.EXACT_COUNT)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsMixOfCollectivesRepeatCount")
			}
		} else {
			intVal := otg.CollectiveCommunicationsMixOfCollectivesRepeatCount_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsMixOfCollectivesRepeatCount_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
