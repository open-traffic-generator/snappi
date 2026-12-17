package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** FlowUltraEthernetCbfcVcManual *****
type flowUltraEthernetCbfcVcManual struct {
	validation
	obj          *otg.FlowUltraEthernetCbfcVcManual
	marshaller   marshalFlowUltraEthernetCbfcVcManual
	unMarshaller unMarshalFlowUltraEthernetCbfcVcManual
}

func NewFlowUltraEthernetCbfcVcManual() FlowUltraEthernetCbfcVcManual {
	obj := flowUltraEthernetCbfcVcManual{obj: &otg.FlowUltraEthernetCbfcVcManual{}}
	obj.setDefault()
	return &obj
}

func (obj *flowUltraEthernetCbfcVcManual) msg() *otg.FlowUltraEthernetCbfcVcManual {
	return obj.obj
}

func (obj *flowUltraEthernetCbfcVcManual) setMsg(msg *otg.FlowUltraEthernetCbfcVcManual) FlowUltraEthernetCbfcVcManual {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalflowUltraEthernetCbfcVcManual struct {
	obj *flowUltraEthernetCbfcVcManual
}

type marshalFlowUltraEthernetCbfcVcManual interface {
	// ToProto marshals FlowUltraEthernetCbfcVcManual to protobuf object *otg.FlowUltraEthernetCbfcVcManual
	ToProto() (*otg.FlowUltraEthernetCbfcVcManual, error)
	// ToPbText marshals FlowUltraEthernetCbfcVcManual to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals FlowUltraEthernetCbfcVcManual to YAML text
	ToYaml() (string, error)
	// ToJson marshals FlowUltraEthernetCbfcVcManual to JSON text
	ToJson() (string, error)
}

type unMarshalflowUltraEthernetCbfcVcManual struct {
	obj *flowUltraEthernetCbfcVcManual
}

type unMarshalFlowUltraEthernetCbfcVcManual interface {
	// FromProto unmarshals FlowUltraEthernetCbfcVcManual from protobuf object *otg.FlowUltraEthernetCbfcVcManual
	FromProto(msg *otg.FlowUltraEthernetCbfcVcManual) (FlowUltraEthernetCbfcVcManual, error)
	// FromPbText unmarshals FlowUltraEthernetCbfcVcManual from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals FlowUltraEthernetCbfcVcManual from YAML text
	FromYaml(value string) error
	// FromJson unmarshals FlowUltraEthernetCbfcVcManual from JSON text
	FromJson(value string) error
}

func (obj *flowUltraEthernetCbfcVcManual) Marshal() marshalFlowUltraEthernetCbfcVcManual {
	if obj.marshaller == nil {
		obj.marshaller = &marshalflowUltraEthernetCbfcVcManual{obj: obj}
	}
	return obj.marshaller
}

func (obj *flowUltraEthernetCbfcVcManual) Unmarshal() unMarshalFlowUltraEthernetCbfcVcManual {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalflowUltraEthernetCbfcVcManual{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalflowUltraEthernetCbfcVcManual) ToProto() (*otg.FlowUltraEthernetCbfcVcManual, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalflowUltraEthernetCbfcVcManual) FromProto(msg *otg.FlowUltraEthernetCbfcVcManual) (FlowUltraEthernetCbfcVcManual, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalflowUltraEthernetCbfcVcManual) ToPbText() (string, error) {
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

func (m *unMarshalflowUltraEthernetCbfcVcManual) FromPbText(value string) error {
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

func (m *marshalflowUltraEthernetCbfcVcManual) ToYaml() (string, error) {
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

func (m *unMarshalflowUltraEthernetCbfcVcManual) FromYaml(value string) error {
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

func (m *marshalflowUltraEthernetCbfcVcManual) ToJson() (string, error) {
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

func (m *unMarshalflowUltraEthernetCbfcVcManual) FromJson(value string) error {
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

func (obj *flowUltraEthernetCbfcVcManual) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *flowUltraEthernetCbfcVcManual) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *flowUltraEthernetCbfcVcManual) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *flowUltraEthernetCbfcVcManual) Clone() (FlowUltraEthernetCbfcVcManual, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewFlowUltraEthernetCbfcVcManual()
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

// FlowUltraEthernetCbfcVcManual is fixed CBFC virtual channel assignment.
type FlowUltraEthernetCbfcVcManual interface {
	Validation
	// msg marshals FlowUltraEthernetCbfcVcManual to protobuf object *otg.FlowUltraEthernetCbfcVcManual
	// and doesn't set defaults
	msg() *otg.FlowUltraEthernetCbfcVcManual
	// setMsg unmarshals FlowUltraEthernetCbfcVcManual from protobuf object *otg.FlowUltraEthernetCbfcVcManual
	// and doesn't set defaults
	setMsg(*otg.FlowUltraEthernetCbfcVcManual) FlowUltraEthernetCbfcVcManual
	// provides marshal interface
	Marshal() marshalFlowUltraEthernetCbfcVcManual
	// provides unmarshal interface
	Unmarshal() unMarshalFlowUltraEthernetCbfcVcManual
	// validate validates FlowUltraEthernetCbfcVcManual
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (FlowUltraEthernetCbfcVcManual, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// VcId returns uint32, set in FlowUltraEthernetCbfcVcManual.
	VcId() uint32
	// SetVcId assigns uint32 provided by user to FlowUltraEthernetCbfcVcManual
	SetVcId(value uint32) FlowUltraEthernetCbfcVcManual
	// HasVcId checks if VcId has been set in FlowUltraEthernetCbfcVcManual
	HasVcId() bool
}

// The zero based number of a VC configured on the CBFC sender of the
// transmit port: the position of that VC in the sender virtual_channels
// list.
// VcId returns a uint32
func (obj *flowUltraEthernetCbfcVcManual) VcId() uint32 {

	return *obj.obj.VcId

}

// The zero based number of a VC configured on the CBFC sender of the
// transmit port: the position of that VC in the sender virtual_channels
// list.
// VcId returns a uint32
func (obj *flowUltraEthernetCbfcVcManual) HasVcId() bool {
	return obj.obj.VcId != nil
}

// The zero based number of a VC configured on the CBFC sender of the
// transmit port: the position of that VC in the sender virtual_channels
// list.
// SetVcId sets the uint32 value in the FlowUltraEthernetCbfcVcManual object
func (obj *flowUltraEthernetCbfcVcManual) SetVcId(value uint32) FlowUltraEthernetCbfcVcManual {

	obj.obj.VcId = &value
	return obj
}

func (obj *flowUltraEthernetCbfcVcManual) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.VcId != nil {

		if *obj.obj.VcId > 31 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= FlowUltraEthernetCbfcVcManual.VcId <= 31 but Got %d", *obj.obj.VcId))
		}

	}

}

func (obj *flowUltraEthernetCbfcVcManual) setDefault() {
	if obj.obj.VcId == nil {
		obj.SetVcId(0)
	}

}
