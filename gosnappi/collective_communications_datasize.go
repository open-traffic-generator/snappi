package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsDatasize *****
type collectiveCommunicationsDatasize struct {
	validation
	obj          *otg.CollectiveCommunicationsDatasize
	marshaller   marshalCollectiveCommunicationsDatasize
	unMarshaller unMarshalCollectiveCommunicationsDatasize
}

func NewCollectiveCommunicationsDatasize() CollectiveCommunicationsDatasize {
	obj := collectiveCommunicationsDatasize{obj: &otg.CollectiveCommunicationsDatasize{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsDatasize) msg() *otg.CollectiveCommunicationsDatasize {
	return obj.obj
}

func (obj *collectiveCommunicationsDatasize) setMsg(msg *otg.CollectiveCommunicationsDatasize) CollectiveCommunicationsDatasize {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsDatasize struct {
	obj *collectiveCommunicationsDatasize
}

type marshalCollectiveCommunicationsDatasize interface {
	// ToProto marshals CollectiveCommunicationsDatasize to protobuf object *otg.CollectiveCommunicationsDatasize
	ToProto() (*otg.CollectiveCommunicationsDatasize, error)
	// ToPbText marshals CollectiveCommunicationsDatasize to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsDatasize to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsDatasize to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsDatasize struct {
	obj *collectiveCommunicationsDatasize
}

type unMarshalCollectiveCommunicationsDatasize interface {
	// FromProto unmarshals CollectiveCommunicationsDatasize from protobuf object *otg.CollectiveCommunicationsDatasize
	FromProto(msg *otg.CollectiveCommunicationsDatasize) (CollectiveCommunicationsDatasize, error)
	// FromPbText unmarshals CollectiveCommunicationsDatasize from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsDatasize from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsDatasize from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsDatasize) Marshal() marshalCollectiveCommunicationsDatasize {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsDatasize{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsDatasize) Unmarshal() unMarshalCollectiveCommunicationsDatasize {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsDatasize{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsDatasize) ToProto() (*otg.CollectiveCommunicationsDatasize, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsDatasize) FromProto(msg *otg.CollectiveCommunicationsDatasize) (CollectiveCommunicationsDatasize, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsDatasize) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsDatasize) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsDatasize) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsDatasize) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsDatasize) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsDatasize) FromJson(value string) error {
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

func (obj *collectiveCommunicationsDatasize) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsDatasize) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsDatasize) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsDatasize) Clone() (CollectiveCommunicationsDatasize, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsDatasize()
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

// CollectiveCommunicationsDatasize is data size range specification for a collective communications benchmark. Starting at start, each subsequent size is obtained by multiplying by multiplier, continuing until end is reached.
type CollectiveCommunicationsDatasize interface {
	Validation
	// msg marshals CollectiveCommunicationsDatasize to protobuf object *otg.CollectiveCommunicationsDatasize
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsDatasize
	// setMsg unmarshals CollectiveCommunicationsDatasize from protobuf object *otg.CollectiveCommunicationsDatasize
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsDatasize) CollectiveCommunicationsDatasize
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsDatasize
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsDatasize
	// validate validates CollectiveCommunicationsDatasize
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsDatasize, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Start returns uint64, set in CollectiveCommunicationsDatasize.
	Start() uint64
	// SetStart assigns uint64 provided by user to CollectiveCommunicationsDatasize
	SetStart(value uint64) CollectiveCommunicationsDatasize
	// HasStart checks if Start has been set in CollectiveCommunicationsDatasize
	HasStart() bool
	// Multiplier returns uint32, set in CollectiveCommunicationsDatasize.
	Multiplier() uint32
	// SetMultiplier assigns uint32 provided by user to CollectiveCommunicationsDatasize
	SetMultiplier(value uint32) CollectiveCommunicationsDatasize
	// HasMultiplier checks if Multiplier has been set in CollectiveCommunicationsDatasize
	HasMultiplier() bool
	// End returns uint64, set in CollectiveCommunicationsDatasize.
	End() uint64
	// SetEnd assigns uint64 provided by user to CollectiveCommunicationsDatasize
	SetEnd(value uint64) CollectiveCommunicationsDatasize
	// HasEnd checks if End has been set in CollectiveCommunicationsDatasize
	HasEnd() bool
}

// Initial data size in bytes. Default 134217728 (128 MiB).
// Start returns a uint64
func (obj *collectiveCommunicationsDatasize) Start() uint64 {

	return *obj.obj.Start

}

// Initial data size in bytes. Default 134217728 (128 MiB).
// Start returns a uint64
func (obj *collectiveCommunicationsDatasize) HasStart() bool {
	return obj.obj.Start != nil
}

// Initial data size in bytes. Default 134217728 (128 MiB).
// SetStart sets the uint64 value in the CollectiveCommunicationsDatasize object
func (obj *collectiveCommunicationsDatasize) SetStart(value uint64) CollectiveCommunicationsDatasize {

	obj.obj.Start = &value
	return obj
}

// Factor by which the data size is multiplied at each step.
// Multiplier returns a uint32
func (obj *collectiveCommunicationsDatasize) Multiplier() uint32 {

	return *obj.obj.Multiplier

}

// Factor by which the data size is multiplied at each step.
// Multiplier returns a uint32
func (obj *collectiveCommunicationsDatasize) HasMultiplier() bool {
	return obj.obj.Multiplier != nil
}

// Factor by which the data size is multiplied at each step.
// SetMultiplier sets the uint32 value in the CollectiveCommunicationsDatasize object
func (obj *collectiveCommunicationsDatasize) SetMultiplier(value uint32) CollectiveCommunicationsDatasize {

	obj.obj.Multiplier = &value
	return obj
}

// Maximum data size in bytes. The last size run is the largest value not exceeding end. Default 4294967296 (4 GiB).
// End returns a uint64
func (obj *collectiveCommunicationsDatasize) End() uint64 {

	return *obj.obj.End

}

// Maximum data size in bytes. The last size run is the largest value not exceeding end. Default 4294967296 (4 GiB).
// End returns a uint64
func (obj *collectiveCommunicationsDatasize) HasEnd() bool {
	return obj.obj.End != nil
}

// Maximum data size in bytes. The last size run is the largest value not exceeding end. Default 4294967296 (4 GiB).
// SetEnd sets the uint64 value in the CollectiveCommunicationsDatasize object
func (obj *collectiveCommunicationsDatasize) SetEnd(value uint64) CollectiveCommunicationsDatasize {

	obj.obj.End = &value
	return obj
}

func (obj *collectiveCommunicationsDatasize) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Start != nil {

		if *obj.obj.Start < 1 || *obj.obj.Start > 18446744073709551615 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= CollectiveCommunicationsDatasize.Start <= 18446744073709551615 but Got %d", *obj.obj.Start))
		}

	}

	if obj.obj.Multiplier != nil {

		if *obj.obj.Multiplier < 2 || *obj.obj.Multiplier > 4294967295 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("2 <= CollectiveCommunicationsDatasize.Multiplier <= 4294967295 but Got %d", *obj.obj.Multiplier))
		}

	}

	if obj.obj.End != nil {

		if *obj.obj.End < 1 || *obj.obj.End > 18446744073709551615 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= CollectiveCommunicationsDatasize.End <= 18446744073709551615 but Got %d", *obj.obj.End))
		}

	}

}

func (obj *collectiveCommunicationsDatasize) setDefault() {
	if obj.obj.Start == nil {
		obj.SetStart(134217728)
	}
	if obj.obj.Multiplier == nil {
		obj.SetMultiplier(2)
	}
	if obj.obj.End == nil {
		obj.SetEnd(4294967296)
	}

}
