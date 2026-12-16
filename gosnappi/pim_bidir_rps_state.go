package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimBidirRpsState *****
type pimBidirRpsState struct {
	validation
	obj            *otg.PimBidirRpsState
	marshaller     marshalPimBidirRpsState
	unMarshaller   unMarshalPimBidirRpsState
	bidirRpsHolder PimBidirRpsStatePimBidirRpStateIter
}

func NewPimBidirRpsState() PimBidirRpsState {
	obj := pimBidirRpsState{obj: &otg.PimBidirRpsState{}}
	obj.setDefault()
	return &obj
}

func (obj *pimBidirRpsState) msg() *otg.PimBidirRpsState {
	return obj.obj
}

func (obj *pimBidirRpsState) setMsg(msg *otg.PimBidirRpsState) PimBidirRpsState {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimBidirRpsState struct {
	obj *pimBidirRpsState
}

type marshalPimBidirRpsState interface {
	// ToProto marshals PimBidirRpsState to protobuf object *otg.PimBidirRpsState
	ToProto() (*otg.PimBidirRpsState, error)
	// ToPbText marshals PimBidirRpsState to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimBidirRpsState to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimBidirRpsState to JSON text
	ToJson() (string, error)
}

type unMarshalpimBidirRpsState struct {
	obj *pimBidirRpsState
}

type unMarshalPimBidirRpsState interface {
	// FromProto unmarshals PimBidirRpsState from protobuf object *otg.PimBidirRpsState
	FromProto(msg *otg.PimBidirRpsState) (PimBidirRpsState, error)
	// FromPbText unmarshals PimBidirRpsState from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimBidirRpsState from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimBidirRpsState from JSON text
	FromJson(value string) error
}

func (obj *pimBidirRpsState) Marshal() marshalPimBidirRpsState {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimBidirRpsState{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimBidirRpsState) Unmarshal() unMarshalPimBidirRpsState {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimBidirRpsState{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimBidirRpsState) ToProto() (*otg.PimBidirRpsState, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimBidirRpsState) FromProto(msg *otg.PimBidirRpsState) (PimBidirRpsState, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimBidirRpsState) ToPbText() (string, error) {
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

func (m *unMarshalpimBidirRpsState) FromPbText(value string) error {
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

func (m *marshalpimBidirRpsState) ToYaml() (string, error) {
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

func (m *unMarshalpimBidirRpsState) FromYaml(value string) error {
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

func (m *marshalpimBidirRpsState) ToJson() (string, error) {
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

func (m *unMarshalpimBidirRpsState) FromJson(value string) error {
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

func (obj *pimBidirRpsState) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimBidirRpsState) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimBidirRpsState) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimBidirRpsState) Clone() (PimBidirRpsState, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimBidirRpsState()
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

func (obj *pimBidirRpsState) setNil() {
	obj.bidirRpsHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PimBidirRpsState is the Designated Forwarder election result of one PIM interface for each BIDIR RP Address (RFC 5015 Section 3.5).
type PimBidirRpsState interface {
	Validation
	// msg marshals PimBidirRpsState to protobuf object *otg.PimBidirRpsState
	// and doesn't set defaults
	msg() *otg.PimBidirRpsState
	// setMsg unmarshals PimBidirRpsState from protobuf object *otg.PimBidirRpsState
	// and doesn't set defaults
	setMsg(*otg.PimBidirRpsState) PimBidirRpsState
	// provides marshal interface
	Marshal() marshalPimBidirRpsState
	// provides unmarshal interface
	Unmarshal() unMarshalPimBidirRpsState
	// validate validates PimBidirRpsState
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimBidirRpsState, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// InterfaceName returns string, set in PimBidirRpsState.
	InterfaceName() string
	// SetInterfaceName assigns string provided by user to PimBidirRpsState
	SetInterfaceName(value string) PimBidirRpsState
	// HasInterfaceName checks if InterfaceName has been set in PimBidirRpsState
	HasInterfaceName() bool
	// BidirRps returns PimBidirRpsStatePimBidirRpStateIterIter, set in PimBidirRpsState
	BidirRps() PimBidirRpsStatePimBidirRpStateIter
	setNil()
}

// The name of the PIM interface.
// InterfaceName returns a string
func (obj *pimBidirRpsState) InterfaceName() string {

	return *obj.obj.InterfaceName

}

// The name of the PIM interface.
// InterfaceName returns a string
func (obj *pimBidirRpsState) HasInterfaceName() bool {
	return obj.obj.InterfaceName != nil
}

// The name of the PIM interface.
// SetInterfaceName sets the string value in the PimBidirRpsState object
func (obj *pimBidirRpsState) SetInterfaceName(value string) PimBidirRpsState {

	obj.obj.InterfaceName = &value
	return obj
}

// One entry per RP Address.
// BidirRps returns a []PimBidirRpState
func (obj *pimBidirRpsState) BidirRps() PimBidirRpsStatePimBidirRpStateIter {
	if len(obj.obj.BidirRps) == 0 {
		obj.obj.BidirRps = []*otg.PimBidirRpState{}
	}
	if obj.bidirRpsHolder == nil {
		obj.bidirRpsHolder = newPimBidirRpsStatePimBidirRpStateIter(&obj.obj.BidirRps).setMsg(obj)
	}
	return obj.bidirRpsHolder
}

type pimBidirRpsStatePimBidirRpStateIter struct {
	obj                  *pimBidirRpsState
	pimBidirRpStateSlice []PimBidirRpState
	fieldPtr             *[]*otg.PimBidirRpState
}

func newPimBidirRpsStatePimBidirRpStateIter(ptr *[]*otg.PimBidirRpState) PimBidirRpsStatePimBidirRpStateIter {
	return &pimBidirRpsStatePimBidirRpStateIter{fieldPtr: ptr}
}

type PimBidirRpsStatePimBidirRpStateIter interface {
	setMsg(*pimBidirRpsState) PimBidirRpsStatePimBidirRpStateIter
	Items() []PimBidirRpState
	Add() PimBidirRpState
	Append(items ...PimBidirRpState) PimBidirRpsStatePimBidirRpStateIter
	Set(index int, newObj PimBidirRpState) PimBidirRpsStatePimBidirRpStateIter
	Clear() PimBidirRpsStatePimBidirRpStateIter
	clearHolderSlice() PimBidirRpsStatePimBidirRpStateIter
	appendHolderSlice(item PimBidirRpState) PimBidirRpsStatePimBidirRpStateIter
}

func (obj *pimBidirRpsStatePimBidirRpStateIter) setMsg(msg *pimBidirRpsState) PimBidirRpsStatePimBidirRpStateIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&pimBidirRpState{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *pimBidirRpsStatePimBidirRpStateIter) Items() []PimBidirRpState {
	return obj.pimBidirRpStateSlice
}

func (obj *pimBidirRpsStatePimBidirRpStateIter) Add() PimBidirRpState {
	newObj := &otg.PimBidirRpState{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &pimBidirRpState{obj: newObj}
	newLibObj.setDefault()
	obj.pimBidirRpStateSlice = append(obj.pimBidirRpStateSlice, newLibObj)
	return newLibObj
}

func (obj *pimBidirRpsStatePimBidirRpStateIter) Append(items ...PimBidirRpState) PimBidirRpsStatePimBidirRpStateIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.pimBidirRpStateSlice = append(obj.pimBidirRpStateSlice, item)
	}
	return obj
}

func (obj *pimBidirRpsStatePimBidirRpStateIter) Set(index int, newObj PimBidirRpState) PimBidirRpsStatePimBidirRpStateIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.pimBidirRpStateSlice[index] = newObj
	return obj
}
func (obj *pimBidirRpsStatePimBidirRpStateIter) Clear() PimBidirRpsStatePimBidirRpStateIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.PimBidirRpState{}
		obj.pimBidirRpStateSlice = []PimBidirRpState{}
	}
	return obj
}
func (obj *pimBidirRpsStatePimBidirRpStateIter) clearHolderSlice() PimBidirRpsStatePimBidirRpStateIter {
	if len(obj.pimBidirRpStateSlice) > 0 {
		obj.pimBidirRpStateSlice = []PimBidirRpState{}
	}
	return obj
}
func (obj *pimBidirRpsStatePimBidirRpStateIter) appendHolderSlice(item PimBidirRpState) PimBidirRpsStatePimBidirRpStateIter {
	obj.pimBidirRpStateSlice = append(obj.pimBidirRpStateSlice, item)
	return obj
}

func (obj *pimBidirRpsState) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if len(obj.obj.BidirRps) != 0 {

		if set_default {
			obj.BidirRps().clearHolderSlice()
			for _, item := range obj.obj.BidirRps {
				obj.BidirRps().appendHolderSlice(&pimBidirRpState{obj: item})
			}
		}
		for _, item := range obj.BidirRps().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *pimBidirRpsState) setDefault() {

}
