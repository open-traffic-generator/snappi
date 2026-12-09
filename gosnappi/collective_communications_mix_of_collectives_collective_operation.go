package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesCollectiveOperation *****
type collectiveCommunicationsMixOfCollectivesCollectiveOperation struct {
	validation
	obj                       *otg.CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	marshaller                marshalCollectiveCommunicationsMixOfCollectivesCollectiveOperation
	unMarshaller              unMarshalCollectiveCommunicationsMixOfCollectivesCollectiveOperation
	collectiveAlgorithmHolder CollectiveCommunicationsAlgorithm
	repeatCountHolder         CollectiveCommunicationsMixOfCollectivesRepeatCount
	transportHolder           CollectiveCommunicationsTransport
}

func NewCollectiveCommunicationsMixOfCollectivesCollectiveOperation() CollectiveCommunicationsMixOfCollectivesCollectiveOperation {
	obj := collectiveCommunicationsMixOfCollectivesCollectiveOperation{obj: &otg.CollectiveCommunicationsMixOfCollectivesCollectiveOperation{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) msg() *otg.CollectiveCommunicationsMixOfCollectivesCollectiveOperation {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesCollectiveOperation) CollectiveCommunicationsMixOfCollectivesCollectiveOperation {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesCollectiveOperation struct {
	obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation
}

type marshalCollectiveCommunicationsMixOfCollectivesCollectiveOperation interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesCollectiveOperation to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesCollectiveOperation, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesCollectiveOperation to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesCollectiveOperation to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesCollectiveOperation to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesCollectiveOperation struct {
	obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation
}

type unMarshalCollectiveCommunicationsMixOfCollectivesCollectiveOperation interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesCollectiveOperation from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesCollectiveOperation) (CollectiveCommunicationsMixOfCollectivesCollectiveOperation, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesCollectiveOperation from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesCollectiveOperation from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesCollectiveOperation from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) Marshal() marshalCollectiveCommunicationsMixOfCollectivesCollectiveOperation {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesCollectiveOperation{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesCollectiveOperation {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesCollectiveOperation{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesCollectiveOperation) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesCollectiveOperation, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesCollectiveOperation) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesCollectiveOperation) (CollectiveCommunicationsMixOfCollectivesCollectiveOperation, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesCollectiveOperation) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesCollectiveOperation) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesCollectiveOperation) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesCollectiveOperation) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesCollectiveOperation) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesCollectiveOperation) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) Clone() (CollectiveCommunicationsMixOfCollectivesCollectiveOperation, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesCollectiveOperation()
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

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) setNil() {
	obj.collectiveAlgorithmHolder = nil
	obj.repeatCountHolder = nil
	obj.transportHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsMixOfCollectivesCollectiveOperation is a collective operation, executed as part of a CollectiveCommunications.MixOfCollectives.Workload.
type CollectiveCommunicationsMixOfCollectivesCollectiveOperation interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesCollectiveOperation to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesCollectiveOperation from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesCollectiveOperation) CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesCollectiveOperation
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesCollectiveOperation
	// validate validates CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesCollectiveOperation, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// CollectiveAlgorithm returns CollectiveCommunicationsAlgorithm, set in CollectiveCommunicationsMixOfCollectivesCollectiveOperation.
	// CollectiveCommunicationsAlgorithm is specifies a collective communication algorithm.
	// Currently only the type can be specified, but more parameters may be added in the future to support e.g. parameters for certain algorithms.
	// For algorithms that are influenced by the order in which the ranks in the collective are specified, the order is taken from the definition of the corresponding process group. If the process group is not specified explicitly (e.g. the world), the default order is simply the list of ranks in ascending numerical order, e.g. from 0 to N-1 for the world.
	// For tree-based algorithms that feature a root rank, the default root rank is the first one in the rank ordering (either the default or explicit one).
	CollectiveAlgorithm() CollectiveCommunicationsAlgorithm
	// SetCollectiveAlgorithm assigns CollectiveCommunicationsAlgorithm provided by user to CollectiveCommunicationsMixOfCollectivesCollectiveOperation.
	// CollectiveCommunicationsAlgorithm is specifies a collective communication algorithm.
	// Currently only the type can be specified, but more parameters may be added in the future to support e.g. parameters for certain algorithms.
	// For algorithms that are influenced by the order in which the ranks in the collective are specified, the order is taken from the definition of the corresponding process group. If the process group is not specified explicitly (e.g. the world), the default order is simply the list of ranks in ascending numerical order, e.g. from 0 to N-1 for the world.
	// For tree-based algorithms that feature a root rank, the default root rank is the first one in the rank ordering (either the default or explicit one).
	SetCollectiveAlgorithm(value CollectiveCommunicationsAlgorithm) CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	// DataSize returns uint64, set in CollectiveCommunicationsMixOfCollectivesCollectiveOperation.
	DataSize() uint64
	// SetDataSize assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	SetDataSize(value uint64) CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	// HasDataSize checks if DataSize has been set in CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	HasDataSize() bool
	// ProcessGroup returns string, set in CollectiveCommunicationsMixOfCollectivesCollectiveOperation.
	ProcessGroup() string
	// SetProcessGroup assigns string provided by user to CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	// RepeatCount returns CollectiveCommunicationsMixOfCollectivesRepeatCount, set in CollectiveCommunicationsMixOfCollectivesCollectiveOperation.
	// CollectiveCommunicationsMixOfCollectivesRepeatCount is a description for how many times to execute an operation.
	RepeatCount() CollectiveCommunicationsMixOfCollectivesRepeatCount
	// SetRepeatCount assigns CollectiveCommunicationsMixOfCollectivesRepeatCount provided by user to CollectiveCommunicationsMixOfCollectivesCollectiveOperation.
	// CollectiveCommunicationsMixOfCollectivesRepeatCount is a description for how many times to execute an operation.
	SetRepeatCount(value CollectiveCommunicationsMixOfCollectivesRepeatCount) CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	// HasRepeatCount checks if RepeatCount has been set in CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	HasRepeatCount() bool
	// RepeatDelay returns uint32, set in CollectiveCommunicationsMixOfCollectivesCollectiveOperation.
	RepeatDelay() uint32
	// SetRepeatDelay assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	SetRepeatDelay(value uint32) CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	// HasRepeatDelay checks if RepeatDelay has been set in CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	HasRepeatDelay() bool
	// Transport returns CollectiveCommunicationsTransport, set in CollectiveCommunicationsMixOfCollectivesCollectiveOperation.
	// CollectiveCommunicationsTransport is selects the network transport used to carry the workload's traffic and provides additional settings for that transport, if any.
	Transport() CollectiveCommunicationsTransport
	// SetTransport assigns CollectiveCommunicationsTransport provided by user to CollectiveCommunicationsMixOfCollectivesCollectiveOperation.
	// CollectiveCommunicationsTransport is selects the network transport used to carry the workload's traffic and provides additional settings for that transport, if any.
	SetTransport(value CollectiveCommunicationsTransport) CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	// HasTransport checks if Transport has been set in CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	HasTransport() bool
	setNil()
}

// The collective communication operation and algorithm to execute.
// CollectiveAlgorithm returns a CollectiveCommunicationsAlgorithm
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) CollectiveAlgorithm() CollectiveCommunicationsAlgorithm {
	if obj.obj.CollectiveAlgorithm == nil {
		obj.obj.CollectiveAlgorithm = NewCollectiveCommunicationsAlgorithm().msg()
	}
	if obj.collectiveAlgorithmHolder == nil {
		obj.collectiveAlgorithmHolder = &collectiveCommunicationsAlgorithm{obj: obj.obj.CollectiveAlgorithm}
	}
	return obj.collectiveAlgorithmHolder
}

// The collective communication operation and algorithm to execute.
// SetCollectiveAlgorithm sets the CollectiveCommunicationsAlgorithm value in the CollectiveCommunicationsMixOfCollectivesCollectiveOperation object
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) SetCollectiveAlgorithm(value CollectiveCommunicationsAlgorithm) CollectiveCommunicationsMixOfCollectivesCollectiveOperation {

	obj.collectiveAlgorithmHolder = nil
	obj.obj.CollectiveAlgorithm = value.msg()

	return obj
}

// Total data size of this collective operation in bytes across all ranks.
// DataSize returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) DataSize() uint64 {

	return *obj.obj.DataSize

}

// Total data size of this collective operation in bytes across all ranks.
// DataSize returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) HasDataSize() bool {
	return obj.obj.DataSize != nil
}

// Total data size of this collective operation in bytes across all ranks.
// SetDataSize sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesCollectiveOperation object
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) SetDataSize(value uint64) CollectiveCommunicationsMixOfCollectivesCollectiveOperation {

	obj.obj.DataSize = &value
	return obj
}

// The name of the process group (defined in the enclosing WorkloadSet's process_groups) over which this collective operation executes.
//
// x-constraint:
// - /components/schemas/CollectiveCommunications.ProcessGroup/properties/name
//
// ProcessGroup returns a string
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) ProcessGroup() string {

	return *obj.obj.ProcessGroup

}

// The name of the process group (defined in the enclosing WorkloadSet's process_groups) over which this collective operation executes.
//
// x-constraint:
// - /components/schemas/CollectiveCommunications.ProcessGroup/properties/name
//
// SetProcessGroup sets the string value in the CollectiveCommunicationsMixOfCollectivesCollectiveOperation object
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) SetProcessGroup(value string) CollectiveCommunicationsMixOfCollectivesCollectiveOperation {

	obj.obj.ProcessGroup = &value
	return obj
}

// A description for how many times to execute this operation
// RepeatCount returns a CollectiveCommunicationsMixOfCollectivesRepeatCount
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) RepeatCount() CollectiveCommunicationsMixOfCollectivesRepeatCount {
	if obj.obj.RepeatCount == nil {
		obj.obj.RepeatCount = NewCollectiveCommunicationsMixOfCollectivesRepeatCount().msg()
	}
	if obj.repeatCountHolder == nil {
		obj.repeatCountHolder = &collectiveCommunicationsMixOfCollectivesRepeatCount{obj: obj.obj.RepeatCount}
	}
	return obj.repeatCountHolder
}

// A description for how many times to execute this operation
// RepeatCount returns a CollectiveCommunicationsMixOfCollectivesRepeatCount
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) HasRepeatCount() bool {
	return obj.obj.RepeatCount != nil
}

// A description for how many times to execute this operation
// SetRepeatCount sets the CollectiveCommunicationsMixOfCollectivesRepeatCount value in the CollectiveCommunicationsMixOfCollectivesCollectiveOperation object
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) SetRepeatCount(value CollectiveCommunicationsMixOfCollectivesRepeatCount) CollectiveCommunicationsMixOfCollectivesCollectiveOperation {

	obj.repeatCountHolder = nil
	obj.obj.RepeatCount = value.msg()

	return obj
}

// Delay between repeats, in microseconds.
// RepeatDelay returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) RepeatDelay() uint32 {

	return *obj.obj.RepeatDelay

}

// Delay between repeats, in microseconds.
// RepeatDelay returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) HasRepeatDelay() bool {
	return obj.obj.RepeatDelay != nil
}

// Delay between repeats, in microseconds.
// SetRepeatDelay sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesCollectiveOperation object
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) SetRepeatDelay(value uint32) CollectiveCommunicationsMixOfCollectivesCollectiveOperation {

	obj.obj.RepeatDelay = &value
	return obj
}

// Collective-communications-specific transport settings for the traffic generated for this operation. If set, they replace the workload's transport as a whole for this operation (there is no field-by-field merge). If not set, the workload's transport is used.
// Transport returns a CollectiveCommunicationsTransport
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) Transport() CollectiveCommunicationsTransport {
	if obj.obj.Transport == nil {
		obj.obj.Transport = NewCollectiveCommunicationsTransport().msg()
	}
	if obj.transportHolder == nil {
		obj.transportHolder = &collectiveCommunicationsTransport{obj: obj.obj.Transport}
	}
	return obj.transportHolder
}

// Collective-communications-specific transport settings for the traffic generated for this operation. If set, they replace the workload's transport as a whole for this operation (there is no field-by-field merge). If not set, the workload's transport is used.
// Transport returns a CollectiveCommunicationsTransport
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) HasTransport() bool {
	return obj.obj.Transport != nil
}

// Collective-communications-specific transport settings for the traffic generated for this operation. If set, they replace the workload's transport as a whole for this operation (there is no field-by-field merge). If not set, the workload's transport is used.
// SetTransport sets the CollectiveCommunicationsTransport value in the CollectiveCommunicationsMixOfCollectivesCollectiveOperation object
func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) SetTransport(value CollectiveCommunicationsTransport) CollectiveCommunicationsMixOfCollectivesCollectiveOperation {

	obj.transportHolder = nil
	obj.obj.Transport = value.msg()

	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// CollectiveAlgorithm is required
	if obj.obj.CollectiveAlgorithm == nil {
		vObj.validationErrors = append(vObj.validationErrors, "CollectiveAlgorithm is required field on interface CollectiveCommunicationsMixOfCollectivesCollectiveOperation")
	}

	if obj.obj.CollectiveAlgorithm != nil {

		obj.CollectiveAlgorithm().validateObj(vObj, set_default)
	}

	if obj.obj.DataSize != nil {

		if *obj.obj.DataSize < 1 || *obj.obj.DataSize > 18446744073709551615 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= CollectiveCommunicationsMixOfCollectivesCollectiveOperation.DataSize <= 18446744073709551615 but Got %d", *obj.obj.DataSize))
		}

	}

	// ProcessGroup is required
	if obj.obj.ProcessGroup == nil {
		vObj.validationErrors = append(vObj.validationErrors, "ProcessGroup is required field on interface CollectiveCommunicationsMixOfCollectivesCollectiveOperation")
	}

	if obj.obj.RepeatCount != nil {

		obj.RepeatCount().validateObj(vObj, set_default)
	}

	if obj.obj.RepeatDelay != nil {

		if *obj.obj.RepeatDelay > 100000000 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= CollectiveCommunicationsMixOfCollectivesCollectiveOperation.RepeatDelay <= 100000000 but Got %d", *obj.obj.RepeatDelay))
		}

	}

	if obj.obj.Transport != nil {

		obj.Transport().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesCollectiveOperation) setDefault() {
	if obj.obj.DataSize == nil {
		obj.SetDataSize(1073741824)
	}
	if obj.obj.RepeatDelay == nil {
		obj.SetRepeatDelay(0)
	}

}
