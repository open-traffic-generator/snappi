package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesWorkload *****
type collectiveCommunicationsMixOfCollectivesWorkload struct {
	validation
	obj              *otg.CollectiveCommunicationsMixOfCollectivesWorkload
	marshaller       marshalCollectiveCommunicationsMixOfCollectivesWorkload
	unMarshaller     unMarshalCollectiveCommunicationsMixOfCollectivesWorkload
	operationsHolder CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter
	transportHolder  CollectiveCommunicationsTransport
}

func NewCollectiveCommunicationsMixOfCollectivesWorkload() CollectiveCommunicationsMixOfCollectivesWorkload {
	obj := collectiveCommunicationsMixOfCollectivesWorkload{obj: &otg.CollectiveCommunicationsMixOfCollectivesWorkload{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkload) msg() *otg.CollectiveCommunicationsMixOfCollectivesWorkload {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkload) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkload) CollectiveCommunicationsMixOfCollectivesWorkload {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesWorkload struct {
	obj *collectiveCommunicationsMixOfCollectivesWorkload
}

type marshalCollectiveCommunicationsMixOfCollectivesWorkload interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesWorkload to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkload
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesWorkload, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesWorkload to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesWorkload to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesWorkload to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesWorkload struct {
	obj *collectiveCommunicationsMixOfCollectivesWorkload
}

type unMarshalCollectiveCommunicationsMixOfCollectivesWorkload interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesWorkload from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkload
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkload) (CollectiveCommunicationsMixOfCollectivesWorkload, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesWorkload from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesWorkload from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesWorkload from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkload) Marshal() marshalCollectiveCommunicationsMixOfCollectivesWorkload {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesWorkload{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkload) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesWorkload {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesWorkload{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkload) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesWorkload, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkload) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesWorkload) (CollectiveCommunicationsMixOfCollectivesWorkload, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkload) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkload) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkload) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkload) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesWorkload) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesWorkload) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesWorkload) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkload) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkload) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkload) Clone() (CollectiveCommunicationsMixOfCollectivesWorkload, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesWorkload()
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

func (obj *collectiveCommunicationsMixOfCollectivesWorkload) setNil() {
	obj.operationsHolder = nil
	obj.transportHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsMixOfCollectivesWorkload is a workload that consists of one or more operations, executed in sequence or in parallel.
type CollectiveCommunicationsMixOfCollectivesWorkload interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesWorkload to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkload
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesWorkload
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesWorkload from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesWorkload
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesWorkload) CollectiveCommunicationsMixOfCollectivesWorkload
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesWorkload
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesWorkload
	// validate validates CollectiveCommunicationsMixOfCollectivesWorkload
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesWorkload, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in CollectiveCommunicationsMixOfCollectivesWorkload.
	Name() string
	// SetName assigns string provided by user to CollectiveCommunicationsMixOfCollectivesWorkload
	SetName(value string) CollectiveCommunicationsMixOfCollectivesWorkload
	// ExecutionMode returns CollectiveCommunicationsMixOfCollectivesWorkloadExecutionModeEnum, set in CollectiveCommunicationsMixOfCollectivesWorkload
	ExecutionMode() CollectiveCommunicationsMixOfCollectivesWorkloadExecutionModeEnum
	// SetExecutionMode assigns CollectiveCommunicationsMixOfCollectivesWorkloadExecutionModeEnum provided by user to CollectiveCommunicationsMixOfCollectivesWorkload
	SetExecutionMode(value CollectiveCommunicationsMixOfCollectivesWorkloadExecutionModeEnum) CollectiveCommunicationsMixOfCollectivesWorkload
	// HasExecutionMode checks if ExecutionMode has been set in CollectiveCommunicationsMixOfCollectivesWorkload
	HasExecutionMode() bool
	// Operations returns CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIterIter, set in CollectiveCommunicationsMixOfCollectivesWorkload
	Operations() CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter
	// RepeatCount returns uint32, set in CollectiveCommunicationsMixOfCollectivesWorkload.
	RepeatCount() uint32
	// SetRepeatCount assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkload
	SetRepeatCount(value uint32) CollectiveCommunicationsMixOfCollectivesWorkload
	// HasRepeatCount checks if RepeatCount has been set in CollectiveCommunicationsMixOfCollectivesWorkload
	HasRepeatCount() bool
	// RepeatDelay returns uint32, set in CollectiveCommunicationsMixOfCollectivesWorkload.
	RepeatDelay() uint32
	// SetRepeatDelay assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesWorkload
	SetRepeatDelay(value uint32) CollectiveCommunicationsMixOfCollectivesWorkload
	// HasRepeatDelay checks if RepeatDelay has been set in CollectiveCommunicationsMixOfCollectivesWorkload
	HasRepeatDelay() bool
	// Transport returns CollectiveCommunicationsTransport, set in CollectiveCommunicationsMixOfCollectivesWorkload.
	// CollectiveCommunicationsTransport is selects the network transport used to carry the workload's traffic and provides additional settings for that transport, if any.
	Transport() CollectiveCommunicationsTransport
	// SetTransport assigns CollectiveCommunicationsTransport provided by user to CollectiveCommunicationsMixOfCollectivesWorkload.
	// CollectiveCommunicationsTransport is selects the network transport used to carry the workload's traffic and provides additional settings for that transport, if any.
	SetTransport(value CollectiveCommunicationsTransport) CollectiveCommunicationsMixOfCollectivesWorkload
	// HasTransport checks if Transport has been set in CollectiveCommunicationsMixOfCollectivesWorkload
	HasTransport() bool
	setNil()
}

// A unique name for this workload.
// Name returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkload) Name() string {

	return *obj.obj.Name

}

// A unique name for this workload.
// SetName sets the string value in the CollectiveCommunicationsMixOfCollectivesWorkload object
func (obj *collectiveCommunicationsMixOfCollectivesWorkload) SetName(value string) CollectiveCommunicationsMixOfCollectivesWorkload {

	obj.obj.Name = &value
	return obj
}

type CollectiveCommunicationsMixOfCollectivesWorkloadExecutionModeEnum string

// Enum of ExecutionMode on CollectiveCommunicationsMixOfCollectivesWorkload
var CollectiveCommunicationsMixOfCollectivesWorkloadExecutionMode = struct {
	SEQUENTIAL CollectiveCommunicationsMixOfCollectivesWorkloadExecutionModeEnum
	PARALLEL   CollectiveCommunicationsMixOfCollectivesWorkloadExecutionModeEnum
}{
	SEQUENTIAL: CollectiveCommunicationsMixOfCollectivesWorkloadExecutionModeEnum("sequential"),
	PARALLEL:   CollectiveCommunicationsMixOfCollectivesWorkloadExecutionModeEnum("parallel"),
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkload) ExecutionMode() CollectiveCommunicationsMixOfCollectivesWorkloadExecutionModeEnum {
	return CollectiveCommunicationsMixOfCollectivesWorkloadExecutionModeEnum(obj.obj.ExecutionMode.Enum().String())
}

// Selects whether the operations in this workload are executed sequentially or in parallel.
// ExecutionMode returns a string
func (obj *collectiveCommunicationsMixOfCollectivesWorkload) HasExecutionMode() bool {
	return obj.obj.ExecutionMode != nil
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkload) SetExecutionMode(value CollectiveCommunicationsMixOfCollectivesWorkloadExecutionModeEnum) CollectiveCommunicationsMixOfCollectivesWorkload {
	intValue, ok := otg.CollectiveCommunicationsMixOfCollectivesWorkload_ExecutionMode_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsMixOfCollectivesWorkloadExecutionModeEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsMixOfCollectivesWorkload_ExecutionMode_Enum(intValue)
	obj.obj.ExecutionMode = &enumValue

	return obj
}

// The operations executed as part of this workload.
// Operations returns a []CollectiveCommunicationsMixOfCollectivesOperation
func (obj *collectiveCommunicationsMixOfCollectivesWorkload) Operations() CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter {
	if len(obj.obj.Operations) == 0 {
		obj.obj.Operations = []*otg.CollectiveCommunicationsMixOfCollectivesOperation{}
	}
	if obj.operationsHolder == nil {
		obj.operationsHolder = newCollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter(&obj.obj.Operations).setMsg(obj)
	}
	return obj.operationsHolder
}

type collectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter struct {
	obj                                                    *collectiveCommunicationsMixOfCollectivesWorkload
	collectiveCommunicationsMixOfCollectivesOperationSlice []CollectiveCommunicationsMixOfCollectivesOperation
	fieldPtr                                               *[]*otg.CollectiveCommunicationsMixOfCollectivesOperation
}

func newCollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter(ptr *[]*otg.CollectiveCommunicationsMixOfCollectivesOperation) CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter {
	return &collectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter{fieldPtr: ptr}
}

type CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter interface {
	setMsg(*collectiveCommunicationsMixOfCollectivesWorkload) CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter
	Items() []CollectiveCommunicationsMixOfCollectivesOperation
	Add() CollectiveCommunicationsMixOfCollectivesOperation
	Append(items ...CollectiveCommunicationsMixOfCollectivesOperation) CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter
	Set(index int, newObj CollectiveCommunicationsMixOfCollectivesOperation) CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter
	Clear() CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter
	clearHolderSlice() CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter
	appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesOperation) CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter) setMsg(msg *collectiveCommunicationsMixOfCollectivesWorkload) CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&collectiveCommunicationsMixOfCollectivesOperation{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter) Items() []CollectiveCommunicationsMixOfCollectivesOperation {
	return obj.collectiveCommunicationsMixOfCollectivesOperationSlice
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter) Add() CollectiveCommunicationsMixOfCollectivesOperation {
	newObj := &otg.CollectiveCommunicationsMixOfCollectivesOperation{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &collectiveCommunicationsMixOfCollectivesOperation{obj: newObj}
	newLibObj.setDefault()
	obj.collectiveCommunicationsMixOfCollectivesOperationSlice = append(obj.collectiveCommunicationsMixOfCollectivesOperationSlice, newLibObj)
	return newLibObj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter) Append(items ...CollectiveCommunicationsMixOfCollectivesOperation) CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.collectiveCommunicationsMixOfCollectivesOperationSlice = append(obj.collectiveCommunicationsMixOfCollectivesOperationSlice, item)
	}
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter) Set(index int, newObj CollectiveCommunicationsMixOfCollectivesOperation) CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.collectiveCommunicationsMixOfCollectivesOperationSlice[index] = newObj
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter) Clear() CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.CollectiveCommunicationsMixOfCollectivesOperation{}
		obj.collectiveCommunicationsMixOfCollectivesOperationSlice = []CollectiveCommunicationsMixOfCollectivesOperation{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter) clearHolderSlice() CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter {
	if len(obj.collectiveCommunicationsMixOfCollectivesOperationSlice) > 0 {
		obj.collectiveCommunicationsMixOfCollectivesOperationSlice = []CollectiveCommunicationsMixOfCollectivesOperation{}
	}
	return obj
}
func (obj *collectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter) appendHolderSlice(item CollectiveCommunicationsMixOfCollectivesOperation) CollectiveCommunicationsMixOfCollectivesWorkloadCollectiveCommunicationsMixOfCollectivesOperationIter {
	obj.collectiveCommunicationsMixOfCollectivesOperationSlice = append(obj.collectiveCommunicationsMixOfCollectivesOperationSlice, item)
	return obj
}

// Number of times to repeat the execution of this workload.
// RepeatCount returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkload) RepeatCount() uint32 {

	return *obj.obj.RepeatCount

}

// Number of times to repeat the execution of this workload.
// RepeatCount returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkload) HasRepeatCount() bool {
	return obj.obj.RepeatCount != nil
}

// Number of times to repeat the execution of this workload.
// SetRepeatCount sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesWorkload object
func (obj *collectiveCommunicationsMixOfCollectivesWorkload) SetRepeatCount(value uint32) CollectiveCommunicationsMixOfCollectivesWorkload {

	obj.obj.RepeatCount = &value
	return obj
}

// Delay between repeats, in microseconds.
// RepeatDelay returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkload) RepeatDelay() uint32 {

	return *obj.obj.RepeatDelay

}

// Delay between repeats, in microseconds.
// RepeatDelay returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesWorkload) HasRepeatDelay() bool {
	return obj.obj.RepeatDelay != nil
}

// Delay between repeats, in microseconds.
// SetRepeatDelay sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesWorkload object
func (obj *collectiveCommunicationsMixOfCollectivesWorkload) SetRepeatDelay(value uint32) CollectiveCommunicationsMixOfCollectivesWorkload {

	obj.obj.RepeatDelay = &value
	return obj
}

// Collective-communications-specific transport settings that apply to traffic generated for this workload.
// Transport returns a CollectiveCommunicationsTransport
func (obj *collectiveCommunicationsMixOfCollectivesWorkload) Transport() CollectiveCommunicationsTransport {
	if obj.obj.Transport == nil {
		obj.obj.Transport = NewCollectiveCommunicationsTransport().msg()
	}
	if obj.transportHolder == nil {
		obj.transportHolder = &collectiveCommunicationsTransport{obj: obj.obj.Transport}
	}
	return obj.transportHolder
}

// Collective-communications-specific transport settings that apply to traffic generated for this workload.
// Transport returns a CollectiveCommunicationsTransport
func (obj *collectiveCommunicationsMixOfCollectivesWorkload) HasTransport() bool {
	return obj.obj.Transport != nil
}

// Collective-communications-specific transport settings that apply to traffic generated for this workload.
// SetTransport sets the CollectiveCommunicationsTransport value in the CollectiveCommunicationsMixOfCollectivesWorkload object
func (obj *collectiveCommunicationsMixOfCollectivesWorkload) SetTransport(value CollectiveCommunicationsTransport) CollectiveCommunicationsMixOfCollectivesWorkload {

	obj.transportHolder = nil
	obj.obj.Transport = value.msg()

	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesWorkload) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Name is required
	if obj.obj.Name == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Name is required field on interface CollectiveCommunicationsMixOfCollectivesWorkload")
	}
	if obj.obj.Name != nil {

		if len(*obj.obj.Name) < 1 || len(*obj.obj.Name) > 35 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf(
					"1 <= length of CollectiveCommunicationsMixOfCollectivesWorkload.Name <= 35 but Got %d",
					len(*obj.obj.Name)))
		}

	}

	if len(obj.obj.Operations) != 0 {

		if set_default {
			obj.Operations().clearHolderSlice()
			for _, item := range obj.obj.Operations {
				obj.Operations().appendHolderSlice(&collectiveCommunicationsMixOfCollectivesOperation{obj: item})
			}
		}
		for _, item := range obj.Operations().Items() {
			item.validateObj(vObj, set_default)
		}

	}

	if obj.obj.RepeatCount != nil {

		if *obj.obj.RepeatCount < 1 || *obj.obj.RepeatCount > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= CollectiveCommunicationsMixOfCollectivesWorkload.RepeatCount <= 4294967295 but Got %d", *obj.obj.RepeatCount))
		}

	}

	if obj.obj.RepeatDelay != nil {

		if *obj.obj.RepeatDelay > 100000000 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= CollectiveCommunicationsMixOfCollectivesWorkload.RepeatDelay <= 100000000 but Got %d", *obj.obj.RepeatDelay))
		}

	}

	if obj.obj.Transport != nil {

		obj.Transport().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesWorkload) setDefault() {
	if obj.obj.ExecutionMode == nil {
		obj.SetExecutionMode(CollectiveCommunicationsMixOfCollectivesWorkloadExecutionMode.SEQUENTIAL)

	}
	if obj.obj.RepeatCount == nil {
		obj.SetRepeatCount(1)
	}
	if obj.obj.RepeatDelay == nil {
		obj.SetRepeatDelay(0)
	}

}
