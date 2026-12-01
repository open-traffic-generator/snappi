package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesOperation *****
type collectiveCommunicationsMixOfCollectivesOperation struct {
	validation
	obj                *otg.CollectiveCommunicationsMixOfCollectivesOperation
	marshaller         marshalCollectiveCommunicationsMixOfCollectivesOperation
	unMarshaller       unMarshalCollectiveCommunicationsMixOfCollectivesOperation
	collectiveHolder   CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	pointToPointHolder CollectiveCommunicationsMixOfCollectivesPointToPointOperation
}

func NewCollectiveCommunicationsMixOfCollectivesOperation() CollectiveCommunicationsMixOfCollectivesOperation {
	obj := collectiveCommunicationsMixOfCollectivesOperation{obj: &otg.CollectiveCommunicationsMixOfCollectivesOperation{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesOperation) msg() *otg.CollectiveCommunicationsMixOfCollectivesOperation {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesOperation) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesOperation) CollectiveCommunicationsMixOfCollectivesOperation {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesOperation struct {
	obj *collectiveCommunicationsMixOfCollectivesOperation
}

type marshalCollectiveCommunicationsMixOfCollectivesOperation interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesOperation to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesOperation
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesOperation, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesOperation to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesOperation to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesOperation to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesOperation struct {
	obj *collectiveCommunicationsMixOfCollectivesOperation
}

type unMarshalCollectiveCommunicationsMixOfCollectivesOperation interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesOperation from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesOperation
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesOperation) (CollectiveCommunicationsMixOfCollectivesOperation, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesOperation from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesOperation from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesOperation from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesOperation) Marshal() marshalCollectiveCommunicationsMixOfCollectivesOperation {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesOperation{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesOperation) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesOperation {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesOperation{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesOperation) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesOperation, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesOperation) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesOperation) (CollectiveCommunicationsMixOfCollectivesOperation, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesOperation) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesOperation) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesOperation) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesOperation) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesOperation) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesOperation) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesOperation) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesOperation) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesOperation) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesOperation) Clone() (CollectiveCommunicationsMixOfCollectivesOperation, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesOperation()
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

func (obj *collectiveCommunicationsMixOfCollectivesOperation) setNil() {
	obj.collectiveHolder = nil
	obj.pointToPointHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsMixOfCollectivesOperation is an operation, executed as part of a CollectiveCommunications.MixOfCollectives.Workload.
type CollectiveCommunicationsMixOfCollectivesOperation interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesOperation to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesOperation
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesOperation
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesOperation from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesOperation
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesOperation) CollectiveCommunicationsMixOfCollectivesOperation
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesOperation
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesOperation
	// validate validates CollectiveCommunicationsMixOfCollectivesOperation
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesOperation, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in CollectiveCommunicationsMixOfCollectivesOperation.
	Name() string
	// SetName assigns string provided by user to CollectiveCommunicationsMixOfCollectivesOperation
	SetName(value string) CollectiveCommunicationsMixOfCollectivesOperation
	// Choice returns CollectiveCommunicationsMixOfCollectivesOperationChoiceEnum, set in CollectiveCommunicationsMixOfCollectivesOperation
	Choice() CollectiveCommunicationsMixOfCollectivesOperationChoiceEnum
	// setChoice assigns CollectiveCommunicationsMixOfCollectivesOperationChoiceEnum provided by user to CollectiveCommunicationsMixOfCollectivesOperation
	setChoice(value CollectiveCommunicationsMixOfCollectivesOperationChoiceEnum) CollectiveCommunicationsMixOfCollectivesOperation
	// Collective returns CollectiveCommunicationsMixOfCollectivesCollectiveOperation, set in CollectiveCommunicationsMixOfCollectivesOperation.
	// CollectiveCommunicationsMixOfCollectivesCollectiveOperation is a collective operation, executed as part of a CollectiveCommunications.MixOfCollectives.Workload.
	Collective() CollectiveCommunicationsMixOfCollectivesCollectiveOperation
	// SetCollective assigns CollectiveCommunicationsMixOfCollectivesCollectiveOperation provided by user to CollectiveCommunicationsMixOfCollectivesOperation.
	// CollectiveCommunicationsMixOfCollectivesCollectiveOperation is a collective operation, executed as part of a CollectiveCommunications.MixOfCollectives.Workload.
	SetCollective(value CollectiveCommunicationsMixOfCollectivesCollectiveOperation) CollectiveCommunicationsMixOfCollectivesOperation
	// HasCollective checks if Collective has been set in CollectiveCommunicationsMixOfCollectivesOperation
	HasCollective() bool
	// PointToPoint returns CollectiveCommunicationsMixOfCollectivesPointToPointOperation, set in CollectiveCommunicationsMixOfCollectivesOperation.
	// CollectiveCommunicationsMixOfCollectivesPointToPointOperation is a point-to-point (send/recv) operation, executed as part of a CollectiveCommunications.MixOfCollectives.Workload.
	PointToPoint() CollectiveCommunicationsMixOfCollectivesPointToPointOperation
	// SetPointToPoint assigns CollectiveCommunicationsMixOfCollectivesPointToPointOperation provided by user to CollectiveCommunicationsMixOfCollectivesOperation.
	// CollectiveCommunicationsMixOfCollectivesPointToPointOperation is a point-to-point (send/recv) operation, executed as part of a CollectiveCommunications.MixOfCollectives.Workload.
	SetPointToPoint(value CollectiveCommunicationsMixOfCollectivesPointToPointOperation) CollectiveCommunicationsMixOfCollectivesOperation
	// HasPointToPoint checks if PointToPoint has been set in CollectiveCommunicationsMixOfCollectivesOperation
	HasPointToPoint() bool
	setNil()
}

// A name for this operation, unique within its workload set.
// Name returns a string
func (obj *collectiveCommunicationsMixOfCollectivesOperation) Name() string {

	return *obj.obj.Name

}

// A name for this operation, unique within its workload set.
// SetName sets the string value in the CollectiveCommunicationsMixOfCollectivesOperation object
func (obj *collectiveCommunicationsMixOfCollectivesOperation) SetName(value string) CollectiveCommunicationsMixOfCollectivesOperation {

	obj.obj.Name = &value
	return obj
}

type CollectiveCommunicationsMixOfCollectivesOperationChoiceEnum string

// Enum of Choice on CollectiveCommunicationsMixOfCollectivesOperation
var CollectiveCommunicationsMixOfCollectivesOperationChoice = struct {
	COLLECTIVE     CollectiveCommunicationsMixOfCollectivesOperationChoiceEnum
	POINT_TO_POINT CollectiveCommunicationsMixOfCollectivesOperationChoiceEnum
}{
	COLLECTIVE:     CollectiveCommunicationsMixOfCollectivesOperationChoiceEnum("collective"),
	POINT_TO_POINT: CollectiveCommunicationsMixOfCollectivesOperationChoiceEnum("point_to_point"),
}

func (obj *collectiveCommunicationsMixOfCollectivesOperation) Choice() CollectiveCommunicationsMixOfCollectivesOperationChoiceEnum {
	return CollectiveCommunicationsMixOfCollectivesOperationChoiceEnum(obj.obj.Choice.Enum().String())
}

func (obj *collectiveCommunicationsMixOfCollectivesOperation) setChoice(value CollectiveCommunicationsMixOfCollectivesOperationChoiceEnum) CollectiveCommunicationsMixOfCollectivesOperation {
	intValue, ok := otg.CollectiveCommunicationsMixOfCollectivesOperation_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on CollectiveCommunicationsMixOfCollectivesOperationChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.CollectiveCommunicationsMixOfCollectivesOperation_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.PointToPoint = nil
	obj.pointToPointHolder = nil
	obj.obj.Collective = nil
	obj.collectiveHolder = nil

	if value == CollectiveCommunicationsMixOfCollectivesOperationChoice.COLLECTIVE {
		obj.obj.Collective = NewCollectiveCommunicationsMixOfCollectivesCollectiveOperation().msg()
	}

	if value == CollectiveCommunicationsMixOfCollectivesOperationChoice.POINT_TO_POINT {
		obj.obj.PointToPoint = NewCollectiveCommunicationsMixOfCollectivesPointToPointOperation().msg()
	}

	return obj
}

// A collective communication operation.
// Collective returns a CollectiveCommunicationsMixOfCollectivesCollectiveOperation
func (obj *collectiveCommunicationsMixOfCollectivesOperation) Collective() CollectiveCommunicationsMixOfCollectivesCollectiveOperation {
	if obj.obj.Collective == nil {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesOperationChoice.COLLECTIVE)
	}
	if obj.collectiveHolder == nil {
		obj.collectiveHolder = &collectiveCommunicationsMixOfCollectivesCollectiveOperation{obj: obj.obj.Collective}
	}
	return obj.collectiveHolder
}

// A collective communication operation.
// Collective returns a CollectiveCommunicationsMixOfCollectivesCollectiveOperation
func (obj *collectiveCommunicationsMixOfCollectivesOperation) HasCollective() bool {
	return obj.obj.Collective != nil
}

// A collective communication operation.
// SetCollective sets the CollectiveCommunicationsMixOfCollectivesCollectiveOperation value in the CollectiveCommunicationsMixOfCollectivesOperation object
func (obj *collectiveCommunicationsMixOfCollectivesOperation) SetCollective(value CollectiveCommunicationsMixOfCollectivesCollectiveOperation) CollectiveCommunicationsMixOfCollectivesOperation {
	obj.setChoice(CollectiveCommunicationsMixOfCollectivesOperationChoice.COLLECTIVE)
	obj.collectiveHolder = nil
	obj.obj.Collective = value.msg()

	return obj
}

// A point-to-point (send/recv) operation.
// PointToPoint returns a CollectiveCommunicationsMixOfCollectivesPointToPointOperation
func (obj *collectiveCommunicationsMixOfCollectivesOperation) PointToPoint() CollectiveCommunicationsMixOfCollectivesPointToPointOperation {
	if obj.obj.PointToPoint == nil {
		obj.setChoice(CollectiveCommunicationsMixOfCollectivesOperationChoice.POINT_TO_POINT)
	}
	if obj.pointToPointHolder == nil {
		obj.pointToPointHolder = &collectiveCommunicationsMixOfCollectivesPointToPointOperation{obj: obj.obj.PointToPoint}
	}
	return obj.pointToPointHolder
}

// A point-to-point (send/recv) operation.
// PointToPoint returns a CollectiveCommunicationsMixOfCollectivesPointToPointOperation
func (obj *collectiveCommunicationsMixOfCollectivesOperation) HasPointToPoint() bool {
	return obj.obj.PointToPoint != nil
}

// A point-to-point (send/recv) operation.
// SetPointToPoint sets the CollectiveCommunicationsMixOfCollectivesPointToPointOperation value in the CollectiveCommunicationsMixOfCollectivesOperation object
func (obj *collectiveCommunicationsMixOfCollectivesOperation) SetPointToPoint(value CollectiveCommunicationsMixOfCollectivesPointToPointOperation) CollectiveCommunicationsMixOfCollectivesOperation {
	obj.setChoice(CollectiveCommunicationsMixOfCollectivesOperationChoice.POINT_TO_POINT)
	obj.pointToPointHolder = nil
	obj.obj.PointToPoint = value.msg()

	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesOperation) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Name is required
	if obj.obj.Name == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Name is required field on interface CollectiveCommunicationsMixOfCollectivesOperation")
	}
	if obj.obj.Name != nil {

		if len(*obj.obj.Name) < 1 || len(*obj.obj.Name) > 35 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf(
					"1 <= length of CollectiveCommunicationsMixOfCollectivesOperation.Name <= 35 but Got %d",
					len(*obj.obj.Name)))
		}

	}

	// Choice is required
	if obj.obj.Choice == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Choice is required field on interface CollectiveCommunicationsMixOfCollectivesOperation")
	}

	if obj.obj.Collective != nil {

		obj.Collective().validateObj(vObj, set_default)
	}

	if obj.obj.PointToPoint != nil {

		obj.PointToPoint().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsMixOfCollectivesOperation) setDefault() {
	var choices_set int = 0
	var choice CollectiveCommunicationsMixOfCollectivesOperationChoiceEnum

	if obj.obj.Collective != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesOperationChoice.COLLECTIVE
	}

	if obj.obj.PointToPoint != nil {
		choices_set += 1
		choice = CollectiveCommunicationsMixOfCollectivesOperationChoice.POINT_TO_POINT
	}
	if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in CollectiveCommunicationsMixOfCollectivesOperation")
			}
		} else {
			intVal := otg.CollectiveCommunicationsMixOfCollectivesOperation_Choice_Enum_value[string(choice)]
			enumValue := otg.CollectiveCommunicationsMixOfCollectivesOperation_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
