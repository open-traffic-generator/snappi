package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsQpNegotiation *****
type collectiveCommunicationsQpNegotiation struct {
	validation
	obj            *otg.CollectiveCommunicationsQpNegotiation
	marshaller     marshalCollectiveCommunicationsQpNegotiation
	unMarshaller   unMarshalCollectiveCommunicationsQpNegotiation
	customHolder   CollectiveCommunicationsCustomQpNegotiation
	tcpStoreHolder CollectiveCommunicationsTcpStore
}

func NewCollectiveCommunicationsQpNegotiation() CollectiveCommunicationsQpNegotiation {
	obj := collectiveCommunicationsQpNegotiation{obj: &otg.CollectiveCommunicationsQpNegotiation{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsQpNegotiation) msg() *otg.CollectiveCommunicationsQpNegotiation {
	return obj.obj
}

func (obj *collectiveCommunicationsQpNegotiation) setMsg(msg *otg.CollectiveCommunicationsQpNegotiation) CollectiveCommunicationsQpNegotiation {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsQpNegotiation struct {
	obj *collectiveCommunicationsQpNegotiation
}

type marshalCollectiveCommunicationsQpNegotiation interface {
	// ToProto marshals CollectiveCommunicationsQpNegotiation to protobuf object *otg.CollectiveCommunicationsQpNegotiation
	ToProto() (*otg.CollectiveCommunicationsQpNegotiation, error)
	// ToPbText marshals CollectiveCommunicationsQpNegotiation to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsQpNegotiation to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsQpNegotiation to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsQpNegotiation struct {
	obj *collectiveCommunicationsQpNegotiation
}

type unMarshalCollectiveCommunicationsQpNegotiation interface {
	// FromProto unmarshals CollectiveCommunicationsQpNegotiation from protobuf object *otg.CollectiveCommunicationsQpNegotiation
	FromProto(msg *otg.CollectiveCommunicationsQpNegotiation) (CollectiveCommunicationsQpNegotiation, error)
	// FromPbText unmarshals CollectiveCommunicationsQpNegotiation from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsQpNegotiation from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsQpNegotiation from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsQpNegotiation) Marshal() marshalCollectiveCommunicationsQpNegotiation {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsQpNegotiation{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsQpNegotiation) Unmarshal() unMarshalCollectiveCommunicationsQpNegotiation {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsQpNegotiation{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsQpNegotiation) ToProto() (*otg.CollectiveCommunicationsQpNegotiation, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsQpNegotiation) FromProto(msg *otg.CollectiveCommunicationsQpNegotiation) (CollectiveCommunicationsQpNegotiation, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsQpNegotiation) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsQpNegotiation) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsQpNegotiation) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsQpNegotiation) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsQpNegotiation) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsQpNegotiation) FromJson(value string) error {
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

func (obj *collectiveCommunicationsQpNegotiation) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsQpNegotiation) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsQpNegotiation) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsQpNegotiation) Clone() (CollectiveCommunicationsQpNegotiation, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsQpNegotiation()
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

func (obj *collectiveCommunicationsQpNegotiation) setNil() {
	obj.customHolder = nil
	obj.tcpStoreHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsQpNegotiation is selects the method used to negotiate Queue Pairs across ranks.
type CollectiveCommunicationsQpNegotiation interface {
	Validation
	// msg marshals CollectiveCommunicationsQpNegotiation to protobuf object *otg.CollectiveCommunicationsQpNegotiation
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsQpNegotiation
	// setMsg unmarshals CollectiveCommunicationsQpNegotiation from protobuf object *otg.CollectiveCommunicationsQpNegotiation
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsQpNegotiation) CollectiveCommunicationsQpNegotiation
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsQpNegotiation
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsQpNegotiation
	// validate validates CollectiveCommunicationsQpNegotiation
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsQpNegotiation, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsQpNegotiationChoiceEnum, set in CollectiveCommunicationsQpNegotiation
	Choice() CollectiveCommunicationsQpNegotiationChoiceEnum
	// setChoice assigns CollectiveCommunicationsQpNegotiationChoiceEnum provided by user to CollectiveCommunicationsQpNegotiation
	setChoice(value CollectiveCommunicationsQpNegotiationChoiceEnum) CollectiveCommunicationsQpNegotiation
	// HasChoice checks if Choice has been set in CollectiveCommunicationsQpNegotiation
	HasChoice() bool
	// getter for Automatic to set choice.
	Automatic()
	// getter for RdmaCm to set choice.
	RdmaCm()
	// Custom returns CollectiveCommunicationsCustomQpNegotiation, set in CollectiveCommunicationsQpNegotiation.
	// CollectiveCommunicationsCustomQpNegotiation is vendor/Implementation-specific queue pair negotiation method.
	Custom() CollectiveCommunicationsCustomQpNegotiation
	// SetCustom assigns CollectiveCommunicationsCustomQpNegotiation provided by user to CollectiveCommunicationsQpNegotiation.
	// CollectiveCommunicationsCustomQpNegotiation is vendor/Implementation-specific queue pair negotiation method.
	SetCustom(value CollectiveCommunicationsCustomQpNegotiation) CollectiveCommunicationsQpNegotiation
	// HasCustom checks if Custom has been set in CollectiveCommunicationsQpNegotiation
	HasCustom() bool
	// TcpStore returns CollectiveCommunicationsTcpStore, set in CollectiveCommunicationsQpNegotiation.
	// CollectiveCommunicationsTcpStore is rendezvous endpoint for TCP-store-based Queue Pair negotiation. Shared by every rank in the scope to which the transport applies (e.g. workload, operation etc)
	TcpStore() CollectiveCommunicationsTcpStore
	// SetTcpStore assigns CollectiveCommunicationsTcpStore provided by user to CollectiveCommunicationsQpNegotiation.
	// CollectiveCommunicationsTcpStore is rendezvous endpoint for TCP-store-based Queue Pair negotiation. Shared by every rank in the scope to which the transport applies (e.g. workload, operation etc)
	SetTcpStore(value CollectiveCommunicationsTcpStore) CollectiveCommunicationsQpNegotiation
	// HasTcpStore checks if TcpStore has been set in CollectiveCommunicationsQpNegotiation
	HasTcpStore() bool
	setNil()
}

type CollectiveCommunicationsQpNegotiationChoiceEnum string

// Enum of Choice on CollectiveCommunicationsQpNegotiation
var CollectiveCommunicationsQpNegotiationChoice = struct {
	AUTOMATIC CollectiveCommunicationsQpNegotiationChoiceEnum
	CUSTOM    CollectiveCommunicationsQpNegotiationChoiceEnum
	TCP_STORE CollectiveCommunicationsQpNegotiationChoiceEnum
	RDMA_CM   CollectiveCommunicationsQpNegotiationChoiceEnum
}{
	AUTOMATIC: CollectiveCommunicationsQpNegotiationChoiceEnum("automatic"),
	CUSTOM:    CollectiveCommunicationsQpNegotiationChoiceEnum("custom"),
	TCP_STORE: CollectiveCommunicationsQpNegotiationChoiceEnum("tcp_store"),
	RDMA_CM:   CollectiveCommunicationsQpNegotiationChoiceEnum("rdma_cm"),
}

func (obj *collectiveCommunicationsQpNegotiation) Choice() CollectiveCommunicationsQpNegotiationChoiceEnum {
	return CollectiveCommunicationsQpNegotiationChoiceEnum(obj.obj.Choice.Enum().String())
}

// getter for Automatic to set choice
func (obj *collectiveCommunicationsQpNegotiation) Automatic() {
	obj.setChoice(CollectiveCommunicationsQpNegotiationChoice.AUTOMATIC)
}

// getter for RdmaCm to set choice
func (obj *collectiveCommunicationsQpNegotiation) RdmaCm() {
	obj.setChoice(CollectiveCommunicationsQpNegotiationChoice.RDMA_CM)
}

// Selects the QP negotiation method.
// Choice returns a string
func (obj *collectiveCommunicationsQpNegotiation) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *collectiveCommunicationsQpNegotiation) setChoice(value CollectiveCommunicationsQpNegotiationChoiceEnum) CollectiveCommunicationsQpNegotiation {
	intValue, ok := otg.CollectiveCommunicationsQpNegotiation_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsQpNegotiationChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsQpNegotiation_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.TcpStore = nil
	obj.tcpStoreHolder = nil
	obj.obj.Custom = nil
	obj.customHolder = nil

	if value == CollectiveCommunicationsQpNegotiationChoice.CUSTOM {
		obj.obj.Custom = NewCollectiveCommunicationsCustomQpNegotiation().msg()
	}

	if value == CollectiveCommunicationsQpNegotiationChoice.TCP_STORE {
		obj.obj.TcpStore = NewCollectiveCommunicationsTcpStore().msg()
	}

	return obj
}

// Vendor/Implementation-specific queue pair negotiation method.
// Custom returns a CollectiveCommunicationsCustomQpNegotiation
func (obj *collectiveCommunicationsQpNegotiation) Custom() CollectiveCommunicationsCustomQpNegotiation {
	if obj.obj.Custom == nil {
		obj.setChoice(CollectiveCommunicationsQpNegotiationChoice.CUSTOM)
	}
	if obj.customHolder == nil {
		obj.customHolder = &collectiveCommunicationsCustomQpNegotiation{obj: obj.obj.Custom}
	}
	return obj.customHolder
}

// Vendor/Implementation-specific queue pair negotiation method.
// Custom returns a CollectiveCommunicationsCustomQpNegotiation
func (obj *collectiveCommunicationsQpNegotiation) HasCustom() bool {
	return obj.obj.Custom != nil
}

// Vendor/Implementation-specific queue pair negotiation method.
// SetCustom sets the CollectiveCommunicationsCustomQpNegotiation value in the CollectiveCommunicationsQpNegotiation object
func (obj *collectiveCommunicationsQpNegotiation) SetCustom(value CollectiveCommunicationsCustomQpNegotiation) CollectiveCommunicationsQpNegotiation {
	obj.setChoice(CollectiveCommunicationsQpNegotiationChoice.CUSTOM)
	obj.customHolder = nil
	obj.obj.Custom = value.msg()

	return obj
}

// TCP store rendezvous endpoint.
// TcpStore returns a CollectiveCommunicationsTcpStore
func (obj *collectiveCommunicationsQpNegotiation) TcpStore() CollectiveCommunicationsTcpStore {
	if obj.obj.TcpStore == nil {
		obj.setChoice(CollectiveCommunicationsQpNegotiationChoice.TCP_STORE)
	}
	if obj.tcpStoreHolder == nil {
		obj.tcpStoreHolder = &collectiveCommunicationsTcpStore{obj: obj.obj.TcpStore}
	}
	return obj.tcpStoreHolder
}

// TCP store rendezvous endpoint.
// TcpStore returns a CollectiveCommunicationsTcpStore
func (obj *collectiveCommunicationsQpNegotiation) HasTcpStore() bool {
	return obj.obj.TcpStore != nil
}

// TCP store rendezvous endpoint.
// SetTcpStore sets the CollectiveCommunicationsTcpStore value in the CollectiveCommunicationsQpNegotiation object
func (obj *collectiveCommunicationsQpNegotiation) SetTcpStore(value CollectiveCommunicationsTcpStore) CollectiveCommunicationsQpNegotiation {
	obj.setChoice(CollectiveCommunicationsQpNegotiationChoice.TCP_STORE)
	obj.tcpStoreHolder = nil
	obj.obj.TcpStore = value.msg()

	return obj
}

func (obj *collectiveCommunicationsQpNegotiation) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Custom != nil {

		obj.Custom().validateObj(vObj, set_default)
	}

	if obj.obj.TcpStore != nil {

		obj.TcpStore().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsQpNegotiation) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsQpNegotiationChoiceEnum

	if obj.obj.Custom != nil {
		choices_set += 1
		choice = CollectiveCommunicationsQpNegotiationChoice.CUSTOM
	}

	if obj.obj.TcpStore != nil {
		choices_set += 1
		choice = CollectiveCommunicationsQpNegotiationChoice.TCP_STORE
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(CollectiveCommunicationsQpNegotiationChoice.AUTOMATIC)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsQpNegotiation")
			}
		} else {
			intVal := otg.CollectiveCommunicationsQpNegotiation_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsQpNegotiation_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
