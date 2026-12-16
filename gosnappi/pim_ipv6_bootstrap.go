package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv6Bootstrap *****
type pimIpv6Bootstrap struct {
	validation
	obj          *otg.PimIpv6Bootstrap
	marshaller   marshalPimIpv6Bootstrap
	unMarshaller unMarshalPimIpv6Bootstrap
}

func NewPimIpv6Bootstrap() PimIpv6Bootstrap {
	obj := pimIpv6Bootstrap{obj: &otg.PimIpv6Bootstrap{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv6Bootstrap) msg() *otg.PimIpv6Bootstrap {
	return obj.obj
}

func (obj *pimIpv6Bootstrap) setMsg(msg *otg.PimIpv6Bootstrap) PimIpv6Bootstrap {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv6Bootstrap struct {
	obj *pimIpv6Bootstrap
}

type marshalPimIpv6Bootstrap interface {
	// ToProto marshals PimIpv6Bootstrap to protobuf object *otg.PimIpv6Bootstrap
	ToProto() (*otg.PimIpv6Bootstrap, error)
	// ToPbText marshals PimIpv6Bootstrap to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv6Bootstrap to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv6Bootstrap to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv6Bootstrap struct {
	obj *pimIpv6Bootstrap
}

type unMarshalPimIpv6Bootstrap interface {
	// FromProto unmarshals PimIpv6Bootstrap from protobuf object *otg.PimIpv6Bootstrap
	FromProto(msg *otg.PimIpv6Bootstrap) (PimIpv6Bootstrap, error)
	// FromPbText unmarshals PimIpv6Bootstrap from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv6Bootstrap from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv6Bootstrap from JSON text
	FromJson(value string) error
}

func (obj *pimIpv6Bootstrap) Marshal() marshalPimIpv6Bootstrap {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv6Bootstrap{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv6Bootstrap) Unmarshal() unMarshalPimIpv6Bootstrap {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv6Bootstrap{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv6Bootstrap) ToProto() (*otg.PimIpv6Bootstrap, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv6Bootstrap) FromProto(msg *otg.PimIpv6Bootstrap) (PimIpv6Bootstrap, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv6Bootstrap) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv6Bootstrap) FromPbText(value string) error {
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

func (m *marshalpimIpv6Bootstrap) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv6Bootstrap) FromYaml(value string) error {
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

func (m *marshalpimIpv6Bootstrap) ToJson() (string, error) {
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

func (m *unMarshalpimIpv6Bootstrap) FromJson(value string) error {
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

func (obj *pimIpv6Bootstrap) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv6Bootstrap) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv6Bootstrap) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv6Bootstrap) Clone() (PimIpv6Bootstrap, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv6Bootstrap()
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

// PimIpv6Bootstrap is a candidate Bootstrap Router (C-BSR, RFC 5059 Section 3.1) on an IPv6 interface. The BSR is elected by the highest priority and then the highest address, and the BSR sends Bootstrap messages to ff02::d (RFC 5059 Section 4). The BSR address is a global address of the interface.
type PimIpv6Bootstrap interface {
	Validation
	// msg marshals PimIpv6Bootstrap to protobuf object *otg.PimIpv6Bootstrap
	// and doesn't set defaults
	msg() *otg.PimIpv6Bootstrap
	// setMsg unmarshals PimIpv6Bootstrap from protobuf object *otg.PimIpv6Bootstrap
	// and doesn't set defaults
	setMsg(*otg.PimIpv6Bootstrap) PimIpv6Bootstrap
	// provides marshal interface
	Marshal() marshalPimIpv6Bootstrap
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv6Bootstrap
	// validate validates PimIpv6Bootstrap
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv6Bootstrap, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Priority returns uint32, set in PimIpv6Bootstrap.
	Priority() uint32
	// SetPriority assigns uint32 provided by user to PimIpv6Bootstrap
	SetPriority(value uint32) PimIpv6Bootstrap
	// HasPriority checks if Priority has been set in PimIpv6Bootstrap
	HasPriority() bool
	// HashMaskLength returns uint32, set in PimIpv6Bootstrap.
	HashMaskLength() uint32
	// SetHashMaskLength assigns uint32 provided by user to PimIpv6Bootstrap
	SetHashMaskLength(value uint32) PimIpv6Bootstrap
	// HasHashMaskLength checks if HashMaskLength has been set in PimIpv6Bootstrap
	HasHashMaskLength() bool
	// Interval returns uint32, set in PimIpv6Bootstrap.
	Interval() uint32
	// SetInterval assigns uint32 provided by user to PimIpv6Bootstrap
	SetInterval(value uint32) PimIpv6Bootstrap
	// HasInterval checks if Interval has been set in PimIpv6Bootstrap
	HasInterval() bool
	// Timeout returns uint32, set in PimIpv6Bootstrap.
	Timeout() uint32
	// SetTimeout assigns uint32 provided by user to PimIpv6Bootstrap
	SetTimeout(value uint32) PimIpv6Bootstrap
	// HasTimeout checks if Timeout has been set in PimIpv6Bootstrap
	HasTimeout() bool
}

// The BSR Priority sent in Bootstrap messages (RFC 5059 Section 4.1), where the highest value wins. Note this is the opposite direction to the candidate RP priority, where the lowest value wins. RFC 5059 Section 4.1 recommends 64 by default.
// Priority returns a uint32
func (obj *pimIpv6Bootstrap) Priority() uint32 {

	return *obj.obj.Priority

}

// The BSR Priority sent in Bootstrap messages (RFC 5059 Section 4.1), where the highest value wins. Note this is the opposite direction to the candidate RP priority, where the lowest value wins. RFC 5059 Section 4.1 recommends 64 by default.
// Priority returns a uint32
func (obj *pimIpv6Bootstrap) HasPriority() bool {
	return obj.obj.Priority != nil
}

// The BSR Priority sent in Bootstrap messages (RFC 5059 Section 4.1), where the highest value wins. Note this is the opposite direction to the candidate RP priority, where the lowest value wins. RFC 5059 Section 4.1 recommends 64 by default.
// SetPriority sets the uint32 value in the PimIpv6Bootstrap object
func (obj *pimIpv6Bootstrap) SetPriority(value uint32) PimIpv6Bootstrap {

	obj.obj.Priority = &value
	return obj
}

// The Hash Mask Length sent in Bootstrap messages (RFC 5059 Section 4.1), used to hash a group to an RP (RFC 7761 Section 4.7.2). RFC 5059 Section 4.1 recommends 126 for IPv6.
// HashMaskLength returns a uint32
func (obj *pimIpv6Bootstrap) HashMaskLength() uint32 {

	return *obj.obj.HashMaskLength

}

// The Hash Mask Length sent in Bootstrap messages (RFC 5059 Section 4.1), used to hash a group to an RP (RFC 7761 Section 4.7.2). RFC 5059 Section 4.1 recommends 126 for IPv6.
// HashMaskLength returns a uint32
func (obj *pimIpv6Bootstrap) HasHashMaskLength() bool {
	return obj.obj.HashMaskLength != nil
}

// The Hash Mask Length sent in Bootstrap messages (RFC 5059 Section 4.1), used to hash a group to an RP (RFC 7761 Section 4.7.2). RFC 5059 Section 4.1 recommends 126 for IPv6.
// SetHashMaskLength sets the uint32 value in the PimIpv6Bootstrap object
func (obj *pimIpv6Bootstrap) SetHashMaskLength(value uint32) PimIpv6Bootstrap {

	obj.obj.HashMaskLength = &value
	return obj
}

// BS_Period in seconds, the interval between Bootstrap messages (RFC 5059 Section 5). Default 60. RFC 5059 Section 5 also sets BS_Min_Interval, 10 seconds, as the shortest interval at which Bootstrap messages may be originated; a smaller value here is a negative test.
// Interval returns a uint32
func (obj *pimIpv6Bootstrap) Interval() uint32 {

	return *obj.obj.Interval

}

// BS_Period in seconds, the interval between Bootstrap messages (RFC 5059 Section 5). Default 60. RFC 5059 Section 5 also sets BS_Min_Interval, 10 seconds, as the shortest interval at which Bootstrap messages may be originated; a smaller value here is a negative test.
// Interval returns a uint32
func (obj *pimIpv6Bootstrap) HasInterval() bool {
	return obj.obj.Interval != nil
}

// BS_Period in seconds, the interval between Bootstrap messages (RFC 5059 Section 5). Default 60. RFC 5059 Section 5 also sets BS_Min_Interval, 10 seconds, as the shortest interval at which Bootstrap messages may be originated; a smaller value here is a negative test.
// SetInterval sets the uint32 value in the PimIpv6Bootstrap object
func (obj *pimIpv6Bootstrap) SetInterval(value uint32) PimIpv6Bootstrap {

	obj.obj.Interval = &value
	return obj
}

// BS_Timeout in seconds: with no Bootstrap message for this time, a candidate BSR takes the elected BSR as down and starts a new election (RFC 5059 Section 5). RFC 5059 gives 130 seconds, that is 2 times BS_Period plus 10, and requires that it is larger than interval, even when both are changed from the defaults.
// Timeout returns a uint32
func (obj *pimIpv6Bootstrap) Timeout() uint32 {

	return *obj.obj.Timeout

}

// BS_Timeout in seconds: with no Bootstrap message for this time, a candidate BSR takes the elected BSR as down and starts a new election (RFC 5059 Section 5). RFC 5059 gives 130 seconds, that is 2 times BS_Period plus 10, and requires that it is larger than interval, even when both are changed from the defaults.
// Timeout returns a uint32
func (obj *pimIpv6Bootstrap) HasTimeout() bool {
	return obj.obj.Timeout != nil
}

// BS_Timeout in seconds: with no Bootstrap message for this time, a candidate BSR takes the elected BSR as down and starts a new election (RFC 5059 Section 5). RFC 5059 gives 130 seconds, that is 2 times BS_Period plus 10, and requires that it is larger than interval, even when both are changed from the defaults.
// SetTimeout sets the uint32 value in the PimIpv6Bootstrap object
func (obj *pimIpv6Bootstrap) SetTimeout(value uint32) PimIpv6Bootstrap {

	obj.obj.Timeout = &value
	return obj
}

func (obj *pimIpv6Bootstrap) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Priority != nil {

		if *obj.obj.Priority > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimIpv6Bootstrap.Priority <= 255 but Got %d", *obj.obj.Priority))
		}

	}

	if obj.obj.HashMaskLength != nil {

		if *obj.obj.HashMaskLength < 1 || *obj.obj.HashMaskLength > 128 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6Bootstrap.HashMaskLength <= 128 but Got %d", *obj.obj.HashMaskLength))
		}

	}

	if obj.obj.Interval != nil {

		if *obj.obj.Interval < 1 || *obj.obj.Interval > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6Bootstrap.Interval <= 65535 but Got %d", *obj.obj.Interval))
		}

	}

	if obj.obj.Timeout != nil {

		if *obj.obj.Timeout < 1 || *obj.obj.Timeout > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimIpv6Bootstrap.Timeout <= 65535 but Got %d", *obj.obj.Timeout))
		}

	}

}

func (obj *pimIpv6Bootstrap) setDefault() {
	if obj.obj.Priority == nil {
		obj.SetPriority(64)
	}
	if obj.obj.HashMaskLength == nil {
		obj.SetHashMaskLength(126)
	}
	if obj.obj.Interval == nil {
		obj.SetInterval(60)
	}
	if obj.obj.Timeout == nil {
		obj.SetTimeout(130)
	}

}
