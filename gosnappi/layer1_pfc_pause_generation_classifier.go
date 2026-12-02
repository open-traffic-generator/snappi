package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** Layer1PfcPauseGenerationClassifier *****
type layer1PfcPauseGenerationClassifier struct {
	validation
	obj          *otg.Layer1PfcPauseGenerationClassifier
	marshaller   marshalLayer1PfcPauseGenerationClassifier
	unMarshaller unMarshalLayer1PfcPauseGenerationClassifier
	dscpHolder   Layer1PfcPauseGenerationClassifierDscp
}

func NewLayer1PfcPauseGenerationClassifier() Layer1PfcPauseGenerationClassifier {
	obj := layer1PfcPauseGenerationClassifier{obj: &otg.Layer1PfcPauseGenerationClassifier{}}
	obj.setDefault()
	return &obj
}

func (obj *layer1PfcPauseGenerationClassifier) msg() *otg.Layer1PfcPauseGenerationClassifier {
	return obj.obj
}

func (obj *layer1PfcPauseGenerationClassifier) setMsg(msg *otg.Layer1PfcPauseGenerationClassifier) Layer1PfcPauseGenerationClassifier {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshallayer1PfcPauseGenerationClassifier struct {
	obj *layer1PfcPauseGenerationClassifier
}

type marshalLayer1PfcPauseGenerationClassifier interface {
	// ToProto marshals Layer1PfcPauseGenerationClassifier to protobuf object *otg.Layer1PfcPauseGenerationClassifier
	ToProto() (*otg.Layer1PfcPauseGenerationClassifier, error)
	// ToPbText marshals Layer1PfcPauseGenerationClassifier to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals Layer1PfcPauseGenerationClassifier to YAML text
	ToYaml() (string, error)
	// ToJson marshals Layer1PfcPauseGenerationClassifier to JSON text
	ToJson() (string, error)
}

type unMarshallayer1PfcPauseGenerationClassifier struct {
	obj *layer1PfcPauseGenerationClassifier
}

type unMarshalLayer1PfcPauseGenerationClassifier interface {
	// FromProto unmarshals Layer1PfcPauseGenerationClassifier from protobuf object *otg.Layer1PfcPauseGenerationClassifier
	FromProto(msg *otg.Layer1PfcPauseGenerationClassifier) (Layer1PfcPauseGenerationClassifier, error)
	// FromPbText unmarshals Layer1PfcPauseGenerationClassifier from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals Layer1PfcPauseGenerationClassifier from YAML text
	FromYaml(value string) error
	// FromJson unmarshals Layer1PfcPauseGenerationClassifier from JSON text
	FromJson(value string) error
}

func (obj *layer1PfcPauseGenerationClassifier) Marshal() marshalLayer1PfcPauseGenerationClassifier {
	if obj.marshaller == nil {
		obj.marshaller = &marshallayer1PfcPauseGenerationClassifier{obj: obj}
	}
	return obj.marshaller
}

func (obj *layer1PfcPauseGenerationClassifier) Unmarshal() unMarshalLayer1PfcPauseGenerationClassifier {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshallayer1PfcPauseGenerationClassifier{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshallayer1PfcPauseGenerationClassifier) ToProto() (*otg.Layer1PfcPauseGenerationClassifier, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshallayer1PfcPauseGenerationClassifier) FromProto(msg *otg.Layer1PfcPauseGenerationClassifier) (Layer1PfcPauseGenerationClassifier, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshallayer1PfcPauseGenerationClassifier) ToPbText() (string, error) {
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

func (m *unMarshallayer1PfcPauseGenerationClassifier) FromPbText(value string) error {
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

func (m *marshallayer1PfcPauseGenerationClassifier) ToYaml() (string, error) {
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

func (m *unMarshallayer1PfcPauseGenerationClassifier) FromYaml(value string) error {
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

func (m *marshallayer1PfcPauseGenerationClassifier) ToJson() (string, error) {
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

func (m *unMarshallayer1PfcPauseGenerationClassifier) FromJson(value string) error {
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

func (obj *layer1PfcPauseGenerationClassifier) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *layer1PfcPauseGenerationClassifier) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *layer1PfcPauseGenerationClassifier) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *layer1PfcPauseGenerationClassifier) Clone() (Layer1PfcPauseGenerationClassifier, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewLayer1PfcPauseGenerationClassifier()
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

func (obj *layer1PfcPauseGenerationClassifier) setNil() {
	obj.dscpHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// Layer1PfcPauseGenerationClassifier is packet classification for one priority of PFC pause generation.
type Layer1PfcPauseGenerationClassifier interface {
	Validation
	// msg marshals Layer1PfcPauseGenerationClassifier to protobuf object *otg.Layer1PfcPauseGenerationClassifier
	// and doesn't set defaults
	msg() *otg.Layer1PfcPauseGenerationClassifier
	// setMsg unmarshals Layer1PfcPauseGenerationClassifier from protobuf object *otg.Layer1PfcPauseGenerationClassifier
	// and doesn't set defaults
	setMsg(*otg.Layer1PfcPauseGenerationClassifier) Layer1PfcPauseGenerationClassifier
	// provides marshal interface
	Marshal() marshalLayer1PfcPauseGenerationClassifier
	// provides unmarshal interface
	Unmarshal() unMarshalLayer1PfcPauseGenerationClassifier
	// validate validates Layer1PfcPauseGenerationClassifier
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (Layer1PfcPauseGenerationClassifier, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns Layer1PfcPauseGenerationClassifierChoiceEnum, set in Layer1PfcPauseGenerationClassifier
	Choice() Layer1PfcPauseGenerationClassifierChoiceEnum
	// setChoice assigns Layer1PfcPauseGenerationClassifierChoiceEnum provided by user to Layer1PfcPauseGenerationClassifier
	setChoice(value Layer1PfcPauseGenerationClassifierChoiceEnum) Layer1PfcPauseGenerationClassifier
	// HasChoice checks if Choice has been set in Layer1PfcPauseGenerationClassifier
	HasChoice() bool
	// Dscp returns Layer1PfcPauseGenerationClassifierDscp, set in Layer1PfcPauseGenerationClassifier.
	// Layer1PfcPauseGenerationClassifierDscp is classification by IPv4/IPv6 DSCP (RFC 2474). DSCP is not carried in the generated PFC frames; it only selects which received traffic fills the buffer.
	Dscp() Layer1PfcPauseGenerationClassifierDscp
	// SetDscp assigns Layer1PfcPauseGenerationClassifierDscp provided by user to Layer1PfcPauseGenerationClassifier.
	// Layer1PfcPauseGenerationClassifierDscp is classification by IPv4/IPv6 DSCP (RFC 2474). DSCP is not carried in the generated PFC frames; it only selects which received traffic fills the buffer.
	SetDscp(value Layer1PfcPauseGenerationClassifierDscp) Layer1PfcPauseGenerationClassifier
	// HasDscp checks if Dscp has been set in Layer1PfcPauseGenerationClassifier
	HasDscp() bool
	setNil()
}

type Layer1PfcPauseGenerationClassifierChoiceEnum string

// Enum of Choice on Layer1PfcPauseGenerationClassifier
var Layer1PfcPauseGenerationClassifierChoice = struct {
	DSCP Layer1PfcPauseGenerationClassifierChoiceEnum
}{
	DSCP: Layer1PfcPauseGenerationClassifierChoiceEnum("dscp"),
}

func (obj *layer1PfcPauseGenerationClassifier) Choice() Layer1PfcPauseGenerationClassifierChoiceEnum {
	return Layer1PfcPauseGenerationClassifierChoiceEnum(obj.obj.Choice.Enum().String())
}

// The packet field used for classification.
// Choice returns a string
func (obj *layer1PfcPauseGenerationClassifier) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *layer1PfcPauseGenerationClassifier) setChoice(value Layer1PfcPauseGenerationClassifierChoiceEnum) Layer1PfcPauseGenerationClassifier {
	intValue, ok := otg.Layer1PfcPauseGenerationClassifier_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on Layer1PfcPauseGenerationClassifierChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.Layer1PfcPauseGenerationClassifier_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Dscp = nil
	obj.dscpHolder = nil

	if value == Layer1PfcPauseGenerationClassifierChoice.DSCP {
		obj.obj.Dscp = NewLayer1PfcPauseGenerationClassifierDscp().msg()
	}

	return obj
}

// Classification by the DSCP of received IPv4/IPv6 packets.
// Dscp returns a Layer1PfcPauseGenerationClassifierDscp
func (obj *layer1PfcPauseGenerationClassifier) Dscp() Layer1PfcPauseGenerationClassifierDscp {
	if obj.obj.Dscp == nil {
		obj.setChoice(Layer1PfcPauseGenerationClassifierChoice.DSCP)
	}
	if obj.dscpHolder == nil {
		obj.dscpHolder = &layer1PfcPauseGenerationClassifierDscp{obj: obj.obj.Dscp}
	}
	return obj.dscpHolder
}

// Classification by the DSCP of received IPv4/IPv6 packets.
// Dscp returns a Layer1PfcPauseGenerationClassifierDscp
func (obj *layer1PfcPauseGenerationClassifier) HasDscp() bool {
	return obj.obj.Dscp != nil
}

// Classification by the DSCP of received IPv4/IPv6 packets.
// SetDscp sets the Layer1PfcPauseGenerationClassifierDscp value in the Layer1PfcPauseGenerationClassifier object
func (obj *layer1PfcPauseGenerationClassifier) SetDscp(value Layer1PfcPauseGenerationClassifierDscp) Layer1PfcPauseGenerationClassifier {
	obj.setChoice(Layer1PfcPauseGenerationClassifierChoice.DSCP)
	obj.dscpHolder = nil
	obj.obj.Dscp = value.msg()

	return obj
}

func (obj *layer1PfcPauseGenerationClassifier) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Dscp != nil {

		obj.Dscp().validateObj(vObj, set_default)
	}

}

func (obj *layer1PfcPauseGenerationClassifier) setDefault() {
	var choices_set int = 0
	var choice Layer1PfcPauseGenerationClassifierChoiceEnum

	if obj.obj.Dscp != nil {
		choices_set += 1
		choice = Layer1PfcPauseGenerationClassifierChoice.DSCP
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(Layer1PfcPauseGenerationClassifierChoice.DSCP)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in Layer1PfcPauseGenerationClassifier")
			}
		} else {
			intVal := otg.Layer1PfcPauseGenerationClassifier_Choice_Enum_value[string(choice)]
			enumValue := otg.Layer1PfcPauseGenerationClassifier_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
