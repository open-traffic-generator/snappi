package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** ActionProtocolPim *****
type actionProtocolPim struct {
	validation
	obj                         *otg.ActionProtocolPim
	marshaller                  marshalActionProtocolPim
	unMarshaller                unMarshalActionProtocolPim
	incrementGenerationIdHolder ActionProtocolPimIncrementGenerationId
}

func NewActionProtocolPim() ActionProtocolPim {
	obj := actionProtocolPim{obj: &otg.ActionProtocolPim{}}
	obj.setDefault()
	return &obj
}

func (obj *actionProtocolPim) msg() *otg.ActionProtocolPim {
	return obj.obj
}

func (obj *actionProtocolPim) setMsg(msg *otg.ActionProtocolPim) ActionProtocolPim {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalactionProtocolPim struct {
	obj *actionProtocolPim
}

type marshalActionProtocolPim interface {
	// ToProto marshals ActionProtocolPim to protobuf object *otg.ActionProtocolPim
	ToProto() (*otg.ActionProtocolPim, error)
	// ToPbText marshals ActionProtocolPim to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals ActionProtocolPim to YAML text
	ToYaml() (string, error)
	// ToJson marshals ActionProtocolPim to JSON text
	ToJson() (string, error)
}

type unMarshalactionProtocolPim struct {
	obj *actionProtocolPim
}

type unMarshalActionProtocolPim interface {
	// FromProto unmarshals ActionProtocolPim from protobuf object *otg.ActionProtocolPim
	FromProto(msg *otg.ActionProtocolPim) (ActionProtocolPim, error)
	// FromPbText unmarshals ActionProtocolPim from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals ActionProtocolPim from YAML text
	FromYaml(value string) error
	// FromJson unmarshals ActionProtocolPim from JSON text
	FromJson(value string) error
}

func (obj *actionProtocolPim) Marshal() marshalActionProtocolPim {
	if obj.marshaller == nil {
		obj.marshaller = &marshalactionProtocolPim{obj: obj}
	}
	return obj.marshaller
}

func (obj *actionProtocolPim) Unmarshal() unMarshalActionProtocolPim {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalactionProtocolPim{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalactionProtocolPim) ToProto() (*otg.ActionProtocolPim, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalactionProtocolPim) FromProto(msg *otg.ActionProtocolPim) (ActionProtocolPim, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalactionProtocolPim) ToPbText() (string, error) {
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

func (m *unMarshalactionProtocolPim) FromPbText(value string) error {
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

func (m *marshalactionProtocolPim) ToYaml() (string, error) {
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

func (m *unMarshalactionProtocolPim) FromYaml(value string) error {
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

func (m *marshalactionProtocolPim) ToJson() (string, error) {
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

func (m *unMarshalactionProtocolPim) FromJson(value string) error {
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

func (obj *actionProtocolPim) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *actionProtocolPim) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *actionProtocolPim) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *actionProtocolPim) Clone() (ActionProtocolPim, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewActionProtocolPim()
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

func (obj *actionProtocolPim) setNil() {
	obj.incrementGenerationIdHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// ActionProtocolPim is actions associated with PIM on configured resources.
type ActionProtocolPim interface {
	Validation
	// msg marshals ActionProtocolPim to protobuf object *otg.ActionProtocolPim
	// and doesn't set defaults
	msg() *otg.ActionProtocolPim
	// setMsg unmarshals ActionProtocolPim from protobuf object *otg.ActionProtocolPim
	// and doesn't set defaults
	setMsg(*otg.ActionProtocolPim) ActionProtocolPim
	// provides marshal interface
	Marshal() marshalActionProtocolPim
	// provides unmarshal interface
	Unmarshal() unMarshalActionProtocolPim
	// validate validates ActionProtocolPim
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (ActionProtocolPim, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns ActionProtocolPimChoiceEnum, set in ActionProtocolPim
	Choice() ActionProtocolPimChoiceEnum
	// setChoice assigns ActionProtocolPimChoiceEnum provided by user to ActionProtocolPim
	setChoice(value ActionProtocolPimChoiceEnum) ActionProtocolPim
	// IncrementGenerationId returns ActionProtocolPimIncrementGenerationId, set in ActionProtocolPim.
	// ActionProtocolPimIncrementGenerationId is simulates a PIM restart on the selected interfaces. Each interface picks a new value for the Generation ID option of its Hello messages and sends a triggered Hello (RFC 7761 Sections 4.3.1 and 4.9.2). A neighbour that sees the Generation ID change treats this router as having restarted: it should remove the state it held for this router, send a triggered Hello back, and re-send its Join/Prune state so that the restarted router can rebuild it. The interface keeps its adjacency and its configuration; only the Generation ID changes. An interface whose hello.generation_id is disabled sends no Generation ID option, and an interface that is not sending Hellos, for example because its router is stopped, cannot send the new value. The action has no effect on either, and the implementation should report that. The action must not be carried out as a stop and start of the router, which would take the adjacency down.
	IncrementGenerationId() ActionProtocolPimIncrementGenerationId
	// SetIncrementGenerationId assigns ActionProtocolPimIncrementGenerationId provided by user to ActionProtocolPim.
	// ActionProtocolPimIncrementGenerationId is simulates a PIM restart on the selected interfaces. Each interface picks a new value for the Generation ID option of its Hello messages and sends a triggered Hello (RFC 7761 Sections 4.3.1 and 4.9.2). A neighbour that sees the Generation ID change treats this router as having restarted: it should remove the state it held for this router, send a triggered Hello back, and re-send its Join/Prune state so that the restarted router can rebuild it. The interface keeps its adjacency and its configuration; only the Generation ID changes. An interface whose hello.generation_id is disabled sends no Generation ID option, and an interface that is not sending Hellos, for example because its router is stopped, cannot send the new value. The action has no effect on either, and the implementation should report that. The action must not be carried out as a stop and start of the router, which would take the adjacency down.
	SetIncrementGenerationId(value ActionProtocolPimIncrementGenerationId) ActionProtocolPim
	// HasIncrementGenerationId checks if IncrementGenerationId has been set in ActionProtocolPim
	HasIncrementGenerationId() bool
	setNil()
}

type ActionProtocolPimChoiceEnum string

// Enum of Choice on ActionProtocolPim
var ActionProtocolPimChoice = struct {
	INCREMENT_GENERATION_ID ActionProtocolPimChoiceEnum
}{
	INCREMENT_GENERATION_ID: ActionProtocolPimChoiceEnum("increment_generation_id"),
}

func (obj *actionProtocolPim) Choice() ActionProtocolPimChoiceEnum {
	return ActionProtocolPimChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *actionProtocolPim) setChoice(value ActionProtocolPimChoiceEnum) ActionProtocolPim {
	intValue, ok := otg.ActionProtocolPim_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on ActionProtocolPimChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.ActionProtocolPim_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.IncrementGenerationId = nil
	obj.incrementGenerationIdHolder = nil

	if value == ActionProtocolPimChoice.INCREMENT_GENERATION_ID {
		obj.obj.IncrementGenerationId = NewActionProtocolPimIncrementGenerationId().msg()
	}

	return obj
}

// Configuration for incrementing the Generation ID of PIM interfaces.
// IncrementGenerationId returns a ActionProtocolPimIncrementGenerationId
func (obj *actionProtocolPim) IncrementGenerationId() ActionProtocolPimIncrementGenerationId {
	if obj.obj.IncrementGenerationId == nil {
		obj.setChoice(ActionProtocolPimChoice.INCREMENT_GENERATION_ID)
	}
	if obj.incrementGenerationIdHolder == nil {
		obj.incrementGenerationIdHolder = &actionProtocolPimIncrementGenerationId{obj: obj.obj.IncrementGenerationId}
	}
	return obj.incrementGenerationIdHolder
}

// Configuration for incrementing the Generation ID of PIM interfaces.
// IncrementGenerationId returns a ActionProtocolPimIncrementGenerationId
func (obj *actionProtocolPim) HasIncrementGenerationId() bool {
	return obj.obj.IncrementGenerationId != nil
}

// Configuration for incrementing the Generation ID of PIM interfaces.
// SetIncrementGenerationId sets the ActionProtocolPimIncrementGenerationId value in the ActionProtocolPim object
func (obj *actionProtocolPim) SetIncrementGenerationId(value ActionProtocolPimIncrementGenerationId) ActionProtocolPim {
	obj.setChoice(ActionProtocolPimChoice.INCREMENT_GENERATION_ID)
	obj.incrementGenerationIdHolder = nil
	obj.obj.IncrementGenerationId = value.msg()

	return obj
}

func (obj *actionProtocolPim) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface ActionProtocolPim")
	}

	if obj.obj.IncrementGenerationId != nil {

		obj.IncrementGenerationId().validateObj(vObj, set_default)
	}

}

func (obj *actionProtocolPim) setDefault() {
	var choices_set int = 0
	var choice ActionProtocolPimChoiceEnum

	if obj.obj.IncrementGenerationId != nil {
		choices_set += 1
		choice = ActionProtocolPimChoice.INCREMENT_GENERATION_ID
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in ActionProtocolPim")
			}
		} else {
			intVal := otg.ActionProtocolPim_Choice_Enum_value[string(choice)]
			enumValue := otg.ActionProtocolPim_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
