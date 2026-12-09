package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsPointToPointFlow *****
type collectiveCommunicationsPointToPointFlow struct {
	validation
	obj          *otg.CollectiveCommunicationsPointToPointFlow
	marshaller   marshalCollectiveCommunicationsPointToPointFlow
	unMarshaller unMarshalCollectiveCommunicationsPointToPointFlow
}

func NewCollectiveCommunicationsPointToPointFlow() CollectiveCommunicationsPointToPointFlow {
	obj := collectiveCommunicationsPointToPointFlow{obj: &otg.CollectiveCommunicationsPointToPointFlow{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsPointToPointFlow) msg() *otg.CollectiveCommunicationsPointToPointFlow {
	return obj.obj
}

func (obj *collectiveCommunicationsPointToPointFlow) setMsg(msg *otg.CollectiveCommunicationsPointToPointFlow) CollectiveCommunicationsPointToPointFlow {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsPointToPointFlow struct {
	obj *collectiveCommunicationsPointToPointFlow
}

type marshalCollectiveCommunicationsPointToPointFlow interface {
	// ToProto marshals CollectiveCommunicationsPointToPointFlow to protobuf object *otg.CollectiveCommunicationsPointToPointFlow
	ToProto() (*otg.CollectiveCommunicationsPointToPointFlow, error)
	// ToPbText marshals CollectiveCommunicationsPointToPointFlow to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsPointToPointFlow to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsPointToPointFlow to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsPointToPointFlow struct {
	obj *collectiveCommunicationsPointToPointFlow
}

type unMarshalCollectiveCommunicationsPointToPointFlow interface {
	// FromProto unmarshals CollectiveCommunicationsPointToPointFlow from protobuf object *otg.CollectiveCommunicationsPointToPointFlow
	FromProto(msg *otg.CollectiveCommunicationsPointToPointFlow) (CollectiveCommunicationsPointToPointFlow, error)
	// FromPbText unmarshals CollectiveCommunicationsPointToPointFlow from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsPointToPointFlow from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsPointToPointFlow from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsPointToPointFlow) Marshal() marshalCollectiveCommunicationsPointToPointFlow {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsPointToPointFlow{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsPointToPointFlow) Unmarshal() unMarshalCollectiveCommunicationsPointToPointFlow {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsPointToPointFlow{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsPointToPointFlow) ToProto() (*otg.CollectiveCommunicationsPointToPointFlow, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsPointToPointFlow) FromProto(msg *otg.CollectiveCommunicationsPointToPointFlow) (CollectiveCommunicationsPointToPointFlow, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsPointToPointFlow) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsPointToPointFlow) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsPointToPointFlow) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsPointToPointFlow) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsPointToPointFlow) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsPointToPointFlow) FromJson(value string) error {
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

func (obj *collectiveCommunicationsPointToPointFlow) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsPointToPointFlow) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsPointToPointFlow) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsPointToPointFlow) Clone() (CollectiveCommunicationsPointToPointFlow, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsPointToPointFlow()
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

// CollectiveCommunicationsPointToPointFlow is a single directed point-to-point flow: sender transmits to receiver.
type CollectiveCommunicationsPointToPointFlow interface {
	Validation
	// msg marshals CollectiveCommunicationsPointToPointFlow to protobuf object *otg.CollectiveCommunicationsPointToPointFlow
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsPointToPointFlow
	// setMsg unmarshals CollectiveCommunicationsPointToPointFlow from protobuf object *otg.CollectiveCommunicationsPointToPointFlow
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsPointToPointFlow) CollectiveCommunicationsPointToPointFlow
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsPointToPointFlow
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsPointToPointFlow
	// validate validates CollectiveCommunicationsPointToPointFlow
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsPointToPointFlow, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Sender returns uint32, set in CollectiveCommunicationsPointToPointFlow.
	Sender() uint32
	// SetSender assigns uint32 provided by user to CollectiveCommunicationsPointToPointFlow
	SetSender(value uint32) CollectiveCommunicationsPointToPointFlow
	// Receiver returns uint32, set in CollectiveCommunicationsPointToPointFlow.
	Receiver() uint32
	// SetReceiver assigns uint32 provided by user to CollectiveCommunicationsPointToPointFlow
	SetReceiver(value uint32) CollectiveCommunicationsPointToPointFlow
}

// Rank that sends on this flow.
// Sender returns a uint32
func (obj *collectiveCommunicationsPointToPointFlow) Sender() uint32 {

	return *obj.obj.Sender

}

// Rank that sends on this flow.
// SetSender sets the uint32 value in the CollectiveCommunicationsPointToPointFlow object
func (obj *collectiveCommunicationsPointToPointFlow) SetSender(value uint32) CollectiveCommunicationsPointToPointFlow {

	obj.obj.Sender = &value
	return obj
}

// Rank that receives on this flow.
// Receiver returns a uint32
func (obj *collectiveCommunicationsPointToPointFlow) Receiver() uint32 {

	return *obj.obj.Receiver

}

// Rank that receives on this flow.
// SetReceiver sets the uint32 value in the CollectiveCommunicationsPointToPointFlow object
func (obj *collectiveCommunicationsPointToPointFlow) SetReceiver(value uint32) CollectiveCommunicationsPointToPointFlow {

	obj.obj.Receiver = &value
	return obj
}

func (obj *collectiveCommunicationsPointToPointFlow) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Sender is required
	if obj.obj.Sender == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Sender is required field on interface CollectiveCommunicationsPointToPointFlow")
	}
	if obj.obj.Sender != nil {

		if *obj.obj.Sender > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= CollectiveCommunicationsPointToPointFlow.Sender <= 4294967295 but Got %d", *obj.obj.Sender))
		}

	}

	// Receiver is required
	if obj.obj.Receiver == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Receiver is required field on interface CollectiveCommunicationsPointToPointFlow")
	}
	if obj.obj.Receiver != nil {

		if *obj.obj.Receiver > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= CollectiveCommunicationsPointToPointFlow.Receiver <= 4294967295 but Got %d", *obj.obj.Receiver))
		}

	}

}

func (obj *collectiveCommunicationsPointToPointFlow) setDefault() {

}
