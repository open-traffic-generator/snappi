package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimGroupRpsState *****
type pimGroupRpsState struct {
	validation
	obj            *otg.PimGroupRpsState
	marshaller     marshalPimGroupRpsState
	unMarshaller   unMarshalPimGroupRpsState
	groupRpsHolder PimGroupRpsStatePimGroupRpStateIter
}

func NewPimGroupRpsState() PimGroupRpsState {
	obj := pimGroupRpsState{obj: &otg.PimGroupRpsState{}}
	obj.setDefault()
	return &obj
}

func (obj *pimGroupRpsState) msg() *otg.PimGroupRpsState {
	return obj.obj
}

func (obj *pimGroupRpsState) setMsg(msg *otg.PimGroupRpsState) PimGroupRpsState {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimGroupRpsState struct {
	obj *pimGroupRpsState
}

type marshalPimGroupRpsState interface {
	// ToProto marshals PimGroupRpsState to protobuf object *otg.PimGroupRpsState
	ToProto() (*otg.PimGroupRpsState, error)
	// ToPbText marshals PimGroupRpsState to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimGroupRpsState to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimGroupRpsState to JSON text
	ToJson() (string, error)
}

type unMarshalpimGroupRpsState struct {
	obj *pimGroupRpsState
}

type unMarshalPimGroupRpsState interface {
	// FromProto unmarshals PimGroupRpsState from protobuf object *otg.PimGroupRpsState
	FromProto(msg *otg.PimGroupRpsState) (PimGroupRpsState, error)
	// FromPbText unmarshals PimGroupRpsState from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimGroupRpsState from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimGroupRpsState from JSON text
	FromJson(value string) error
}

func (obj *pimGroupRpsState) Marshal() marshalPimGroupRpsState {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimGroupRpsState{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimGroupRpsState) Unmarshal() unMarshalPimGroupRpsState {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimGroupRpsState{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimGroupRpsState) ToProto() (*otg.PimGroupRpsState, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimGroupRpsState) FromProto(msg *otg.PimGroupRpsState) (PimGroupRpsState, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimGroupRpsState) ToPbText() (string, error) {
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

func (m *unMarshalpimGroupRpsState) FromPbText(value string) error {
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

func (m *marshalpimGroupRpsState) ToYaml() (string, error) {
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

func (m *unMarshalpimGroupRpsState) FromYaml(value string) error {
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

func (m *marshalpimGroupRpsState) ToJson() (string, error) {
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

func (m *unMarshalpimGroupRpsState) FromJson(value string) error {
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

func (obj *pimGroupRpsState) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimGroupRpsState) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimGroupRpsState) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimGroupRpsState) Clone() (PimGroupRpsState, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimGroupRpsState()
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

func (obj *pimGroupRpsState) setNil() {
	obj.groupRpsHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PimGroupRpsState is the group to RP mappings learned on one PIM interface: from the RP-Set of Bootstrap messages, or, on the elected BSR, from received Candidate-RP-Advertisement messages (RFC 5059 Sections 3.3, 3.6 and 4.1).
type PimGroupRpsState interface {
	Validation
	// msg marshals PimGroupRpsState to protobuf object *otg.PimGroupRpsState
	// and doesn't set defaults
	msg() *otg.PimGroupRpsState
	// setMsg unmarshals PimGroupRpsState from protobuf object *otg.PimGroupRpsState
	// and doesn't set defaults
	setMsg(*otg.PimGroupRpsState) PimGroupRpsState
	// provides marshal interface
	Marshal() marshalPimGroupRpsState
	// provides unmarshal interface
	Unmarshal() unMarshalPimGroupRpsState
	// validate validates PimGroupRpsState
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimGroupRpsState, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// InterfaceName returns string, set in PimGroupRpsState.
	InterfaceName() string
	// SetInterfaceName assigns string provided by user to PimGroupRpsState
	SetInterfaceName(value string) PimGroupRpsState
	// HasInterfaceName checks if InterfaceName has been set in PimGroupRpsState
	HasInterfaceName() bool
	// GroupRps returns PimGroupRpsStatePimGroupRpStateIterIter, set in PimGroupRpsState
	GroupRps() PimGroupRpsStatePimGroupRpStateIter
	setNil()
}

// The name of the PIM interface.
// InterfaceName returns a string
func (obj *pimGroupRpsState) InterfaceName() string {

	return *obj.obj.InterfaceName

}

// The name of the PIM interface.
// InterfaceName returns a string
func (obj *pimGroupRpsState) HasInterfaceName() bool {
	return obj.obj.InterfaceName != nil
}

// The name of the PIM interface.
// SetInterfaceName sets the string value in the PimGroupRpsState object
func (obj *pimGroupRpsState) SetInterfaceName(value string) PimGroupRpsState {

	obj.obj.InterfaceName = &value
	return obj
}

// The learned mappings, one entry per group and RP.
// GroupRps returns a []PimGroupRpState
func (obj *pimGroupRpsState) GroupRps() PimGroupRpsStatePimGroupRpStateIter {
	if len(obj.obj.GroupRps) == 0 {
		obj.obj.GroupRps = []*otg.PimGroupRpState{}
	}
	if obj.groupRpsHolder == nil {
		obj.groupRpsHolder = newPimGroupRpsStatePimGroupRpStateIter(&obj.obj.GroupRps).setMsg(obj)
	}
	return obj.groupRpsHolder
}

type pimGroupRpsStatePimGroupRpStateIter struct {
	obj                  *pimGroupRpsState
	pimGroupRpStateSlice []PimGroupRpState
	fieldPtr             *[]*otg.PimGroupRpState
}

func newPimGroupRpsStatePimGroupRpStateIter(ptr *[]*otg.PimGroupRpState) PimGroupRpsStatePimGroupRpStateIter {
	return &pimGroupRpsStatePimGroupRpStateIter{fieldPtr: ptr}
}

type PimGroupRpsStatePimGroupRpStateIter interface {
	setMsg(*pimGroupRpsState) PimGroupRpsStatePimGroupRpStateIter
	Items() []PimGroupRpState
	Add() PimGroupRpState
	Append(items ...PimGroupRpState) PimGroupRpsStatePimGroupRpStateIter
	Set(index int, newObj PimGroupRpState) PimGroupRpsStatePimGroupRpStateIter
	Clear() PimGroupRpsStatePimGroupRpStateIter
	clearHolderSlice() PimGroupRpsStatePimGroupRpStateIter
	appendHolderSlice(item PimGroupRpState) PimGroupRpsStatePimGroupRpStateIter
}

func (obj *pimGroupRpsStatePimGroupRpStateIter) setMsg(msg *pimGroupRpsState) PimGroupRpsStatePimGroupRpStateIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&pimGroupRpState{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *pimGroupRpsStatePimGroupRpStateIter) Items() []PimGroupRpState {
	return obj.pimGroupRpStateSlice
}

func (obj *pimGroupRpsStatePimGroupRpStateIter) Add() PimGroupRpState {
	newObj := &otg.PimGroupRpState{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &pimGroupRpState{obj: newObj}
	newLibObj.setDefault()
	obj.pimGroupRpStateSlice = append(obj.pimGroupRpStateSlice, newLibObj)
	return newLibObj
}

func (obj *pimGroupRpsStatePimGroupRpStateIter) Append(items ...PimGroupRpState) PimGroupRpsStatePimGroupRpStateIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.pimGroupRpStateSlice = append(obj.pimGroupRpStateSlice, item)
	}
	return obj
}

func (obj *pimGroupRpsStatePimGroupRpStateIter) Set(index int, newObj PimGroupRpState) PimGroupRpsStatePimGroupRpStateIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.pimGroupRpStateSlice[index] = newObj
	return obj
}
func (obj *pimGroupRpsStatePimGroupRpStateIter) Clear() PimGroupRpsStatePimGroupRpStateIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.PimGroupRpState{}
		obj.pimGroupRpStateSlice = []PimGroupRpState{}
	}
	return obj
}
func (obj *pimGroupRpsStatePimGroupRpStateIter) clearHolderSlice() PimGroupRpsStatePimGroupRpStateIter {
	if len(obj.pimGroupRpStateSlice) > 0 {
		obj.pimGroupRpStateSlice = []PimGroupRpState{}
	}
	return obj
}
func (obj *pimGroupRpsStatePimGroupRpStateIter) appendHolderSlice(item PimGroupRpState) PimGroupRpsStatePimGroupRpStateIter {
	obj.pimGroupRpStateSlice = append(obj.pimGroupRpStateSlice, item)
	return obj
}

func (obj *pimGroupRpsState) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if len(obj.obj.GroupRps) != 0 {

		if set_default {
			obj.GroupRps().clearHolderSlice()
			for _, item := range obj.obj.GroupRps {
				obj.GroupRps().appendHolderSlice(&pimGroupRpState{obj: item})
			}
		}
		for _, item := range obj.GroupRps().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *pimGroupRpsState) setDefault() {

}
