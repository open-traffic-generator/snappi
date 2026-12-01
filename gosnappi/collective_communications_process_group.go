package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsProcessGroup *****
type collectiveCommunicationsProcessGroup struct {
	validation
	obj          *otg.CollectiveCommunicationsProcessGroup
	marshaller   marshalCollectiveCommunicationsProcessGroup
	unMarshaller unMarshalCollectiveCommunicationsProcessGroup
	ranksHolder  CollectiveCommunicationsRankSet
}

func NewCollectiveCommunicationsProcessGroup() CollectiveCommunicationsProcessGroup {
	obj := collectiveCommunicationsProcessGroup{obj: &otg.CollectiveCommunicationsProcessGroup{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsProcessGroup) msg() *otg.CollectiveCommunicationsProcessGroup {
	return obj.obj
}

func (obj *collectiveCommunicationsProcessGroup) setMsg(msg *otg.CollectiveCommunicationsProcessGroup) CollectiveCommunicationsProcessGroup {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsProcessGroup struct {
	obj *collectiveCommunicationsProcessGroup
}

type marshalCollectiveCommunicationsProcessGroup interface {
	// ToProto marshals CollectiveCommunicationsProcessGroup to protobuf object *otg.CollectiveCommunicationsProcessGroup
	ToProto() (*otg.CollectiveCommunicationsProcessGroup, error)
	// ToPbText marshals CollectiveCommunicationsProcessGroup to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsProcessGroup to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsProcessGroup to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsProcessGroup struct {
	obj *collectiveCommunicationsProcessGroup
}

type unMarshalCollectiveCommunicationsProcessGroup interface {
	// FromProto unmarshals CollectiveCommunicationsProcessGroup from protobuf object *otg.CollectiveCommunicationsProcessGroup
	FromProto(msg *otg.CollectiveCommunicationsProcessGroup) (CollectiveCommunicationsProcessGroup, error)
	// FromPbText unmarshals CollectiveCommunicationsProcessGroup from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsProcessGroup from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsProcessGroup from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsProcessGroup) Marshal() marshalCollectiveCommunicationsProcessGroup {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsProcessGroup{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsProcessGroup) Unmarshal() unMarshalCollectiveCommunicationsProcessGroup {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsProcessGroup{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsProcessGroup) ToProto() (*otg.CollectiveCommunicationsProcessGroup, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsProcessGroup) FromProto(msg *otg.CollectiveCommunicationsProcessGroup) (CollectiveCommunicationsProcessGroup, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsProcessGroup) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsProcessGroup) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsProcessGroup) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsProcessGroup) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsProcessGroup) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsProcessGroup) FromJson(value string) error {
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

func (obj *collectiveCommunicationsProcessGroup) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsProcessGroup) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsProcessGroup) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsProcessGroup) Clone() (CollectiveCommunicationsProcessGroup, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsProcessGroup()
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

func (obj *collectiveCommunicationsProcessGroup) setNil() {
	obj.ranksHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// CollectiveCommunicationsProcessGroup is description of a process group over which collective communications are run.
type CollectiveCommunicationsProcessGroup interface {
	Validation
	// msg marshals CollectiveCommunicationsProcessGroup to protobuf object *otg.CollectiveCommunicationsProcessGroup
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsProcessGroup
	// setMsg unmarshals CollectiveCommunicationsProcessGroup from protobuf object *otg.CollectiveCommunicationsProcessGroup
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsProcessGroup) CollectiveCommunicationsProcessGroup
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsProcessGroup
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsProcessGroup
	// validate validates CollectiveCommunicationsProcessGroup
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsProcessGroup, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in CollectiveCommunicationsProcessGroup.
	Name() string
	// SetName assigns string provided by user to CollectiveCommunicationsProcessGroup
	SetName(value string) CollectiveCommunicationsProcessGroup
	// Ranks returns CollectiveCommunicationsRankSet, set in CollectiveCommunicationsProcessGroup.
	// CollectiveCommunicationsRankSet is a set of ranks that form a communication group.
	// The order in which the ranks are supplied is significant and may be used by the implementation to inform the way in which flows are created for e.g. ring and tree-based collective operations.
	// If an implementation does not support a specific order but rather requires the ranks to be sorted, it can reject non-sorted rank sets with an error.
	Ranks() CollectiveCommunicationsRankSet
	// SetRanks assigns CollectiveCommunicationsRankSet provided by user to CollectiveCommunicationsProcessGroup.
	// CollectiveCommunicationsRankSet is a set of ranks that form a communication group.
	// The order in which the ranks are supplied is significant and may be used by the implementation to inform the way in which flows are created for e.g. ring and tree-based collective operations.
	// If an implementation does not support a specific order but rather requires the ranks to be sorted, it can reject non-sorted rank sets with an error.
	SetRanks(value CollectiveCommunicationsRankSet) CollectiveCommunicationsProcessGroup
	setNil()
}

// A unique name for this process group.
// Name returns a string
func (obj *collectiveCommunicationsProcessGroup) Name() string {

	return *obj.obj.Name

}

// A unique name for this process group.
// SetName sets the string value in the CollectiveCommunicationsProcessGroup object
func (obj *collectiveCommunicationsProcessGroup) SetName(value string) CollectiveCommunicationsProcessGroup {

	obj.obj.Name = &value
	return obj
}

// The ranks that form this process group.
// Whether a rank can participate in multiple process groups depends on the specifics of the benchmark being run. Implementations will validate whether process groups are non-overlapping when they are required to be so.
// Ranks returns a CollectiveCommunicationsRankSet
func (obj *collectiveCommunicationsProcessGroup) Ranks() CollectiveCommunicationsRankSet {
	if obj.obj.Ranks == nil {
		obj.obj.Ranks = NewCollectiveCommunicationsRankSet().msg()
	}
	if obj.ranksHolder == nil {
		obj.ranksHolder = &collectiveCommunicationsRankSet{obj: obj.obj.Ranks}
	}
	return obj.ranksHolder
}

// The ranks that form this process group.
// Whether a rank can participate in multiple process groups depends on the specifics of the benchmark being run. Implementations will validate whether process groups are non-overlapping when they are required to be so.
// SetRanks sets the CollectiveCommunicationsRankSet value in the CollectiveCommunicationsProcessGroup object
func (obj *collectiveCommunicationsProcessGroup) SetRanks(value CollectiveCommunicationsRankSet) CollectiveCommunicationsProcessGroup {

	obj.ranksHolder = nil
	obj.obj.Ranks = value.msg()

	return obj
}

func (obj *collectiveCommunicationsProcessGroup) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	// Name is required
	if obj.obj.Name == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Name is required field on interface CollectiveCommunicationsProcessGroup")
	}
	if obj.obj.Name != nil {

		if len(*obj.obj.Name) < 1 || len(*obj.obj.Name) > 35 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf(
					"1 <= length of CollectiveCommunicationsProcessGroup.Name <= 35 but Got %d",
					len(*obj.obj.Name)))
		}

	}

	// Ranks is required
	if obj.obj.Ranks == nil {
		vObj.validationErrors = append(vObj.validationErrors, "Ranks is required field on interface CollectiveCommunicationsProcessGroup")
	}

	if obj.obj.Ranks != nil {

		obj.Ranks().validateObj(vObj, set_default)
	}

}

func (obj *collectiveCommunicationsProcessGroup) setDefault() {

}
