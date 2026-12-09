package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesPointToPointOperation *****
type collectiveCommunicationsMixOfCollectivesPointToPointOperation struct {
	validation
	obj               *otg.CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	marshaller        marshalCollectiveCommunicationsMixOfCollectivesPointToPointOperation
	unMarshaller      unMarshalCollectiveCommunicationsMixOfCollectivesPointToPointOperation
	flowsHolder       CollectiveCommunicationsPointToPointFlows
	repeatCountHolder CollectiveCommunicationsMixOfCollectivesRepeatCount
	transportHolder   CollectiveCommunicationsTransport
}

func NewCollectiveCommunicationsMixOfCollectivesPointToPointOperation() CollectiveCommunicationsMixOfCollectivesPointToPointOperation {
	obj := collectiveCommunicationsMixOfCollectivesPointToPointOperation{obj: &otg.CollectiveCommunicationsMixOfCollectivesPointToPointOperation{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) msg() *otg.CollectiveCommunicationsMixOfCollectivesPointToPointOperation {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesPointToPointOperation) CollectiveCommunicationsMixOfCollectivesPointToPointOperation {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesPointToPointOperation struct {
	obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation
}

type marshalCollectiveCommunicationsMixOfCollectivesPointToPointOperation interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesPointToPointOperation to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesPointToPointOperation, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesPointToPointOperation to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesPointToPointOperation to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesPointToPointOperation to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesPointToPointOperation struct {
	obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation
}

type unMarshalCollectiveCommunicationsMixOfCollectivesPointToPointOperation interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesPointToPointOperation from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesPointToPointOperation) (CollectiveCommunicationsMixOfCollectivesPointToPointOperation, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesPointToPointOperation from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesPointToPointOperation from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesPointToPointOperation from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) Marshal() marshalCollectiveCommunicationsMixOfCollectivesPointToPointOperation {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesPointToPointOperation{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesPointToPointOperation {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesPointToPointOperation{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesPointToPointOperation) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesPointToPointOperation, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesPointToPointOperation) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesPointToPointOperation) (CollectiveCommunicationsMixOfCollectivesPointToPointOperation, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesPointToPointOperation) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesPointToPointOperation) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesPointToPointOperation) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesPointToPointOperation) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesPointToPointOperation) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesPointToPointOperation) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) Clone() (CollectiveCommunicationsMixOfCollectivesPointToPointOperation, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesPointToPointOperation()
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

func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) setNil() {
	obj.flowsHolder = nil
	obj.repeatCountHolder = nil
	obj.transportHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsMixOfCollectivesPointToPointOperation is a point-to-point (send/recv) operation, executed as part of a CollectiveCommunications.MixOfCollectives.Workload.
type CollectiveCommunicationsMixOfCollectivesPointToPointOperation interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesPointToPointOperation to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesPointToPointOperation from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesPointToPointOperation) CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesPointToPointOperation
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesPointToPointOperation
	// validate validates CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesPointToPointOperation, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Flows returns CollectiveCommunicationsPointToPointFlows, set in CollectiveCommunicationsMixOfCollectivesPointToPointOperation.
	// CollectiveCommunicationsPointToPointFlows is a collection of point-to-point flows, specified either explicitly or implicitly.
	Flows() CollectiveCommunicationsPointToPointFlows
	// SetFlows assigns CollectiveCommunicationsPointToPointFlows provided by user to CollectiveCommunicationsMixOfCollectivesPointToPointOperation.
	// CollectiveCommunicationsPointToPointFlows is a collection of point-to-point flows, specified either explicitly or implicitly.
	SetFlows(value CollectiveCommunicationsPointToPointFlows) CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	// DataSize returns uint64, set in CollectiveCommunicationsMixOfCollectivesPointToPointOperation.
	DataSize() uint64
	// SetDataSize assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	SetDataSize(value uint64) CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	// HasDataSize checks if DataSize has been set in CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	HasDataSize() bool
	// RepeatCount returns CollectiveCommunicationsMixOfCollectivesRepeatCount, set in CollectiveCommunicationsMixOfCollectivesPointToPointOperation.
	// CollectiveCommunicationsMixOfCollectivesRepeatCount is a description for how many times to execute an operation.
	RepeatCount() CollectiveCommunicationsMixOfCollectivesRepeatCount
	// SetRepeatCount assigns CollectiveCommunicationsMixOfCollectivesRepeatCount provided by user to CollectiveCommunicationsMixOfCollectivesPointToPointOperation.
	// CollectiveCommunicationsMixOfCollectivesRepeatCount is a description for how many times to execute an operation.
	SetRepeatCount(value CollectiveCommunicationsMixOfCollectivesRepeatCount) CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	// HasRepeatCount checks if RepeatCount has been set in CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	HasRepeatCount() bool
	// RepeatDelay returns uint32, set in CollectiveCommunicationsMixOfCollectivesPointToPointOperation.
	RepeatDelay() uint32
	// SetRepeatDelay assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	SetRepeatDelay(value uint32) CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	// HasRepeatDelay checks if RepeatDelay has been set in CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	HasRepeatDelay() bool
	// Transport returns CollectiveCommunicationsTransport, set in CollectiveCommunicationsMixOfCollectivesPointToPointOperation.
	// CollectiveCommunicationsTransport is selects the network transport used to carry the workload's traffic and provides additional settings for that transport, if any.
	Transport() CollectiveCommunicationsTransport
	// SetTransport assigns CollectiveCommunicationsTransport provided by user to CollectiveCommunicationsMixOfCollectivesPointToPointOperation.
	// CollectiveCommunicationsTransport is selects the network transport used to carry the workload's traffic and provides additional settings for that transport, if any.
	SetTransport(value CollectiveCommunicationsTransport) CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	// HasTransport checks if Transport has been set in CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	HasTransport() bool
	setNil()
}

// A collection of point-to-point flows, specified either explicitly or implicitly.
// Flows returns a CollectiveCommunicationsPointToPointFlows
func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) Flows() CollectiveCommunicationsPointToPointFlows {
	if obj.obj.Flows == nil {
		obj.obj.Flows = NewCollectiveCommunicationsPointToPointFlows().msg()
	}
	if obj.flowsHolder == nil {
		obj.flowsHolder = &collectiveCommunicationsPointToPointFlows{obj: obj.obj.Flows}
	}
	return obj.flowsHolder
}

// A collection of point-to-point flows, specified either explicitly or implicitly.
// SetFlows sets the CollectiveCommunicationsPointToPointFlows value in the CollectiveCommunicationsMixOfCollectivesPointToPointOperation object
func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) SetFlows(value CollectiveCommunicationsPointToPointFlows) CollectiveCommunicationsMixOfCollectivesPointToPointOperation {

	obj.flowsHolder = nil
	obj.obj.Flows = value.msg()

	return obj
}

// Data size for each point-to-point flow, in bytes.
// DataSize returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) DataSize() uint64 {

	return *obj.obj.DataSize

}

// Data size for each point-to-point flow, in bytes.
// DataSize returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) HasDataSize() bool {
	return obj.obj.DataSize != nil
}

// Data size for each point-to-point flow, in bytes.
// SetDataSize sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPointToPointOperation object
func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) SetDataSize(value uint64) CollectiveCommunicationsMixOfCollectivesPointToPointOperation {

	obj.obj.DataSize = &value
	return obj
}

// A description for how many times to execute this operation
// RepeatCount returns a CollectiveCommunicationsMixOfCollectivesRepeatCount
func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) RepeatCount() CollectiveCommunicationsMixOfCollectivesRepeatCount {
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
func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) HasRepeatCount() bool {
	return obj.obj.RepeatCount != nil
}

// A description for how many times to execute this operation
// SetRepeatCount sets the CollectiveCommunicationsMixOfCollectivesRepeatCount value in the CollectiveCommunicationsMixOfCollectivesPointToPointOperation object
func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) SetRepeatCount(value CollectiveCommunicationsMixOfCollectivesRepeatCount) CollectiveCommunicationsMixOfCollectivesPointToPointOperation {

	obj.repeatCountHolder = nil
	obj.obj.RepeatCount = value.msg()

	return obj
}

// Delay between repeats, in microseconds.
// RepeatDelay returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) RepeatDelay() uint32 {

	return *obj.obj.RepeatDelay

}

// Delay between repeats, in microseconds.
// RepeatDelay returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) HasRepeatDelay() bool {
	return obj.obj.RepeatDelay != nil
}

// Delay between repeats, in microseconds.
// SetRepeatDelay sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesPointToPointOperation object
func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) SetRepeatDelay(value uint32) CollectiveCommunicationsMixOfCollectivesPointToPointOperation {

	obj.obj.RepeatDelay = &value
	return obj
}

// Collective-communications-specific transport settings for the traffic generated for this operation. If set, they replace the workload's transport as a whole for this operation (there is no field-by-field merge). If not set, the workload's transport is used.
// Transport returns a CollectiveCommunicationsTransport
func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) Transport() CollectiveCommunicationsTransport {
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
func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) HasTransport() bool {
	return obj.obj.Transport != nil
}

// Collective-communications-specific transport settings for the traffic generated for this operation. If set, they replace the workload's transport as a whole for this operation (there is no field-by-field merge). If not set, the workload's transport is used.
// SetTransport sets the CollectiveCommunicationsTransport value in the CollectiveCommunicationsMixOfCollectivesPointToPointOperation object
func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) SetTransport(value CollectiveCommunicationsTransport) CollectiveCommunicationsMixOfCollectivesPointToPointOperation {

	obj.transportHolder = nil
	obj.obj.Transport = value.msg()

	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Flows is required
	if obj.obj.Flows == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Flows is required field on interface CollectiveCommunicationsMixOfCollectivesPointToPointOperation")
	}

	if obj.obj.Flows != nil {

		obj.Flows().validateObj(vObj, set_default)
	}

	if obj.obj.DataSize != nil {

		if *obj.obj.DataSize < 1 || *obj.obj.DataSize > 18446744073709551615 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= CollectiveCommunicationsMixOfCollectivesPointToPointOperation.DataSize <= 18446744073709551615 but Got %d", *obj.obj.DataSize))
		}

	}

	if obj.obj.RepeatCount != nil {

		obj.RepeatCount().validateObj(vObj, set_default)
	}

	if obj.obj.RepeatDelay != nil {

		if *obj.obj.RepeatDelay > 100000000 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= CollectiveCommunicationsMixOfCollectivesPointToPointOperation.RepeatDelay <= 100000000 but Got %d", *obj.obj.RepeatDelay))
		}

	}

	if obj.obj.Transport != nil {

		obj.Transport().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesPointToPointOperation) setDefault() {
	if obj.obj.DataSize == nil {
		obj.SetDataSize(1073741824)
	}
	if obj.obj.RepeatDelay == nil {
		obj.SetRepeatDelay(0)
	}

}
