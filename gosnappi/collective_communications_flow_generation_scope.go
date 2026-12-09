package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsFlowGenerationScope *****
type collectiveCommunicationsFlowGenerationScope struct {
	validation
	obj          *otg.CollectiveCommunicationsFlowGenerationScope
	marshaller   marshalCollectiveCommunicationsFlowGenerationScope
	unMarshaller unMarshalCollectiveCommunicationsFlowGenerationScope
}

func NewCollectiveCommunicationsFlowGenerationScope() CollectiveCommunicationsFlowGenerationScope {
	obj := collectiveCommunicationsFlowGenerationScope{obj: &otg.CollectiveCommunicationsFlowGenerationScope{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsFlowGenerationScope) msg() *otg.CollectiveCommunicationsFlowGenerationScope {
	return obj.obj
}

func (obj *collectiveCommunicationsFlowGenerationScope) setMsg(msg *otg.CollectiveCommunicationsFlowGenerationScope) CollectiveCommunicationsFlowGenerationScope {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsFlowGenerationScope struct {
	obj *collectiveCommunicationsFlowGenerationScope
}

type marshalCollectiveCommunicationsFlowGenerationScope interface {
	// ToProto marshals CollectiveCommunicationsFlowGenerationScope to protobuf object *otg.CollectiveCommunicationsFlowGenerationScope
	ToProto() (*otg.CollectiveCommunicationsFlowGenerationScope, error)
	// ToPbText marshals CollectiveCommunicationsFlowGenerationScope to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsFlowGenerationScope to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsFlowGenerationScope to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsFlowGenerationScope struct {
	obj *collectiveCommunicationsFlowGenerationScope
}

type unMarshalCollectiveCommunicationsFlowGenerationScope interface {
	// FromProto unmarshals CollectiveCommunicationsFlowGenerationScope from protobuf object *otg.CollectiveCommunicationsFlowGenerationScope
	FromProto(msg *otg.CollectiveCommunicationsFlowGenerationScope) (CollectiveCommunicationsFlowGenerationScope, error)
	// FromPbText unmarshals CollectiveCommunicationsFlowGenerationScope from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsFlowGenerationScope from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsFlowGenerationScope from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsFlowGenerationScope) Marshal() marshalCollectiveCommunicationsFlowGenerationScope {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsFlowGenerationScope{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsFlowGenerationScope) Unmarshal() unMarshalCollectiveCommunicationsFlowGenerationScope {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsFlowGenerationScope{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsFlowGenerationScope) ToProto() (*otg.CollectiveCommunicationsFlowGenerationScope, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsFlowGenerationScope) FromProto(msg *otg.CollectiveCommunicationsFlowGenerationScope) (CollectiveCommunicationsFlowGenerationScope, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsFlowGenerationScope) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsFlowGenerationScope) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsFlowGenerationScope) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsFlowGenerationScope) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsFlowGenerationScope) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsFlowGenerationScope) FromJson(value string) error {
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

func (obj *collectiveCommunicationsFlowGenerationScope) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsFlowGenerationScope) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsFlowGenerationScope) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsFlowGenerationScope) Clone() (CollectiveCommunicationsFlowGenerationScope, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsFlowGenerationScope()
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

// CollectiveCommunicationsFlowGenerationScope is selects the set of ranks for which flows will be generated as part of an automatic flow generation algorithm.
type CollectiveCommunicationsFlowGenerationScope interface {
	Validation
	// msg marshals CollectiveCommunicationsFlowGenerationScope to protobuf object *otg.CollectiveCommunicationsFlowGenerationScope
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsFlowGenerationScope
	// setMsg unmarshals CollectiveCommunicationsFlowGenerationScope from protobuf object *otg.CollectiveCommunicationsFlowGenerationScope
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsFlowGenerationScope) CollectiveCommunicationsFlowGenerationScope
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsFlowGenerationScope
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsFlowGenerationScope
	// validate validates CollectiveCommunicationsFlowGenerationScope
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsFlowGenerationScope, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns CollectiveCommunicationsFlowGenerationScopeChoiceEnum, set in CollectiveCommunicationsFlowGenerationScope
	Choice() CollectiveCommunicationsFlowGenerationScopeChoiceEnum
	// setChoice assigns CollectiveCommunicationsFlowGenerationScopeChoiceEnum provided by user to CollectiveCommunicationsFlowGenerationScope
	setChoice(value CollectiveCommunicationsFlowGenerationScopeChoiceEnum) CollectiveCommunicationsFlowGenerationScope
	// getter for Maximal to set choice.
	Maximal()
	// ProcessGroup returns string, set in CollectiveCommunicationsFlowGenerationScope.
	ProcessGroup() string
	// SetProcessGroup assigns string provided by user to CollectiveCommunicationsFlowGenerationScope
	SetProcessGroup(value string) CollectiveCommunicationsFlowGenerationScope
	// HasProcessGroup checks if ProcessGroup has been set in CollectiveCommunicationsFlowGenerationScope
	HasProcessGroup() bool
}

type CollectiveCommunicationsFlowGenerationScopeChoiceEnum string

// Enum of Choice on CollectiveCommunicationsFlowGenerationScope
var CollectiveCommunicationsFlowGenerationScopeChoice = struct {
	MAXIMAL       CollectiveCommunicationsFlowGenerationScopeChoiceEnum
	PROCESS_GROUP CollectiveCommunicationsFlowGenerationScopeChoiceEnum
}{
	MAXIMAL:       CollectiveCommunicationsFlowGenerationScopeChoiceEnum("maximal"),
	PROCESS_GROUP: CollectiveCommunicationsFlowGenerationScopeChoiceEnum("process_group"),
}

func (obj *collectiveCommunicationsFlowGenerationScope) Choice() CollectiveCommunicationsFlowGenerationScopeChoiceEnum {
	return CollectiveCommunicationsFlowGenerationScopeChoiceEnum(obj.obj.Choice.Enum().String())
}

// getter for Maximal to set choice
func (obj *collectiveCommunicationsFlowGenerationScope) Maximal() {
	obj.setChoice(CollectiveCommunicationsFlowGenerationScopeChoice.MAXIMAL)
}

func (obj *collectiveCommunicationsFlowGenerationScope) setChoice(value CollectiveCommunicationsFlowGenerationScopeChoiceEnum) CollectiveCommunicationsFlowGenerationScope {
	intValue, ok := otg.CollectiveCommunicationsFlowGenerationScope_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsFlowGenerationScopeChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsFlowGenerationScope_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.ProcessGroup = nil
	return obj
}

// The name of a process group. Flows will be generated only between ranks in this process group.
// The implementation will validate whether the selected process group is allowed in context (e.g. a tenant may be forbidden from using another tenant's process group).
//
// x-constraint:
// - /components/schemas/CollectiveCommunications.ProcessGroup/properties/name
//
// ProcessGroup returns a string
func (obj *collectiveCommunicationsFlowGenerationScope) ProcessGroup() string {

	if obj.obj.ProcessGroup == nil {
		obj.setChoice(CollectiveCommunicationsFlowGenerationScopeChoice.PROCESS_GROUP)
	}

	return *obj.obj.ProcessGroup

}

// The name of a process group. Flows will be generated only between ranks in this process group.
// The implementation will validate whether the selected process group is allowed in context (e.g. a tenant may be forbidden from using another tenant's process group).
//
// x-constraint:
// - /components/schemas/CollectiveCommunications.ProcessGroup/properties/name
//
// ProcessGroup returns a string
func (obj *collectiveCommunicationsFlowGenerationScope) HasProcessGroup() bool {
	return obj.obj.ProcessGroup != nil
}

// The name of a process group. Flows will be generated only between ranks in this process group.
// The implementation will validate whether the selected process group is allowed in context (e.g. a tenant may be forbidden from using another tenant's process group).
//
// x-constraint:
// - /components/schemas/CollectiveCommunications.ProcessGroup/properties/name
//
// SetProcessGroup sets the string value in the CollectiveCommunicationsFlowGenerationScope object
func (obj *collectiveCommunicationsFlowGenerationScope) SetProcessGroup(value string) CollectiveCommunicationsFlowGenerationScope {
	obj.setChoice(CollectiveCommunicationsFlowGenerationScopeChoice.PROCESS_GROUP)
	obj.obj.ProcessGroup = &value
	return obj
}

func (obj *collectiveCommunicationsFlowGenerationScope) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsFlowGenerationScope")
	}
}

func (obj *collectiveCommunicationsFlowGenerationScope) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsFlowGenerationScopeChoiceEnum

	if obj.obj.ProcessGroup != nil {
		choices_set += 1
		choice = CollectiveCommunicationsFlowGenerationScopeChoice.PROCESS_GROUP
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsFlowGenerationScope")
			}
		} else {
			intVal := otg.CollectiveCommunicationsFlowGenerationScope_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsFlowGenerationScope_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
