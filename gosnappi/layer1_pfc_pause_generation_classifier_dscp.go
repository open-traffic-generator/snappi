package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** Layer1PfcPauseGenerationClassifierDscp *****
type layer1PfcPauseGenerationClassifierDscp struct {
	validation
	obj          *otg.Layer1PfcPauseGenerationClassifierDscp
	marshaller   marshalLayer1PfcPauseGenerationClassifierDscp
	unMarshaller unMarshalLayer1PfcPauseGenerationClassifierDscp
}

func NewLayer1PfcPauseGenerationClassifierDscp() Layer1PfcPauseGenerationClassifierDscp {
	obj := layer1PfcPauseGenerationClassifierDscp{obj: &otg.Layer1PfcPauseGenerationClassifierDscp{}}
	obj.setDefault()
	return &obj
}

func (obj *layer1PfcPauseGenerationClassifierDscp) msg() *otg.Layer1PfcPauseGenerationClassifierDscp {
	return obj.obj
}

func (obj *layer1PfcPauseGenerationClassifierDscp) setMsg(msg *otg.Layer1PfcPauseGenerationClassifierDscp) Layer1PfcPauseGenerationClassifierDscp {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshallayer1PfcPauseGenerationClassifierDscp struct {
	obj *layer1PfcPauseGenerationClassifierDscp
}

type marshalLayer1PfcPauseGenerationClassifierDscp interface {
	// ToProto marshals Layer1PfcPauseGenerationClassifierDscp to protobuf object *otg.Layer1PfcPauseGenerationClassifierDscp
	ToProto() (*otg.Layer1PfcPauseGenerationClassifierDscp, error)
	// ToPbText marshals Layer1PfcPauseGenerationClassifierDscp to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals Layer1PfcPauseGenerationClassifierDscp to YAML text
	ToYaml() (string, error)
	// ToJson marshals Layer1PfcPauseGenerationClassifierDscp to JSON text
	ToJson() (string, error)
}

type unMarshallayer1PfcPauseGenerationClassifierDscp struct {
	obj *layer1PfcPauseGenerationClassifierDscp
}

type unMarshalLayer1PfcPauseGenerationClassifierDscp interface {
	// FromProto unmarshals Layer1PfcPauseGenerationClassifierDscp from protobuf object *otg.Layer1PfcPauseGenerationClassifierDscp
	FromProto(msg *otg.Layer1PfcPauseGenerationClassifierDscp) (Layer1PfcPauseGenerationClassifierDscp, error)
	// FromPbText unmarshals Layer1PfcPauseGenerationClassifierDscp from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals Layer1PfcPauseGenerationClassifierDscp from YAML text
	FromYaml(value string) error
	// FromJson unmarshals Layer1PfcPauseGenerationClassifierDscp from JSON text
	FromJson(value string) error
}

func (obj *layer1PfcPauseGenerationClassifierDscp) Marshal() marshalLayer1PfcPauseGenerationClassifierDscp {
	if obj.marshaller == nil {
		obj.marshaller = &marshallayer1PfcPauseGenerationClassifierDscp{obj: obj}
	}
	return obj.marshaller
}

func (obj *layer1PfcPauseGenerationClassifierDscp) Unmarshal() unMarshalLayer1PfcPauseGenerationClassifierDscp {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshallayer1PfcPauseGenerationClassifierDscp{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshallayer1PfcPauseGenerationClassifierDscp) ToProto() (*otg.Layer1PfcPauseGenerationClassifierDscp, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshallayer1PfcPauseGenerationClassifierDscp) FromProto(msg *otg.Layer1PfcPauseGenerationClassifierDscp) (Layer1PfcPauseGenerationClassifierDscp, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshallayer1PfcPauseGenerationClassifierDscp) ToPbText() (string, error) {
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

func (m *unMarshallayer1PfcPauseGenerationClassifierDscp) FromPbText(value string) error {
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

func (m *marshallayer1PfcPauseGenerationClassifierDscp) ToYaml() (string, error) {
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

func (m *unMarshallayer1PfcPauseGenerationClassifierDscp) FromYaml(value string) error {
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

func (m *marshallayer1PfcPauseGenerationClassifierDscp) ToJson() (string, error) {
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

func (m *unMarshallayer1PfcPauseGenerationClassifierDscp) FromJson(value string) error {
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

func (obj *layer1PfcPauseGenerationClassifierDscp) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *layer1PfcPauseGenerationClassifierDscp) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *layer1PfcPauseGenerationClassifierDscp) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *layer1PfcPauseGenerationClassifierDscp) Clone() (Layer1PfcPauseGenerationClassifierDscp, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewLayer1PfcPauseGenerationClassifierDscp()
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

// Layer1PfcPauseGenerationClassifierDscp is classification by IPv4/IPv6 DSCP (RFC 2474). DSCP is not carried in the generated PFC frames; it only selects which received traffic fills the buffer.
type Layer1PfcPauseGenerationClassifierDscp interface {
	Validation
	// msg marshals Layer1PfcPauseGenerationClassifierDscp to protobuf object *otg.Layer1PfcPauseGenerationClassifierDscp
	// and doesn't set defaults
	msg() *otg.Layer1PfcPauseGenerationClassifierDscp
	// setMsg unmarshals Layer1PfcPauseGenerationClassifierDscp from protobuf object *otg.Layer1PfcPauseGenerationClassifierDscp
	// and doesn't set defaults
	setMsg(*otg.Layer1PfcPauseGenerationClassifierDscp) Layer1PfcPauseGenerationClassifierDscp
	// provides marshal interface
	Marshal() marshalLayer1PfcPauseGenerationClassifierDscp
	// provides unmarshal interface
	Unmarshal() unMarshalLayer1PfcPauseGenerationClassifierDscp
	// validate validates Layer1PfcPauseGenerationClassifierDscp
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (Layer1PfcPauseGenerationClassifierDscp, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Values returns []uint32, set in Layer1PfcPauseGenerationClassifierDscp.
	Values() []uint32
	// SetValues assigns []uint32 provided by user to Layer1PfcPauseGenerationClassifierDscp
	SetValues(value []uint32) Layer1PfcPauseGenerationClassifierDscp
}

// DSCP values counted into this priority's buffer. A DSCP value shall not appear in more than one entry of priorities; an implementation shall reject an overlapping configuration.
// Values returns a []uint32
func (obj *layer1PfcPauseGenerationClassifierDscp) Values() []uint32 {
	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	return obj.obj.Values
}

// DSCP values counted into this priority's buffer. A DSCP value shall not appear in more than one entry of priorities; an implementation shall reject an overlapping configuration.
// SetValues sets the []uint32 value in the Layer1PfcPauseGenerationClassifierDscp object
func (obj *layer1PfcPauseGenerationClassifierDscp) SetValues(value []uint32) Layer1PfcPauseGenerationClassifierDscp {

	if obj.obj.Values == nil {
		obj.obj.Values = make([]uint32, 0)
	}
	obj.obj.Values = value

	return obj
}

func (obj *layer1PfcPauseGenerationClassifierDscp) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Values != nil {

		for _, item := range obj.obj.Values {
			if item > 63 {
				vObj.validationErrors = append(
					vObj.validationErrors,
					fmt.Sprintf("min(uint32) <= Layer1PfcPauseGenerationClassifierDscp.Values <= 63 but Got %d", item))
			}

		}

	}

}

func (obj *layer1PfcPauseGenerationClassifierDscp) setDefault() {

}
