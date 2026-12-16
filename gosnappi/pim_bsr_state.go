package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimBsrState *****
type pimBsrState struct {
	validation
	obj          *otg.PimBsrState
	marshaller   marshalPimBsrState
	unMarshaller unMarshalPimBsrState
}

func NewPimBsrState() PimBsrState {
	obj := pimBsrState{obj: &otg.PimBsrState{}}
	obj.setDefault()
	return &obj
}

func (obj *pimBsrState) msg() *otg.PimBsrState {
	return obj.obj
}

func (obj *pimBsrState) setMsg(msg *otg.PimBsrState) PimBsrState {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimBsrState struct {
	obj *pimBsrState
}

type marshalPimBsrState interface {
	// ToProto marshals PimBsrState to protobuf object *otg.PimBsrState
	ToProto() (*otg.PimBsrState, error)
	// ToPbText marshals PimBsrState to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimBsrState to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimBsrState to JSON text
	ToJson() (string, error)
}

type unMarshalpimBsrState struct {
	obj *pimBsrState
}

type unMarshalPimBsrState interface {
	// FromProto unmarshals PimBsrState from protobuf object *otg.PimBsrState
	FromProto(msg *otg.PimBsrState) (PimBsrState, error)
	// FromPbText unmarshals PimBsrState from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimBsrState from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimBsrState from JSON text
	FromJson(value string) error
}

func (obj *pimBsrState) Marshal() marshalPimBsrState {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimBsrState{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimBsrState) Unmarshal() unMarshalPimBsrState {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimBsrState{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimBsrState) ToProto() (*otg.PimBsrState, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimBsrState) FromProto(msg *otg.PimBsrState) (PimBsrState, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimBsrState) ToPbText() (string, error) {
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

func (m *unMarshalpimBsrState) FromPbText(value string) error {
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

func (m *marshalpimBsrState) ToYaml() (string, error) {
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

func (m *unMarshalpimBsrState) FromYaml(value string) error {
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

func (m *marshalpimBsrState) ToJson() (string, error) {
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

func (m *unMarshalpimBsrState) FromJson(value string) error {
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

func (obj *pimBsrState) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimBsrState) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimBsrState) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimBsrState) Clone() (PimBsrState, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimBsrState()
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

// PimBsrState is the bootstrap router state of one PIM interface (RFC 5059 Section 3.1).
type PimBsrState interface {
	Validation
	// msg marshals PimBsrState to protobuf object *otg.PimBsrState
	// and doesn't set defaults
	msg() *otg.PimBsrState
	// setMsg unmarshals PimBsrState from protobuf object *otg.PimBsrState
	// and doesn't set defaults
	setMsg(*otg.PimBsrState) PimBsrState
	// provides marshal interface
	Marshal() marshalPimBsrState
	// provides unmarshal interface
	Unmarshal() unMarshalPimBsrState
	// validate validates PimBsrState
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimBsrState, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// InterfaceName returns string, set in PimBsrState.
	InterfaceName() string
	// SetInterfaceName assigns string provided by user to PimBsrState
	SetInterfaceName(value string) PimBsrState
	// HasInterfaceName checks if InterfaceName has been set in PimBsrState
	HasInterfaceName() bool
	// LocalState returns PimBsrStateLocalStateEnum, set in PimBsrState
	LocalState() PimBsrStateLocalStateEnum
	// SetLocalState assigns PimBsrStateLocalStateEnum provided by user to PimBsrState
	SetLocalState(value PimBsrStateLocalStateEnum) PimBsrState
	// HasLocalState checks if LocalState has been set in PimBsrState
	HasLocalState() bool
	// ElectedBsrAddress returns string, set in PimBsrState.
	ElectedBsrAddress() string
	// SetElectedBsrAddress assigns string provided by user to PimBsrState
	SetElectedBsrAddress(value string) PimBsrState
	// HasElectedBsrAddress checks if ElectedBsrAddress has been set in PimBsrState
	HasElectedBsrAddress() bool
	// ElectedBsrPriority returns uint32, set in PimBsrState.
	ElectedBsrPriority() uint32
	// SetElectedBsrPriority assigns uint32 provided by user to PimBsrState
	SetElectedBsrPriority(value uint32) PimBsrState
	// HasElectedBsrPriority checks if ElectedBsrPriority has been set in PimBsrState
	HasElectedBsrPriority() bool
	// LastBootstrapMessageTime returns uint32, set in PimBsrState.
	LastBootstrapMessageTime() uint32
	// SetLastBootstrapMessageTime assigns uint32 provided by user to PimBsrState
	SetLastBootstrapMessageTime(value uint32) PimBsrState
	// HasLastBootstrapMessageTime checks if LastBootstrapMessageTime has been set in PimBsrState
	HasLastBootstrapMessageTime() bool
}

// The name of the PIM interface.
// InterfaceName returns a string
func (obj *pimBsrState) InterfaceName() string {

	return *obj.obj.InterfaceName

}

// The name of the PIM interface.
// InterfaceName returns a string
func (obj *pimBsrState) HasInterfaceName() bool {
	return obj.obj.InterfaceName != nil
}

// The name of the PIM interface.
// SetInterfaceName sets the string value in the PimBsrState object
func (obj *pimBsrState) SetInterfaceName(value string) PimBsrState {

	obj.obj.InterfaceName = &value
	return obj
}

type PimBsrStateLocalStateEnum string

// Enum of LocalState on PimBsrState
var PimBsrStateLocalState = struct {
	NOT_STARTED PimBsrStateLocalStateEnum
	CANDIDATE   PimBsrStateLocalStateEnum
	PENDING     PimBsrStateLocalStateEnum
	ELECTED     PimBsrStateLocalStateEnum
}{
	NOT_STARTED: PimBsrStateLocalStateEnum("not_started"),
	CANDIDATE:   PimBsrStateLocalStateEnum("candidate"),
	PENDING:     PimBsrStateLocalStateEnum("pending"),
	ELECTED:     PimBsrStateLocalStateEnum("elected"),
}

func (obj *pimBsrState) LocalState() PimBsrStateLocalStateEnum {
	return PimBsrStateLocalStateEnum(obj.obj.LocalState.Enum().String())
}

// The state of this interface in the BSR election. not_started - the interface has no bootstrap object, or the election has not started. candidate - a candidate BSR that is not the elected BSR. pending - a candidate BSR that knows of no preferred BSR and is waiting out BS_Rand_Override before declaring itself elected (RFC 5059 Sections 3.1.1 and 5). elected - the elected BSR.
// LocalState returns a string
func (obj *pimBsrState) HasLocalState() bool {
	return obj.obj.LocalState != nil
}

func (obj *pimBsrState) SetLocalState(value PimBsrStateLocalStateEnum) PimBsrState {
	intValue, ok := otg.PimBsrState_LocalState_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PimBsrStateLocalStateEnum", string(value)))
		return obj
	}
	enumValue := otg.PimBsrState_LocalState_Enum(intValue)
	obj.obj.LocalState = &enumValue

	return obj
}

// The IPv4 or IPv6 address of the elected BSR. It is absent when no BSR is known.
// ElectedBsrAddress returns a string
func (obj *pimBsrState) ElectedBsrAddress() string {

	return *obj.obj.ElectedBsrAddress

}

// The IPv4 or IPv6 address of the elected BSR. It is absent when no BSR is known.
// ElectedBsrAddress returns a string
func (obj *pimBsrState) HasElectedBsrAddress() bool {
	return obj.obj.ElectedBsrAddress != nil
}

// The IPv4 or IPv6 address of the elected BSR. It is absent when no BSR is known.
// SetElectedBsrAddress sets the string value in the PimBsrState object
func (obj *pimBsrState) SetElectedBsrAddress(value string) PimBsrState {

	obj.obj.ElectedBsrAddress = &value
	return obj
}

// The BSR Priority of the elected BSR (RFC 5059 Section 3.1). It is absent when no BSR is known.
// ElectedBsrPriority returns a uint32
func (obj *pimBsrState) ElectedBsrPriority() uint32 {

	return *obj.obj.ElectedBsrPriority

}

// The BSR Priority of the elected BSR (RFC 5059 Section 3.1). It is absent when no BSR is known.
// ElectedBsrPriority returns a uint32
func (obj *pimBsrState) HasElectedBsrPriority() bool {
	return obj.obj.ElectedBsrPriority != nil
}

// The BSR Priority of the elected BSR (RFC 5059 Section 3.1). It is absent when no BSR is known.
// SetElectedBsrPriority sets the uint32 value in the PimBsrState object
func (obj *pimBsrState) SetElectedBsrPriority(value uint32) PimBsrState {

	obj.obj.ElectedBsrPriority = &value
	return obj
}

// The time in seconds since the last Bootstrap message was sent, on the elected BSR, or received (RFC 5059 Sections 3.1.1 and 3.4).
// LastBootstrapMessageTime returns a uint32
func (obj *pimBsrState) LastBootstrapMessageTime() uint32 {

	return *obj.obj.LastBootstrapMessageTime

}

// The time in seconds since the last Bootstrap message was sent, on the elected BSR, or received (RFC 5059 Sections 3.1.1 and 3.4).
// LastBootstrapMessageTime returns a uint32
func (obj *pimBsrState) HasLastBootstrapMessageTime() bool {
	return obj.obj.LastBootstrapMessageTime != nil
}

// The time in seconds since the last Bootstrap message was sent, on the elected BSR, or received (RFC 5059 Sections 3.1.1 and 3.4).
// SetLastBootstrapMessageTime sets the uint32 value in the PimBsrState object
func (obj *pimBsrState) SetLastBootstrapMessageTime(value uint32) PimBsrState {

	obj.obj.LastBootstrapMessageTime = &value
	return obj
}

func (obj *pimBsrState) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.ElectedBsrPriority != nil {

		if *obj.obj.ElectedBsrPriority > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimBsrState.ElectedBsrPriority <= 255 but Got %d", *obj.obj.ElectedBsrPriority))
		}

	}

}

func (obj *pimBsrState) setDefault() {

}
