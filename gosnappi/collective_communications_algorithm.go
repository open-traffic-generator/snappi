package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsAlgorithm *****
type collectiveCommunicationsAlgorithm struct {
	validation
	obj          *otg.CollectiveCommunicationsAlgorithm
	marshaller   marshalCollectiveCommunicationsAlgorithm
	unMarshaller unMarshalCollectiveCommunicationsAlgorithm
}

func NewCollectiveCommunicationsAlgorithm() CollectiveCommunicationsAlgorithm {
	obj := collectiveCommunicationsAlgorithm{obj: &otg.CollectiveCommunicationsAlgorithm{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsAlgorithm) msg() *otg.CollectiveCommunicationsAlgorithm {
	return obj.obj
}

func (obj *collectiveCommunicationsAlgorithm) setMsg(msg *otg.CollectiveCommunicationsAlgorithm) CollectiveCommunicationsAlgorithm {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsAlgorithm struct {
	obj *collectiveCommunicationsAlgorithm
}

type marshalCollectiveCommunicationsAlgorithm interface {
	// ToProto marshals CollectiveCommunicationsAlgorithm to protobuf object *otg.CollectiveCommunicationsAlgorithm
	ToProto() (*otg.CollectiveCommunicationsAlgorithm, error)
	// ToPbText marshals CollectiveCommunicationsAlgorithm to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsAlgorithm to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsAlgorithm to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsAlgorithm struct {
	obj *collectiveCommunicationsAlgorithm
}

type unMarshalCollectiveCommunicationsAlgorithm interface {
	// FromProto unmarshals CollectiveCommunicationsAlgorithm from protobuf object *otg.CollectiveCommunicationsAlgorithm
	FromProto(msg *otg.CollectiveCommunicationsAlgorithm) (CollectiveCommunicationsAlgorithm, error)
	// FromPbText unmarshals CollectiveCommunicationsAlgorithm from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsAlgorithm from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsAlgorithm from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsAlgorithm) Marshal() marshalCollectiveCommunicationsAlgorithm {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsAlgorithm{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsAlgorithm) Unmarshal() unMarshalCollectiveCommunicationsAlgorithm {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsAlgorithm{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsAlgorithm) ToProto() (*otg.CollectiveCommunicationsAlgorithm, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsAlgorithm) FromProto(msg *otg.CollectiveCommunicationsAlgorithm) (CollectiveCommunicationsAlgorithm, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsAlgorithm) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsAlgorithm) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsAlgorithm) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsAlgorithm) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsAlgorithm) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsAlgorithm) FromJson(value string) error {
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

func (obj *collectiveCommunicationsAlgorithm) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsAlgorithm) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsAlgorithm) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsAlgorithm) Clone() (CollectiveCommunicationsAlgorithm, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsAlgorithm()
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

// CollectiveCommunicationsAlgorithm is specifies a collective communication algorithm.
// Currently only the type can be specified, but more parameters may be added in the future to support e.g. parameters for certain algorithms.
// For algorithms that are influenced by the order in which the ranks in the collective are specified, the order is taken from the definition of the corresponding process group. If the process group is not specified explicitly (e.g. the world), the default order is simply the list of ranks in ascending numerical order, e.g. from 0 to N-1 for the world.
// For tree-based algorithms that feature a root rank, the default root rank is the first one in the rank ordering (either the default or explicit one).
type CollectiveCommunicationsAlgorithm interface {
	Validation
	// msg marshals CollectiveCommunicationsAlgorithm to protobuf object *otg.CollectiveCommunicationsAlgorithm
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsAlgorithm
	// setMsg unmarshals CollectiveCommunicationsAlgorithm from protobuf object *otg.CollectiveCommunicationsAlgorithm
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsAlgorithm) CollectiveCommunicationsAlgorithm
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsAlgorithm
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsAlgorithm
	// validate validates CollectiveCommunicationsAlgorithm
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsAlgorithm, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// AlgorithmType returns CollectiveCommunicationsAlgorithmAlgorithmTypeEnum, set in CollectiveCommunicationsAlgorithm
	AlgorithmType() CollectiveCommunicationsAlgorithmAlgorithmTypeEnum
	// SetAlgorithmType assigns CollectiveCommunicationsAlgorithmAlgorithmTypeEnum provided by user to CollectiveCommunicationsAlgorithm
	SetAlgorithmType(value CollectiveCommunicationsAlgorithmAlgorithmTypeEnum) CollectiveCommunicationsAlgorithm
	// HasAlgorithmType checks if AlgorithmType has been set in CollectiveCommunicationsAlgorithm
	HasAlgorithmType() bool
}

type CollectiveCommunicationsAlgorithmAlgorithmTypeEnum string

// Enum of AlgorithmType on CollectiveCommunicationsAlgorithm
var CollectiveCommunicationsAlgorithmAlgorithmType = struct {
	ALL_TO_ALL_PARALLEL                CollectiveCommunicationsAlgorithmAlgorithmTypeEnum
	ALL_TO_ALL_PXN                     CollectiveCommunicationsAlgorithmAlgorithmTypeEnum
	ALL_REDUCE_UNIDIRECTIONAL_RING     CollectiveCommunicationsAlgorithmAlgorithmTypeEnum
	ALL_REDUCE_BIDIRECTIONAL_RING      CollectiveCommunicationsAlgorithmAlgorithmTypeEnum
	ALL_REDUCE_VECTOR_HALVING_DOUBLING CollectiveCommunicationsAlgorithmAlgorithmTypeEnum
	ALL_REDUCE_DOUBLE_BINARY_TREE      CollectiveCommunicationsAlgorithmAlgorithmTypeEnum
	ALL_GATHER_RING                    CollectiveCommunicationsAlgorithmAlgorithmTypeEnum
	REDUCE_SCATTER_RING                CollectiveCommunicationsAlgorithmAlgorithmTypeEnum
	BROADCAST_PARALLEL                 CollectiveCommunicationsAlgorithmAlgorithmTypeEnum
	GATHER_PARALLEL                    CollectiveCommunicationsAlgorithmAlgorithmTypeEnum
}{
	ALL_TO_ALL_PARALLEL:                CollectiveCommunicationsAlgorithmAlgorithmTypeEnum("all_to_all_parallel"),
	ALL_TO_ALL_PXN:                     CollectiveCommunicationsAlgorithmAlgorithmTypeEnum("all_to_all_pxn"),
	ALL_REDUCE_UNIDIRECTIONAL_RING:     CollectiveCommunicationsAlgorithmAlgorithmTypeEnum("all_reduce_unidirectional_ring"),
	ALL_REDUCE_BIDIRECTIONAL_RING:      CollectiveCommunicationsAlgorithmAlgorithmTypeEnum("all_reduce_bidirectional_ring"),
	ALL_REDUCE_VECTOR_HALVING_DOUBLING: CollectiveCommunicationsAlgorithmAlgorithmTypeEnum("all_reduce_vector_halving_doubling"),
	ALL_REDUCE_DOUBLE_BINARY_TREE:      CollectiveCommunicationsAlgorithmAlgorithmTypeEnum("all_reduce_double_binary_tree"),
	ALL_GATHER_RING:                    CollectiveCommunicationsAlgorithmAlgorithmTypeEnum("all_gather_ring"),
	REDUCE_SCATTER_RING:                CollectiveCommunicationsAlgorithmAlgorithmTypeEnum("reduce_scatter_ring"),
	BROADCAST_PARALLEL:                 CollectiveCommunicationsAlgorithmAlgorithmTypeEnum("broadcast_parallel"),
	GATHER_PARALLEL:                    CollectiveCommunicationsAlgorithmAlgorithmTypeEnum("gather_parallel"),
}

func (obj *collectiveCommunicationsAlgorithm) AlgorithmType() CollectiveCommunicationsAlgorithmAlgorithmTypeEnum {
	return CollectiveCommunicationsAlgorithmAlgorithmTypeEnum(obj.obj.AlgorithmType.Enum().String())
}

// The collective algorithm to use. Default is all_to_all_parallel.
// AlgorithmType returns a string
func (obj *collectiveCommunicationsAlgorithm) HasAlgorithmType() bool {
	return obj.obj.AlgorithmType != nil
}

func (obj *collectiveCommunicationsAlgorithm) SetAlgorithmType(value CollectiveCommunicationsAlgorithmAlgorithmTypeEnum) CollectiveCommunicationsAlgorithm {
	intValue, ok := otg.CollectiveCommunicationsAlgorithm_AlgorithmType_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsAlgorithmAlgorithmTypeEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsAlgorithm_AlgorithmType_Enum(intValue)
	obj.obj.AlgorithmType = &enumValue

	return obj
}

func (obj *collectiveCommunicationsAlgorithm) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *collectiveCommunicationsAlgorithm) setDefault() {
	if obj.obj.AlgorithmType == nil {
		obj.SetAlgorithmType(CollectiveCommunicationsAlgorithmAlgorithmType.ALL_TO_ALL_PARALLEL)

	}

}
