package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimJoinPruneRangeFlap *****
type pimJoinPruneRangeFlap struct {
	validation
	obj          *otg.PimJoinPruneRangeFlap
	marshaller   marshalPimJoinPruneRangeFlap
	unMarshaller unMarshalPimJoinPruneRangeFlap
}

func NewPimJoinPruneRangeFlap() PimJoinPruneRangeFlap {
	obj := pimJoinPruneRangeFlap{obj: &otg.PimJoinPruneRangeFlap{}}
	obj.setDefault()
	return &obj
}

func (obj *pimJoinPruneRangeFlap) msg() *otg.PimJoinPruneRangeFlap {
	return obj.obj
}

func (obj *pimJoinPruneRangeFlap) setMsg(msg *otg.PimJoinPruneRangeFlap) PimJoinPruneRangeFlap {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimJoinPruneRangeFlap struct {
	obj *pimJoinPruneRangeFlap
}

type marshalPimJoinPruneRangeFlap interface {
	// ToProto marshals PimJoinPruneRangeFlap to protobuf object *otg.PimJoinPruneRangeFlap
	ToProto() (*otg.PimJoinPruneRangeFlap, error)
	// ToPbText marshals PimJoinPruneRangeFlap to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimJoinPruneRangeFlap to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimJoinPruneRangeFlap to JSON text
	ToJson() (string, error)
}

type unMarshalpimJoinPruneRangeFlap struct {
	obj *pimJoinPruneRangeFlap
}

type unMarshalPimJoinPruneRangeFlap interface {
	// FromProto unmarshals PimJoinPruneRangeFlap from protobuf object *otg.PimJoinPruneRangeFlap
	FromProto(msg *otg.PimJoinPruneRangeFlap) (PimJoinPruneRangeFlap, error)
	// FromPbText unmarshals PimJoinPruneRangeFlap from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimJoinPruneRangeFlap from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimJoinPruneRangeFlap from JSON text
	FromJson(value string) error
}

func (obj *pimJoinPruneRangeFlap) Marshal() marshalPimJoinPruneRangeFlap {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimJoinPruneRangeFlap{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimJoinPruneRangeFlap) Unmarshal() unMarshalPimJoinPruneRangeFlap {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimJoinPruneRangeFlap{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimJoinPruneRangeFlap) ToProto() (*otg.PimJoinPruneRangeFlap, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimJoinPruneRangeFlap) FromProto(msg *otg.PimJoinPruneRangeFlap) (PimJoinPruneRangeFlap, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimJoinPruneRangeFlap) ToPbText() (string, error) {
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

func (m *unMarshalpimJoinPruneRangeFlap) FromPbText(value string) error {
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

func (m *marshalpimJoinPruneRangeFlap) ToYaml() (string, error) {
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

func (m *unMarshalpimJoinPruneRangeFlap) FromYaml(value string) error {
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

func (m *marshalpimJoinPruneRangeFlap) ToJson() (string, error) {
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

func (m *unMarshalpimJoinPruneRangeFlap) FromJson(value string) error {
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

func (obj *pimJoinPruneRangeFlap) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimJoinPruneRangeFlap) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimJoinPruneRangeFlap) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimJoinPruneRangeFlap) Clone() (PimJoinPruneRangeFlap, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimJoinPruneRangeFlap()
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

// PimJoinPruneRangeFlap is periodic leave and join of a Join/Prune range.
type PimJoinPruneRangeFlap interface {
	Validation
	// msg marshals PimJoinPruneRangeFlap to protobuf object *otg.PimJoinPruneRangeFlap
	// and doesn't set defaults
	msg() *otg.PimJoinPruneRangeFlap
	// setMsg unmarshals PimJoinPruneRangeFlap from protobuf object *otg.PimJoinPruneRangeFlap
	// and doesn't set defaults
	setMsg(*otg.PimJoinPruneRangeFlap) PimJoinPruneRangeFlap
	// provides marshal interface
	Marshal() marshalPimJoinPruneRangeFlap
	// provides unmarshal interface
	Unmarshal() unMarshalPimJoinPruneRangeFlap
	// validate validates PimJoinPruneRangeFlap
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimJoinPruneRangeFlap, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Interval returns uint32, set in PimJoinPruneRangeFlap.
	Interval() uint32
	// SetInterval assigns uint32 provided by user to PimJoinPruneRangeFlap
	SetInterval(value uint32) PimJoinPruneRangeFlap
	// HasInterval checks if Interval has been set in PimJoinPruneRangeFlap
	HasInterval() bool
}

// The time in seconds between two flap events. Session impact: OTF.
// Interval returns a uint32
func (obj *pimJoinPruneRangeFlap) Interval() uint32 {

	return *obj.obj.Interval

}

// The time in seconds between two flap events. Session impact: OTF.
// Interval returns a uint32
func (obj *pimJoinPruneRangeFlap) HasInterval() bool {
	return obj.obj.Interval != nil
}

// The time in seconds between two flap events. Session impact: OTF.
// SetInterval sets the uint32 value in the PimJoinPruneRangeFlap object
func (obj *pimJoinPruneRangeFlap) SetInterval(value uint32) PimJoinPruneRangeFlap {

	obj.obj.Interval = &value
	return obj
}

func (obj *pimJoinPruneRangeFlap) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Interval != nil {

		if *obj.obj.Interval < 1 || *obj.obj.Interval > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimJoinPruneRangeFlap.Interval <= 65535 but Got %d", *obj.obj.Interval))
		}

	}

}

func (obj *pimJoinPruneRangeFlap) setDefault() {
	if obj.obj.Interval == nil {
		obj.SetInterval(60)
	}

}
