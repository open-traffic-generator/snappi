package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsBackgroundTrafficLineRatePercentage *****
type collectiveCommunicationsBackgroundTrafficLineRatePercentage struct {
	validation
	obj          *otg.CollectiveCommunicationsBackgroundTrafficLineRatePercentage
	marshaller   marshalCollectiveCommunicationsBackgroundTrafficLineRatePercentage
	unMarshaller unMarshalCollectiveCommunicationsBackgroundTrafficLineRatePercentage
	scopeHolder  CollectiveCommunicationsFlowGenerationScope
}

func NewCollectiveCommunicationsBackgroundTrafficLineRatePercentage() CollectiveCommunicationsBackgroundTrafficLineRatePercentage {
	obj := collectiveCommunicationsBackgroundTrafficLineRatePercentage{obj: &otg.CollectiveCommunicationsBackgroundTrafficLineRatePercentage{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) msg() *otg.CollectiveCommunicationsBackgroundTrafficLineRatePercentage {
	return obj.obj
}

func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) setMsg(msg *otg.CollectiveCommunicationsBackgroundTrafficLineRatePercentage) CollectiveCommunicationsBackgroundTrafficLineRatePercentage {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsBackgroundTrafficLineRatePercentage struct {
	obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage
}

type marshalCollectiveCommunicationsBackgroundTrafficLineRatePercentage interface {
	// ToProto marshals CollectiveCommunicationsBackgroundTrafficLineRatePercentage to protobuf object *otg.CollectiveCommunicationsBackgroundTrafficLineRatePercentage
	ToProto() (*otg.CollectiveCommunicationsBackgroundTrafficLineRatePercentage, error)
	// ToPbText marshals CollectiveCommunicationsBackgroundTrafficLineRatePercentage to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsBackgroundTrafficLineRatePercentage to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsBackgroundTrafficLineRatePercentage to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsBackgroundTrafficLineRatePercentage struct {
	obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage
}

type unMarshalCollectiveCommunicationsBackgroundTrafficLineRatePercentage interface {
	// FromProto unmarshals CollectiveCommunicationsBackgroundTrafficLineRatePercentage from protobuf object *otg.CollectiveCommunicationsBackgroundTrafficLineRatePercentage
	FromProto(msg *otg.CollectiveCommunicationsBackgroundTrafficLineRatePercentage) (CollectiveCommunicationsBackgroundTrafficLineRatePercentage, error)
	// FromPbText unmarshals CollectiveCommunicationsBackgroundTrafficLineRatePercentage from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsBackgroundTrafficLineRatePercentage from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsBackgroundTrafficLineRatePercentage from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) Marshal() marshalCollectiveCommunicationsBackgroundTrafficLineRatePercentage {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsBackgroundTrafficLineRatePercentage{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) Unmarshal() unMarshalCollectiveCommunicationsBackgroundTrafficLineRatePercentage {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsBackgroundTrafficLineRatePercentage{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsBackgroundTrafficLineRatePercentage) ToProto() (*otg.CollectiveCommunicationsBackgroundTrafficLineRatePercentage, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsBackgroundTrafficLineRatePercentage) FromProto(msg *otg.CollectiveCommunicationsBackgroundTrafficLineRatePercentage) (CollectiveCommunicationsBackgroundTrafficLineRatePercentage, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsBackgroundTrafficLineRatePercentage) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsBackgroundTrafficLineRatePercentage) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsBackgroundTrafficLineRatePercentage) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsBackgroundTrafficLineRatePercentage) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsBackgroundTrafficLineRatePercentage) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsBackgroundTrafficLineRatePercentage) FromJson(value string) error {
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

func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) Clone() (CollectiveCommunicationsBackgroundTrafficLineRatePercentage, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsBackgroundTrafficLineRatePercentage()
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

func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) setNil() {
	obj.scopeHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsBackgroundTrafficLineRatePercentage is specification for generating background traffic such that a given percentage of the line rate is consumed.
// The server will automatically set up flows timed and sized appropriately to achieve the target line rate usage percentage.
type CollectiveCommunicationsBackgroundTrafficLineRatePercentage interface {
	Validation
	// msg marshals CollectiveCommunicationsBackgroundTrafficLineRatePercentage to protobuf object *otg.CollectiveCommunicationsBackgroundTrafficLineRatePercentage
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsBackgroundTrafficLineRatePercentage
	// setMsg unmarshals CollectiveCommunicationsBackgroundTrafficLineRatePercentage from protobuf object *otg.CollectiveCommunicationsBackgroundTrafficLineRatePercentage
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsBackgroundTrafficLineRatePercentage) CollectiveCommunicationsBackgroundTrafficLineRatePercentage
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsBackgroundTrafficLineRatePercentage
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsBackgroundTrafficLineRatePercentage
	// validate validates CollectiveCommunicationsBackgroundTrafficLineRatePercentage
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsBackgroundTrafficLineRatePercentage, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// LineRatePercentage returns uint32, set in CollectiveCommunicationsBackgroundTrafficLineRatePercentage.
	LineRatePercentage() uint32
	// SetLineRatePercentage assigns uint32 provided by user to CollectiveCommunicationsBackgroundTrafficLineRatePercentage
	SetLineRatePercentage(value uint32) CollectiveCommunicationsBackgroundTrafficLineRatePercentage
	// HasLineRatePercentage checks if LineRatePercentage has been set in CollectiveCommunicationsBackgroundTrafficLineRatePercentage
	HasLineRatePercentage() bool
	// Scope returns CollectiveCommunicationsFlowGenerationScope, set in CollectiveCommunicationsBackgroundTrafficLineRatePercentage.
	// CollectiveCommunicationsFlowGenerationScope is selects the set of ranks for which flows will be generated as part of an automatic flow generation algorithm.
	Scope() CollectiveCommunicationsFlowGenerationScope
	// SetScope assigns CollectiveCommunicationsFlowGenerationScope provided by user to CollectiveCommunicationsBackgroundTrafficLineRatePercentage.
	// CollectiveCommunicationsFlowGenerationScope is selects the set of ranks for which flows will be generated as part of an automatic flow generation algorithm.
	SetScope(value CollectiveCommunicationsFlowGenerationScope) CollectiveCommunicationsBackgroundTrafficLineRatePercentage
	// HasScope checks if Scope has been set in CollectiveCommunicationsBackgroundTrafficLineRatePercentage
	HasScope() bool
	setNil()
}

// Target average percentage of line rate used by the background traffic. The remaining line rate is available to other operations.
// LineRatePercentage returns a uint32
func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) LineRatePercentage() uint32 {

	return *obj.obj.LineRatePercentage

}

// Target average percentage of line rate used by the background traffic. The remaining line rate is available to other operations.
// LineRatePercentage returns a uint32
func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) HasLineRatePercentage() bool {
	return obj.obj.LineRatePercentage != nil
}

// Target average percentage of line rate used by the background traffic. The remaining line rate is available to other operations.
// SetLineRatePercentage sets the uint32 value in the CollectiveCommunicationsBackgroundTrafficLineRatePercentage object
func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) SetLineRatePercentage(value uint32) CollectiveCommunicationsBackgroundTrafficLineRatePercentage {

	obj.obj.LineRatePercentage = &value
	return obj
}

// The set of ranks between which background traffic flows will be generated, for optionally restricting the background traffic effect to only a section of the world. The target percentage will apply to the communication within this scope.
// If the scope is not specified, a default scope is applied corresponding to the maximal set of ranks that is allowed in the context of the enclosing object (e.g. the world, a tenant etc)
// Scope returns a CollectiveCommunicationsFlowGenerationScope
func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) Scope() CollectiveCommunicationsFlowGenerationScope {
	if obj.obj.Scope == nil {
		obj.obj.Scope = NewCollectiveCommunicationsFlowGenerationScope().msg()
	}
	if obj.scopeHolder == nil {
		obj.scopeHolder = &collectiveCommunicationsFlowGenerationScope{obj: obj.obj.Scope}
	}
	return obj.scopeHolder
}

// The set of ranks between which background traffic flows will be generated, for optionally restricting the background traffic effect to only a section of the world. The target percentage will apply to the communication within this scope.
// If the scope is not specified, a default scope is applied corresponding to the maximal set of ranks that is allowed in the context of the enclosing object (e.g. the world, a tenant etc)
// Scope returns a CollectiveCommunicationsFlowGenerationScope
func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) HasScope() bool {
	return obj.obj.Scope != nil
}

// The set of ranks between which background traffic flows will be generated, for optionally restricting the background traffic effect to only a section of the world. The target percentage will apply to the communication within this scope.
// If the scope is not specified, a default scope is applied corresponding to the maximal set of ranks that is allowed in the context of the enclosing object (e.g. the world, a tenant etc)
// SetScope sets the CollectiveCommunicationsFlowGenerationScope value in the CollectiveCommunicationsBackgroundTrafficLineRatePercentage object
func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) SetScope(value CollectiveCommunicationsFlowGenerationScope) CollectiveCommunicationsBackgroundTrafficLineRatePercentage {

	obj.scopeHolder = nil
	obj.obj.Scope = value.msg()

	return obj
}

func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.LineRatePercentage != nil {

		if *obj.obj.LineRatePercentage < 1 || *obj.obj.LineRatePercentage > 100 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= CollectiveCommunicationsBackgroundTrafficLineRatePercentage.LineRatePercentage <= 100 but Got %d", *obj.obj.LineRatePercentage))
		}

	}

	if obj.obj.Scope != nil {

		obj.Scope().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsBackgroundTrafficLineRatePercentage) setDefault() {
	if obj.obj.LineRatePercentage == nil {
		obj.SetLineRatePercentage(5)
	}

}
