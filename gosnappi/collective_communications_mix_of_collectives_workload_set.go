package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesWorkloadSet *****
type collectiveCommunicationsMixOfCollectivesWorkloadSet struct {
	validation
	obj                     *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet
	marshaller              marshalCollectiveCommunicationsMixOfCollectivesWorkloadSet
	unMarshaller            unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadSet
	workloadsHolder         CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter
	processGroupsHolder     CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter
	backgroundTrafficHolder CollectiveCommunicationsBackgroundTraffic
}

func NewCollectiveCommunicationsMixOfCollectivesWorkloadSet() CollectiveCommunicationsMixOfCollectivesWorkloadSet {
	obj := collectiveCommunicationsMixOfCollectivesWorkloadSet{obj: &otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) msg() *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet) CollectiveCommunicationsMixOfCollectivesWorkloadSet {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesWorkloadSet struct {
	obj *collectiveCommunicationsMixOfCollectivesWorkloadSet
}

type marshalCollectiveCommunicationsMixOfCollectivesWorkloadSet interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesWorkloadSet to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesWorkloadSet to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesWorkloadSet to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesWorkloadSet to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSet struct {
	obj *collectiveCommunicationsMixOfCollectivesWorkloadSet
}

type unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadSet interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadSet from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet) (CollectiveCommunicationsMixOfCollectivesWorkloadSet, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadSet from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadSet from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadSet from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) Marshal() marshalCollectiveCommunicationsMixOfCollectivesWorkloadSet {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesWorkloadSet{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadSet {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSet{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadSet) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSet) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet) (CollectiveCommunicationsMixOfCollectivesWorkloadSet, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadSet) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSet) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadSet) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSet) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkloadSet) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkloadSet) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) Clone() (CollectiveCommunicationsMixOfCollectivesWorkloadSet, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesWorkloadSet()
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

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) setNil() {
	obj.workloadsHolder = nil
	obj.processGroupsHolder = nil
	obj.backgroundTrafficHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsMixOfCollectivesWorkloadSet is a workload set consisting of a number of workloads, executed on a distinct subset of the infrastructure, as part of a Mix of Collectives run.
// The workloads run sequentially, each with a potentially different mix of process groups carrying out collective communications. The entire set of workloads can be repeated a configurable number of times.
type CollectiveCommunicationsMixOfCollectivesWorkloadSet interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesWorkloadSet to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesWorkloadSet from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet) CollectiveCommunicationsMixOfCollectivesWorkloadSet
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesWorkloadSet
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesWorkloadSet
	// validate validates CollectiveCommunicationsMixOfCollectivesWorkloadSet
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesWorkloadSet, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in CollectiveCommunicationsMixOfCollectivesWorkloadSet.
	Name() string
	// SetName assigns string provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSet
	SetName(value string) CollectiveCommunicationsMixOfCollectivesWorkloadSet
	// Workloads returns CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIterIter, set in CollectiveCommunicationsMixOfCollectivesWorkloadSet
	Workloads() CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter
	// ProcessGroups returns CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIterIter, set in CollectiveCommunicationsMixOfCollectivesWorkloadSet
	ProcessGroups() CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter
	// RepeatCount returns uint32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSet.
	RepeatCount() uint32
	// SetRepeatCount assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSet
	SetRepeatCount(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadSet
	// HasRepeatCount checks if RepeatCount has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSet
	HasRepeatCount() bool
	// RepeatDelay returns uint32, set in CollectiveCommunicationsMixOfCollectivesWorkloadSet.
	RepeatDelay() uint32
	// SetRepeatDelay assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSet
	SetRepeatDelay(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadSet
	// HasRepeatDelay checks if RepeatDelay has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSet
	HasRepeatDelay() bool
	// BackgroundTraffic returns CollectiveCommunicationsBackgroundTraffic, set in CollectiveCommunicationsMixOfCollectivesWorkloadSet.
	// CollectiveCommunicationsBackgroundTraffic is specification for generating background traffic.
	BackgroundTraffic() CollectiveCommunicationsBackgroundTraffic
	// SetBackgroundTraffic assigns CollectiveCommunicationsBackgroundTraffic provided by user to CollectiveCommunicationsMixOfCollectivesWorkloadSet.
	// CollectiveCommunicationsBackgroundTraffic is specification for generating background traffic.
	SetBackgroundTraffic(value CollectiveCommunicationsBackgroundTraffic) CollectiveCommunicationsMixOfCollectivesWorkloadSet
	// HasBackgroundTraffic checks if BackgroundTraffic has been set in CollectiveCommunicationsMixOfCollectivesWorkloadSet
	HasBackgroundTraffic() bool
	setNil()
}

// A unique name for this workload set.
// Name returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) Name() string {

	return *obj.obj.Name

}

// A unique name for this workload set.
// SetName sets the string value in the CollectiveCommunicationsMixOfCollectivesWorkloadSet object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) SetName(value string) CollectiveCommunicationsMixOfCollectivesWorkloadSet {

	obj.obj.Name = &value
	return obj
}

// The workloads in the set, executed sequentially.
// Workloads returns a []CollectiveCommunicationsMixOfCollectivesWorkload
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) Workloads() CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter {
	if len(obj.obj.Workloads) == 0 {
		obj.obj.Workloads = []*otg.CollectiveCommunicationsMixOfCollectivesWorkload{}
	}
	if obj.workloadsHolder == nil {
		obj.workloadsHolder = newCollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter(&obj.obj.Workloads).setMsg(obj)
	}
	return obj.workloadsHolder
}

type collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter struct {
	obj                                                   *collectiveCommunicationsMixOfCollectivesWorkloadSet
	collectiveCommunicationsMixOfCollectivesWorkloadSlice []CollectiveCommunicationsMixOfCollectivesWorkload
	fieldPtr                                              *[]*otg.CollectiveCommunicationsMixOfCollectivesWorkload
}

func newCollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter(ptr *[]*otg.CollectiveCommunicationsMixOfCollectivesWorkload) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter {
	return &collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter{fieldPtr: ptr}
}

type CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter interface {
	setMsg(*collectiveCommunicationsMixOfCollectivesWorkloadSet) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter
	Items() []CollectiveCommunicationsMixOfCollectivesWorkload
	Add() CollectiveCommunicationsMixOfCollectivesWorkload
	Append(items ...CollectiveCommunicationsMixOfCollectivesWorkload) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter
	Set(index int, newObj CollectiveCommunicationsMixOfCollectivesWorkload) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter
	Clear() CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter
	clearHolderSlice() CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter
	appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesWorkload) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter) setMsg(msg *collectiveCommunicationsMixOfCollectivesWorkloadSet) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsMixOfCollectivesWorkload{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter) Items() []CollectiveCommunicationsMixOfCollectivesWorkload {
	return obj.collectiveCommunicationsMixOfCollectivesWorkloadSlice
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter) Add() CollectiveCommunicationsMixOfCollectivesWorkload {
	newObj := &otg.CollectiveCommunicationsMixOfCollectivesWorkload{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsMixOfCollectivesWorkload{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsMixOfCollectivesWorkloadSlice = append(obj.collectiveCommunicationsMixOfCollectivesWorkloadSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter) Append(items ...CollectiveCommunicationsMixOfCollectivesWorkload) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsMixOfCollectivesWorkloadSlice = append(obj.collectiveCommunicationsMixOfCollectivesWorkloadSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter) Set(index int, newObj CollectiveCommunicationsMixOfCollectivesWorkload) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsMixOfCollectivesWorkloadSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter) Clear() CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsMixOfCollectivesWorkload{}
		obj.collectiveCommunicationsMixOfCollectivesWorkloadSlice = []CollectiveCommunicationsMixOfCollectivesWorkload{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter) clearHolderSlice() CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter {
	if len(obj.collectiveCommunicationsMixOfCollectivesWorkloadSlice) > 0 {
		obj.collectiveCommunicationsMixOfCollectivesWorkloadSlice = []CollectiveCommunicationsMixOfCollectivesWorkload{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter) appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesWorkload) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsMixOfCollectivesWorkloadIter {
	obj.collectiveCommunicationsMixOfCollectivesWorkloadSlice = append(obj.collectiveCommunicationsMixOfCollectivesWorkloadSlice, item)
	return obj
}

// Definitions for the process groups over which collective operations will be executed.
// Process group names must be distinct within a workload set.
// ProcessGroups returns a []CollectiveCommunicationsProcessGroup
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) ProcessGroups() CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter {
	if len(obj.obj.ProcessGroups) == 0 {
		obj.obj.ProcessGroups = []*otg.CollectiveCommunicationsProcessGroup{}
	}
	if obj.processGroupsHolder == nil {
		obj.processGroupsHolder = newCollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter(&obj.obj.ProcessGroups).setMsg(obj)
	}
	return obj.processGroupsHolder
}

type collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter struct {
	obj                                       *collectiveCommunicationsMixOfCollectivesWorkloadSet
	collectiveCommunicationsProcessGroupSlice []CollectiveCommunicationsProcessGroup
	fieldPtr                                  *[]*otg.CollectiveCommunicationsProcessGroup
}

func newCollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter(ptr *[]*otg.CollectiveCommunicationsProcessGroup) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter {
	return &collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter{fieldPtr: ptr}
}

type CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter interface {
	setMsg(*collectiveCommunicationsMixOfCollectivesWorkloadSet) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter
	Items() []CollectiveCommunicationsProcessGroup
	Add() CollectiveCommunicationsProcessGroup
	Append(items ...CollectiveCommunicationsProcessGroup) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter
	Set(index int, newObj CollectiveCommunicationsProcessGroup) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter
	Clear() CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter
	clearHolderSlice() CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter
	appendHolderSlice(item CollectiveCommunicationsProcessGroup) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter) setMsg(msg *collectiveCommunicationsMixOfCollectivesWorkloadSet) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsProcessGroup{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter) Items() []CollectiveCommunicationsProcessGroup {
	return obj.collectiveCommunicationsProcessGroupSlice
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter) Add() CollectiveCommunicationsProcessGroup {
	newObj := &otg.CollectiveCommunicationsProcessGroup{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsProcessGroup{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsProcessGroupSlice = append(obj.collectiveCommunicationsProcessGroupSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter) Append(items ...CollectiveCommunicationsProcessGroup) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsProcessGroupSlice = append(obj.collectiveCommunicationsProcessGroupSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter) Set(index int, newObj CollectiveCommunicationsProcessGroup) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsProcessGroupSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter) Clear() CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsProcessGroup{}
		obj.collectiveCommunicationsProcessGroupSlice = []CollectiveCommunicationsProcessGroup{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter) clearHolderSlice() CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter {
	if len(obj.collectiveCommunicationsProcessGroupSlice) > 0 {
		obj.collectiveCommunicationsProcessGroupSlice = []CollectiveCommunicationsProcessGroup{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter) appendHolderSlice(item CollectiveCommunicationsProcessGroup) CollectiveCommunicationsMixOfCollectivesWorkloadSetCollectiveCommunicationsProcessGroupIter {
	obj.collectiveCommunicationsProcessGroupSlice = append(obj.collectiveCommunicationsProcessGroupSlice, item)
	return obj
}

// Number of times to repeat the execution of workloads in this set. Each repeat executes all of the configured workloads.
// RepeatCount returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) RepeatCount() uint32 {

	return *obj.obj.RepeatCount

}

// Number of times to repeat the execution of workloads in this set. Each repeat executes all of the configured workloads.
// RepeatCount returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) HasRepeatCount() bool {
	return obj.obj.RepeatCount != nil
}

// Number of times to repeat the execution of workloads in this set. Each repeat executes all of the configured workloads.
// SetRepeatCount sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSet object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) SetRepeatCount(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadSet {

	obj.obj.RepeatCount = &value
	return obj
}

// Delay between repeats, in microseconds.
// RepeatDelay returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) RepeatDelay() uint32 {

	return *obj.obj.RepeatDelay

}

// Delay between repeats, in microseconds.
// RepeatDelay returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) HasRepeatDelay() bool {
	return obj.obj.RepeatDelay != nil
}

// Delay between repeats, in microseconds.
// SetRepeatDelay sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesWorkloadSet object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) SetRepeatDelay(value uint32) CollectiveCommunicationsMixOfCollectivesWorkloadSet {

	obj.obj.RepeatDelay = &value
	return obj
}

// Optional specification for generating background traffic while this workload is executing.
// BackgroundTraffic returns a CollectiveCommunicationsBackgroundTraffic
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) BackgroundTraffic() CollectiveCommunicationsBackgroundTraffic {
	if obj.obj.BackgroundTraffic == nil {
		obj.obj.BackgroundTraffic = NewCollectiveCommunicationsBackgroundTraffic().msg()
	}
	if obj.backgroundTrafficHolder == nil {
		obj.backgroundTrafficHolder = &collectiveCommunicationsBackgroundTraffic{obj: obj.obj.BackgroundTraffic}
	}
	return obj.backgroundTrafficHolder
}

// Optional specification for generating background traffic while this workload is executing.
// BackgroundTraffic returns a CollectiveCommunicationsBackgroundTraffic
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) HasBackgroundTraffic() bool {
	return obj.obj.BackgroundTraffic != nil
}

// Optional specification for generating background traffic while this workload is executing.
// SetBackgroundTraffic sets the CollectiveCommunicationsBackgroundTraffic value in the CollectiveCommunicationsMixOfCollectivesWorkloadSet object
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) SetBackgroundTraffic(value CollectiveCommunicationsBackgroundTraffic) CollectiveCommunicationsMixOfCollectivesWorkloadSet {

	obj.backgroundTrafficHolder = nil
	obj.obj.BackgroundTraffic = value.msg()

	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Name is required
	if obj.obj.Name == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Name is required field on interface CollectiveCommunicationsMixOfCollectivesWorkloadSet")
	}
	if obj.obj.Name != nil {

		if len(*obj.obj.Name) < 1 || len(*obj.obj.Name) > 35 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf(
					"1 <= length of CollectiveCommunicationsMixOfCollectivesWorkloadSet.Name <= 35 but Got %d",
					len(*obj.obj.Name)))
		}

	}

	if len(obj.obj.Workloads) != 0 {

		if set_default {
			obj.Workloads().clearHolderSlice()
			for _, item := range obj.obj.Workloads {
				obj.Workloads().appendHolderSlice(&collectiveCommunicationsMixOfCollectivesWorkload{obj: item})
			}
		}
		for _, item := range obj.Workloads().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if len(obj.obj.ProcessGroups) != 0 {

		if set_default {
			obj.ProcessGroups().clearHolderSlice()
			for _, item := range obj.obj.ProcessGroups {
				obj.ProcessGroups().appendHolderSlice(&collectiveCommunicationsProcessGroup{obj: item})
			}
		}
		for _, item := range obj.ProcessGroups().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if obj.obj.RepeatCount != nil {

		if *obj.obj.RepeatCount < 1 || *obj.obj.RepeatCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= CollectiveCommunicationsMixOfCollectivesWorkloadSet.RepeatCount <= 4294967295 but Got %d", *obj.obj.RepeatCount))
		}

	}

	if obj.obj.RepeatDelay != nil {

		if *obj.obj.RepeatDelay > 100000000 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= CollectiveCommunicationsMixOfCollectivesWorkloadSet.RepeatDelay <= 100000000 but Got %d", *obj.obj.RepeatDelay))
		}

	}

	if obj.obj.BackgroundTraffic != nil {

		obj.BackgroundTraffic().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadSet) setDefault() {
	if obj.obj.RepeatCount == nil {
		obj.SetRepeatCount(1)
	}
	if obj.obj.RepeatDelay == nil {
		obj.SetRepeatDelay(0)
	}

}
