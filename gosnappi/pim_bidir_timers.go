package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimBidirTimers *****
type pimBidirTimers struct {
	validation
	obj          *otg.PimBidirTimers
	marshaller   marshalPimBidirTimers
	unMarshaller unMarshalPimBidirTimers
}

func NewPimBidirTimers() PimBidirTimers {
	obj := pimBidirTimers{obj: &otg.PimBidirTimers{}}
	obj.setDefault()
	return &obj
}

func (obj *pimBidirTimers) msg() *otg.PimBidirTimers {
	return obj.obj
}

func (obj *pimBidirTimers) setMsg(msg *otg.PimBidirTimers) PimBidirTimers {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimBidirTimers struct {
	obj *pimBidirTimers
}

type marshalPimBidirTimers interface {
	// ToProto marshals PimBidirTimers to protobuf object *otg.PimBidirTimers
	ToProto() (*otg.PimBidirTimers, error)
	// ToPbText marshals PimBidirTimers to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimBidirTimers to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimBidirTimers to JSON text
	ToJson() (string, error)
}

type unMarshalpimBidirTimers struct {
	obj *pimBidirTimers
}

type unMarshalPimBidirTimers interface {
	// FromProto unmarshals PimBidirTimers from protobuf object *otg.PimBidirTimers
	FromProto(msg *otg.PimBidirTimers) (PimBidirTimers, error)
	// FromPbText unmarshals PimBidirTimers from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimBidirTimers from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimBidirTimers from JSON text
	FromJson(value string) error
}

func (obj *pimBidirTimers) Marshal() marshalPimBidirTimers {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimBidirTimers{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimBidirTimers) Unmarshal() unMarshalPimBidirTimers {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimBidirTimers{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimBidirTimers) ToProto() (*otg.PimBidirTimers, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimBidirTimers) FromProto(msg *otg.PimBidirTimers) (PimBidirTimers, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimBidirTimers) ToPbText() (string, error) {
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

func (m *unMarshalpimBidirTimers) FromPbText(value string) error {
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

func (m *marshalpimBidirTimers) ToYaml() (string, error) {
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

func (m *unMarshalpimBidirTimers) FromYaml(value string) error {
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

func (m *marshalpimBidirTimers) ToJson() (string, error) {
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

func (m *unMarshalpimBidirTimers) FromJson(value string) error {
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

func (obj *pimBidirTimers) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimBidirTimers) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimBidirTimers) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimBidirTimers) Clone() (PimBidirTimers, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimBidirTimers()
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

// PimBidirTimers is the Designated Forwarder election timers of bidirectional PIM. The values are from RFC 5015 Section 3.6 and the election is Section 3.5.
type PimBidirTimers interface {
	Validation
	// msg marshals PimBidirTimers to protobuf object *otg.PimBidirTimers
	// and doesn't set defaults
	msg() *otg.PimBidirTimers
	// setMsg unmarshals PimBidirTimers from protobuf object *otg.PimBidirTimers
	// and doesn't set defaults
	setMsg(*otg.PimBidirTimers) PimBidirTimers
	// provides marshal interface
	Marshal() marshalPimBidirTimers
	// provides unmarshal interface
	Unmarshal() unMarshalPimBidirTimers
	// validate validates PimBidirTimers
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimBidirTimers, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// OfferPeriod returns uint32, set in PimBidirTimers.
	OfferPeriod() uint32
	// SetOfferPeriod assigns uint32 provided by user to PimBidirTimers
	SetOfferPeriod(value uint32) PimBidirTimers
	// HasOfferPeriod checks if OfferPeriod has been set in PimBidirTimers
	HasOfferPeriod() bool
	// BackoffPeriod returns uint32, set in PimBidirTimers.
	BackoffPeriod() uint32
	// SetBackoffPeriod assigns uint32 provided by user to PimBidirTimers
	SetBackoffPeriod(value uint32) PimBidirTimers
	// HasBackoffPeriod checks if BackoffPeriod has been set in PimBidirTimers
	HasBackoffPeriod() bool
	// Robustness returns uint32, set in PimBidirTimers.
	Robustness() uint32
	// SetRobustness assigns uint32 provided by user to PimBidirTimers
	SetRobustness(value uint32) PimBidirTimers
	// HasRobustness checks if Robustness has been set in PimBidirTimers
	HasRobustness() bool
}

// Offer_Period in milliseconds: the wait between repeated Offer and Winner messages (RFC 5015 Section 3.6). Default 100.
// OfferPeriod returns a uint32
func (obj *pimBidirTimers) OfferPeriod() uint32 {

	return *obj.obj.OfferPeriod

}

// Offer_Period in milliseconds: the wait between repeated Offer and Winner messages (RFC 5015 Section 3.6). Default 100.
// OfferPeriod returns a uint32
func (obj *pimBidirTimers) HasOfferPeriod() bool {
	return obj.obj.OfferPeriod != nil
}

// Offer_Period in milliseconds: the wait between repeated Offer and Winner messages (RFC 5015 Section 3.6). Default 100.
// SetOfferPeriod sets the uint32 value in the PimBidirTimers object
func (obj *pimBidirTimers) SetOfferPeriod(value uint32) PimBidirTimers {

	obj.obj.OfferPeriod = &value
	return obj
}

// Backoff_Period in milliseconds: the time the acting DF waits between a better Offer and sending Pass (RFC 5015 Section 3.6). Default 1000.
// BackoffPeriod returns a uint32
func (obj *pimBidirTimers) BackoffPeriod() uint32 {

	return *obj.obj.BackoffPeriod

}

// Backoff_Period in milliseconds: the time the acting DF waits between a better Offer and sending Pass (RFC 5015 Section 3.6). Default 1000.
// BackoffPeriod returns a uint32
func (obj *pimBidirTimers) HasBackoffPeriod() bool {
	return obj.obj.BackoffPeriod != nil
}

// Backoff_Period in milliseconds: the time the acting DF waits between a better Offer and sending Pass (RFC 5015 Section 3.6). Default 1000.
// SetBackoffPeriod sets the uint32 value in the PimBidirTimers object
func (obj *pimBidirTimers) SetBackoffPeriod(value uint32) PimBidirTimers {

	obj.obj.BackoffPeriod = &value
	return obj
}

// Election_Robustness: the minimum number of election messages that must be lost for the election to fail (RFC 5015 Section 3.6). It also sets how many times a message is repeated, and the offer period before a router declares itself DF is this value times offer_period. Default 3.
// Robustness returns a uint32
func (obj *pimBidirTimers) Robustness() uint32 {

	return *obj.obj.Robustness

}

// Election_Robustness: the minimum number of election messages that must be lost for the election to fail (RFC 5015 Section 3.6). It also sets how many times a message is repeated, and the offer period before a router declares itself DF is this value times offer_period. Default 3.
// Robustness returns a uint32
func (obj *pimBidirTimers) HasRobustness() bool {
	return obj.obj.Robustness != nil
}

// Election_Robustness: the minimum number of election messages that must be lost for the election to fail (RFC 5015 Section 3.6). It also sets how many times a message is repeated, and the offer period before a router declares itself DF is this value times offer_period. Default 3.
// SetRobustness sets the uint32 value in the PimBidirTimers object
func (obj *pimBidirTimers) SetRobustness(value uint32) PimBidirTimers {

	obj.obj.Robustness = &value
	return obj
}

func (obj *pimBidirTimers) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.OfferPeriod != nil {

		if *obj.obj.OfferPeriod < 1 || *obj.obj.OfferPeriod > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimBidirTimers.OfferPeriod <= 4294967295 but Got %d", *obj.obj.OfferPeriod))
		}

	}

	if obj.obj.BackoffPeriod != nil {

		if *obj.obj.BackoffPeriod < 1 || *obj.obj.BackoffPeriod > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimBidirTimers.BackoffPeriod <= 4294967295 but Got %d", *obj.obj.BackoffPeriod))
		}

	}

	if obj.obj.Robustness != nil {

		if *obj.obj.Robustness < 1 || *obj.obj.Robustness > 255 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimBidirTimers.Robustness <= 255 but Got %d", *obj.obj.Robustness))
		}

	}

}

func (obj *pimBidirTimers) setDefault() {
	if obj.obj.OfferPeriod == nil {
		obj.SetOfferPeriod(100)
	}
	if obj.obj.BackoffPeriod == nil {
		obj.SetBackoffPeriod(1000)
	}
	if obj.obj.Robustness == nil {
		obj.SetRobustness(3)
	}

}
