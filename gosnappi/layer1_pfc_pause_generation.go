package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** Layer1PfcPauseGeneration *****
type layer1PfcPauseGeneration struct {
	validation
	obj              *otg.Layer1PfcPauseGeneration
	marshaller       marshalLayer1PfcPauseGeneration
	unMarshaller     unMarshalLayer1PfcPauseGeneration
	prioritiesHolder Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter
}

func NewLayer1PfcPauseGeneration() Layer1PfcPauseGeneration {
	obj := layer1PfcPauseGeneration{obj: &otg.Layer1PfcPauseGeneration{}}
	obj.setDefault()
	return &obj
}

func (obj *layer1PfcPauseGeneration) msg() *otg.Layer1PfcPauseGeneration {
	return obj.obj
}

func (obj *layer1PfcPauseGeneration) setMsg(msg *otg.Layer1PfcPauseGeneration) Layer1PfcPauseGeneration {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshallayer1PfcPauseGeneration struct {
	obj *layer1PfcPauseGeneration
}

type marshalLayer1PfcPauseGeneration interface {
	// ToProto marshals Layer1PfcPauseGeneration to protobuf object *otg.Layer1PfcPauseGeneration
	ToProto() (*otg.Layer1PfcPauseGeneration, error)
	// ToPbText marshals Layer1PfcPauseGeneration to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals Layer1PfcPauseGeneration to YAML text
	ToYaml() (string, error)
	// ToJson marshals Layer1PfcPauseGeneration to JSON text
	ToJson() (string, error)
}

type unMarshallayer1PfcPauseGeneration struct {
	obj *layer1PfcPauseGeneration
}

type unMarshalLayer1PfcPauseGeneration interface {
	// FromProto unmarshals Layer1PfcPauseGeneration from protobuf object *otg.Layer1PfcPauseGeneration
	FromProto(msg *otg.Layer1PfcPauseGeneration) (Layer1PfcPauseGeneration, error)
	// FromPbText unmarshals Layer1PfcPauseGeneration from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals Layer1PfcPauseGeneration from YAML text
	FromYaml(value string) error
	// FromJson unmarshals Layer1PfcPauseGeneration from JSON text
	FromJson(value string) error
}

func (obj *layer1PfcPauseGeneration) Marshal() marshalLayer1PfcPauseGeneration {
	if obj.marshaller == nil {
		obj.marshaller = &marshallayer1PfcPauseGeneration{obj: obj}
	}
	return obj.marshaller
}

func (obj *layer1PfcPauseGeneration) Unmarshal() unMarshalLayer1PfcPauseGeneration {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshallayer1PfcPauseGeneration{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshallayer1PfcPauseGeneration) ToProto() (*otg.Layer1PfcPauseGeneration, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshallayer1PfcPauseGeneration) FromProto(msg *otg.Layer1PfcPauseGeneration) (Layer1PfcPauseGeneration, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshallayer1PfcPauseGeneration) ToPbText() (string, error) {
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

func (m *unMarshallayer1PfcPauseGeneration) FromPbText(value string) error {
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

func (m *marshallayer1PfcPauseGeneration) ToYaml() (string, error) {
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

func (m *unMarshallayer1PfcPauseGeneration) FromYaml(value string) error {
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

func (m *marshallayer1PfcPauseGeneration) ToJson() (string, error) {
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

func (m *unMarshallayer1PfcPauseGeneration) FromJson(value string) error {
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

func (obj *layer1PfcPauseGeneration) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *layer1PfcPauseGeneration) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *layer1PfcPauseGeneration) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *layer1PfcPauseGeneration) Clone() (Layer1PfcPauseGeneration, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewLayer1PfcPauseGeneration()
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

func (obj *layer1PfcPauseGeneration) setNil() {
	obj.prioritiesHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// Layer1PfcPauseGeneration is under Review: This feature is currently under review for pending exploration on use cases.
//
// PFC (IEEE 802.1Q Priority-based Flow Control; frame format IEEE 802.3 Annex 31D) pause generation. When this object is present, each port in port_names emulates a congested receiver: received packets are classified into a per-priority emulated ingress buffer, the buffer drains at consumption_rate, and the port starts sending PFC pause for a priority when the fill of its buffer reaches high_threshold and stops when the fill falls to low_threshold. The thresholds, buffer and drain rate are test-equipment emulation parameters; they are not defined by IEEE 802.1Q. Generated frames use destination 01:80:C2:00:00:01. The pause time values and the refresh interval of generated frames are implementation specific. Generation is per physical port; each LAG member keeps its own buffers. Generation does not depend on the flow_control settings of the same port. Applied at set_config; changing it requires a new set_config. A receiving test port reacts to the generated pause according to its own flow_control.ieee_802_1qbb settings: it honours the pause for a priority only if that priority is in its enabled_pfc_priorities, and then treats it as a pause of the priority group given by its pfc_class_N (with the default mapping the group number equals the priority); per-port PFC counters of the receiving port count the frame under that group. A peer that does not honour a priority ignores the generated pause for it. User-crafted pause frames are sent with flows that use the pfcpause packet header. An implementation that restricts a port in layer1 mode mode_rocev2 to RoCEv2 traffic rejects such flows on that port; this object is then the only way to send PFC from that port. If a port in port_names does not support PFC pause generation, an error shall be returned.
type Layer1PfcPauseGeneration interface {
	Validation
	// msg marshals Layer1PfcPauseGeneration to protobuf object *otg.Layer1PfcPauseGeneration
	// and doesn't set defaults
	msg() *otg.Layer1PfcPauseGeneration
	// setMsg unmarshals Layer1PfcPauseGeneration from protobuf object *otg.Layer1PfcPauseGeneration
	// and doesn't set defaults
	setMsg(*otg.Layer1PfcPauseGeneration) Layer1PfcPauseGeneration
	// provides marshal interface
	Marshal() marshalLayer1PfcPauseGeneration
	// provides unmarshal interface
	Unmarshal() unMarshalLayer1PfcPauseGeneration
	// validate validates Layer1PfcPauseGeneration
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (Layer1PfcPauseGeneration, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// SourceAddress returns string, set in Layer1PfcPauseGeneration.
	SourceAddress() string
	// SetSourceAddress assigns string provided by user to Layer1PfcPauseGeneration
	SetSourceAddress(value string) Layer1PfcPauseGeneration
	// HasSourceAddress checks if SourceAddress has been set in Layer1PfcPauseGeneration
	HasSourceAddress() bool
	// HighThreshold returns uint32, set in Layer1PfcPauseGeneration.
	HighThreshold() uint32
	// SetHighThreshold assigns uint32 provided by user to Layer1PfcPauseGeneration
	SetHighThreshold(value uint32) Layer1PfcPauseGeneration
	// HasHighThreshold checks if HighThreshold has been set in Layer1PfcPauseGeneration
	HasHighThreshold() bool
	// LowThreshold returns uint32, set in Layer1PfcPauseGeneration.
	LowThreshold() uint32
	// SetLowThreshold assigns uint32 provided by user to Layer1PfcPauseGeneration
	SetLowThreshold(value uint32) Layer1PfcPauseGeneration
	// HasLowThreshold checks if LowThreshold has been set in Layer1PfcPauseGeneration
	HasLowThreshold() bool
	// Priorities returns Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIterIter, set in Layer1PfcPauseGeneration
	Priorities() Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter
	setNil()
}

// Source MAC address of the generated PFC frames. When omitted, an implementation-specific source address is used.
// SourceAddress returns a string
func (obj *layer1PfcPauseGeneration) SourceAddress() string {

	return *obj.obj.SourceAddress

}

// Source MAC address of the generated PFC frames. When omitted, an implementation-specific source address is used.
// SourceAddress returns a string
func (obj *layer1PfcPauseGeneration) HasSourceAddress() bool {
	return obj.obj.SourceAddress != nil
}

// Source MAC address of the generated PFC frames. When omitted, an implementation-specific source address is used.
// SetSourceAddress sets the string value in the Layer1PfcPauseGeneration object
func (obj *layer1PfcPauseGeneration) SetSourceAddress(value string) Layer1PfcPauseGeneration {

	obj.obj.SourceAddress = &value
	return obj
}

// Fill level of each enabled priority's emulated ingress buffer, in percent of that priority's buffer_size, at which the port starts sending PFC pause for the priority. Shall be greater than low_threshold; an implementation shall reject the configuration otherwise.
// HighThreshold returns a uint32
func (obj *layer1PfcPauseGeneration) HighThreshold() uint32 {

	return *obj.obj.HighThreshold

}

// Fill level of each enabled priority's emulated ingress buffer, in percent of that priority's buffer_size, at which the port starts sending PFC pause for the priority. Shall be greater than low_threshold; an implementation shall reject the configuration otherwise.
// HighThreshold returns a uint32
func (obj *layer1PfcPauseGeneration) HasHighThreshold() bool {
	return obj.obj.HighThreshold != nil
}

// Fill level of each enabled priority's emulated ingress buffer, in percent of that priority's buffer_size, at which the port starts sending PFC pause for the priority. Shall be greater than low_threshold; an implementation shall reject the configuration otherwise.
// SetHighThreshold sets the uint32 value in the Layer1PfcPauseGeneration object
func (obj *layer1PfcPauseGeneration) SetHighThreshold(value uint32) Layer1PfcPauseGeneration {

	obj.obj.HighThreshold = &value
	return obj
}

// Fill level, in percent of buffer_size, at which the port stops pausing the priority. Shall be less than high_threshold.
// LowThreshold returns a uint32
func (obj *layer1PfcPauseGeneration) LowThreshold() uint32 {

	return *obj.obj.LowThreshold

}

// Fill level, in percent of buffer_size, at which the port stops pausing the priority. Shall be less than high_threshold.
// LowThreshold returns a uint32
func (obj *layer1PfcPauseGeneration) HasLowThreshold() bool {
	return obj.obj.LowThreshold != nil
}

// Fill level, in percent of buffer_size, at which the port stops pausing the priority. Shall be less than high_threshold.
// SetLowThreshold sets the uint32 value in the Layer1PfcPauseGeneration object
func (obj *layer1PfcPauseGeneration) SetLowThreshold(value uint32) Layer1PfcPauseGeneration {

	obj.obj.LowThreshold = &value
	return obj
}

// The IEEE 802.1Q priorities that generate pause; at least one entry is required. A priority absent from this list never generates pause. Each priority shall appear at most once, and the classifier values of different entries shall not overlap; an implementation shall reject a configuration that violates either rule. A list of objects rather than of integers is used because each priority carries its own classifier, buffer and drain rate.
// Priorities returns a []Layer1PfcPauseGenerationPriority
func (obj *layer1PfcPauseGeneration) Priorities() Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter {
	if len(obj.obj.Priorities) == 0 {
		obj.obj.Priorities = []*otg.Layer1PfcPauseGenerationPriority{}
	}
	if obj.prioritiesHolder == nil {
		obj.prioritiesHolder = newLayer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter(&obj.obj.Priorities).setMsg(obj)
	}
	return obj.prioritiesHolder
}

type layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter struct {
	obj                                   *layer1PfcPauseGeneration
	layer1PfcPauseGenerationPrioritySlice []Layer1PfcPauseGenerationPriority
	fieldPtr                              *[]*otg.Layer1PfcPauseGenerationPriority
}

func newLayer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter(ptr *[]*otg.Layer1PfcPauseGenerationPriority) Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter {
	return &layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter{fieldPtr: ptr}
}

type Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter interface {
	setMsg(*layer1PfcPauseGeneration) Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter
	Items() []Layer1PfcPauseGenerationPriority
	Add() Layer1PfcPauseGenerationPriority
	Append(items ...Layer1PfcPauseGenerationPriority) Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter
	Set(index int, newObj Layer1PfcPauseGenerationPriority) Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter
	Clear() Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter
	clearHolderSlice() Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter
	appendHolderSlice(item Layer1PfcPauseGenerationPriority) Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter
}

func (obj *layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter) setMsg(msg *layer1PfcPauseGeneration) Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&layer1PfcPauseGenerationPriority{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter) Items() []Layer1PfcPauseGenerationPriority {
	return obj.layer1PfcPauseGenerationPrioritySlice
}

func (obj *layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter) Add() Layer1PfcPauseGenerationPriority {
	newObj := &otg.Layer1PfcPauseGenerationPriority{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &layer1PfcPauseGenerationPriority{obj: newObj}
	newLibObj.setDefault()
	obj.layer1PfcPauseGenerationPrioritySlice = append(obj.layer1PfcPauseGenerationPrioritySlice, newLibObj)
	return newLibObj
}

func (obj *layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter) Append(items ...Layer1PfcPauseGenerationPriority) Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.layer1PfcPauseGenerationPrioritySlice = append(obj.layer1PfcPauseGenerationPrioritySlice, item)
	}
	return obj
}

func (obj *layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter) Set(index int, newObj Layer1PfcPauseGenerationPriority) Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.layer1PfcPauseGenerationPrioritySlice[index] = newObj
	return obj
}
func (obj *layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter) Clear() Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.Layer1PfcPauseGenerationPriority{}
		obj.layer1PfcPauseGenerationPrioritySlice = []Layer1PfcPauseGenerationPriority{}
	}
	return obj
}
func (obj *layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter) clearHolderSlice() Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter {
	if len(obj.layer1PfcPauseGenerationPrioritySlice) > 0 {
		obj.layer1PfcPauseGenerationPrioritySlice = []Layer1PfcPauseGenerationPriority{}
	}
	return obj
}
func (obj *layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter) appendHolderSlice(item Layer1PfcPauseGenerationPriority) Layer1PfcPauseGenerationLayer1PfcPauseGenerationPriorityIter {
	obj.layer1PfcPauseGenerationPrioritySlice = append(obj.layer1PfcPauseGenerationPrioritySlice, item)
	return obj
}

func (obj *layer1PfcPauseGeneration) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	obj.addWarnings("Layer1PfcPauseGeneration is under review, This feature is currently under review for pending exploration on use cases.")

	if obj.obj.SourceAddress != nil {

		err := obj.validateMac(obj.SourceAddress())
		if err != nil {
			vObj.validationErrors = append(vObj.validationErrors, fmt.Sprintf("%s %s", err.Error(), "on Layer1PfcPauseGeneration.SourceAddress"))
		}

	}

	if obj.obj.HighThreshold != nil {

		if *obj.obj.HighThreshold > 100 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= Layer1PfcPauseGeneration.HighThreshold <= 100 but Got %d", *obj.obj.HighThreshold))
		}

	}

	if obj.obj.LowThreshold != nil {

		if *obj.obj.LowThreshold > 100 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= Layer1PfcPauseGeneration.LowThreshold <= 100 but Got %d", *obj.obj.LowThreshold))
		}

	}

	if len(obj.obj.Priorities) != 0 {

		if set_default {
			obj.Priorities().clearHolderSlice()
			for _, item := range obj.obj.Priorities {
				obj.Priorities().appendHolderSlice(&layer1PfcPauseGenerationPriority{obj: item})
			}
		}
		for _, item := range obj.Priorities().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *layer1PfcPauseGeneration) setDefault() {
	if obj.obj.HighThreshold == nil {
		obj.SetHighThreshold(90)
	}
	if obj.obj.LowThreshold == nil {
		obj.SetLowThreshold(10)
	}

}
