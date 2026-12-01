package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSimpleImplicitInfrastructure *****
type collectiveCommunicationsSimpleImplicitInfrastructure struct {
	validation
	obj          *otg.CollectiveCommunicationsSimpleImplicitInfrastructure
	marshaller   marshalCollectiveCommunicationsSimpleImplicitInfrastructure
	unMarshaller unMarshalCollectiveCommunicationsSimpleImplicitInfrastructure
}

func NewCollectiveCommunicationsSimpleImplicitInfrastructure() CollectiveCommunicationsSimpleImplicitInfrastructure {
	obj := collectiveCommunicationsSimpleImplicitInfrastructure{obj: &otg.CollectiveCommunicationsSimpleImplicitInfrastructure{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSimpleImplicitInfrastructure) msg() *otg.CollectiveCommunicationsSimpleImplicitInfrastructure {
	return obj.obj
}

func (obj *collectiveCommunicationsSimpleImplicitInfrastructure) setMsg(msg *otg.CollectiveCommunicationsSimpleImplicitInfrastructure) CollectiveCommunicationsSimpleImplicitInfrastructure {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSimpleImplicitInfrastructure struct {
	obj *collectiveCommunicationsSimpleImplicitInfrastructure
}

type marshalCollectiveCommunicationsSimpleImplicitInfrastructure interface {
	// ToProto marshals CollectiveCommunicationsSimpleImplicitInfrastructure to protobuf object *otg.CollectiveCommunicationsSimpleImplicitInfrastructure
	ToProto() (*otg.CollectiveCommunicationsSimpleImplicitInfrastructure, error)
	// ToPbText marshals CollectiveCommunicationsSimpleImplicitInfrastructure to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSimpleImplicitInfrastructure to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSimpleImplicitInfrastructure to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSimpleImplicitInfrastructure struct {
	obj *collectiveCommunicationsSimpleImplicitInfrastructure
}

type unMarshalCollectiveCommunicationsSimpleImplicitInfrastructure interface {
	// FromProto unmarshals CollectiveCommunicationsSimpleImplicitInfrastructure from protobuf object *otg.CollectiveCommunicationsSimpleImplicitInfrastructure
	FromProto(msg *otg.CollectiveCommunicationsSimpleImplicitInfrastructure) (CollectiveCommunicationsSimpleImplicitInfrastructure, error)
	// FromPbText unmarshals CollectiveCommunicationsSimpleImplicitInfrastructure from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSimpleImplicitInfrastructure from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSimpleImplicitInfrastructure from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSimpleImplicitInfrastructure) Marshal() marshalCollectiveCommunicationsSimpleImplicitInfrastructure {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSimpleImplicitInfrastructure{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSimpleImplicitInfrastructure) Unmarshal() unMarshalCollectiveCommunicationsSimpleImplicitInfrastructure {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSimpleImplicitInfrastructure{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSimpleImplicitInfrastructure) ToProto() (*otg.CollectiveCommunicationsSimpleImplicitInfrastructure, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSimpleImplicitInfrastructure) FromProto(msg *otg.CollectiveCommunicationsSimpleImplicitInfrastructure) (CollectiveCommunicationsSimpleImplicitInfrastructure, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSimpleImplicitInfrastructure) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSimpleImplicitInfrastructure) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSimpleImplicitInfrastructure) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSimpleImplicitInfrastructure) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSimpleImplicitInfrastructure) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSimpleImplicitInfrastructure) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSimpleImplicitInfrastructure) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSimpleImplicitInfrastructure) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSimpleImplicitInfrastructure) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSimpleImplicitInfrastructure) Clone() (CollectiveCommunicationsSimpleImplicitInfrastructure, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSimpleImplicitInfrastructure()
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

// CollectiveCommunicationsSimpleImplicitInfrastructure is a simple infrastructure consisting of a number of generic hosts, each with a number of XPUs, each XPU
// connected 1:1 to a NIC.
//
// To set up a number of hosts, the user will declare as many devices as there are hosts. For each host, they
// will add as many ethernets as there are XPUs in that host, with the understanding that one NIC maps to
// one XPU. The ethernets can then be connected to declared test ports.
//
// Ranks are automatically mapped to the implicitly defined XPUs as per the order of definition of devices and
// their ethernets: for each device in the order of definition, we go over each ethernet in the device, in their
// order of definition, and assign the next rank in order (0, 1, 2 etc.) to the XPU corresponding to the ethernet.
//
// With this simple mapping option, the user may not declare devices for any other purpose, as they will be
// taken to be a host.
//
// Specific implementations may introduce extra restrictions, such as requiring that all hosts define the same
// number of XPUs.
type CollectiveCommunicationsSimpleImplicitInfrastructure interface {
	Validation
	// msg marshals CollectiveCommunicationsSimpleImplicitInfrastructure to protobuf object *otg.CollectiveCommunicationsSimpleImplicitInfrastructure
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSimpleImplicitInfrastructure
	// setMsg unmarshals CollectiveCommunicationsSimpleImplicitInfrastructure from protobuf object *otg.CollectiveCommunicationsSimpleImplicitInfrastructure
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSimpleImplicitInfrastructure) CollectiveCommunicationsSimpleImplicitInfrastructure
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSimpleImplicitInfrastructure
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSimpleImplicitInfrastructure
	// validate validates CollectiveCommunicationsSimpleImplicitInfrastructure
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSimpleImplicitInfrastructure, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// XpuInterconnectBandwidthGbps returns uint32, set in CollectiveCommunicationsSimpleImplicitInfrastructure.
	XpuInterconnectBandwidthGbps() uint32
	// SetXpuInterconnectBandwidthGbps assigns uint32 provided by user to CollectiveCommunicationsSimpleImplicitInfrastructure
	SetXpuInterconnectBandwidthGbps(value uint32) CollectiveCommunicationsSimpleImplicitInfrastructure
	// HasXpuInterconnectBandwidthGbps checks if XpuInterconnectBandwidthGbps has been set in CollectiveCommunicationsSimpleImplicitInfrastructure
	HasXpuInterconnectBandwidthGbps() bool
}

// If non-zero, XPUs within the same host will be linked with a generic interconnect of the specified bandwidth, in gigabits per second. If 0, XPU interconnect will be disabled and XPUs within the same host will only communicate via the network.
// XpuInterconnectBandwidthGbps returns a uint32
func (obj *collectiveCommunicationsSimpleImplicitInfrastructure) XpuInterconnectBandwidthGbps() uint32 {

	return *obj.obj.XpuInterconnectBandwidthGbps

}

// If non-zero, XPUs within the same host will be linked with a generic interconnect of the specified bandwidth, in gigabits per second. If 0, XPU interconnect will be disabled and XPUs within the same host will only communicate via the network.
// XpuInterconnectBandwidthGbps returns a uint32
func (obj *collectiveCommunicationsSimpleImplicitInfrastructure) HasXpuInterconnectBandwidthGbps() bool {
	return obj.obj.XpuInterconnectBandwidthGbps != nil
}

// If non-zero, XPUs within the same host will be linked with a generic interconnect of the specified bandwidth, in gigabits per second. If 0, XPU interconnect will be disabled and XPUs within the same host will only communicate via the network.
// SetXpuInterconnectBandwidthGbps sets the uint32 value in the CollectiveCommunicationsSimpleImplicitInfrastructure object
func (obj *collectiveCommunicationsSimpleImplicitInfrastructure) SetXpuInterconnectBandwidthGbps(value uint32) CollectiveCommunicationsSimpleImplicitInfrastructure {

	obj.obj.XpuInterconnectBandwidthGbps = &value
	return obj
}

func (obj *collectiveCommunicationsSimpleImplicitInfrastructure) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.XpuInterconnectBandwidthGbps != nil {

		if *obj.obj.XpuInterconnectBandwidthGbps > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= CollectiveCommunicationsSimpleImplicitInfrastructure.XpuInterconnectBandwidthGbps <= 4294967295 but Got %d", *obj.obj.XpuInterconnectBandwidthGbps))
		}

	}

}

func (obj *collectiveCommunicationsSimpleImplicitInfrastructure) setDefault() {
	if obj.obj.XpuInterconnectBandwidthGbps == nil {
		obj.SetXpuInterconnectBandwidthGbps(1600)
	}

}
