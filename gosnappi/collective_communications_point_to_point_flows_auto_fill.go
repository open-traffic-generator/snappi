package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsPointToPointFlowsAutoFill *****
type collectiveCommunicationsPointToPointFlowsAutoFill struct {
	validation
	obj          *otg.CollectiveCommunicationsPointToPointFlowsAutoFill
	marshaller   marshalCollectiveCommunicationsPointToPointFlowsAutoFill
	unMarshaller unMarshalCollectiveCommunicationsPointToPointFlowsAutoFill
	scopeHolder  CollectiveCommunicationsFlowGenerationScope
}

func NewCollectiveCommunicationsPointToPointFlowsAutoFill() CollectiveCommunicationsPointToPointFlowsAutoFill {
	obj := collectiveCommunicationsPointToPointFlowsAutoFill{obj: &otg.CollectiveCommunicationsPointToPointFlowsAutoFill{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) msg() *otg.CollectiveCommunicationsPointToPointFlowsAutoFill {
	return obj.obj
}

func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) setMsg(msg *otg.CollectiveCommunicationsPointToPointFlowsAutoFill) CollectiveCommunicationsPointToPointFlowsAutoFill {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsPointToPointFlowsAutoFill struct {
	obj *collectiveCommunicationsPointToPointFlowsAutoFill
}

type marshalCollectiveCommunicationsPointToPointFlowsAutoFill interface {
	// ToProto marshals CollectiveCommunicationsPointToPointFlowsAutoFill to protobuf object *otg.CollectiveCommunicationsPointToPointFlowsAutoFill
	ToProto() (*otg.CollectiveCommunicationsPointToPointFlowsAutoFill, error)
	// ToPbText marshals CollectiveCommunicationsPointToPointFlowsAutoFill to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsPointToPointFlowsAutoFill to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsPointToPointFlowsAutoFill to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsPointToPointFlowsAutoFill struct {
	obj *collectiveCommunicationsPointToPointFlowsAutoFill
}

type unMarshalCollectiveCommunicationsPointToPointFlowsAutoFill interface {
	// FromProto unmarshals CollectiveCommunicationsPointToPointFlowsAutoFill from protobuf object *otg.CollectiveCommunicationsPointToPointFlowsAutoFill
	FromProto(msg *otg.CollectiveCommunicationsPointToPointFlowsAutoFill) (CollectiveCommunicationsPointToPointFlowsAutoFill, error)
	// FromPbText unmarshals CollectiveCommunicationsPointToPointFlowsAutoFill from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsPointToPointFlowsAutoFill from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsPointToPointFlowsAutoFill from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) Marshal() marshalCollectiveCommunicationsPointToPointFlowsAutoFill {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsPointToPointFlowsAutoFill{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) Unmarshal() unMarshalCollectiveCommunicationsPointToPointFlowsAutoFill {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsPointToPointFlowsAutoFill{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsPointToPointFlowsAutoFill) ToProto() (*otg.CollectiveCommunicationsPointToPointFlowsAutoFill, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsPointToPointFlowsAutoFill) FromProto(msg *otg.CollectiveCommunicationsPointToPointFlowsAutoFill) (CollectiveCommunicationsPointToPointFlowsAutoFill, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsPointToPointFlowsAutoFill) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsPointToPointFlowsAutoFill) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsPointToPointFlowsAutoFill) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsPointToPointFlowsAutoFill) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsPointToPointFlowsAutoFill) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsPointToPointFlowsAutoFill) FromJson(value string) error {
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

func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) Clone() (CollectiveCommunicationsPointToPointFlowsAutoFill, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsPointToPointFlowsAutoFill()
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

func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) setNil() {
	obj.scopeHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsPointToPointFlowsAutoFill is a specification for automatically generating flows between ranks in a given scope.
type CollectiveCommunicationsPointToPointFlowsAutoFill interface {
	Validation
	// msg marshals CollectiveCommunicationsPointToPointFlowsAutoFill to protobuf object *otg.CollectiveCommunicationsPointToPointFlowsAutoFill
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsPointToPointFlowsAutoFill
	// setMsg unmarshals CollectiveCommunicationsPointToPointFlowsAutoFill from protobuf object *otg.CollectiveCommunicationsPointToPointFlowsAutoFill
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsPointToPointFlowsAutoFill) CollectiveCommunicationsPointToPointFlowsAutoFill
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsPointToPointFlowsAutoFill
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsPointToPointFlowsAutoFill
	// validate validates CollectiveCommunicationsPointToPointFlowsAutoFill
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsPointToPointFlowsAutoFill, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Scope returns CollectiveCommunicationsFlowGenerationScope, set in CollectiveCommunicationsPointToPointFlowsAutoFill.
	// CollectiveCommunicationsFlowGenerationScope is selects the set of ranks for which flows will be generated as part of an automatic flow generation algorithm.
	Scope() CollectiveCommunicationsFlowGenerationScope
	// SetScope assigns CollectiveCommunicationsFlowGenerationScope provided by user to CollectiveCommunicationsPointToPointFlowsAutoFill.
	// CollectiveCommunicationsFlowGenerationScope is selects the set of ranks for which flows will be generated as part of an automatic flow generation algorithm.
	SetScope(value CollectiveCommunicationsFlowGenerationScope) CollectiveCommunicationsPointToPointFlowsAutoFill
	// Algorithm returns CollectiveCommunicationsPointToPointFlowsAutoFillAlgorithmEnum, set in CollectiveCommunicationsPointToPointFlowsAutoFill
	Algorithm() CollectiveCommunicationsPointToPointFlowsAutoFillAlgorithmEnum
	// SetAlgorithm assigns CollectiveCommunicationsPointToPointFlowsAutoFillAlgorithmEnum provided by user to CollectiveCommunicationsPointToPointFlowsAutoFill
	SetAlgorithm(value CollectiveCommunicationsPointToPointFlowsAutoFillAlgorithmEnum) CollectiveCommunicationsPointToPointFlowsAutoFill
	// HasAlgorithm checks if Algorithm has been set in CollectiveCommunicationsPointToPointFlowsAutoFill
	HasAlgorithm() bool
	setNil()
}

// The set of ranks between which flows will be generated.
// Scope returns a CollectiveCommunicationsFlowGenerationScope
func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) Scope() CollectiveCommunicationsFlowGenerationScope {
	if obj.obj.Scope == nil {
		obj.obj.Scope = NewCollectiveCommunicationsFlowGenerationScope().msg()
	}
	if obj.scopeHolder == nil {
		obj.scopeHolder = &collectiveCommunicationsFlowGenerationScope{obj: obj.obj.Scope}
	}
	return obj.scopeHolder
}

// The set of ranks between which flows will be generated.
// SetScope sets the CollectiveCommunicationsFlowGenerationScope value in the CollectiveCommunicationsPointToPointFlowsAutoFill object
func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) SetScope(value CollectiveCommunicationsFlowGenerationScope) CollectiveCommunicationsPointToPointFlowsAutoFill {

	obj.scopeHolder = nil
	obj.obj.Scope = value.msg()

	return obj
}

type CollectiveCommunicationsPointToPointFlowsAutoFillAlgorithmEnum string

// Enum of Algorithm on CollectiveCommunicationsPointToPointFlowsAutoFill
var CollectiveCommunicationsPointToPointFlowsAutoFillAlgorithm = struct {
	BIDI_CONSECUTIVE_PAIRS CollectiveCommunicationsPointToPointFlowsAutoFillAlgorithmEnum
}{
	BIDI_CONSECUTIVE_PAIRS: CollectiveCommunicationsPointToPointFlowsAutoFillAlgorithmEnum("bidi_consecutive_pairs"),
}

func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) Algorithm() CollectiveCommunicationsPointToPointFlowsAutoFillAlgorithmEnum {
	return CollectiveCommunicationsPointToPointFlowsAutoFillAlgorithmEnum(obj.obj.Algorithm.Enum().String())
}

// Selects the algorithm used to generate flows between ranks.
// Algorithm returns a string
func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) HasAlgorithm() bool {
	return obj.obj.Algorithm != nil
}

func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) SetAlgorithm(value CollectiveCommunicationsPointToPointFlowsAutoFillAlgorithmEnum) CollectiveCommunicationsPointToPointFlowsAutoFill {
	intValue, ok := otg.CollectiveCommunicationsPointToPointFlowsAutoFill_Algorithm_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsPointToPointFlowsAutoFillAlgorithmEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsPointToPointFlowsAutoFill_Algorithm_Enum(intValue)
	obj.obj.Algorithm = &enumValue

	return obj
}

func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Scope is required
	if obj.obj.Scope == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Scope is required field on interface CollectiveCommunicationsPointToPointFlowsAutoFill")
	}

	if obj.obj.Scope != nil {

		obj.Scope().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsPointToPointFlowsAutoFill) setDefault() {
	if obj.obj.Algorithm == nil {
		obj.SetAlgorithm(CollectiveCommunicationsPointToPointFlowsAutoFillAlgorithm.BIDI_CONSECUTIVE_PAIRS)

	}

}
