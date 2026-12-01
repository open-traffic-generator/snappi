package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectives *****
type collectiveCommunicationsMixOfCollectives struct {
	validation
	obj                *otg.CollectiveCommunicationsMixOfCollectives
	marshaller         marshalCollectiveCommunicationsMixOfCollectives
	unMarshaller       unMarshalCollectiveCommunicationsMixOfCollectives
	workloadSetsHolder CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter
}

func NewCollectiveCommunicationsMixOfCollectives() CollectiveCommunicationsMixOfCollectives {
	obj := collectiveCommunicationsMixOfCollectives{obj: &otg.CollectiveCommunicationsMixOfCollectives{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectives) msg() *otg.CollectiveCommunicationsMixOfCollectives {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectives) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectives) CollectiveCommunicationsMixOfCollectives {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectives struct {
	obj *collectiveCommunicationsMixOfCollectives
}

type marshalCollectiveCommunicationsMixOfCollectives interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectives to protobuf object *otg.CollectiveCommunicationsMixOfCollectives
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectives, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectives to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectives to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectives to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectives struct {
	obj *collectiveCommunicationsMixOfCollectives
}

type unMarshalCollectiveCommunicationsMixOfCollectives interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectives from protobuf object *otg.CollectiveCommunicationsMixOfCollectives
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectives) (CollectiveCommunicationsMixOfCollectives, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectives from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectives from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectives from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectives) Marshal() marshalCollectiveCommunicationsMixOfCollectives {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectives{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectives) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectives {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectives{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectives) ToProto() (*otg.CollectiveCommunicationsMixOfCollectives, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectives) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectives) (CollectiveCommunicationsMixOfCollectives, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectives) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectives) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectives) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectives) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectives) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectives) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectives) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectives) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectives) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectives) Clone() (CollectiveCommunicationsMixOfCollectives, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectives()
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

func (obj *collectiveCommunicationsMixOfCollectives) setNil() {
	obj.workloadSetsHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsMixOfCollectives is multiple collective communication configuration.
type CollectiveCommunicationsMixOfCollectives interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectives to protobuf object *otg.CollectiveCommunicationsMixOfCollectives
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectives
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectives from protobuf object *otg.CollectiveCommunicationsMixOfCollectives
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectives) CollectiveCommunicationsMixOfCollectives
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectives
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectives
	// validate validates CollectiveCommunicationsMixOfCollectives
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectives, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// WorkloadSets returns CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIterIter, set in CollectiveCommunicationsMixOfCollectives
	WorkloadSets() CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter
	setNil()
}

// The workload sets that form this run. Workload sets are executed in parallel and are intended to model independent jobs or spaces within a run (e.g. coming from different tenants).
// WorkloadSets returns a []CollectiveCommunicationsMixOfCollectivesWorkloadSet
func (obj *collectiveCommunicationsMixOfCollectives) WorkloadSets() CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter {
	if len(obj.obj.WorkloadSets) == 0 {
		obj.obj.WorkloadSets = []*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet{}
	}
	if obj.workloadSetsHolder == nil {
		obj.workloadSetsHolder = newCollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter(&obj.obj.WorkloadSets).setMsg(obj)
	}
	return obj.workloadSetsHolder
}

type collectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter struct {
	obj                                                      *collectiveCommunicationsMixOfCollectives
	collectiveCommunicationsMixOfCollectivesWorkloadSetSlice []CollectiveCommunicationsMixOfCollectivesWorkloadSet
	fieldPtr                                                 *[]*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet
}

func newCollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter(ptr *[]*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet) CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter {
	return &collectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter{fieldPtr: ptr}
}

type CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter interface {
	setMsg(*collectiveCommunicationsMixOfCollectives) CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter
	Items() []CollectiveCommunicationsMixOfCollectivesWorkloadSet
	Add() CollectiveCommunicationsMixOfCollectivesWorkloadSet
	Append(items ...CollectiveCommunicationsMixOfCollectivesWorkloadSet) CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter
	Set(index int, newObj CollectiveCommunicationsMixOfCollectivesWorkloadSet) CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter
	Clear() CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter
	clearHolderSlice() CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter
	appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesWorkloadSet) CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter
}

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter) setMsg(msg *collectiveCommunicationsMixOfCollectives) CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsMixOfCollectivesWorkloadSet{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter) Items() []CollectiveCommunicationsMixOfCollectivesWorkloadSet {
	return obj.collectiveCommunicationsMixOfCollectivesWorkloadSetSlice
}

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter) Add() CollectiveCommunicationsMixOfCollectivesWorkloadSet {
	newObj := &otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsMixOfCollectivesWorkloadSet{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsMixOfCollectivesWorkloadSetSlice = append(obj.collectiveCommunicationsMixOfCollectivesWorkloadSetSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter) Append(items ...CollectiveCommunicationsMixOfCollectivesWorkloadSet) CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsMixOfCollectivesWorkloadSetSlice = append(obj.collectiveCommunicationsMixOfCollectivesWorkloadSetSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter) Set(index int, newObj CollectiveCommunicationsMixOfCollectivesWorkloadSet) CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsMixOfCollectivesWorkloadSetSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter) Clear() CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsMixOfCollectivesWorkloadSet{}
		obj.collectiveCommunicationsMixOfCollectivesWorkloadSetSlice = []CollectiveCommunicationsMixOfCollectivesWorkloadSet{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter) clearHolderSlice() CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter {
	if len(obj.collectiveCommunicationsMixOfCollectivesWorkloadSetSlice) > 0 {
		obj.collectiveCommunicationsMixOfCollectivesWorkloadSetSlice = []CollectiveCommunicationsMixOfCollectivesWorkloadSet{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter) appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesWorkloadSet) CollectiveCommunicationsMixOfCollectivesCollectiveCommunicationsMixOfCollectivesWorkloadSetIter {
	obj.collectiveCommunicationsMixOfCollectivesWorkloadSetSlice = append(obj.collectiveCommunicationsMixOfCollectivesWorkloadSetSlice, item)
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectives) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if len(obj.obj.WorkloadSets) != 0 {

		if set_default {
			obj.WorkloadSets().clearHolderSlice()
			for _, item := range obj.obj.WorkloadSets {
				obj.WorkloadSets().appendHolderSlice(&collectiveCommunicationsMixOfCollectivesWorkloadSet{obj: item})
			}
		}
		for _, item := range obj.WorkloadSets().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *collectiveCommunicationsMixOfCollectives) setDefault() {

}
