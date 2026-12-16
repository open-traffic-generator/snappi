package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimGroupRpState *****
type pimGroupRpState struct {
	validation
	obj          *otg.PimGroupRpState
	marshaller   marshalPimGroupRpState
	unMarshaller unMarshalPimGroupRpState
}

func NewPimGroupRpState() PimGroupRpState {
	obj := pimGroupRpState{obj: &otg.PimGroupRpState{}}
	obj.setDefault()
	return &obj
}

func (obj *pimGroupRpState) msg() *otg.PimGroupRpState {
	return obj.obj
}

func (obj *pimGroupRpState) setMsg(msg *otg.PimGroupRpState) PimGroupRpState {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimGroupRpState struct {
	obj *pimGroupRpState
}

type marshalPimGroupRpState interface {
	// ToProto marshals PimGroupRpState to protobuf object *otg.PimGroupRpState
	ToProto() (*otg.PimGroupRpState, error)
	// ToPbText marshals PimGroupRpState to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimGroupRpState to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimGroupRpState to JSON text
	ToJson() (string, error)
}

type unMarshalpimGroupRpState struct {
	obj *pimGroupRpState
}

type unMarshalPimGroupRpState interface {
	// FromProto unmarshals PimGroupRpState from protobuf object *otg.PimGroupRpState
	FromProto(msg *otg.PimGroupRpState) (PimGroupRpState, error)
	// FromPbText unmarshals PimGroupRpState from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimGroupRpState from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimGroupRpState from JSON text
	FromJson(value string) error
}

func (obj *pimGroupRpState) Marshal() marshalPimGroupRpState {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimGroupRpState{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimGroupRpState) Unmarshal() unMarshalPimGroupRpState {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimGroupRpState{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimGroupRpState) ToProto() (*otg.PimGroupRpState, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimGroupRpState) FromProto(msg *otg.PimGroupRpState) (PimGroupRpState, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimGroupRpState) ToPbText() (string, error) {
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

func (m *unMarshalpimGroupRpState) FromPbText(value string) error {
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

func (m *marshalpimGroupRpState) ToYaml() (string, error) {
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

func (m *unMarshalpimGroupRpState) FromYaml(value string) error {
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

func (m *marshalpimGroupRpState) ToJson() (string, error) {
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

func (m *unMarshalpimGroupRpState) FromJson(value string) error {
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

func (obj *pimGroupRpState) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimGroupRpState) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimGroupRpState) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimGroupRpState) Clone() (PimGroupRpState, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimGroupRpState()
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

// PimGroupRpState is one learned group to RP mapping.
type PimGroupRpState interface {
	Validation
	// msg marshals PimGroupRpState to protobuf object *otg.PimGroupRpState
	// and doesn't set defaults
	msg() *otg.PimGroupRpState
	// setMsg unmarshals PimGroupRpState from protobuf object *otg.PimGroupRpState
	// and doesn't set defaults
	setMsg(*otg.PimGroupRpState) PimGroupRpState
	// provides marshal interface
	Marshal() marshalPimGroupRpState
	// provides unmarshal interface
	Unmarshal() unMarshalPimGroupRpState
	// validate validates PimGroupRpState
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimGroupRpState, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// GroupAddress returns string, set in PimGroupRpState.
	GroupAddress() string
	// SetGroupAddress assigns string provided by user to PimGroupRpState
	SetGroupAddress(value string) PimGroupRpState
	// HasGroupAddress checks if GroupAddress has been set in PimGroupRpState
	HasGroupAddress() bool
	// RpAddress returns string, set in PimGroupRpState.
	RpAddress() string
	// SetRpAddress assigns string provided by user to PimGroupRpState
	SetRpAddress(value string) PimGroupRpState
	// HasRpAddress checks if RpAddress has been set in PimGroupRpState
	HasRpAddress() bool
	// Priority returns uint32, set in PimGroupRpState.
	Priority() uint32
	// SetPriority assigns uint32 provided by user to PimGroupRpState
	SetPriority(value uint32) PimGroupRpState
	// HasPriority checks if Priority has been set in PimGroupRpState
	HasPriority() bool
	// ExpiryTime returns uint32, set in PimGroupRpState.
	ExpiryTime() uint32
	// SetExpiryTime assigns uint32 provided by user to PimGroupRpState
	SetExpiryTime(value uint32) PimGroupRpState
	// HasExpiryTime checks if ExpiryTime has been set in PimGroupRpState
	HasExpiryTime() bool
	// Selected returns bool, set in PimGroupRpState.
	Selected() bool
	// SetSelected assigns bool provided by user to PimGroupRpState
	SetSelected(value bool) PimGroupRpState
	// HasSelected checks if Selected has been set in PimGroupRpState
	HasSelected() bool
}

// The IPv4 or IPv6 group address of the mapping.
// GroupAddress returns a string
func (obj *pimGroupRpState) GroupAddress() string {

	return *obj.obj.GroupAddress

}

// The IPv4 or IPv6 group address of the mapping.
// GroupAddress returns a string
func (obj *pimGroupRpState) HasGroupAddress() bool {
	return obj.obj.GroupAddress != nil
}

// The IPv4 or IPv6 group address of the mapping.
// SetGroupAddress sets the string value in the PimGroupRpState object
func (obj *pimGroupRpState) SetGroupAddress(value string) PimGroupRpState {

	obj.obj.GroupAddress = &value
	return obj
}

// The IPv4 or IPv6 address of the RP for the group.
// RpAddress returns a string
func (obj *pimGroupRpState) RpAddress() string {

	return *obj.obj.RpAddress

}

// The IPv4 or IPv6 address of the RP for the group.
// RpAddress returns a string
func (obj *pimGroupRpState) HasRpAddress() bool {
	return obj.obj.RpAddress != nil
}

// The IPv4 or IPv6 address of the RP for the group.
// SetRpAddress sets the string value in the PimGroupRpState object
func (obj *pimGroupRpState) SetRpAddress(value string) PimGroupRpState {

	obj.obj.RpAddress = &value
	return obj
}

// The RP Priority of the RP for the group (RFC 5059 Section 4.2). A lower value is a higher priority.
// Priority returns a uint32
func (obj *pimGroupRpState) Priority() uint32 {

	return *obj.obj.Priority

}

// The RP Priority of the RP for the group (RFC 5059 Section 4.2). A lower value is a higher priority.
// Priority returns a uint32
func (obj *pimGroupRpState) HasPriority() bool {
	return obj.obj.Priority != nil
}

// The RP Priority of the RP for the group (RFC 5059 Section 4.2). A lower value is a higher priority.
// SetPriority sets the uint32 value in the PimGroupRpState object
func (obj *pimGroupRpState) SetPriority(value uint32) PimGroupRpState {

	obj.obj.Priority = &value
	return obj
}

// The time in seconds left before the mapping expires, from the Holdtime of the RP (RFC 5059 Section 4.2).
// ExpiryTime returns a uint32
func (obj *pimGroupRpState) ExpiryTime() uint32 {

	return *obj.obj.ExpiryTime

}

// The time in seconds left before the mapping expires, from the Holdtime of the RP (RFC 5059 Section 4.2).
// ExpiryTime returns a uint32
func (obj *pimGroupRpState) HasExpiryTime() bool {
	return obj.obj.ExpiryTime != nil
}

// The time in seconds left before the mapping expires, from the Holdtime of the RP (RFC 5059 Section 4.2).
// SetExpiryTime sets the uint32 value in the PimGroupRpState object
func (obj *pimGroupRpState) SetExpiryTime(value uint32) PimGroupRpState {

	obj.obj.ExpiryTime = &value
	return obj
}

// True when this RP is the one selected for the group from the RP-Set. RFC 7761 Section 4.7.1 selects by longest match on the group range, then the highest priority (the numerically lowest value), and only when several RPs still tie is the hash function of Section 4.7.2 used to choose between them.
// Selected returns a bool
func (obj *pimGroupRpState) Selected() bool {

	return *obj.obj.Selected

}

// True when this RP is the one selected for the group from the RP-Set. RFC 7761 Section 4.7.1 selects by longest match on the group range, then the highest priority (the numerically lowest value), and only when several RPs still tie is the hash function of Section 4.7.2 used to choose between them.
// Selected returns a bool
func (obj *pimGroupRpState) HasSelected() bool {
	return obj.obj.Selected != nil
}

// True when this RP is the one selected for the group from the RP-Set. RFC 7761 Section 4.7.1 selects by longest match on the group range, then the highest priority (the numerically lowest value), and only when several RPs still tie is the hash function of Section 4.7.2 used to choose between them.
// SetSelected sets the bool value in the PimGroupRpState object
func (obj *pimGroupRpState) SetSelected(value bool) PimGroupRpState {

	obj.obj.Selected = &value
	return obj
}

func (obj *pimGroupRpState) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Priority != nil {

		if *obj.obj.Priority > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimGroupRpState.Priority <= 255 but Got %d", *obj.obj.Priority))
		}

	}

}

func (obj *pimGroupRpState) setDefault() {

}
