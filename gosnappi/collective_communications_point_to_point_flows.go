package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsPointToPointFlows *****
type collectiveCommunicationsPointToPointFlows struct {
	validation
	obj             *otg.CollectiveCommunicationsPointToPointFlows
	marshaller      marshalCollectiveCommunicationsPointToPointFlows
	unMarshaller    unMarshalCollectiveCommunicationsPointToPointFlows
	endpointsHolder CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter
	autoFillHolder  CollectiveCommunicationsPointToPointFlowsAutoFill
}

func NewCollectiveCommunicationsPointToPointFlows() CollectiveCommunicationsPointToPointFlows {
	obj := collectiveCommunicationsPointToPointFlows{obj: &otg.CollectiveCommunicationsPointToPointFlows{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsPointToPointFlows) msg() *otg.CollectiveCommunicationsPointToPointFlows {
	return obj.obj
}

func (obj *collectiveCommunicationsPointToPointFlows) setMsg(msg *otg.CollectiveCommunicationsPointToPointFlows) CollectiveCommunicationsPointToPointFlows {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsPointToPointFlows struct {
	obj *collectiveCommunicationsPointToPointFlows
}

type marshalCollectiveCommunicationsPointToPointFlows interface {
	// ToProto marshals CollectiveCommunicationsPointToPointFlows to protobuf object *otg.CollectiveCommunicationsPointToPointFlows
	ToProto() (*otg.CollectiveCommunicationsPointToPointFlows, error)
	// ToPbText marshals CollectiveCommunicationsPointToPointFlows to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsPointToPointFlows to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsPointToPointFlows to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsPointToPointFlows struct {
	obj *collectiveCommunicationsPointToPointFlows
}

type unMarshalCollectiveCommunicationsPointToPointFlows interface {
	// FromProto unmarshals CollectiveCommunicationsPointToPointFlows from protobuf object *otg.CollectiveCommunicationsPointToPointFlows
	FromProto(msg *otg.CollectiveCommunicationsPointToPointFlows) (CollectiveCommunicationsPointToPointFlows, error)
	// FromPbText unmarshals CollectiveCommunicationsPointToPointFlows from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsPointToPointFlows from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsPointToPointFlows from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsPointToPointFlows) Marshal() marshalCollectiveCommunicationsPointToPointFlows {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsPointToPointFlows{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsPointToPointFlows) Unmarshal() unMarshalCollectiveCommunicationsPointToPointFlows {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsPointToPointFlows{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsPointToPointFlows) ToProto() (*otg.CollectiveCommunicationsPointToPointFlows, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsPointToPointFlows) FromProto(msg *otg.CollectiveCommunicationsPointToPointFlows) (CollectiveCommunicationsPointToPointFlows, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsPointToPointFlows) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsPointToPointFlows) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsPointToPointFlows) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsPointToPointFlows) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsPointToPointFlows) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsPointToPointFlows) FromJson(value string) error {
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

func (obj *collectiveCommunicationsPointToPointFlows) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsPointToPointFlows) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsPointToPointFlows) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsPointToPointFlows) Clone() (CollectiveCommunicationsPointToPointFlows, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsPointToPointFlows()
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

func (obj *collectiveCommunicationsPointToPointFlows) setNil() {
	obj.endpointsHolder = nil
	obj.autoFillHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsPointToPointFlows is a collection of point-to-point flows, specified either explicitly or implicitly.
type CollectiveCommunicationsPointToPointFlows interface {
	Validation
	// msg marshals CollectiveCommunicationsPointToPointFlows to protobuf object *otg.CollectiveCommunicationsPointToPointFlows
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsPointToPointFlows
	// setMsg unmarshals CollectiveCommunicationsPointToPointFlows from protobuf object *otg.CollectiveCommunicationsPointToPointFlows
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsPointToPointFlows) CollectiveCommunicationsPointToPointFlows
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsPointToPointFlows
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsPointToPointFlows
	// validate validates CollectiveCommunicationsPointToPointFlows
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsPointToPointFlows, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsPointToPointFlowsChoiceEnum, set in CollectiveCommunicationsPointToPointFlows
	Choice() CollectiveCommunicationsPointToPointFlowsChoiceEnum
	// setChoice assigns CollectiveCommunicationsPointToPointFlowsChoiceEnum provided by user to CollectiveCommunicationsPointToPointFlows
	setChoice(value CollectiveCommunicationsPointToPointFlowsChoiceEnum) CollectiveCommunicationsPointToPointFlows
	// Endpoints returns CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIterIter, set in CollectiveCommunicationsPointToPointFlows
	Endpoints() CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter
	// AutoFill returns CollectiveCommunicationsPointToPointFlowsAutoFill, set in CollectiveCommunicationsPointToPointFlows.
	// CollectiveCommunicationsPointToPointFlowsAutoFill is a specification for automatically generating flows between ranks in a given scope.
	AutoFill() CollectiveCommunicationsPointToPointFlowsAutoFill
	// SetAutoFill assigns CollectiveCommunicationsPointToPointFlowsAutoFill provided by user to CollectiveCommunicationsPointToPointFlows.
	// CollectiveCommunicationsPointToPointFlowsAutoFill is a specification for automatically generating flows between ranks in a given scope.
	SetAutoFill(value CollectiveCommunicationsPointToPointFlowsAutoFill) CollectiveCommunicationsPointToPointFlows
	// HasAutoFill checks if AutoFill has been set in CollectiveCommunicationsPointToPointFlows
	HasAutoFill() bool
	setNil()
}

type CollectiveCommunicationsPointToPointFlowsChoiceEnum string

// Enum of Choice on CollectiveCommunicationsPointToPointFlows
var CollectiveCommunicationsPointToPointFlowsChoice = struct {
	ENDPOINTS CollectiveCommunicationsPointToPointFlowsChoiceEnum
	AUTO_FILL CollectiveCommunicationsPointToPointFlowsChoiceEnum
}{
	ENDPOINTS: CollectiveCommunicationsPointToPointFlowsChoiceEnum("endpoints"),
	AUTO_FILL: CollectiveCommunicationsPointToPointFlowsChoiceEnum("auto_fill"),
}

func (obj *collectiveCommunicationsPointToPointFlows) Choice() CollectiveCommunicationsPointToPointFlowsChoiceEnum {
	return CollectiveCommunicationsPointToPointFlowsChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *collectiveCommunicationsPointToPointFlows) setChoice(value CollectiveCommunicationsPointToPointFlowsChoiceEnum) CollectiveCommunicationsPointToPointFlows {
	intValue, ok := otg.CollectiveCommunicationsPointToPointFlows_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsPointToPointFlowsChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsPointToPointFlows_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.AutoFill = nil
	obj.autoFillHolder = nil
	obj.obj.Endpoints = nil
	obj.endpointsHolder = nil

	if value == CollectiveCommunicationsPointToPointFlowsChoice.ENDPOINTS {
		obj.obj.Endpoints = []*otg.CollectiveCommunicationsPointToPointFlow{}
	}

	if value == CollectiveCommunicationsPointToPointFlowsChoice.AUTO_FILL {
		obj.obj.AutoFill = NewCollectiveCommunicationsPointToPointFlowsAutoFill().msg()
	}

	return obj
}

// A list of the sender/receiver rank pairs for each point-to-point flow in the collection.
// Endpoints returns a []CollectiveCommunicationsPointToPointFlow
func (obj *collectiveCommunicationsPointToPointFlows) Endpoints() CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter {
	if len(obj.obj.Endpoints) == 0 {
		obj.setChoice(CollectiveCommunicationsPointToPointFlowsChoice.ENDPOINTS)
	}
	if obj.endpointsHolder == nil {
		obj.endpointsHolder = newCollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter(&obj.obj.Endpoints).setMsg(obj)
	}
	return obj.endpointsHolder
}

type collectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter struct {
	obj                                           *collectiveCommunicationsPointToPointFlows
	collectiveCommunicationsPointToPointFlowSlice []CollectiveCommunicationsPointToPointFlow
	fieldPtr                                      *[]*otg.CollectiveCommunicationsPointToPointFlow
}

func newCollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter(ptr *[]*otg.CollectiveCommunicationsPointToPointFlow) CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter {
	return &collectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter{fieldPtr: ptr}
}

type CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter interface {
	setMsg(*collectiveCommunicationsPointToPointFlows) CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter
	Items() []CollectiveCommunicationsPointToPointFlow
	Add() CollectiveCommunicationsPointToPointFlow
	Append(items ...CollectiveCommunicationsPointToPointFlow) CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter
	Set(index int, newObj CollectiveCommunicationsPointToPointFlow) CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter
	Clear() CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter
	clearHolderSlice() CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter
	appendHolderSlice(item CollectiveCommunicationsPointToPointFlow) CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter
}

func (obj *collectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter) setMsg(msg *collectiveCommunicationsPointToPointFlows) CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsPointToPointFlow{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter) Items() []CollectiveCommunicationsPointToPointFlow {
	return obj.collectiveCommunicationsPointToPointFlowSlice
}

func (obj *collectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter) Add() CollectiveCommunicationsPointToPointFlow {
	newObj := &otg.CollectiveCommunicationsPointToPointFlow{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsPointToPointFlow{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsPointToPointFlowSlice = append(obj.collectiveCommunicationsPointToPointFlowSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter) Append(items ...CollectiveCommunicationsPointToPointFlow) CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsPointToPointFlowSlice = append(obj.collectiveCommunicationsPointToPointFlowSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter) Set(index int, newObj CollectiveCommunicationsPointToPointFlow) CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsPointToPointFlowSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter) Clear() CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsPointToPointFlow{}
		obj.collectiveCommunicationsPointToPointFlowSlice = []CollectiveCommunicationsPointToPointFlow{}
	}
	return obj
}
func (obj *collectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter) clearHolderSlice() CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter {
	if len(obj.collectiveCommunicationsPointToPointFlowSlice) > 0 {
		obj.collectiveCommunicationsPointToPointFlowSlice = []CollectiveCommunicationsPointToPointFlow{}
	}
	return obj
}
func (obj *collectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter) appendHolderSlice(item CollectiveCommunicationsPointToPointFlow) CollectiveCommunicationsPointToPointFlowsCollectiveCommunicationsPointToPointFlowIter {
	obj.collectiveCommunicationsPointToPointFlowSlice = append(obj.collectiveCommunicationsPointToPointFlowSlice, item)
	return obj
}

// A specification for automatically generating flows between ranks in a given scope.
// AutoFill returns a CollectiveCommunicationsPointToPointFlowsAutoFill
func (obj *collectiveCommunicationsPointToPointFlows) AutoFill() CollectiveCommunicationsPointToPointFlowsAutoFill {
	if obj.obj.AutoFill == nil {
		obj.setChoice(CollectiveCommunicationsPointToPointFlowsChoice.AUTO_FILL)
	}
	if obj.autoFillHolder == nil {
		obj.autoFillHolder = &collectiveCommunicationsPointToPointFlowsAutoFill{obj: obj.obj.AutoFill}
	}
	return obj.autoFillHolder
}

// A specification for automatically generating flows between ranks in a given scope.
// AutoFill returns a CollectiveCommunicationsPointToPointFlowsAutoFill
func (obj *collectiveCommunicationsPointToPointFlows) HasAutoFill() bool {
	return obj.obj.AutoFill != nil
}

// A specification for automatically generating flows between ranks in a given scope.
// SetAutoFill sets the CollectiveCommunicationsPointToPointFlowsAutoFill value in the CollectiveCommunicationsPointToPointFlows object
func (obj *collectiveCommunicationsPointToPointFlows) SetAutoFill(value CollectiveCommunicationsPointToPointFlowsAutoFill) CollectiveCommunicationsPointToPointFlows {
	obj.setChoice(CollectiveCommunicationsPointToPointFlowsChoice.AUTO_FILL)
	obj.autoFillHolder = nil
	obj.obj.AutoFill = value.msg()

	return obj
}

func (obj *collectiveCommunicationsPointToPointFlows) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsPointToPointFlows")
	}

	if len(obj.obj.Endpoints) != 0 {

		if set_default {
			obj.Endpoints().clearHolderSlice()
			for _, item := range obj.obj.Endpoints {
				obj.Endpoints().appendHolderSlice(&collectiveCommunicationsPointToPointFlow{obj: item})
			}
		}
		for _, item := range obj.Endpoints().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if obj.obj.AutoFill != nil {

		obj.AutoFill().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsPointToPointFlows) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsPointToPointFlowsChoiceEnum

	if len(obj.obj.Endpoints) > 0 {
		choices_set += 1
		choice = CollectiveCommunicationsPointToPointFlowsChoice.ENDPOINTS
	}

	if obj.obj.AutoFill != nil {
		choices_set += 1
		choice = CollectiveCommunicationsPointToPointFlowsChoice.AUTO_FILL
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsPointToPointFlows")
			}
		} else {
			intVal := otg.CollectiveCommunicationsPointToPointFlows_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsPointToPointFlows_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
