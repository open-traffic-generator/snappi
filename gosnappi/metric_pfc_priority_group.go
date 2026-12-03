package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** MetricPfcPriorityGroup *****
type metricPfcPriorityGroup struct {
	validation
	obj          *otg.MetricPfcPriorityGroup
	marshaller   marshalMetricPfcPriorityGroup
	unMarshaller unMarshalMetricPfcPriorityGroup
}

func NewMetricPfcPriorityGroup() MetricPfcPriorityGroup {
	obj := metricPfcPriorityGroup{obj: &otg.MetricPfcPriorityGroup{}}
	obj.setDefault()
	return &obj
}

func (obj *metricPfcPriorityGroup) msg() *otg.MetricPfcPriorityGroup {
	return obj.obj
}

func (obj *metricPfcPriorityGroup) setMsg(msg *otg.MetricPfcPriorityGroup) MetricPfcPriorityGroup {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalmetricPfcPriorityGroup struct {
	obj *metricPfcPriorityGroup
}

type marshalMetricPfcPriorityGroup interface {
	// ToProto marshals MetricPfcPriorityGroup to protobuf object *otg.MetricPfcPriorityGroup
	ToProto() (*otg.MetricPfcPriorityGroup, error)
	// ToPbText marshals MetricPfcPriorityGroup to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals MetricPfcPriorityGroup to YAML text
	ToYaml() (string, error)
	// ToJson marshals MetricPfcPriorityGroup to JSON text
	ToJson() (string, error)
}

type unMarshalmetricPfcPriorityGroup struct {
	obj *metricPfcPriorityGroup
}

type unMarshalMetricPfcPriorityGroup interface {
	// FromProto unmarshals MetricPfcPriorityGroup from protobuf object *otg.MetricPfcPriorityGroup
	FromProto(msg *otg.MetricPfcPriorityGroup) (MetricPfcPriorityGroup, error)
	// FromPbText unmarshals MetricPfcPriorityGroup from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals MetricPfcPriorityGroup from YAML text
	FromYaml(value string) error
	// FromJson unmarshals MetricPfcPriorityGroup from JSON text
	FromJson(value string) error
}

func (obj *metricPfcPriorityGroup) Marshal() marshalMetricPfcPriorityGroup {
	if obj.marshaller == nil {
		obj.marshaller = &marshalmetricPfcPriorityGroup{obj: obj}
	}
	return obj.marshaller
}

func (obj *metricPfcPriorityGroup) Unmarshal() unMarshalMetricPfcPriorityGroup {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalmetricPfcPriorityGroup{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalmetricPfcPriorityGroup) ToProto() (*otg.MetricPfcPriorityGroup, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalmetricPfcPriorityGroup) FromProto(msg *otg.MetricPfcPriorityGroup) (MetricPfcPriorityGroup, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalmetricPfcPriorityGroup) ToPbText() (string, error) {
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

func (m *unMarshalmetricPfcPriorityGroup) FromPbText(value string) error {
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

func (m *marshalmetricPfcPriorityGroup) ToYaml() (string, error) {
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

func (m *unMarshalmetricPfcPriorityGroup) FromYaml(value string) error {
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

func (m *marshalmetricPfcPriorityGroup) ToJson() (string, error) {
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

func (m *unMarshalmetricPfcPriorityGroup) FromJson(value string) error {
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

func (obj *metricPfcPriorityGroup) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *metricPfcPriorityGroup) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *metricPfcPriorityGroup) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *metricPfcPriorityGroup) Clone() (MetricPfcPriorityGroup, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewMetricPfcPriorityGroup()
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

// MetricPfcPriorityGroup is pFC receive counters of one priority group.
type MetricPfcPriorityGroup interface {
	Validation
	// msg marshals MetricPfcPriorityGroup to protobuf object *otg.MetricPfcPriorityGroup
	// and doesn't set defaults
	msg() *otg.MetricPfcPriorityGroup
	// setMsg unmarshals MetricPfcPriorityGroup from protobuf object *otg.MetricPfcPriorityGroup
	// and doesn't set defaults
	setMsg(*otg.MetricPfcPriorityGroup) MetricPfcPriorityGroup
	// provides marshal interface
	Marshal() marshalMetricPfcPriorityGroup
	// provides unmarshal interface
	Unmarshal() unMarshalMetricPfcPriorityGroup
	// validate validates MetricPfcPriorityGroup
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (MetricPfcPriorityGroup, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// PriorityGroup returns uint32, set in MetricPfcPriorityGroup.
	PriorityGroup() uint32
	// SetPriorityGroup assigns uint32 provided by user to MetricPfcPriorityGroup
	SetPriorityGroup(value uint32) MetricPfcPriorityGroup
	// HasPriorityGroup checks if PriorityGroup has been set in MetricPfcPriorityGroup
	HasPriorityGroup() bool
	// FramesRx returns uint64, set in MetricPfcPriorityGroup.
	FramesRx() uint64
	// SetFramesRx assigns uint64 provided by user to MetricPfcPriorityGroup
	SetFramesRx(value uint64) MetricPfcPriorityGroup
	// HasFramesRx checks if FramesRx has been set in MetricPfcPriorityGroup
	HasFramesRx() bool
}

// The priority group (0-7), as assigned by pfc_class_N, that these counters apply to. With the default mapping (pfc_class_N = N), group N is priority N, which requests the peer to pause priority N traffic. Priority N corresponds to PCP N, whose default traffic type in IEEE 802.1Q Annex I is: 0 Best Effort, 1 Background, 2 Excellent Effort, 3 Critical Applications, 4 Video, 5 Voice, 6 Internetwork Control, 7 Network Control. IEEE 802.1Qbb does not itself define the use of each priority; the traffic type mapping is the IEEE 802.1Q default and operators can remap it.
// PriorityGroup returns a uint32
func (obj *metricPfcPriorityGroup) PriorityGroup() uint32 {

	return *obj.obj.PriorityGroup

}

// The priority group (0-7), as assigned by pfc_class_N, that these counters apply to. With the default mapping (pfc_class_N = N), group N is priority N, which requests the peer to pause priority N traffic. Priority N corresponds to PCP N, whose default traffic type in IEEE 802.1Q Annex I is: 0 Best Effort, 1 Background, 2 Excellent Effort, 3 Critical Applications, 4 Video, 5 Voice, 6 Internetwork Control, 7 Network Control. IEEE 802.1Qbb does not itself define the use of each priority; the traffic type mapping is the IEEE 802.1Q default and operators can remap it.
// PriorityGroup returns a uint32
func (obj *metricPfcPriorityGroup) HasPriorityGroup() bool {
	return obj.obj.PriorityGroup != nil
}

// The priority group (0-7), as assigned by pfc_class_N, that these counters apply to. With the default mapping (pfc_class_N = N), group N is priority N, which requests the peer to pause priority N traffic. Priority N corresponds to PCP N, whose default traffic type in IEEE 802.1Q Annex I is: 0 Best Effort, 1 Background, 2 Excellent Effort, 3 Critical Applications, 4 Video, 5 Voice, 6 Internetwork Control, 7 Network Control. IEEE 802.1Qbb does not itself define the use of each priority; the traffic type mapping is the IEEE 802.1Q default and operators can remap it.
// SetPriorityGroup sets the uint32 value in the MetricPfcPriorityGroup object
func (obj *metricPfcPriorityGroup) SetPriorityGroup(value uint32) MetricPfcPriorityGroup {

	obj.obj.PriorityGroup = &value
	return obj
}

// The number of IEEE 802.1Qbb PFC pause frames received on this port whose priority-enable vector has the bit set for at least one priority of this group, requesting the peer to pause the traffic of the priorities in this group. A frame that enables priorities in several groups is counted in each of those groups, and once per group even if it enables several priorities of the same group. Frames whose time value is 0 (resume) are included.
// FramesRx returns a uint64
func (obj *metricPfcPriorityGroup) FramesRx() uint64 {

	return *obj.obj.FramesRx

}

// The number of IEEE 802.1Qbb PFC pause frames received on this port whose priority-enable vector has the bit set for at least one priority of this group, requesting the peer to pause the traffic of the priorities in this group. A frame that enables priorities in several groups is counted in each of those groups, and once per group even if it enables several priorities of the same group. Frames whose time value is 0 (resume) are included.
// FramesRx returns a uint64
func (obj *metricPfcPriorityGroup) HasFramesRx() bool {
	return obj.obj.FramesRx != nil
}

// The number of IEEE 802.1Qbb PFC pause frames received on this port whose priority-enable vector has the bit set for at least one priority of this group, requesting the peer to pause the traffic of the priorities in this group. A frame that enables priorities in several groups is counted in each of those groups, and once per group even if it enables several priorities of the same group. Frames whose time value is 0 (resume) are included.
// SetFramesRx sets the uint64 value in the MetricPfcPriorityGroup object
func (obj *metricPfcPriorityGroup) SetFramesRx(value uint64) MetricPfcPriorityGroup {

	obj.obj.FramesRx = &value
	return obj
}

func (obj *metricPfcPriorityGroup) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.PriorityGroup != nil {

		if *obj.obj.PriorityGroup > 7 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= MetricPfcPriorityGroup.PriorityGroup <= 7 but Got %d", *obj.obj.PriorityGroup))
		}

	}

}

func (obj *metricPfcPriorityGroup) setDefault() {

}
