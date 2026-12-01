package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsRocev2TransportSettings *****
type collectiveCommunicationsRocev2TransportSettings struct {
	validation
	obj                 *otg.CollectiveCommunicationsRocev2TransportSettings
	marshaller          marshalCollectiveCommunicationsRocev2TransportSettings
	unMarshaller        unMarshalCollectiveCommunicationsRocev2TransportSettings
	qpNegotiationHolder CollectiveCommunicationsQpNegotiation
}

func NewCollectiveCommunicationsRocev2TransportSettings() CollectiveCommunicationsRocev2TransportSettings {
	obj := collectiveCommunicationsRocev2TransportSettings{obj: &otg.CollectiveCommunicationsRocev2TransportSettings{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsRocev2TransportSettings) msg() *otg.CollectiveCommunicationsRocev2TransportSettings {
	return obj.obj
}

func (obj *collectiveCommunicationsRocev2TransportSettings) setMsg(msg *otg.CollectiveCommunicationsRocev2TransportSettings) CollectiveCommunicationsRocev2TransportSettings {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsRocev2TransportSettings struct {
	obj *collectiveCommunicationsRocev2TransportSettings
}

type marshalCollectiveCommunicationsRocev2TransportSettings interface {
	// ToProto marshals CollectiveCommunicationsRocev2TransportSettings to protobuf object *otg.CollectiveCommunicationsRocev2TransportSettings
	ToProto() (*otg.CollectiveCommunicationsRocev2TransportSettings, error)
	// ToPbText marshals CollectiveCommunicationsRocev2TransportSettings to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsRocev2TransportSettings to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsRocev2TransportSettings to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsRocev2TransportSettings struct {
	obj *collectiveCommunicationsRocev2TransportSettings
}

type unMarshalCollectiveCommunicationsRocev2TransportSettings interface {
	// FromProto unmarshals CollectiveCommunicationsRocev2TransportSettings from protobuf object *otg.CollectiveCommunicationsRocev2TransportSettings
	FromProto(msg *otg.CollectiveCommunicationsRocev2TransportSettings) (CollectiveCommunicationsRocev2TransportSettings, error)
	// FromPbText unmarshals CollectiveCommunicationsRocev2TransportSettings from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsRocev2TransportSettings from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsRocev2TransportSettings from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsRocev2TransportSettings) Marshal() marshalCollectiveCommunicationsRocev2TransportSettings {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsRocev2TransportSettings{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsRocev2TransportSettings) Unmarshal() unMarshalCollectiveCommunicationsRocev2TransportSettings {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsRocev2TransportSettings{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsRocev2TransportSettings) ToProto() (*otg.CollectiveCommunicationsRocev2TransportSettings, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsRocev2TransportSettings) FromProto(msg *otg.CollectiveCommunicationsRocev2TransportSettings) (CollectiveCommunicationsRocev2TransportSettings, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsRocev2TransportSettings) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsRocev2TransportSettings) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsRocev2TransportSettings) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsRocev2TransportSettings) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsRocev2TransportSettings) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsRocev2TransportSettings) FromJson(value string) error {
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

func (obj *collectiveCommunicationsRocev2TransportSettings) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsRocev2TransportSettings) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsRocev2TransportSettings) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsRocev2TransportSettings) Clone() (CollectiveCommunicationsRocev2TransportSettings, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsRocev2TransportSettings()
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

func (obj *collectiveCommunicationsRocev2TransportSettings) setNil() {
	obj.qpNegotiationHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsRocev2TransportSettings is workload-level RoCEv2 transport settings, applied uniformly across every rank pair using this transport.
type CollectiveCommunicationsRocev2TransportSettings interface {
	Validation
	// msg marshals CollectiveCommunicationsRocev2TransportSettings to protobuf object *otg.CollectiveCommunicationsRocev2TransportSettings
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsRocev2TransportSettings
	// setMsg unmarshals CollectiveCommunicationsRocev2TransportSettings from protobuf object *otg.CollectiveCommunicationsRocev2TransportSettings
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsRocev2TransportSettings) CollectiveCommunicationsRocev2TransportSettings
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsRocev2TransportSettings
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsRocev2TransportSettings
	// validate validates CollectiveCommunicationsRocev2TransportSettings
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsRocev2TransportSettings, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// RdmaMessageSize returns uint32, set in CollectiveCommunicationsRocev2TransportSettings.
	RdmaMessageSize() uint32
	// SetRdmaMessageSize assigns uint32 provided by user to CollectiveCommunicationsRocev2TransportSettings
	SetRdmaMessageSize(value uint32) CollectiveCommunicationsRocev2TransportSettings
	// HasRdmaMessageSize checks if RdmaMessageSize has been set in CollectiveCommunicationsRocev2TransportSettings
	HasRdmaMessageSize() bool
	// QpsPerRankpair returns uint32, set in CollectiveCommunicationsRocev2TransportSettings.
	QpsPerRankpair() uint32
	// SetQpsPerRankpair assigns uint32 provided by user to CollectiveCommunicationsRocev2TransportSettings
	SetQpsPerRankpair(value uint32) CollectiveCommunicationsRocev2TransportSettings
	// HasQpsPerRankpair checks if QpsPerRankpair has been set in CollectiveCommunicationsRocev2TransportSettings
	HasQpsPerRankpair() bool
	// Verb returns CollectiveCommunicationsRocev2TransportSettingsVerbEnum, set in CollectiveCommunicationsRocev2TransportSettings
	Verb() CollectiveCommunicationsRocev2TransportSettingsVerbEnum
	// SetVerb assigns CollectiveCommunicationsRocev2TransportSettingsVerbEnum provided by user to CollectiveCommunicationsRocev2TransportSettings
	SetVerb(value CollectiveCommunicationsRocev2TransportSettingsVerbEnum) CollectiveCommunicationsRocev2TransportSettings
	// HasVerb checks if Verb has been set in CollectiveCommunicationsRocev2TransportSettings
	HasVerb() bool
	// ReuseQps returns bool, set in CollectiveCommunicationsRocev2TransportSettings.
	ReuseQps() bool
	// SetReuseQps assigns bool provided by user to CollectiveCommunicationsRocev2TransportSettings
	SetReuseQps(value bool) CollectiveCommunicationsRocev2TransportSettings
	// HasReuseQps checks if ReuseQps has been set in CollectiveCommunicationsRocev2TransportSettings
	HasReuseQps() bool
	// QpNegotiation returns CollectiveCommunicationsQpNegotiation, set in CollectiveCommunicationsRocev2TransportSettings.
	// CollectiveCommunicationsQpNegotiation is selects the method used to negotiate Queue Pairs across ranks.
	QpNegotiation() CollectiveCommunicationsQpNegotiation
	// SetQpNegotiation assigns CollectiveCommunicationsQpNegotiation provided by user to CollectiveCommunicationsRocev2TransportSettings.
	// CollectiveCommunicationsQpNegotiation is selects the method used to negotiate Queue Pairs across ranks.
	SetQpNegotiation(value CollectiveCommunicationsQpNegotiation) CollectiveCommunicationsRocev2TransportSettings
	// HasQpNegotiation checks if QpNegotiation has been set in CollectiveCommunicationsRocev2TransportSettings
	HasQpNegotiation() bool
	setNil()
}

// (Maximum) RDMA message size in bytes.
// RdmaMessageSize returns a uint32
func (obj *collectiveCommunicationsRocev2TransportSettings) RdmaMessageSize() uint32 {

	return *obj.obj.RdmaMessageSize

}

// (Maximum) RDMA message size in bytes.
// RdmaMessageSize returns a uint32
func (obj *collectiveCommunicationsRocev2TransportSettings) HasRdmaMessageSize() bool {
	return obj.obj.RdmaMessageSize != nil
}

// (Maximum) RDMA message size in bytes.
// SetRdmaMessageSize sets the uint32 value in the CollectiveCommunicationsRocev2TransportSettings object
func (obj *collectiveCommunicationsRocev2TransportSettings) SetRdmaMessageSize(value uint32) CollectiveCommunicationsRocev2TransportSettings {

	obj.obj.RdmaMessageSize = &value
	return obj
}

// Number of Queue Pairs per rank pair.
// QpsPerRankpair returns a uint32
func (obj *collectiveCommunicationsRocev2TransportSettings) QpsPerRankpair() uint32 {

	return *obj.obj.QpsPerRankpair

}

// Number of Queue Pairs per rank pair.
// QpsPerRankpair returns a uint32
func (obj *collectiveCommunicationsRocev2TransportSettings) HasQpsPerRankpair() bool {
	return obj.obj.QpsPerRankpair != nil
}

// Number of Queue Pairs per rank pair.
// SetQpsPerRankpair sets the uint32 value in the CollectiveCommunicationsRocev2TransportSettings object
func (obj *collectiveCommunicationsRocev2TransportSettings) SetQpsPerRankpair(value uint32) CollectiveCommunicationsRocev2TransportSettings {

	obj.obj.QpsPerRankpair = &value
	return obj
}

type CollectiveCommunicationsRocev2TransportSettingsVerbEnum string

// Enum of Verb on CollectiveCommunicationsRocev2TransportSettings
var CollectiveCommunicationsRocev2TransportSettingsVerb = struct {
	WRITE CollectiveCommunicationsRocev2TransportSettingsVerbEnum
	SEND  CollectiveCommunicationsRocev2TransportSettingsVerbEnum
}{
	WRITE: CollectiveCommunicationsRocev2TransportSettingsVerbEnum("write"),
	SEND:  CollectiveCommunicationsRocev2TransportSettingsVerbEnum("send"),
}

func (obj *collectiveCommunicationsRocev2TransportSettings) Verb() CollectiveCommunicationsRocev2TransportSettingsVerbEnum {
	return CollectiveCommunicationsRocev2TransportSettingsVerbEnum(obj.obj.Verb.Enum().String())
}

// RDMA verb used for data transfers in collective communication operations. Default is write.
// Verb returns a string
func (obj *collectiveCommunicationsRocev2TransportSettings) HasVerb() bool {
	return obj.obj.Verb != nil
}

func (obj *collectiveCommunicationsRocev2TransportSettings) SetVerb(value CollectiveCommunicationsRocev2TransportSettingsVerbEnum) CollectiveCommunicationsRocev2TransportSettings {
	intValue, ok := otg.CollectiveCommunicationsRocev2TransportSettings_Verb_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsRocev2TransportSettingsVerbEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsRocev2TransportSettings_Verb_Enum(intValue)
	obj.obj.Verb = &enumValue

	return obj
}

// Enable reuse of Queue Pairs (QPs) for RDMA messages between a rank pair, rather than opening a new QP per message.
// ReuseQps returns a bool
func (obj *collectiveCommunicationsRocev2TransportSettings) ReuseQps() bool {

	return *obj.obj.ReuseQps

}

// Enable reuse of Queue Pairs (QPs) for RDMA messages between a rank pair, rather than opening a new QP per message.
// ReuseQps returns a bool
func (obj *collectiveCommunicationsRocev2TransportSettings) HasReuseQps() bool {
	return obj.obj.ReuseQps != nil
}

// Enable reuse of Queue Pairs (QPs) for RDMA messages between a rank pair, rather than opening a new QP per message.
// SetReuseQps sets the bool value in the CollectiveCommunicationsRocev2TransportSettings object
func (obj *collectiveCommunicationsRocev2TransportSettings) SetReuseQps(value bool) CollectiveCommunicationsRocev2TransportSettings {

	obj.obj.ReuseQps = &value
	return obj
}

// Queue Pair negotiation method.
// QpNegotiation returns a CollectiveCommunicationsQpNegotiation
func (obj *collectiveCommunicationsRocev2TransportSettings) QpNegotiation() CollectiveCommunicationsQpNegotiation {
	if obj.obj.QpNegotiation == nil {
		obj.obj.QpNegotiation = NewCollectiveCommunicationsQpNegotiation().msg()
	}
	if obj.qpNegotiationHolder == nil {
		obj.qpNegotiationHolder = &collectiveCommunicationsQpNegotiation{obj: obj.obj.QpNegotiation}
	}
	return obj.qpNegotiationHolder
}

// Queue Pair negotiation method.
// QpNegotiation returns a CollectiveCommunicationsQpNegotiation
func (obj *collectiveCommunicationsRocev2TransportSettings) HasQpNegotiation() bool {
	return obj.obj.QpNegotiation != nil
}

// Queue Pair negotiation method.
// SetQpNegotiation sets the CollectiveCommunicationsQpNegotiation value in the CollectiveCommunicationsRocev2TransportSettings object
func (obj *collectiveCommunicationsRocev2TransportSettings) SetQpNegotiation(value CollectiveCommunicationsQpNegotiation) CollectiveCommunicationsRocev2TransportSettings {

	obj.qpNegotiationHolder = nil
	obj.obj.QpNegotiation = value.msg()

	return obj
}

func (obj *collectiveCommunicationsRocev2TransportSettings) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.RdmaMessageSize != nil {

		if *obj.obj.RdmaMessageSize < 1 || *obj.obj.RdmaMessageSize > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= CollectiveCommunicationsRocev2TransportSettings.RdmaMessageSize <= 4294967295 but Got %d", *obj.obj.RdmaMessageSize))
		}

	}

	if obj.obj.QpsPerRankpair != nil {

		if *obj.obj.QpsPerRankpair < 1 || *obj.obj.QpsPerRankpair > 128 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= CollectiveCommunicationsRocev2TransportSettings.QpsPerRankpair <= 128 but Got %d", *obj.obj.QpsPerRankpair))
		}

	}

	if obj.obj.QpNegotiation != nil {

		obj.QpNegotiation().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsRocev2TransportSettings) setDefault() {
	if obj.obj.RdmaMessageSize == nil {
		obj.SetRdmaMessageSize(131072)
	}
	if obj.obj.QpsPerRankpair == nil {
		obj.SetQpsPerRankpair(1)
	}
	if obj.obj.Verb == nil {
		obj.SetVerb(CollectiveCommunicationsRocev2TransportSettingsVerb.WRITE)

	}
	if obj.obj.ReuseQps == nil {
		obj.SetReuseQps(true)
	}

}
