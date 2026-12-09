package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsTcpStore *****
type collectiveCommunicationsTcpStore struct {
	validation
	obj          *otg.CollectiveCommunicationsTcpStore
	marshaller   marshalCollectiveCommunicationsTcpStore
	unMarshaller unMarshalCollectiveCommunicationsTcpStore
}

func NewCollectiveCommunicationsTcpStore() CollectiveCommunicationsTcpStore {
	obj := collectiveCommunicationsTcpStore{obj: &otg.CollectiveCommunicationsTcpStore{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsTcpStore) msg() *otg.CollectiveCommunicationsTcpStore {
	return obj.obj
}

func (obj *collectiveCommunicationsTcpStore) setMsg(msg *otg.CollectiveCommunicationsTcpStore) CollectiveCommunicationsTcpStore {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsTcpStore struct {
	obj *collectiveCommunicationsTcpStore
}

type marshalCollectiveCommunicationsTcpStore interface {
	// ToProto marshals CollectiveCommunicationsTcpStore to protobuf object *otg.CollectiveCommunicationsTcpStore
	ToProto() (*otg.CollectiveCommunicationsTcpStore, error)
	// ToPbText marshals CollectiveCommunicationsTcpStore to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsTcpStore to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsTcpStore to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsTcpStore struct {
	obj *collectiveCommunicationsTcpStore
}

type unMarshalCollectiveCommunicationsTcpStore interface {
	// FromProto unmarshals CollectiveCommunicationsTcpStore from protobuf object *otg.CollectiveCommunicationsTcpStore
	FromProto(msg *otg.CollectiveCommunicationsTcpStore) (CollectiveCommunicationsTcpStore, error)
	// FromPbText unmarshals CollectiveCommunicationsTcpStore from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsTcpStore from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsTcpStore from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsTcpStore) Marshal() marshalCollectiveCommunicationsTcpStore {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsTcpStore{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsTcpStore) Unmarshal() unMarshalCollectiveCommunicationsTcpStore {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsTcpStore{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsTcpStore) ToProto() (*otg.CollectiveCommunicationsTcpStore, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsTcpStore) FromProto(msg *otg.CollectiveCommunicationsTcpStore) (CollectiveCommunicationsTcpStore, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsTcpStore) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsTcpStore) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsTcpStore) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsTcpStore) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsTcpStore) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsTcpStore) FromJson(value string) error {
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

func (obj *collectiveCommunicationsTcpStore) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsTcpStore) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsTcpStore) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsTcpStore) Clone() (CollectiveCommunicationsTcpStore, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsTcpStore()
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

// CollectiveCommunicationsTcpStore is rendezvous endpoint for TCP-store-based Queue Pair negotiation. Shared by every rank in the scope to which the transport applies (e.g. workload, operation etc)
type CollectiveCommunicationsTcpStore interface {
	Validation
	// msg marshals CollectiveCommunicationsTcpStore to protobuf object *otg.CollectiveCommunicationsTcpStore
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsTcpStore
	// setMsg unmarshals CollectiveCommunicationsTcpStore from protobuf object *otg.CollectiveCommunicationsTcpStore
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsTcpStore) CollectiveCommunicationsTcpStore
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsTcpStore
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsTcpStore
	// validate validates CollectiveCommunicationsTcpStore
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsTcpStore, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Address returns string, set in CollectiveCommunicationsTcpStore.
	Address() string
	// SetAddress assigns string provided by user to CollectiveCommunicationsTcpStore
	SetAddress(value string) CollectiveCommunicationsTcpStore
	// HasAddress checks if Address has been set in CollectiveCommunicationsTcpStore
	HasAddress() bool
	// Port returns uint32, set in CollectiveCommunicationsTcpStore.
	Port() uint32
	// SetPort assigns uint32 provided by user to CollectiveCommunicationsTcpStore
	SetPort(value uint32) CollectiveCommunicationsTcpStore
	// HasPort checks if Port has been set in CollectiveCommunicationsTcpStore
	HasPort() bool
}

// TCP store hostname or IP address.
// Address returns a string
func (obj *collectiveCommunicationsTcpStore) Address() string {

	return *obj.obj.Address

}

// TCP store hostname or IP address.
// Address returns a string
func (obj *collectiveCommunicationsTcpStore) HasAddress() bool {
	return obj.obj.Address != nil
}

// TCP store hostname or IP address.
// SetAddress sets the string value in the CollectiveCommunicationsTcpStore object
func (obj *collectiveCommunicationsTcpStore) SetAddress(value string) CollectiveCommunicationsTcpStore {

	obj.obj.Address = &value
	return obj
}

// TCP store port number.
// Port returns a uint32
func (obj *collectiveCommunicationsTcpStore) Port() uint32 {

	return *obj.obj.Port

}

// TCP store port number.
// Port returns a uint32
func (obj *collectiveCommunicationsTcpStore) HasPort() bool {
	return obj.obj.Port != nil
}

// TCP store port number.
// SetPort sets the uint32 value in the CollectiveCommunicationsTcpStore object
func (obj *collectiveCommunicationsTcpStore) SetPort(value uint32) CollectiveCommunicationsTcpStore {

	obj.obj.Port = &value
	return obj
}

func (obj *collectiveCommunicationsTcpStore) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Port != nil {

		if *obj.obj.Port < 1024 || *obj.obj.Port > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1024 <= CollectiveCommunicationsTcpStore.Port <= 65535 but Got %d", *obj.obj.Port))
		}

	}

}

func (obj *collectiveCommunicationsTcpStore) setDefault() {
	if obj.obj.Address == nil {
		obj.SetAddress("localhost")
	}
	if obj.obj.Port == nil {
		obj.SetPort(12345)
	}

}
