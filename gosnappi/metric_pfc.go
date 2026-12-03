package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** MetricPfc *****
type metricPfc struct {
	validation
	obj                  *otg.MetricPfc
	marshaller           marshalMetricPfc
	unMarshaller         unMarshalMetricPfc
	priorityGroupsHolder MetricPfcMetricPfcPriorityGroupIter
}

func NewMetricPfc() MetricPfc {
	obj := metricPfc{obj: &otg.MetricPfc{}}
	obj.setDefault()
	return &obj
}

func (obj *metricPfc) msg() *otg.MetricPfc {
	return obj.obj
}

func (obj *metricPfc) setMsg(msg *otg.MetricPfc) MetricPfc {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalmetricPfc struct {
	obj *metricPfc
}

type marshalMetricPfc interface {
	// ToProto marshals MetricPfc to protobuf object *otg.MetricPfc
	ToProto() (*otg.MetricPfc, error)
	// ToPbText marshals MetricPfc to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals MetricPfc to YAML text
	ToYaml() (string, error)
	// ToJson marshals MetricPfc to JSON text
	ToJson() (string, error)
}

type unMarshalmetricPfc struct {
	obj *metricPfc
}

type unMarshalMetricPfc interface {
	// FromProto unmarshals MetricPfc from protobuf object *otg.MetricPfc
	FromProto(msg *otg.MetricPfc) (MetricPfc, error)
	// FromPbText unmarshals MetricPfc from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals MetricPfc from YAML text
	FromYaml(value string) error
	// FromJson unmarshals MetricPfc from JSON text
	FromJson(value string) error
}

func (obj *metricPfc) Marshal() marshalMetricPfc {
	if obj.marshaller == nil {
		obj.marshaller = &marshalmetricPfc{obj: obj}
	}
	return obj.marshaller
}

func (obj *metricPfc) Unmarshal() unMarshalMetricPfc {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalmetricPfc{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalmetricPfc) ToProto() (*otg.MetricPfc, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalmetricPfc) FromProto(msg *otg.MetricPfc) (MetricPfc, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalmetricPfc) ToPbText() (string, error) {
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

func (m *unMarshalmetricPfc) FromPbText(value string) error {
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

func (m *marshalmetricPfc) ToYaml() (string, error) {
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

func (m *unMarshalmetricPfc) FromYaml(value string) error {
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

func (m *marshalmetricPfc) ToJson() (string, error) {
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

func (m *unMarshalmetricPfc) FromJson(value string) error {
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

func (obj *metricPfc) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *metricPfc) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *metricPfc) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *metricPfc) Clone() (MetricPfc, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewMetricPfc()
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

func (obj *metricPfc) setNil() {
	obj.priorityGroupsHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// MetricPfc is priority-based Flow Control (PFC, IEEE 802.1Q clause 36; PFC frame format IEEE 802.3 Annex 31D) receive counters of the port, one entry per priority group in effect on the port. Priorities are assigned to priority groups by layer1[].flow_control.ieee_802_1qbb.pfc_class_N, and only the priorities in enabled_pfc_priorities belong to a group. The number of priority groups is implementation-specific; priorities not mapped to any group are not counted. When every priority is in its own group (pfc_class_N = N, the default), a group number equals the priority number. When the port is not configured for PFC, priority_groups is empty. Counters are per physical port; LAG metrics carry no PFC counters. Collective communications results carry a separate per-run aggregate (pause_frames_rx).
type MetricPfc interface {
	Validation
	// msg marshals MetricPfc to protobuf object *otg.MetricPfc
	// and doesn't set defaults
	msg() *otg.MetricPfc
	// setMsg unmarshals MetricPfc from protobuf object *otg.MetricPfc
	// and doesn't set defaults
	setMsg(*otg.MetricPfc) MetricPfc
	// provides marshal interface
	Marshal() marshalMetricPfc
	// provides unmarshal interface
	Unmarshal() unMarshalMetricPfc
	// validate validates MetricPfc
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (MetricPfc, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// PriorityGroups returns MetricPfcMetricPfcPriorityGroupIterIter, set in MetricPfc
	PriorityGroups() MetricPfcMetricPfcPriorityGroupIter
	setNil()
}

// PFC counters per priority group, one entry per group in effect on the port, identified by priority_group.
// PriorityGroups returns a []MetricPfcPriorityGroup
func (obj *metricPfc) PriorityGroups() MetricPfcMetricPfcPriorityGroupIter {
	if len(obj.obj.PriorityGroups) == 0 {
		obj.obj.PriorityGroups = []*otg.MetricPfcPriorityGroup{}
	}
	if obj.priorityGroupsHolder == nil {
		obj.priorityGroupsHolder = newMetricPfcMetricPfcPriorityGroupIter(&obj.obj.PriorityGroups).setMsg(obj)
	}
	return obj.priorityGroupsHolder
}

type metricPfcMetricPfcPriorityGroupIter struct {
	obj                         *metricPfc
	metricPfcPriorityGroupSlice []MetricPfcPriorityGroup
	fieldPtr                    *[]*otg.MetricPfcPriorityGroup
}

func newMetricPfcMetricPfcPriorityGroupIter(ptr *[]*otg.MetricPfcPriorityGroup) MetricPfcMetricPfcPriorityGroupIter {
	return &metricPfcMetricPfcPriorityGroupIter{fieldPtr: ptr}
}

type MetricPfcMetricPfcPriorityGroupIter interface {
	setMsg(*metricPfc) MetricPfcMetricPfcPriorityGroupIter
	Items() []MetricPfcPriorityGroup
	Add() MetricPfcPriorityGroup
	Append(items ...MetricPfcPriorityGroup) MetricPfcMetricPfcPriorityGroupIter
	Set(index int, newObj MetricPfcPriorityGroup) MetricPfcMetricPfcPriorityGroupIter
	Clear() MetricPfcMetricPfcPriorityGroupIter
	clearHolderSlice() MetricPfcMetricPfcPriorityGroupIter
	appendHolderSlice(item MetricPfcPriorityGroup) MetricPfcMetricPfcPriorityGroupIter
}

func (obj *metricPfcMetricPfcPriorityGroupIter) setMsg(msg *metricPfc) MetricPfcMetricPfcPriorityGroupIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&metricPfcPriorityGroup{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *metricPfcMetricPfcPriorityGroupIter) Items() []MetricPfcPriorityGroup {
	return obj.metricPfcPriorityGroupSlice
}

func (obj *metricPfcMetricPfcPriorityGroupIter) Add() MetricPfcPriorityGroup {
	newObj := &otg.MetricPfcPriorityGroup{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &metricPfcPriorityGroup{obj: newObj}
	newLibObj.setDefault()
	obj.metricPfcPriorityGroupSlice = append(obj.metricPfcPriorityGroupSlice, newLibObj)
	return newLibObj
}

func (obj *metricPfcMetricPfcPriorityGroupIter) Append(items ...MetricPfcPriorityGroup) MetricPfcMetricPfcPriorityGroupIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.metricPfcPriorityGroupSlice = append(obj.metricPfcPriorityGroupSlice, item)
	}
	return obj
}

func (obj *metricPfcMetricPfcPriorityGroupIter) Set(index int, newObj MetricPfcPriorityGroup) MetricPfcMetricPfcPriorityGroupIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.metricPfcPriorityGroupSlice[index] = newObj
	return obj
}
func (obj *metricPfcMetricPfcPriorityGroupIter) Clear() MetricPfcMetricPfcPriorityGroupIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.MetricPfcPriorityGroup{}
		obj.metricPfcPriorityGroupSlice = []MetricPfcPriorityGroup{}
	}
	return obj
}
func (obj *metricPfcMetricPfcPriorityGroupIter) clearHolderSlice() MetricPfcMetricPfcPriorityGroupIter {
	if len(obj.metricPfcPriorityGroupSlice) > 0 {
		obj.metricPfcPriorityGroupSlice = []MetricPfcPriorityGroup{}
	}
	return obj
}
func (obj *metricPfcMetricPfcPriorityGroupIter) appendHolderSlice(item MetricPfcPriorityGroup) MetricPfcMetricPfcPriorityGroupIter {
	obj.metricPfcPriorityGroupSlice = append(obj.metricPfcPriorityGroupSlice, item)
	return obj
}

func (obj *metricPfc) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if len(obj.obj.PriorityGroups) != 0 {

		if set_default {
			obj.PriorityGroups().clearHolderSlice()
			for _, item := range obj.obj.PriorityGroups {
				obj.PriorityGroups().appendHolderSlice(&metricPfcPriorityGroup{obj: item})
			}
		}
		for _, item := range obj.PriorityGroups().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *metricPfc) setDefault() {

}
