package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollective *****
type collectiveCommunicationsSingleCollective struct {
	validation
	obj                       *otg.CollectiveCommunicationsSingleCollective
	marshaller                marshalCollectiveCommunicationsSingleCollective
	unMarshaller              unMarshalCollectiveCommunicationsSingleCollective
	collectiveAlgorithmHolder CollectiveCommunicationsAlgorithm
	datasizesHolder           CollectiveCommunicationsDatasizes
	transportHolder           CollectiveCommunicationsTransport
}

func NewCollectiveCommunicationsSingleCollective() CollectiveCommunicationsSingleCollective {
	obj := collectiveCommunicationsSingleCollective{obj: &otg.CollectiveCommunicationsSingleCollective{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollective) msg() *otg.CollectiveCommunicationsSingleCollective {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollective) setMsg(msg *otg.CollectiveCommunicationsSingleCollective) CollectiveCommunicationsSingleCollective {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollective struct {
	obj *collectiveCommunicationsSingleCollective
}

type marshalCollectiveCommunicationsSingleCollective interface {
	// ToProto marshals CollectiveCommunicationsSingleCollective to protobuf object *otg.CollectiveCommunicationsSingleCollective
	ToProto() (*otg.CollectiveCommunicationsSingleCollective, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollective to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollective to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollective to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollective struct {
	obj *collectiveCommunicationsSingleCollective
}

type unMarshalCollectiveCommunicationsSingleCollective interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollective from protobuf object *otg.CollectiveCommunicationsSingleCollective
	FromProto(msg *otg.CollectiveCommunicationsSingleCollective) (CollectiveCommunicationsSingleCollective, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollective from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollective from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollective from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollective) Marshal() marshalCollectiveCommunicationsSingleCollective {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollective{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollective) Unmarshal() unMarshalCollectiveCommunicationsSingleCollective {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollective{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollective) ToProto() (*otg.CollectiveCommunicationsSingleCollective, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollective) FromProto(msg *otg.CollectiveCommunicationsSingleCollective) (CollectiveCommunicationsSingleCollective, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollective) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollective) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollective) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollective) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollective) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollective) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollective) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollective) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollective) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollective) Clone() (CollectiveCommunicationsSingleCollective, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollective()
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

func (obj *collectiveCommunicationsSingleCollective) setNil() {
	obj.collectiveAlgorithmHolder = nil
	obj.datasizesHolder = nil
	obj.transportHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsSingleCollective is single collective communication configuration.
type CollectiveCommunicationsSingleCollective interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollective to protobuf object *otg.CollectiveCommunicationsSingleCollective
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollective
	// setMsg unmarshals CollectiveCommunicationsSingleCollective from protobuf object *otg.CollectiveCommunicationsSingleCollective
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollective) CollectiveCommunicationsSingleCollective
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollective
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollective
	// validate validates CollectiveCommunicationsSingleCollective
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollective, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// CollectiveAlgorithm returns CollectiveCommunicationsAlgorithm, set in CollectiveCommunicationsSingleCollective.
	// CollectiveCommunicationsAlgorithm is specifies a collective communication algorithm.
	// Currently only the type can be specified, but more parameters may be added in the future to support e.g. parameters for certain algorithms.
	// For algorithms that are influenced by the order in which the ranks in the collective are specified, the order is taken from the definition of the corresponding process group. If the process group is not specified explicitly (e.g. the world), the default order is simply the list of ranks in ascending numerical order, e.g. from 0 to N-1 for the world.
	// For tree-based algorithms that feature a root rank, the default root rank is the first one in the rank ordering (either the default or explicit one).
	CollectiveAlgorithm() CollectiveCommunicationsAlgorithm
	// SetCollectiveAlgorithm assigns CollectiveCommunicationsAlgorithm provided by user to CollectiveCommunicationsSingleCollective.
	// CollectiveCommunicationsAlgorithm is specifies a collective communication algorithm.
	// Currently only the type can be specified, but more parameters may be added in the future to support e.g. parameters for certain algorithms.
	// For algorithms that are influenced by the order in which the ranks in the collective are specified, the order is taken from the definition of the corresponding process group. If the process group is not specified explicitly (e.g. the world), the default order is simply the list of ranks in ascending numerical order, e.g. from 0 to N-1 for the world.
	// For tree-based algorithms that feature a root rank, the default root rank is the first one in the rank ordering (either the default or explicit one).
	SetCollectiveAlgorithm(value CollectiveCommunicationsAlgorithm) CollectiveCommunicationsSingleCollective
	// HasCollectiveAlgorithm checks if CollectiveAlgorithm has been set in CollectiveCommunicationsSingleCollective
	HasCollectiveAlgorithm() bool
	// Datasizes returns CollectiveCommunicationsDatasizes, set in CollectiveCommunicationsSingleCollective.
	// CollectiveCommunicationsDatasizes is data size specification for each benchmark collective run — either an explicit list of sizes or a multiplier-based range.
	Datasizes() CollectiveCommunicationsDatasizes
	// SetDatasizes assigns CollectiveCommunicationsDatasizes provided by user to CollectiveCommunicationsSingleCollective.
	// CollectiveCommunicationsDatasizes is data size specification for each benchmark collective run — either an explicit list of sizes or a multiplier-based range.
	SetDatasizes(value CollectiveCommunicationsDatasizes) CollectiveCommunicationsSingleCollective
	// HasDatasizes checks if Datasizes has been set in CollectiveCommunicationsSingleCollective
	HasDatasizes() bool
	// Transport returns CollectiveCommunicationsTransport, set in CollectiveCommunicationsSingleCollective.
	// CollectiveCommunicationsTransport is selects the network transport used to carry the workload's traffic and provides additional settings for that transport, if any.
	Transport() CollectiveCommunicationsTransport
	// SetTransport assigns CollectiveCommunicationsTransport provided by user to CollectiveCommunicationsSingleCollective.
	// CollectiveCommunicationsTransport is selects the network transport used to carry the workload's traffic and provides additional settings for that transport, if any.
	SetTransport(value CollectiveCommunicationsTransport) CollectiveCommunicationsSingleCollective
	// HasTransport checks if Transport has been set in CollectiveCommunicationsSingleCollective
	HasTransport() bool
	// Iterations returns uint32, set in CollectiveCommunicationsSingleCollective.
	Iterations() uint32
	// SetIterations assigns uint32 provided by user to CollectiveCommunicationsSingleCollective
	SetIterations(value uint32) CollectiveCommunicationsSingleCollective
	// HasIterations checks if Iterations has been set in CollectiveCommunicationsSingleCollective
	HasIterations() bool
	// IterationDelay returns uint32, set in CollectiveCommunicationsSingleCollective.
	IterationDelay() uint32
	// SetIterationDelay assigns uint32 provided by user to CollectiveCommunicationsSingleCollective
	SetIterationDelay(value uint32) CollectiveCommunicationsSingleCollective
	// HasIterationDelay checks if IterationDelay has been set in CollectiveCommunicationsSingleCollective
	HasIterationDelay() bool
	setNil()
}

// The collective communication algorithm to use.
// CollectiveAlgorithm returns a CollectiveCommunicationsAlgorithm
func (obj *collectiveCommunicationsSingleCollective) CollectiveAlgorithm() CollectiveCommunicationsAlgorithm {
	if obj.obj.CollectiveAlgorithm == nil {
		obj.obj.CollectiveAlgorithm = NewCollectiveCommunicationsAlgorithm().msg()
	}
	if obj.collectiveAlgorithmHolder == nil {
		obj.collectiveAlgorithmHolder = &collectiveCommunicationsAlgorithm{obj: obj.obj.CollectiveAlgorithm}
	}
	return obj.collectiveAlgorithmHolder
}

// The collective communication algorithm to use.
// CollectiveAlgorithm returns a CollectiveCommunicationsAlgorithm
func (obj *collectiveCommunicationsSingleCollective) HasCollectiveAlgorithm() bool {
	return obj.obj.CollectiveAlgorithm != nil
}

// The collective communication algorithm to use.
// SetCollectiveAlgorithm sets the CollectiveCommunicationsAlgorithm value in the CollectiveCommunicationsSingleCollective object
func (obj *collectiveCommunicationsSingleCollective) SetCollectiveAlgorithm(value CollectiveCommunicationsAlgorithm) CollectiveCommunicationsSingleCollective {

	obj.collectiveAlgorithmHolder = nil
	obj.obj.CollectiveAlgorithm = value.msg()

	return obj
}

// Data size specification for each benchmark collective run.
// Datasizes returns a CollectiveCommunicationsDatasizes
func (obj *collectiveCommunicationsSingleCollective) Datasizes() CollectiveCommunicationsDatasizes {
	if obj.obj.Datasizes == nil {
		obj.obj.Datasizes = NewCollectiveCommunicationsDatasizes().msg()
	}
	if obj.datasizesHolder == nil {
		obj.datasizesHolder = &collectiveCommunicationsDatasizes{obj: obj.obj.Datasizes}
	}
	return obj.datasizesHolder
}

// Data size specification for each benchmark collective run.
// Datasizes returns a CollectiveCommunicationsDatasizes
func (obj *collectiveCommunicationsSingleCollective) HasDatasizes() bool {
	return obj.obj.Datasizes != nil
}

// Data size specification for each benchmark collective run.
// SetDatasizes sets the CollectiveCommunicationsDatasizes value in the CollectiveCommunicationsSingleCollective object
func (obj *collectiveCommunicationsSingleCollective) SetDatasizes(value CollectiveCommunicationsDatasizes) CollectiveCommunicationsSingleCollective {

	obj.datasizesHolder = nil
	obj.obj.Datasizes = value.msg()

	return obj
}

// Collective-communications-specific transport settings that apply to the traffic generated for this collective.
// Transport returns a CollectiveCommunicationsTransport
func (obj *collectiveCommunicationsSingleCollective) Transport() CollectiveCommunicationsTransport {
	if obj.obj.Transport == nil {
		obj.obj.Transport = NewCollectiveCommunicationsTransport().msg()
	}
	if obj.transportHolder == nil {
		obj.transportHolder = &collectiveCommunicationsTransport{obj: obj.obj.Transport}
	}
	return obj.transportHolder
}

// Collective-communications-specific transport settings that apply to the traffic generated for this collective.
// Transport returns a CollectiveCommunicationsTransport
func (obj *collectiveCommunicationsSingleCollective) HasTransport() bool {
	return obj.obj.Transport != nil
}

// Collective-communications-specific transport settings that apply to the traffic generated for this collective.
// SetTransport sets the CollectiveCommunicationsTransport value in the CollectiveCommunicationsSingleCollective object
func (obj *collectiveCommunicationsSingleCollective) SetTransport(value CollectiveCommunicationsTransport) CollectiveCommunicationsSingleCollective {

	obj.transportHolder = nil
	obj.obj.Transport = value.msg()

	return obj
}

// Number of collective executions per data size.
// Iterations returns a uint32
func (obj *collectiveCommunicationsSingleCollective) Iterations() uint32 {

	return *obj.obj.Iterations

}

// Number of collective executions per data size.
// Iterations returns a uint32
func (obj *collectiveCommunicationsSingleCollective) HasIterations() bool {
	return obj.obj.Iterations != nil
}

// Number of collective executions per data size.
// SetIterations sets the uint32 value in the CollectiveCommunicationsSingleCollective object
func (obj *collectiveCommunicationsSingleCollective) SetIterations(value uint32) CollectiveCommunicationsSingleCollective {

	obj.obj.Iterations = &value
	return obj
}

// Delay between iterations, in microseconds.
// IterationDelay returns a uint32
func (obj *collectiveCommunicationsSingleCollective) IterationDelay() uint32 {

	return *obj.obj.IterationDelay

}

// Delay between iterations, in microseconds.
// IterationDelay returns a uint32
func (obj *collectiveCommunicationsSingleCollective) HasIterationDelay() bool {
	return obj.obj.IterationDelay != nil
}

// Delay between iterations, in microseconds.
// SetIterationDelay sets the uint32 value in the CollectiveCommunicationsSingleCollective object
func (obj *collectiveCommunicationsSingleCollective) SetIterationDelay(value uint32) CollectiveCommunicationsSingleCollective {

	obj.obj.IterationDelay = &value
	return obj
}

func (obj *collectiveCommunicationsSingleCollective) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.CollectiveAlgorithm != nil {

		obj.CollectiveAlgorithm().validateObj(vObj, set_default)
	}

	if obj.obj.Datasizes != nil {

		obj.Datasizes().validateObj(vObj, set_default)
	}

	if obj.obj.Transport != nil {

		obj.Transport().validateObj(vObj, set_default)
	}

	if obj.obj.Iterations != nil {

		if *obj.obj.Iterations < 1 || *obj.obj.Iterations > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= CollectiveCommunicationsSingleCollective.Iterations <= 4294967295 but Got %d", *obj.obj.Iterations))
		}

	}

	if obj.obj.IterationDelay != nil {

		if *obj.obj.IterationDelay > 100000000 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= CollectiveCommunicationsSingleCollective.IterationDelay <= 100000000 but Got %d", *obj.obj.IterationDelay))
		}

	}

}

func (obj *collectiveCommunicationsSingleCollective) setDefault() {
	if obj.obj.Iterations == nil {
		obj.SetIterations(1)
	}
	if obj.obj.IterationDelay == nil {
		obj.SetIterationDelay(0)
	}

}
