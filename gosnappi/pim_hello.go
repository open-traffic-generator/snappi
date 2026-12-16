package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimHello *****
type pimHello struct {
	validation
	obj                 *otg.PimHello
	marshaller          marshalPimHello
	unMarshaller        unMarshalPimHello
	lanPruneDelayHolder PimLanPruneDelay
}

func NewPimHello() PimHello {
	obj := pimHello{obj: &otg.PimHello{}}
	obj.setDefault()
	return &obj
}

func (obj *pimHello) msg() *otg.PimHello {
	return obj.obj
}

func (obj *pimHello) setMsg(msg *otg.PimHello) PimHello {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimHello struct {
	obj *pimHello
}

type marshalPimHello interface {
	// ToProto marshals PimHello to protobuf object *otg.PimHello
	ToProto() (*otg.PimHello, error)
	// ToPbText marshals PimHello to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimHello to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimHello to JSON text
	ToJson() (string, error)
}

type unMarshalpimHello struct {
	obj *pimHello
}

type unMarshalPimHello interface {
	// FromProto unmarshals PimHello from protobuf object *otg.PimHello
	FromProto(msg *otg.PimHello) (PimHello, error)
	// FromPbText unmarshals PimHello from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimHello from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimHello from JSON text
	FromJson(value string) error
}

func (obj *pimHello) Marshal() marshalPimHello {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimHello{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimHello) Unmarshal() unMarshalPimHello {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimHello{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimHello) ToProto() (*otg.PimHello, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimHello) FromProto(msg *otg.PimHello) (PimHello, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimHello) ToPbText() (string, error) {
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

func (m *unMarshalpimHello) FromPbText(value string) error {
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

func (m *marshalpimHello) ToYaml() (string, error) {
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

func (m *unMarshalpimHello) FromYaml(value string) error {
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

func (m *marshalpimHello) ToJson() (string, error) {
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

func (m *unMarshalpimHello) FromJson(value string) error {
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

func (obj *pimHello) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimHello) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimHello) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimHello) Clone() (PimHello, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimHello()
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

func (obj *pimHello) setNil() {
	obj.lanPruneDelayHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PimHello is the parameters of the PIM Hello messages sent on an interface (RFC 7761 Sections 4.3.1 and 4.9.2).
type PimHello interface {
	Validation
	// msg marshals PimHello to protobuf object *otg.PimHello
	// and doesn't set defaults
	msg() *otg.PimHello
	// setMsg unmarshals PimHello from protobuf object *otg.PimHello
	// and doesn't set defaults
	setMsg(*otg.PimHello) PimHello
	// provides marshal interface
	Marshal() marshalPimHello
	// provides unmarshal interface
	Unmarshal() unMarshalPimHello
	// validate validates PimHello
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimHello, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Interval returns uint32, set in PimHello.
	Interval() uint32
	// SetInterval assigns uint32 provided by user to PimHello
	SetInterval(value uint32) PimHello
	// HasInterval checks if Interval has been set in PimHello
	HasInterval() bool
	// HoldTime returns uint32, set in PimHello.
	HoldTime() uint32
	// SetHoldTime assigns uint32 provided by user to PimHello
	SetHoldTime(value uint32) PimHello
	// HasHoldTime checks if HoldTime has been set in PimHello
	HasHoldTime() bool
	// TriggeredDelay returns uint32, set in PimHello.
	TriggeredDelay() uint32
	// SetTriggeredDelay assigns uint32 provided by user to PimHello
	SetTriggeredDelay(value uint32) PimHello
	// HasTriggeredDelay checks if TriggeredDelay has been set in PimHello
	HasTriggeredDelay() bool
	// GenerationId returns PimHelloGenerationIdEnum, set in PimHello
	GenerationId() PimHelloGenerationIdEnum
	// SetGenerationId assigns PimHelloGenerationIdEnum provided by user to PimHello
	SetGenerationId(value PimHelloGenerationIdEnum) PimHello
	// HasGenerationId checks if GenerationId has been set in PimHello
	HasGenerationId() bool
	// LanPruneDelay returns PimLanPruneDelay, set in PimHello.
	// PimLanPruneDelay is the LAN Prune Delay Hello option (option type 2, RFC 7761 Section 4.9.2), which sets the join suppression behaviour of a LAN.
	LanPruneDelay() PimLanPruneDelay
	// SetLanPruneDelay assigns PimLanPruneDelay provided by user to PimHello.
	// PimLanPruneDelay is the LAN Prune Delay Hello option (option type 2, RFC 7761 Section 4.9.2), which sets the join suppression behaviour of a LAN.
	SetLanPruneDelay(value PimLanPruneDelay) PimHello
	// HasLanPruneDelay checks if LanPruneDelay has been set in PimHello
	HasLanPruneDelay() bool
	setNil()
}

// The interval in seconds between Hello messages, Hello_Period (RFC 7761 Section 4.11). Session impact: OTF.
// Interval returns a uint32
func (obj *pimHello) Interval() uint32 {

	return *obj.obj.Interval

}

// The interval in seconds between Hello messages, Hello_Period (RFC 7761 Section 4.11). Session impact: OTF.
// Interval returns a uint32
func (obj *pimHello) HasInterval() bool {
	return obj.obj.Interval != nil
}

// The interval in seconds between Hello messages, Hello_Period (RFC 7761 Section 4.11). Session impact: OTF.
// SetInterval sets the uint32 value in the PimHello object
func (obj *pimHello) SetInterval(value uint32) PimHello {

	obj.obj.Interval = &value
	return obj
}

// The Holdtime option (option type 1, RFC 7761 Section 4.9.2) in seconds: how long a neighbor keeps this router reachable. RFC 7761 Section 4.11 sets it to 3.5 times interval, 105 seconds by default. With 65535 (0xffff) the neighbor never times this router out. With 0 the Hello is a goodbye message, sent by a router whose interface is about to go down (RFC 7761 Sections 4.3.1 and 4.9.2). Session impact: OTF.
// HoldTime returns a uint32
func (obj *pimHello) HoldTime() uint32 {

	return *obj.obj.HoldTime

}

// The Holdtime option (option type 1, RFC 7761 Section 4.9.2) in seconds: how long a neighbor keeps this router reachable. RFC 7761 Section 4.11 sets it to 3.5 times interval, 105 seconds by default. With 65535 (0xffff) the neighbor never times this router out. With 0 the Hello is a goodbye message, sent by a router whose interface is about to go down (RFC 7761 Sections 4.3.1 and 4.9.2). Session impact: OTF.
// HoldTime returns a uint32
func (obj *pimHello) HasHoldTime() bool {
	return obj.obj.HoldTime != nil
}

// The Holdtime option (option type 1, RFC 7761 Section 4.9.2) in seconds: how long a neighbor keeps this router reachable. RFC 7761 Section 4.11 sets it to 3.5 times interval, 105 seconds by default. With 65535 (0xffff) the neighbor never times this router out. With 0 the Hello is a goodbye message, sent by a router whose interface is about to go down (RFC 7761 Sections 4.3.1 and 4.9.2). Session impact: OTF.
// SetHoldTime sets the uint32 value in the PimHello object
func (obj *pimHello) SetHoldTime(value uint32) PimHello {

	obj.obj.HoldTime = &value
	return obj
}

// Triggered_Hello_Delay in seconds (RFC 7761 Section 4.11): the first Hello after start, and the Hello sent in answer to a new or rebooted neighbor, are delayed by a random time between 0 and this value. Session impact: OTF.
// TriggeredDelay returns a uint32
func (obj *pimHello) TriggeredDelay() uint32 {

	return *obj.obj.TriggeredDelay

}

// Triggered_Hello_Delay in seconds (RFC 7761 Section 4.11): the first Hello after start, and the Hello sent in answer to a new or rebooted neighbor, are delayed by a random time between 0 and this value. Session impact: OTF.
// TriggeredDelay returns a uint32
func (obj *pimHello) HasTriggeredDelay() bool {
	return obj.obj.TriggeredDelay != nil
}

// Triggered_Hello_Delay in seconds (RFC 7761 Section 4.11): the first Hello after start, and the Hello sent in answer to a new or rebooted neighbor, are delayed by a random time between 0 and this value. Session impact: OTF.
// SetTriggeredDelay sets the uint32 value in the PimHello object
func (obj *pimHello) SetTriggeredDelay(value uint32) PimHello {

	obj.obj.TriggeredDelay = &value
	return obj
}

type PimHelloGenerationIdEnum string

// Enum of GenerationId on PimHello
var PimHelloGenerationId = struct {
	RANDOM      PimHelloGenerationIdEnum
	INCREMENTAL PimHelloGenerationIdEnum
	CONSTANT    PimHelloGenerationIdEnum
	DISABLED    PimHelloGenerationIdEnum
}{
	RANDOM:      PimHelloGenerationIdEnum("random"),
	INCREMENTAL: PimHelloGenerationIdEnum("incremental"),
	CONSTANT:    PimHelloGenerationIdEnum("constant"),
	DISABLED:    PimHelloGenerationIdEnum("disabled"),
}

func (obj *pimHello) GenerationId() PimHelloGenerationIdEnum {
	return PimHelloGenerationIdEnum(obj.obj.GenerationId.Enum().String())
}

// How the Generation ID option (option type 20, RFC 7761 Section 4.9.2) is chosen. The value is fixed while the interface runs and a new one is chosen when PIM starts or restarts on it, which tells neighbors that this router restarted. random - a random 32-bit value, as RFC 7761 Section 4.3.1 says. incremental - the value of the previous start plus one. constant - the same value on every start. disabled - the option is not sent, a negative test, because RFC 7761 Section 4.3.1 recommends (SHOULD) including it.
// GenerationId returns a string
func (obj *pimHello) HasGenerationId() bool {
	return obj.obj.GenerationId != nil
}

func (obj *pimHello) SetGenerationId(value PimHelloGenerationIdEnum) PimHello {
	intValue, ok := otg.PimHello_GenerationId_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on PimHelloGenerationIdEnum", string(value)))
		return obj
	}
	enumValue := otg.PimHello_GenerationId_Enum(intValue)
	obj.obj.GenerationId = &enumValue

	return obj
}

// When present, the LAN Prune Delay option (option type 2, RFC 7761 Section 4.9.2) is sent. Omit to leave the option out.
// LanPruneDelay returns a PimLanPruneDelay
func (obj *pimHello) LanPruneDelay() PimLanPruneDelay {
	if obj.obj.LanPruneDelay == nil {
		obj.obj.LanPruneDelay = NewPimLanPruneDelay().msg()
	}
	if obj.lanPruneDelayHolder == nil {
		obj.lanPruneDelayHolder = &pimLanPruneDelay{obj: obj.obj.LanPruneDelay}
	}
	return obj.lanPruneDelayHolder
}

// When present, the LAN Prune Delay option (option type 2, RFC 7761 Section 4.9.2) is sent. Omit to leave the option out.
// LanPruneDelay returns a PimLanPruneDelay
func (obj *pimHello) HasLanPruneDelay() bool {
	return obj.obj.LanPruneDelay != nil
}

// When present, the LAN Prune Delay option (option type 2, RFC 7761 Section 4.9.2) is sent. Omit to leave the option out.
// SetLanPruneDelay sets the PimLanPruneDelay value in the PimHello object
func (obj *pimHello) SetLanPruneDelay(value PimLanPruneDelay) PimHello {

	obj.lanPruneDelayHolder = nil
	obj.obj.LanPruneDelay = value.msg()

	return obj
}

func (obj *pimHello) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Interval != nil {

		if *obj.obj.Interval < 1 || *obj.obj.Interval > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimHello.Interval <= 65535 but Got %d", *obj.obj.Interval))
		}

	}

	if obj.obj.HoldTime != nil {

		if *obj.obj.HoldTime > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimHello.HoldTime <= 65535 but Got %d", *obj.obj.HoldTime))
		}

	}

	if obj.obj.TriggeredDelay != nil {

		if *obj.obj.TriggeredDelay > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= PimHello.TriggeredDelay <= 65535 but Got %d", *obj.obj.TriggeredDelay))
		}

	}

	if obj.obj.LanPruneDelay != nil {

		obj.LanPruneDelay().validateObj(vObj, set_default)
	}

}

func (obj *pimHello) setDefault() {
	if obj.obj.Interval == nil {
		obj.SetInterval(30)
	}
	if obj.obj.HoldTime == nil {
		obj.SetHoldTime(105)
	}
	if obj.obj.TriggeredDelay == nil {
		obj.SetTriggeredDelay(5)
	}
	if obj.obj.GenerationId == nil {
		obj.SetGenerationId(PimHelloGenerationId.RANDOM)

	}

}
