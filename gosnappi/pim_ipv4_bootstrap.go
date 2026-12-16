package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv4Bootstrap *****
type pimIpv4Bootstrap struct {
	validation
	obj          *otg.PimIpv4Bootstrap
	marshaller   marshalPimIpv4Bootstrap
	unMarshaller unMarshalPimIpv4Bootstrap
}

func NewPimIpv4Bootstrap() PimIpv4Bootstrap {
	obj := pimIpv4Bootstrap{obj: &otg.PimIpv4Bootstrap{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv4Bootstrap) msg() *otg.PimIpv4Bootstrap {
	return obj.obj
}

func (obj *pimIpv4Bootstrap) setMsg(msg *otg.PimIpv4Bootstrap) PimIpv4Bootstrap {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv4Bootstrap struct {
	obj *pimIpv4Bootstrap
}

type marshalPimIpv4Bootstrap interface {
	// ToProto marshals PimIpv4Bootstrap to protobuf object *otg.PimIpv4Bootstrap
	ToProto() (*otg.PimIpv4Bootstrap, error)
	// ToPbText marshals PimIpv4Bootstrap to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv4Bootstrap to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv4Bootstrap to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv4Bootstrap struct {
	obj *pimIpv4Bootstrap
}

type unMarshalPimIpv4Bootstrap interface {
	// FromProto unmarshals PimIpv4Bootstrap from protobuf object *otg.PimIpv4Bootstrap
	FromProto(msg *otg.PimIpv4Bootstrap) (PimIpv4Bootstrap, error)
	// FromPbText unmarshals PimIpv4Bootstrap from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv4Bootstrap from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv4Bootstrap from JSON text
	FromJson(value string) error
}

func (obj *pimIpv4Bootstrap) Marshal() marshalPimIpv4Bootstrap {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv4Bootstrap{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv4Bootstrap) Unmarshal() unMarshalPimIpv4Bootstrap {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv4Bootstrap{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv4Bootstrap) ToProto() (*otg.PimIpv4Bootstrap, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv4Bootstrap) FromProto(msg *otg.PimIpv4Bootstrap) (PimIpv4Bootstrap, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv4Bootstrap) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv4Bootstrap) FromPbText(value string) error {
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

func (m *marshalpimIpv4Bootstrap) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv4Bootstrap) FromYaml(value string) error {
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

func (m *marshalpimIpv4Bootstrap) ToJson() (string, error) {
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

func (m *unMarshalpimIpv4Bootstrap) FromJson(value string) error {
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

func (obj *pimIpv4Bootstrap) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv4Bootstrap) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv4Bootstrap) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv4Bootstrap) Clone() (PimIpv4Bootstrap, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv4Bootstrap()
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

// PimIpv4Bootstrap is a candidate Bootstrap Router (C-BSR, RFC 5059 Section 3.1) on an IPv4 interface. The BSR is elected by the highest priority and then the highest address, and the BSR sends Bootstrap messages to 224.0.0.13 (RFC 5059 Section 4). The BSR address is the address of the interface.
type PimIpv4Bootstrap interface {
	Validation
	// msg marshals PimIpv4Bootstrap to protobuf object *otg.PimIpv4Bootstrap
	// and doesn't set defaults
	msg() *otg.PimIpv4Bootstrap
	// setMsg unmarshals PimIpv4Bootstrap from protobuf object *otg.PimIpv4Bootstrap
	// and doesn't set defaults
	setMsg(*otg.PimIpv4Bootstrap) PimIpv4Bootstrap
	// provides marshal interface
	Marshal() marshalPimIpv4Bootstrap
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv4Bootstrap
	// validate validates PimIpv4Bootstrap
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv4Bootstrap, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Priority returns uint32, set in PimIpv4Bootstrap.
	Priority() uint32
	// SetPriority assigns uint32 provided by user to PimIpv4Bootstrap
	SetPriority(value uint32) PimIpv4Bootstrap
	// HasPriority checks if Priority has been set in PimIpv4Bootstrap
	HasPriority() bool
	// HashMaskLength returns uint32, set in PimIpv4Bootstrap.
	HashMaskLength() uint32
	// SetHashMaskLength assigns uint32 provided by user to PimIpv4Bootstrap
	SetHashMaskLength(value uint32) PimIpv4Bootstrap
	// HasHashMaskLength checks if HashMaskLength has been set in PimIpv4Bootstrap
	HasHashMaskLength() bool
	// Interval returns uint32, set in PimIpv4Bootstrap.
	Interval() uint32
	// SetInterval assigns uint32 provided by user to PimIpv4Bootstrap
	SetInterval(value uint32) PimIpv4Bootstrap
	// HasInterval checks if Interval has been set in PimIpv4Bootstrap
	HasInterval() bool
	// Timeout returns uint32, set in PimIpv4Bootstrap.
	Timeout() uint32
	// SetTimeout assigns uint32 provided by user to PimIpv4Bootstrap
	SetTimeout(value uint32) PimIpv4Bootstrap
	// HasTimeout checks if Timeout has been set in PimIpv4Bootstrap
	HasTimeout() bool
}

// The BSR Priority sent in Bootstrap messages (RFC 5059 Section 4.1), where the highest value wins. Note this is the opposite direction to the candidate RP priority, where the lowest value wins. RFC 5059 Section 4.1 recommends 64 by default.
// Priority returns a uint32
func (obj *pimIpv4Bootstrap) Priority() uint32 {

	return *obj.obj.Priority

}

// The BSR Priority sent in Bootstrap messages (RFC 5059 Section 4.1), where the highest value wins. Note this is the opposite direction to the candidate RP priority, where the lowest value wins. RFC 5059 Section 4.1 recommends 64 by default.
// Priority returns a uint32
func (obj *pimIpv4Bootstrap) HasPriority() bool {
	return obj.obj.Priority != nil
}

// The BSR Priority sent in Bootstrap messages (RFC 5059 Section 4.1), where the highest value wins. Note this is the opposite direction to the candidate RP priority, where the lowest value wins. RFC 5059 Section 4.1 recommends 64 by default.
// SetPriority sets the uint32 value in the PimIpv4Bootstrap object
func (obj *pimIpv4Bootstrap) SetPriority(value uint32) PimIpv4Bootstrap {

	obj.obj.Priority = &value
	return obj
}

// The Hash Mask Length sent in Bootstrap messages (RFC 5059 Section 4.1), used to hash a group to an RP (RFC 7761 Section 4.7.2). RFC 5059 Section 4.1 recommends 30 for IPv4.
// HashMaskLength returns a uint32
func (obj *pimIpv4Bootstrap) HashMaskLength() uint32 {

	return *obj.obj.HashMaskLength

}

// The Hash Mask Length sent in Bootstrap messages (RFC 5059 Section 4.1), used to hash a group to an RP (RFC 7761 Section 4.7.2). RFC 5059 Section 4.1 recommends 30 for IPv4.
// HashMaskLength returns a uint32
func (obj *pimIpv4Bootstrap) HasHashMaskLength() bool {
	return obj.obj.HashMaskLength != nil
}

// The Hash Mask Length sent in Bootstrap messages (RFC 5059 Section 4.1), used to hash a group to an RP (RFC 7761 Section 4.7.2). RFC 5059 Section 4.1 recommends 30 for IPv4.
// SetHashMaskLength sets the uint32 value in the PimIpv4Bootstrap object
func (obj *pimIpv4Bootstrap) SetHashMaskLength(value uint32) PimIpv4Bootstrap {

	obj.obj.HashMaskLength = &value
	return obj
}

// BS_Period in seconds, the interval between Bootstrap messages (RFC 5059 Section 5). Default 60. RFC 5059 Section 5 also sets BS_Min_Interval, 10 seconds, as the shortest interval at which Bootstrap messages may be originated; a smaller value here is a negative test.
// Interval returns a uint32
func (obj *pimIpv4Bootstrap) Interval() uint32 {

	return *obj.obj.Interval

}

// BS_Period in seconds, the interval between Bootstrap messages (RFC 5059 Section 5). Default 60. RFC 5059 Section 5 also sets BS_Min_Interval, 10 seconds, as the shortest interval at which Bootstrap messages may be originated; a smaller value here is a negative test.
// Interval returns a uint32
func (obj *pimIpv4Bootstrap) HasInterval() bool {
	return obj.obj.Interval != nil
}

// BS_Period in seconds, the interval between Bootstrap messages (RFC 5059 Section 5). Default 60. RFC 5059 Section 5 also sets BS_Min_Interval, 10 seconds, as the shortest interval at which Bootstrap messages may be originated; a smaller value here is a negative test.
// SetInterval sets the uint32 value in the PimIpv4Bootstrap object
func (obj *pimIpv4Bootstrap) SetInterval(value uint32) PimIpv4Bootstrap {

	obj.obj.Interval = &value
	return obj
}

// BS_Timeout in seconds: with no Bootstrap message for this time, a candidate BSR takes the elected BSR as down and starts a new election (RFC 5059 Section 5). RFC 5059 gives 130 seconds, that is 2 times BS_Period plus 10, and requires that it is larger than interval, even when both are changed from the defaults.
// Timeout returns a uint32
func (obj *pimIpv4Bootstrap) Timeout() uint32 {

	return *obj.obj.Timeout

}

// BS_Timeout in seconds: with no Bootstrap message for this time, a candidate BSR takes the elected BSR as down and starts a new election (RFC 5059 Section 5). RFC 5059 gives 130 seconds, that is 2 times BS_Period plus 10, and requires that it is larger than interval, even when both are changed from the defaults.
// Timeout returns a uint32
func (obj *pimIpv4Bootstrap) HasTimeout() bool {
	return obj.obj.Timeout != nil
}

// BS_Timeout in seconds: with no Bootstrap message for this time, a candidate BSR takes the elected BSR as down and starts a new election (RFC 5059 Section 5). RFC 5059 gives 130 seconds, that is 2 times BS_Period plus 10, and requires that it is larger than interval, even when both are changed from the defaults.
// SetTimeout sets the uint32 value in the PimIpv4Bootstrap object
func (obj *pimIpv4Bootstrap) SetTimeout(value uint32) PimIpv4Bootstrap {

	obj.obj.Timeout = &value
	return obj
}

func (obj *pimIpv4Bootstrap) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Priority != nil {

		if *obj.obj.Priority > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimIpv4Bootstrap.Priority <= 255 but Got %d", *obj.obj.Priority))
		}

	}

	if obj.obj.HashMaskLength != nil {

		if *obj.obj.HashMaskLength < 1 || *obj.obj.HashMaskLength > 32 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4Bootstrap.HashMaskLength <= 32 but Got %d", *obj.obj.HashMaskLength))
		}

	}

	if obj.obj.Interval != nil {

		if *obj.obj.Interval < 1 || *obj.obj.Interval > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4Bootstrap.Interval <= 65535 but Got %d", *obj.obj.Interval))
		}

	}

	if obj.obj.Timeout != nil {

		if *obj.obj.Timeout < 1 || *obj.obj.Timeout > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv4Bootstrap.Timeout <= 65535 but Got %d", *obj.obj.Timeout))
		}

	}

}

func (obj *pimIpv4Bootstrap) setDefault() {
	if obj.obj.Priority == nil {
		obj.SetPriority(64)
	}
	if obj.obj.HashMaskLength == nil {
		obj.SetHashMaskLength(30)
	}
	if obj.obj.Interval == nil {
		obj.SetInterval(60)
	}
	if obj.obj.Timeout == nil {
		obj.SetTimeout(130)
	}

}
