package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsRankSet *****
type collectiveCommunicationsRankSet struct {
	validation
	obj          *otg.CollectiveCommunicationsRankSet
	marshaller   marshalCollectiveCommunicationsRankSet
	unMarshaller unMarshalCollectiveCommunicationsRankSet
	rangesHolder CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter
}

func NewCollectiveCommunicationsRankSet() CollectiveCommunicationsRankSet {
	obj := collectiveCommunicationsRankSet{obj: &otg.CollectiveCommunicationsRankSet{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsRankSet) msg() *otg.CollectiveCommunicationsRankSet {
	return obj.obj
}

func (obj *collectiveCommunicationsRankSet) setMsg(msg *otg.CollectiveCommunicationsRankSet) CollectiveCommunicationsRankSet {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsRankSet struct {
	obj *collectiveCommunicationsRankSet
}

type marshalCollectiveCommunicationsRankSet interface {
	// ToProto marshals CollectiveCommunicationsRankSet to protobuf object *otg.CollectiveCommunicationsRankSet
	ToProto() (*otg.CollectiveCommunicationsRankSet, error)
	// ToPbText marshals CollectiveCommunicationsRankSet to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsRankSet to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsRankSet to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsRankSet struct {
	obj *collectiveCommunicationsRankSet
}

type unMarshalCollectiveCommunicationsRankSet interface {
	// FromProto unmarshals CollectiveCommunicationsRankSet from protobuf object *otg.CollectiveCommunicationsRankSet
	FromProto(msg *otg.CollectiveCommunicationsRankSet) (CollectiveCommunicationsRankSet, error)
	// FromPbText unmarshals CollectiveCommunicationsRankSet from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsRankSet from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsRankSet from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsRankSet) Marshal() marshalCollectiveCommunicationsRankSet {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsRankSet{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsRankSet) Unmarshal() unMarshalCollectiveCommunicationsRankSet {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsRankSet{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsRankSet) ToProto() (*otg.CollectiveCommunicationsRankSet, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsRankSet) FromProto(msg *otg.CollectiveCommunicationsRankSet) (CollectiveCommunicationsRankSet, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsRankSet) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsRankSet) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsRankSet) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsRankSet) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsRankSet) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsRankSet) FromJson(value string) error {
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

func (obj *collectiveCommunicationsRankSet) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsRankSet) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsRankSet) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsRankSet) Clone() (CollectiveCommunicationsRankSet, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsRankSet()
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

func (obj *collectiveCommunicationsRankSet) setNil() {
	obj.rangesHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsRankSet is a set of ranks that form a communication group.
// The order in which the ranks are supplied is significant and may be used by the implementation to inform the way in which flows are created for e.g. ring and tree-based collective operations.
// If an implementation does not support a specific order but rather requires the ranks to be sorted, it can reject non-sorted rank sets with an error.
type CollectiveCommunicationsRankSet interface {
	Validation
	// msg marshals CollectiveCommunicationsRankSet to protobuf object *otg.CollectiveCommunicationsRankSet
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsRankSet
	// setMsg unmarshals CollectiveCommunicationsRankSet from protobuf object *otg.CollectiveCommunicationsRankSet
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsRankSet) CollectiveCommunicationsRankSet
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsRankSet
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsRankSet
	// validate validates CollectiveCommunicationsRankSet
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsRankSet, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsRankSetChoiceEnum, set in CollectiveCommunicationsRankSet
	Choice() CollectiveCommunicationsRankSetChoiceEnum
	// setChoice assigns CollectiveCommunicationsRankSetChoiceEnum provided by user to CollectiveCommunicationsRankSet
	setChoice(value CollectiveCommunicationsRankSetChoiceEnum) CollectiveCommunicationsRankSet
	// List returns []uint32, set in CollectiveCommunicationsRankSet.
	List() []uint32
	// SetList assigns []uint32 provided by user to CollectiveCommunicationsRankSet
	SetList(value []uint32) CollectiveCommunicationsRankSet
	// Ranges returns CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIterIter, set in CollectiveCommunicationsRankSet
	Ranges() CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter
	setNil()
}

type CollectiveCommunicationsRankSetChoiceEnum string

// Enum of Choice on CollectiveCommunicationsRankSet
var CollectiveCommunicationsRankSetChoice = struct {
	LIST   CollectiveCommunicationsRankSetChoiceEnum
	RANGES CollectiveCommunicationsRankSetChoiceEnum
}{
	LIST:   CollectiveCommunicationsRankSetChoiceEnum("list"),
	RANGES: CollectiveCommunicationsRankSetChoiceEnum("ranges"),
}

func (obj *collectiveCommunicationsRankSet) Choice() CollectiveCommunicationsRankSetChoiceEnum {
	return CollectiveCommunicationsRankSetChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *collectiveCommunicationsRankSet) setChoice(value CollectiveCommunicationsRankSetChoiceEnum) CollectiveCommunicationsRankSet {
	intValue, ok := otg.CollectiveCommunicationsRankSet_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsRankSetChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsRankSet_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Ranges = nil
	obj.rangesHolder = nil
	obj.obj.List = nil

	if value == CollectiveCommunicationsRankSetChoice.RANGES {
		obj.obj.Ranges = []*otg.CollectiveCommunicationsRankRange{}
	}

	return obj
}

// A list of distinct ranks.
// List returns a []uint32
func (obj *collectiveCommunicationsRankSet) List() []uint32 {
	if obj.obj.List == nil {

		obj.setChoice(CollectiveCommunicationsRankSetChoice.LIST)

	}
	return obj.obj.List
}

// A list of distinct ranks.
// SetList sets the []uint32 value in the CollectiveCommunicationsRankSet object
func (obj *collectiveCommunicationsRankSet) SetList(value []uint32) CollectiveCommunicationsRankSet {
	obj.setChoice(CollectiveCommunicationsRankSetChoice.LIST)
	if obj.obj.List == nil {
		obj.obj.List = make([]uint32, 0)
	}
	obj.obj.List = value

	return obj
}

// A collection of non-overlapping rank ranges.
// Ranges returns a []CollectiveCommunicationsRankRange
func (obj *collectiveCommunicationsRankSet) Ranges() CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter {
	if len(obj.obj.Ranges) == 0 {
		obj.setChoice(CollectiveCommunicationsRankSetChoice.RANGES)
	}
	if obj.rangesHolder == nil {
		obj.rangesHolder = newCollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter(&obj.obj.Ranges).setMsg(obj)
	}
	return obj.rangesHolder
}

type collectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter struct {
	obj                                    *collectiveCommunicationsRankSet
	collectiveCommunicationsRankRangeSlice []CollectiveCommunicationsRankRange
	fieldPtr                               *[]*otg.CollectiveCommunicationsRankRange
}

func newCollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter(ptr *[]*otg.CollectiveCommunicationsRankRange) CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter {
	return &collectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter{fieldPtr: ptr}
}

type CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter interface {
	setMsg(*collectiveCommunicationsRankSet) CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter
	Items() []CollectiveCommunicationsRankRange
	Add() CollectiveCommunicationsRankRange
	Append(items ...CollectiveCommunicationsRankRange) CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter
	Set(index int, newObj CollectiveCommunicationsRankRange) CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter
	Clear() CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter
	clearHolderSlice() CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter
	appendHolderSlice(item CollectiveCommunicationsRankRange) CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter
}

func (obj *collectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter) setMsg(msg *collectiveCommunicationsRankSet) CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsRankRange{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter) Items() []CollectiveCommunicationsRankRange {
	return obj.collectiveCommunicationsRankRangeSlice
}

func (obj *collectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter) Add() CollectiveCommunicationsRankRange {
	newObj := &otg.CollectiveCommunicationsRankRange{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsRankRange{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsRankRangeSlice = append(obj.collectiveCommunicationsRankRangeSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter) Append(items ...CollectiveCommunicationsRankRange) CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsRankRangeSlice = append(obj.collectiveCommunicationsRankRangeSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter) Set(index int, newObj CollectiveCommunicationsRankRange) CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsRankRangeSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter) Clear() CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsRankRange{}
		obj.collectiveCommunicationsRankRangeSlice = []CollectiveCommunicationsRankRange{}
	}
	return obj
}
func (obj *collectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter) clearHolderSlice() CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter {
	if len(obj.collectiveCommunicationsRankRangeSlice) > 0 {
		obj.collectiveCommunicationsRankRangeSlice = []CollectiveCommunicationsRankRange{}
	}
	return obj
}
func (obj *collectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter) appendHolderSlice(item CollectiveCommunicationsRankRange) CollectiveCommunicationsRankSetCollectiveCommunicationsRankRangeIter {
	obj.collectiveCommunicationsRankRangeSlice = append(obj.collectiveCommunicationsRankRangeSlice, item)
	return obj
}

func (obj *collectiveCommunicationsRankSet) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsRankSet")
	}

	if len(obj.obj.Ranges) != 0 {

		if set_default {
			obj.Ranges().clearHolderSlice()
			for _, item := range obj.obj.Ranges {
				obj.Ranges().appendHolderSlice(&collectiveCommunicationsRankRange{obj: item})
			}
		}
		for _, item := range obj.Ranges().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *collectiveCommunicationsRankSet) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsRankSetChoiceEnum

	if len(obj.obj.List) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsRankSetChoice.LIST
	}

	if len(obj.obj.Ranges) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsRankSetChoice.RANGES
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsRankSet")
			}
		} else {
			intVal := otg.CollectiveCommunicationsRankSet_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsRankSet_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
