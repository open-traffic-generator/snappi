package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsDatasizeList *****
type collectiveCommunicationsDatasizeList struct {
	validation
	obj          *otg.CollectiveCommunicationsDatasizeList
	marshaller   marshalCollectiveCommunicationsDatasizeList
	unMarshaller unMarshalCollectiveCommunicationsDatasizeList
}

func NewCollectiveCommunicationsDatasizeList() CollectiveCommunicationsDatasizeList {
	obj := collectiveCommunicationsDatasizeList{obj: &otg.CollectiveCommunicationsDatasizeList{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsDatasizeList) msg() *otg.CollectiveCommunicationsDatasizeList {
	return obj.obj
}

func (obj *collectiveCommunicationsDatasizeList) setMsg(msg *otg.CollectiveCommunicationsDatasizeList) CollectiveCommunicationsDatasizeList {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsDatasizeList struct {
	obj *collectiveCommunicationsDatasizeList
}

type marshalCollectiveCommunicationsDatasizeList interface {
	// ToProto marshals CollectiveCommunicationsDatasizeList to protobuf object *otg.CollectiveCommunicationsDatasizeList
	ToProto() (*otg.CollectiveCommunicationsDatasizeList, error)
	// ToPbText marshals CollectiveCommunicationsDatasizeList to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsDatasizeList to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsDatasizeList to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsDatasizeList struct {
	obj *collectiveCommunicationsDatasizeList
}

type unMarshalCollectiveCommunicationsDatasizeList interface {
	// FromProto unmarshals CollectiveCommunicationsDatasizeList from protobuf object *otg.CollectiveCommunicationsDatasizeList
	FromProto(msg *otg.CollectiveCommunicationsDatasizeList) (CollectiveCommunicationsDatasizeList, error)
	// FromPbText unmarshals CollectiveCommunicationsDatasizeList from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsDatasizeList from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsDatasizeList from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsDatasizeList) Marshal() marshalCollectiveCommunicationsDatasizeList {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsDatasizeList{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsDatasizeList) Unmarshal() unMarshalCollectiveCommunicationsDatasizeList {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsDatasizeList{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsDatasizeList) ToProto() (*otg.CollectiveCommunicationsDatasizeList, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsDatasizeList) FromProto(msg *otg.CollectiveCommunicationsDatasizeList) (CollectiveCommunicationsDatasizeList, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsDatasizeList) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsDatasizeList) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsDatasizeList) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsDatasizeList) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsDatasizeList) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsDatasizeList) FromJson(value string) error {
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

func (obj *collectiveCommunicationsDatasizeList) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsDatasizeList) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsDatasizeList) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsDatasizeList) Clone() (CollectiveCommunicationsDatasizeList, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsDatasizeList()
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

// CollectiveCommunicationsDatasizeList is explicit list of data sizes for a collective communications benchmark.
type CollectiveCommunicationsDatasizeList interface {
	Validation
	// msg marshals CollectiveCommunicationsDatasizeList to protobuf object *otg.CollectiveCommunicationsDatasizeList
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsDatasizeList
	// setMsg unmarshals CollectiveCommunicationsDatasizeList from protobuf object *otg.CollectiveCommunicationsDatasizeList
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsDatasizeList) CollectiveCommunicationsDatasizeList
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsDatasizeList
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsDatasizeList
	// validate validates CollectiveCommunicationsDatasizeList
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsDatasizeList, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// SizeBytes returns []uint64, set in CollectiveCommunicationsDatasizeList.
	SizeBytes() []uint64
	// SetSizeBytes assigns []uint64 provided by user to CollectiveCommunicationsDatasizeList
	SetSizeBytes(value []uint64) CollectiveCommunicationsDatasizeList
}

// List of data sizes in bytes. Default [1073741824] (1 GiB).
// SizeBytes returns a []uint64
func (obj *collectiveCommunicationsDatasizeList) SizeBytes() []uint64 {
	if obj.obj.SizeBytes == nil {
		obj.obj.SizeBytes = make([]uint64, 0)
	}
	return obj.obj.SizeBytes
}

// List of data sizes in bytes. Default [1073741824] (1 GiB).
// SetSizeBytes sets the []uint64 value in the CollectiveCommunicationsDatasizeList object
func (obj *collectiveCommunicationsDatasizeList) SetSizeBytes(value []uint64) CollectiveCommunicationsDatasizeList {

	if obj.obj.SizeBytes == nil {
		obj.obj.SizeBytes = make([]uint64, 0)
	}
	obj.obj.SizeBytes = value

	return obj
}

func (obj *collectiveCommunicationsDatasizeList) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.SizeBytes != nil {

		for _, item := range obj.obj.SizeBytes {
			if item < 1 {
				vObj.validationErrors = append(
					vObj.validationErrors,
					fmt.Sprintf("1 <= CollectiveCommunicationsDatasizeList.SizeBytes <= max(uint64) but Got %d", item))
			}

		}

	}

}

func (obj *collectiveCommunicationsDatasizeList) setDefault() {
	if obj.obj.SizeBytes == nil {
		obj.SetSizeBytes([]uint64{1073741824})
	}

}
