package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** Layer1PfcPauseGenerationPriority *****
type layer1PfcPauseGenerationPriority struct {
	validation
	obj              *otg.Layer1PfcPauseGenerationPriority
	marshaller       marshalLayer1PfcPauseGenerationPriority
	unMarshaller     unMarshalLayer1PfcPauseGenerationPriority
	classifierHolder Layer1PfcPauseGenerationClassifier
}

func NewLayer1PfcPauseGenerationPriority() Layer1PfcPauseGenerationPriority {
	obj := layer1PfcPauseGenerationPriority{obj: &otg.Layer1PfcPauseGenerationPriority{}}
	obj.setDefault()
	return &obj
}

func (obj *layer1PfcPauseGenerationPriority) msg() *otg.Layer1PfcPauseGenerationPriority {
	return obj.obj
}

func (obj *layer1PfcPauseGenerationPriority) setMsg(msg *otg.Layer1PfcPauseGenerationPriority) Layer1PfcPauseGenerationPriority {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshallayer1PfcPauseGenerationPriority struct {
	obj *layer1PfcPauseGenerationPriority
}

type marshalLayer1PfcPauseGenerationPriority interface {
	// ToProto marshals Layer1PfcPauseGenerationPriority to protobuf object *otg.Layer1PfcPauseGenerationPriority
	ToProto() (*otg.Layer1PfcPauseGenerationPriority, error)
	// ToPbText marshals Layer1PfcPauseGenerationPriority to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals Layer1PfcPauseGenerationPriority to YAML text
	ToYaml() (string, error)
	// ToJson marshals Layer1PfcPauseGenerationPriority to JSON text
	ToJson() (string, error)
}

type unMarshallayer1PfcPauseGenerationPriority struct {
	obj *layer1PfcPauseGenerationPriority
}

type unMarshalLayer1PfcPauseGenerationPriority interface {
	// FromProto unmarshals Layer1PfcPauseGenerationPriority from protobuf object *otg.Layer1PfcPauseGenerationPriority
	FromProto(msg *otg.Layer1PfcPauseGenerationPriority) (Layer1PfcPauseGenerationPriority, error)
	// FromPbText unmarshals Layer1PfcPauseGenerationPriority from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals Layer1PfcPauseGenerationPriority from YAML text
	FromYaml(value string) error
	// FromJson unmarshals Layer1PfcPauseGenerationPriority from JSON text
	FromJson(value string) error
}

func (obj *layer1PfcPauseGenerationPriority) Marshal() marshalLayer1PfcPauseGenerationPriority {
	if obj.marshaller == nil {
		obj.marshaller = &marshallayer1PfcPauseGenerationPriority{obj: obj}
	}
	return obj.marshaller
}

func (obj *layer1PfcPauseGenerationPriority) Unmarshal() unMarshalLayer1PfcPauseGenerationPriority {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshallayer1PfcPauseGenerationPriority{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshallayer1PfcPauseGenerationPriority) ToProto() (*otg.Layer1PfcPauseGenerationPriority, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshallayer1PfcPauseGenerationPriority) FromProto(msg *otg.Layer1PfcPauseGenerationPriority) (Layer1PfcPauseGenerationPriority, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshallayer1PfcPauseGenerationPriority) ToPbText() (string, error) {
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

func (m *unMarshallayer1PfcPauseGenerationPriority) FromPbText(value string) error {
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

func (m *marshallayer1PfcPauseGenerationPriority) ToYaml() (string, error) {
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

func (m *unMarshallayer1PfcPauseGenerationPriority) FromYaml(value string) error {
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

func (m *marshallayer1PfcPauseGenerationPriority) ToJson() (string, error) {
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

func (m *unMarshallayer1PfcPauseGenerationPriority) FromJson(value string) error {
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

func (obj *layer1PfcPauseGenerationPriority) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *layer1PfcPauseGenerationPriority) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *layer1PfcPauseGenerationPriority) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *layer1PfcPauseGenerationPriority) Clone() (Layer1PfcPauseGenerationPriority, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewLayer1PfcPauseGenerationPriority()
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

func (obj *layer1PfcPauseGenerationPriority) setNil() {
	obj.classifierHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// Layer1PfcPauseGenerationPriority is pause generation settings of one IEEE 802.1Q priority.
type Layer1PfcPauseGenerationPriority interface {
	Validation
	// msg marshals Layer1PfcPauseGenerationPriority to protobuf object *otg.Layer1PfcPauseGenerationPriority
	// and doesn't set defaults
	msg() *otg.Layer1PfcPauseGenerationPriority
	// setMsg unmarshals Layer1PfcPauseGenerationPriority from protobuf object *otg.Layer1PfcPauseGenerationPriority
	// and doesn't set defaults
	setMsg(*otg.Layer1PfcPauseGenerationPriority) Layer1PfcPauseGenerationPriority
	// provides marshal interface
	Marshal() marshalLayer1PfcPauseGenerationPriority
	// provides unmarshal interface
	Unmarshal() unMarshalLayer1PfcPauseGenerationPriority
	// validate validates Layer1PfcPauseGenerationPriority
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (Layer1PfcPauseGenerationPriority, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Priority returns uint32, set in Layer1PfcPauseGenerationPriority.
	Priority() uint32
	// SetPriority assigns uint32 provided by user to Layer1PfcPauseGenerationPriority
	SetPriority(value uint32) Layer1PfcPauseGenerationPriority
	// Classifier returns Layer1PfcPauseGenerationClassifier, set in Layer1PfcPauseGenerationPriority.
	// Layer1PfcPauseGenerationClassifier is packet classification for one priority of PFC pause generation.
	Classifier() Layer1PfcPauseGenerationClassifier
	// SetClassifier assigns Layer1PfcPauseGenerationClassifier provided by user to Layer1PfcPauseGenerationPriority.
	// Layer1PfcPauseGenerationClassifier is packet classification for one priority of PFC pause generation.
	SetClassifier(value Layer1PfcPauseGenerationClassifier) Layer1PfcPauseGenerationPriority
	// ConsumptionRate returns uint32, set in Layer1PfcPauseGenerationPriority.
	ConsumptionRate() uint32
	// SetConsumptionRate assigns uint32 provided by user to Layer1PfcPauseGenerationPriority
	SetConsumptionRate(value uint32) Layer1PfcPauseGenerationPriority
	// HasConsumptionRate checks if ConsumptionRate has been set in Layer1PfcPauseGenerationPriority
	HasConsumptionRate() bool
	// BufferSize returns uint32, set in Layer1PfcPauseGenerationPriority.
	BufferSize() uint32
	// SetBufferSize assigns uint32 provided by user to Layer1PfcPauseGenerationPriority
	SetBufferSize(value uint32) Layer1PfcPauseGenerationPriority
	// HasBufferSize checks if BufferSize has been set in Layer1PfcPauseGenerationPriority
	HasBufferSize() bool
	setNil()
}

// The IEEE 802.1Q priority (0-7) whose bit is set in the priority-enable vector of the generated PFC frames.
// Priority returns a uint32
func (obj *layer1PfcPauseGenerationPriority) Priority() uint32 {

	return *obj.obj.Priority

}

// The IEEE 802.1Q priority (0-7) whose bit is set in the priority-enable vector of the generated PFC frames.
// SetPriority sets the uint32 value in the Layer1PfcPauseGenerationPriority object
func (obj *layer1PfcPauseGenerationPriority) SetPriority(value uint32) Layer1PfcPauseGenerationPriority {

	obj.obj.Priority = &value
	return obj
}

// Selects which received packets are counted into this priority's emulated ingress buffer. All entries of priorities shall use the same classifier choice; an implementation may reject a mix of choices.
// Classifier returns a Layer1PfcPauseGenerationClassifier
func (obj *layer1PfcPauseGenerationPriority) Classifier() Layer1PfcPauseGenerationClassifier {
	if obj.obj.Classifier == nil {
		obj.obj.Classifier = NewLayer1PfcPauseGenerationClassifier().msg()
	}
	if obj.classifierHolder == nil {
		obj.classifierHolder = &layer1PfcPauseGenerationClassifier{obj: obj.obj.Classifier}
	}
	return obj.classifierHolder
}

// Selects which received packets are counted into this priority's emulated ingress buffer. All entries of priorities shall use the same classifier choice; an implementation may reject a mix of choices.
// SetClassifier sets the Layer1PfcPauseGenerationClassifier value in the Layer1PfcPauseGenerationPriority object
func (obj *layer1PfcPauseGenerationPriority) SetClassifier(value Layer1PfcPauseGenerationClassifier) Layer1PfcPauseGenerationPriority {

	obj.classifierHolder = nil
	obj.obj.Classifier = value.msg()

	return obj
}

// Rate, in percent of the port line rate, at which this priority's emulated buffer drains. Received traffic of this priority above this rate fills the buffer.
// ConsumptionRate returns a uint32
func (obj *layer1PfcPauseGenerationPriority) ConsumptionRate() uint32 {

	return *obj.obj.ConsumptionRate

}

// Rate, in percent of the port line rate, at which this priority's emulated buffer drains. Received traffic of this priority above this rate fills the buffer.
// ConsumptionRate returns a uint32
func (obj *layer1PfcPauseGenerationPriority) HasConsumptionRate() bool {
	return obj.obj.ConsumptionRate != nil
}

// Rate, in percent of the port line rate, at which this priority's emulated buffer drains. Received traffic of this priority above this rate fills the buffer.
// SetConsumptionRate sets the uint32 value in the Layer1PfcPauseGenerationPriority object
func (obj *layer1PfcPauseGenerationPriority) SetConsumptionRate(value uint32) Layer1PfcPauseGenerationPriority {

	obj.obj.ConsumptionRate = &value
	return obj
}

// Size of this priority's emulated ingress buffer, in kilobytes. If the port cannot provide the requested size, an error shall be returned.
// BufferSize returns a uint32
func (obj *layer1PfcPauseGenerationPriority) BufferSize() uint32 {

	return *obj.obj.BufferSize

}

// Size of this priority's emulated ingress buffer, in kilobytes. If the port cannot provide the requested size, an error shall be returned.
// BufferSize returns a uint32
func (obj *layer1PfcPauseGenerationPriority) HasBufferSize() bool {
	return obj.obj.BufferSize != nil
}

// Size of this priority's emulated ingress buffer, in kilobytes. If the port cannot provide the requested size, an error shall be returned.
// SetBufferSize sets the uint32 value in the Layer1PfcPauseGenerationPriority object
func (obj *layer1PfcPauseGenerationPriority) SetBufferSize(value uint32) Layer1PfcPauseGenerationPriority {

	obj.obj.BufferSize = &value
	return obj
}

func (obj *layer1PfcPauseGenerationPriority) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Priority is required
	if obj.obj.Priority == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Priority is required field on interface Layer1PfcPauseGenerationPriority")
	}
	if obj.obj.Priority != nil {

		if *obj.obj.Priority > 7 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= Layer1PfcPauseGenerationPriority.Priority <= 7 but Got %d", *obj.obj.Priority))
		}

	}

	// Classifier is required
	if obj.obj.Classifier == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Classifier is required field on interface Layer1PfcPauseGenerationPriority")
	}

	if obj.obj.Classifier != nil {

		obj.Classifier().validateObj(vObj, set_default)
	}

	if obj.obj.ConsumptionRate != nil {

		if *obj.obj.ConsumptionRate < 1 || *obj.obj.ConsumptionRate > 100 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= Layer1PfcPauseGenerationPriority.ConsumptionRate <= 100 but Got %d", *obj.obj.ConsumptionRate))
		}

	}

	if obj.obj.BufferSize != nil {

		if *obj.obj.BufferSize < 1 || *obj.obj.BufferSize > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= Layer1PfcPauseGenerationPriority.BufferSize <= 4294967295 but Got %d", *obj.obj.BufferSize))
		}

	}

}

func (obj *layer1PfcPauseGenerationPriority) setDefault() {
	if obj.obj.ConsumptionRate == nil {
		obj.SetConsumptionRate(50)
	}
	if obj.obj.BufferSize == nil {
		obj.SetBufferSize(2048)
	}

}
