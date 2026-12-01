package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunications *****
type collectiveCommunications struct {
	validation
	obj                  *otg.CollectiveCommunications
	marshaller           marshalCollectiveCommunications
	unMarshaller         unMarshalCollectiveCommunications
	workloadHolder       CollectiveCommunicationsWorkload
	infrastructureHolder CollectiveCommunicationsInfrastructure
	resultInfoHolder     CollectiveCommunicationsResultInfo
}

func NewCollectiveCommunications() CollectiveCommunications {
	obj := collectiveCommunications{obj: &otg.CollectiveCommunications{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunications) msg() *otg.CollectiveCommunications {
	return obj.obj
}

func (obj *collectiveCommunications) setMsg(msg *otg.CollectiveCommunications) CollectiveCommunications {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunications struct {
	obj *collectiveCommunications
}

type marshalCollectiveCommunications interface {
	// ToProto marshals CollectiveCommunications to protobuf object *otg.CollectiveCommunications
	ToProto() (*otg.CollectiveCommunications, error)
	// ToPbText marshals CollectiveCommunications to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunications to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunications to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunications struct {
	obj *collectiveCommunications
}

type unMarshalCollectiveCommunications interface {
	// FromProto unmarshals CollectiveCommunications from protobuf object *otg.CollectiveCommunications
	FromProto(msg *otg.CollectiveCommunications) (CollectiveCommunications, error)
	// FromPbText unmarshals CollectiveCommunications from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunications from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunications from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunications) Marshal() marshalCollectiveCommunications {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunications{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunications) Unmarshal() unMarshalCollectiveCommunications {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunications{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunications) ToProto() (*otg.CollectiveCommunications, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunications) FromProto(msg *otg.CollectiveCommunications) (CollectiveCommunications, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunications) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunications) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunications) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunications) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunications) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunications) FromJson(value string) error {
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

func (obj *collectiveCommunications) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunications) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunications) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunications) Clone() (CollectiveCommunications, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunications()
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

func (obj *collectiveCommunications) setNil() {
	obj.workloadHolder = nil
	obj.infrastructureHolder = nil
	obj.resultInfoHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunications is collective Communications configuration.
// The configuration consists of high-level configuration objects that describe an AI workload and the infrastructure it is running on. In addition there is a transport section with transport parameters that are unique  to collective communications.
type CollectiveCommunications interface {
	Validation
	// msg marshals CollectiveCommunications to protobuf object *otg.CollectiveCommunications
	// and doesn't set defaults
	msg() *otg.CollectiveCommunications
	// setMsg unmarshals CollectiveCommunications from protobuf object *otg.CollectiveCommunications
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunications) CollectiveCommunications
	// provides marshal interface
	Marshal() marshalCollectiveCommunications
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunications
	// validate validates CollectiveCommunications
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunications, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Workload returns CollectiveCommunicationsWorkload, set in CollectiveCommunications.
	// CollectiveCommunicationsWorkload is definition of the collective communications traffic to run. Selects the workload type (e.g. single collective, mix of collectives etc) and carries its configuration. The definition of what infrastructure it runs on is described by CollectiveCommunications.Infrastructure.
	Workload() CollectiveCommunicationsWorkload
	// SetWorkload assigns CollectiveCommunicationsWorkload provided by user to CollectiveCommunications.
	// CollectiveCommunicationsWorkload is definition of the collective communications traffic to run. Selects the workload type (e.g. single collective, mix of collectives etc) and carries its configuration. The definition of what infrastructure it runs on is described by CollectiveCommunications.Infrastructure.
	SetWorkload(value CollectiveCommunicationsWorkload) CollectiveCommunications
	// HasWorkload checks if Workload has been set in CollectiveCommunications
	HasWorkload() bool
	// Infrastructure returns CollectiveCommunicationsInfrastructure, set in CollectiveCommunications.
	// CollectiveCommunicationsInfrastructure is the declaration of the system testbed.
	Infrastructure() CollectiveCommunicationsInfrastructure
	// SetInfrastructure assigns CollectiveCommunicationsInfrastructure provided by user to CollectiveCommunications.
	// CollectiveCommunicationsInfrastructure is the declaration of the system testbed.
	SetInfrastructure(value CollectiveCommunicationsInfrastructure) CollectiveCommunications
	// HasInfrastructure checks if Infrastructure has been set in CollectiveCommunications
	HasInfrastructure() bool
	// ResultInfo returns CollectiveCommunicationsResultInfo, set in CollectiveCommunications.
	// CollectiveCommunicationsResultInfo is general information about the collective benchmark Result
	ResultInfo() CollectiveCommunicationsResultInfo
	// SetResultInfo assigns CollectiveCommunicationsResultInfo provided by user to CollectiveCommunications.
	// CollectiveCommunicationsResultInfo is general information about the collective benchmark Result
	SetResultInfo(value CollectiveCommunicationsResultInfo) CollectiveCommunications
	// HasResultInfo checks if ResultInfo has been set in CollectiveCommunications
	HasResultInfo() bool
	setNil()
}

// Definition of the collective communications traffic to run.
// Workload returns a CollectiveCommunicationsWorkload
func (obj *collectiveCommunications) Workload() CollectiveCommunicationsWorkload {
	if obj.obj.Workload == nil {
		obj.obj.Workload = NewCollectiveCommunicationsWorkload().msg()
	}
	if obj.workloadHolder == nil {
		obj.workloadHolder = &collectiveCommunicationsWorkload{obj: obj.obj.Workload}
	}
	return obj.workloadHolder
}

// Definition of the collective communications traffic to run.
// Workload returns a CollectiveCommunicationsWorkload
func (obj *collectiveCommunications) HasWorkload() bool {
	return obj.obj.Workload != nil
}

// Definition of the collective communications traffic to run.
// SetWorkload sets the CollectiveCommunicationsWorkload value in the CollectiveCommunications object
func (obj *collectiveCommunications) SetWorkload(value CollectiveCommunicationsWorkload) CollectiveCommunications {

	obj.workloadHolder = nil
	obj.obj.Workload = value.msg()

	return obj
}

// The declaration of the system testbed.
// Infrastructure returns a CollectiveCommunicationsInfrastructure
func (obj *collectiveCommunications) Infrastructure() CollectiveCommunicationsInfrastructure {
	if obj.obj.Infrastructure == nil {
		obj.obj.Infrastructure = NewCollectiveCommunicationsInfrastructure().msg()
	}
	if obj.infrastructureHolder == nil {
		obj.infrastructureHolder = &collectiveCommunicationsInfrastructure{obj: obj.obj.Infrastructure}
	}
	return obj.infrastructureHolder
}

// The declaration of the system testbed.
// Infrastructure returns a CollectiveCommunicationsInfrastructure
func (obj *collectiveCommunications) HasInfrastructure() bool {
	return obj.obj.Infrastructure != nil
}

// The declaration of the system testbed.
// SetInfrastructure sets the CollectiveCommunicationsInfrastructure value in the CollectiveCommunications object
func (obj *collectiveCommunications) SetInfrastructure(value CollectiveCommunicationsInfrastructure) CollectiveCommunications {

	obj.infrastructureHolder = nil
	obj.obj.Infrastructure = value.msg()

	return obj
}

// General information about the collective benchmark Result to populate the collective benchmark Result with. These fields in the collective benchmark Result itself can be further edited after the test.
// ResultInfo returns a CollectiveCommunicationsResultInfo
func (obj *collectiveCommunications) ResultInfo() CollectiveCommunicationsResultInfo {
	if obj.obj.ResultInfo == nil {
		obj.obj.ResultInfo = NewCollectiveCommunicationsResultInfo().msg()
	}
	if obj.resultInfoHolder == nil {
		obj.resultInfoHolder = &collectiveCommunicationsResultInfo{obj: obj.obj.ResultInfo}
	}
	return obj.resultInfoHolder
}

// General information about the collective benchmark Result to populate the collective benchmark Result with. These fields in the collective benchmark Result itself can be further edited after the test.
// ResultInfo returns a CollectiveCommunicationsResultInfo
func (obj *collectiveCommunications) HasResultInfo() bool {
	return obj.obj.ResultInfo != nil
}

// General information about the collective benchmark Result to populate the collective benchmark Result with. These fields in the collective benchmark Result itself can be further edited after the test.
// SetResultInfo sets the CollectiveCommunicationsResultInfo value in the CollectiveCommunications object
func (obj *collectiveCommunications) SetResultInfo(value CollectiveCommunicationsResultInfo) CollectiveCommunications {

	obj.resultInfoHolder = nil
	obj.obj.ResultInfo = value.msg()

	return obj
}

func (obj *collectiveCommunications) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Workload != nil {

		obj.Workload().validateObj(vObj, set_default)
	}

	if obj.obj.Infrastructure != nil {

		obj.Infrastructure().validateObj(vObj, set_default)
	}

	if obj.obj.ResultInfo != nil {

		obj.ResultInfo().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunications) setDefault() {

}
