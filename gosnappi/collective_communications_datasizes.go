package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsDatasizes *****
type collectiveCommunicationsDatasizes struct {
	validation
	obj              *otg.CollectiveCommunicationsDatasizes
	marshaller       marshalCollectiveCommunicationsDatasizes
	unMarshaller     unMarshalCollectiveCommunicationsDatasizes
	multiplierHolder CollectiveCommunicationsDatasize
	listHolder       CollectiveCommunicationsDatasizeList
}

func NewCollectiveCommunicationsDatasizes() CollectiveCommunicationsDatasizes {
	obj := collectiveCommunicationsDatasizes{obj: &otg.CollectiveCommunicationsDatasizes{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsDatasizes) msg() *otg.CollectiveCommunicationsDatasizes {
	return obj.obj
}

func (obj *collectiveCommunicationsDatasizes) setMsg(msg *otg.CollectiveCommunicationsDatasizes) CollectiveCommunicationsDatasizes {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsDatasizes struct {
	obj *collectiveCommunicationsDatasizes
}

type marshalCollectiveCommunicationsDatasizes interface {
	// ToProto marshals CollectiveCommunicationsDatasizes to protobuf object *otg.CollectiveCommunicationsDatasizes
	ToProto() (*otg.CollectiveCommunicationsDatasizes, error)
	// ToPbText marshals CollectiveCommunicationsDatasizes to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsDatasizes to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsDatasizes to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsDatasizes struct {
	obj *collectiveCommunicationsDatasizes
}

type unMarshalCollectiveCommunicationsDatasizes interface {
	// FromProto unmarshals CollectiveCommunicationsDatasizes from protobuf object *otg.CollectiveCommunicationsDatasizes
	FromProto(msg *otg.CollectiveCommunicationsDatasizes) (CollectiveCommunicationsDatasizes, error)
	// FromPbText unmarshals CollectiveCommunicationsDatasizes from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsDatasizes from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsDatasizes from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsDatasizes) Marshal() marshalCollectiveCommunicationsDatasizes {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsDatasizes{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsDatasizes) Unmarshal() unMarshalCollectiveCommunicationsDatasizes {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsDatasizes{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsDatasizes) ToProto() (*otg.CollectiveCommunicationsDatasizes, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsDatasizes) FromProto(msg *otg.CollectiveCommunicationsDatasizes) (CollectiveCommunicationsDatasizes, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsDatasizes) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsDatasizes) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsDatasizes) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsDatasizes) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsDatasizes) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsDatasizes) FromJson(value string) error {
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

func (obj *collectiveCommunicationsDatasizes) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsDatasizes) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsDatasizes) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsDatasizes) Clone() (CollectiveCommunicationsDatasizes, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsDatasizes()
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

func (obj *collectiveCommunicationsDatasizes) setNil() {
	obj.multiplierHolder = nil
	obj.listHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsDatasizes is data size specification for each benchmark collective run — either an explicit list of sizes or a multiplier-based range.
type CollectiveCommunicationsDatasizes interface {
	Validation
	// msg marshals CollectiveCommunicationsDatasizes to protobuf object *otg.CollectiveCommunicationsDatasizes
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsDatasizes
	// setMsg unmarshals CollectiveCommunicationsDatasizes from protobuf object *otg.CollectiveCommunicationsDatasizes
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsDatasizes) CollectiveCommunicationsDatasizes
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsDatasizes
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsDatasizes
	// validate validates CollectiveCommunicationsDatasizes
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsDatasizes, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsDatasizesChoiceEnum, set in CollectiveCommunicationsDatasizes
	Choice() CollectiveCommunicationsDatasizesChoiceEnum
	// setChoice assigns CollectiveCommunicationsDatasizesChoiceEnum provided by user to CollectiveCommunicationsDatasizes
	setChoice(value CollectiveCommunicationsDatasizesChoiceEnum) CollectiveCommunicationsDatasizes
	// HasChoice checks if Choice has been set in CollectiveCommunicationsDatasizes
	HasChoice() bool
	// Multiplier returns CollectiveCommunicationsDatasize, set in CollectiveCommunicationsDatasizes.
	// CollectiveCommunicationsDatasize is data size range specification for a collective communications benchmark. Starting at start, each subsequent size is obtained by multiplying by multiplier, continuing until end is reached.
	Multiplier() CollectiveCommunicationsDatasize
	// SetMultiplier assigns CollectiveCommunicationsDatasize provided by user to CollectiveCommunicationsDatasizes.
	// CollectiveCommunicationsDatasize is data size range specification for a collective communications benchmark. Starting at start, each subsequent size is obtained by multiplying by multiplier, continuing until end is reached.
	SetMultiplier(value CollectiveCommunicationsDatasize) CollectiveCommunicationsDatasizes
	// HasMultiplier checks if Multiplier has been set in CollectiveCommunicationsDatasizes
	HasMultiplier() bool
	// List returns CollectiveCommunicationsDatasizeList, set in CollectiveCommunicationsDatasizes.
	// CollectiveCommunicationsDatasizeList is explicit list of data sizes for a collective communications benchmark.
	List() CollectiveCommunicationsDatasizeList
	// SetList assigns CollectiveCommunicationsDatasizeList provided by user to CollectiveCommunicationsDatasizes.
	// CollectiveCommunicationsDatasizeList is explicit list of data sizes for a collective communications benchmark.
	SetList(value CollectiveCommunicationsDatasizeList) CollectiveCommunicationsDatasizes
	// HasList checks if List has been set in CollectiveCommunicationsDatasizes
	HasList() bool
	setNil()
}

type CollectiveCommunicationsDatasizesChoiceEnum string

// Enum of Choice on CollectiveCommunicationsDatasizes
var CollectiveCommunicationsDatasizesChoice = struct {
	MULTIPLIER CollectiveCommunicationsDatasizesChoiceEnum
	LIST       CollectiveCommunicationsDatasizesChoiceEnum
}{
	MULTIPLIER: CollectiveCommunicationsDatasizesChoiceEnum("multiplier"),
	LIST:       CollectiveCommunicationsDatasizesChoiceEnum("list"),
}

func (obj *collectiveCommunicationsDatasizes) Choice() CollectiveCommunicationsDatasizesChoiceEnum {
	return CollectiveCommunicationsDatasizesChoiceEnum(obj.obj.Choice.Enum().String())
}

// Selects the data size specification.
// Choice returns a string
func (obj *collectiveCommunicationsDatasizes) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *collectiveCommunicationsDatasizes) setChoice(value CollectiveCommunicationsDatasizesChoiceEnum) CollectiveCommunicationsDatasizes {
	intValue, ok := otg.CollectiveCommunicationsDatasizes_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsDatasizesChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsDatasizes_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.List = nil
	obj.listHolder = nil
	obj.obj.Multiplier = nil
	obj.multiplierHolder = nil

	if value == CollectiveCommunicationsDatasizesChoice.MULTIPLIER {
		obj.obj.Multiplier = NewCollectiveCommunicationsDatasize().msg()
	}

	if value == CollectiveCommunicationsDatasizesChoice.LIST {
		obj.obj.List = NewCollectiveCommunicationsDatasizeList().msg()
	}

	return obj
}

// Data size range using a multiplier.
// Multiplier returns a CollectiveCommunicationsDatasize
func (obj *collectiveCommunicationsDatasizes) Multiplier() CollectiveCommunicationsDatasize {
	if obj.obj.Multiplier == nil {
		obj.setChoice(CollectiveCommunicationsDatasizesChoice.MULTIPLIER)
	}
	if obj.multiplierHolder == nil {
		obj.multiplierHolder = &collectiveCommunicationsDatasize{obj: obj.obj.Multiplier}
	}
	return obj.multiplierHolder
}

// Data size range using a multiplier.
// Multiplier returns a CollectiveCommunicationsDatasize
func (obj *collectiveCommunicationsDatasizes) HasMultiplier() bool {
	return obj.obj.Multiplier != nil
}

// Data size range using a multiplier.
// SetMultiplier sets the CollectiveCommunicationsDatasize value in the CollectiveCommunicationsDatasizes object
func (obj *collectiveCommunicationsDatasizes) SetMultiplier(value CollectiveCommunicationsDatasize) CollectiveCommunicationsDatasizes {
	obj.setChoice(CollectiveCommunicationsDatasizesChoice.MULTIPLIER)
	obj.multiplierHolder = nil
	obj.obj.Multiplier = value.msg()

	return obj
}

// Explicit list of data sizes.
// List returns a CollectiveCommunicationsDatasizeList
func (obj *collectiveCommunicationsDatasizes) List() CollectiveCommunicationsDatasizeList {
	if obj.obj.List == nil {
		obj.setChoice(CollectiveCommunicationsDatasizesChoice.LIST)
	}
	if obj.listHolder == nil {
		obj.listHolder = &collectiveCommunicationsDatasizeList{obj: obj.obj.List}
	}
	return obj.listHolder
}

// Explicit list of data sizes.
// List returns a CollectiveCommunicationsDatasizeList
func (obj *collectiveCommunicationsDatasizes) HasList() bool {
	return obj.obj.List != nil
}

// Explicit list of data sizes.
// SetList sets the CollectiveCommunicationsDatasizeList value in the CollectiveCommunicationsDatasizes object
func (obj *collectiveCommunicationsDatasizes) SetList(value CollectiveCommunicationsDatasizeList) CollectiveCommunicationsDatasizes {
	obj.setChoice(CollectiveCommunicationsDatasizesChoice.LIST)
	obj.listHolder = nil
	obj.obj.List = value.msg()

	return obj
}

func (obj *collectiveCommunicationsDatasizes) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Multiplier != nil {

		obj.Multiplier().validateObj(vObj, set_default)
	}

	if obj.obj.List != nil {

		obj.List().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsDatasizes) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsDatasizesChoiceEnum

	if obj.obj.Multiplier != nil {
		choices_set += 1
		choice = CollectiveCommunicationsDatasizesChoice.MULTIPLIER
	}

	if obj.obj.List != nil {
		choices_set += 1
		choice = CollectiveCommunicationsDatasizesChoice.LIST
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(CollectiveCommunicationsDatasizesChoice.LIST)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsDatasizes")
			}
		} else {
			intVal := otg.CollectiveCommunicationsDatasizes_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsDatasizes_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
