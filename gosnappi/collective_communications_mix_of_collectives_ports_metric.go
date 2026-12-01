package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsMixOfCollectivesPortsMetric *****
type collectiveCommunicationsMixOfCollectivesPortsMetric struct {
	validation
	obj          *otg.CollectiveCommunicationsMixOfCollectivesPortsMetric
	marshaller   marshalCollectiveCommunicationsMixOfCollectivesPortsMetric
	unMarshaller unMarshalCollectiveCommunicationsMixOfCollectivesPortsMetric
}

func NewCollectiveCommunicationsMixOfCollectivesPortsMetric() CollectiveCommunicationsMixOfCollectivesPortsMetric {
	obj := collectiveCommunicationsMixOfCollectivesPortsMetric{obj: &otg.CollectiveCommunicationsMixOfCollectivesPortsMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) msg() *otg.CollectiveCommunicationsMixOfCollectivesPortsMetric {
	return obj.obj
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) setMsg(msg *otg.CollectiveCommunicationsMixOfCollectivesPortsMetric) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsMixOfCollectivesPortsMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesPortsMetric
}

type marshalCollectiveCommunicationsMixOfCollectivesPortsMetric interface {
	// ToProto marshals CollectiveCommunicationsMixOfCollectivesPortsMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesPortsMetric
	ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesPortsMetric, error)
	// ToPbText marshals CollectiveCommunicationsMixOfCollectivesPortsMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsMixOfCollectivesPortsMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsMixOfCollectivesPortsMetric to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsMixOfCollectivesPortsMetric struct {
	obj *collectiveCommunicationsMixOfCollectivesPortsMetric
}

type unMarshalCollectiveCommunicationsMixOfCollectivesPortsMetric interface {
	// FromProto unmarshals CollectiveCommunicationsMixOfCollectivesPortsMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesPortsMetric
	FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesPortsMetric) (CollectiveCommunicationsMixOfCollectivesPortsMetric, error)
	// FromPbText unmarshals CollectiveCommunicationsMixOfCollectivesPortsMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsMixOfCollectivesPortsMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsMixOfCollectivesPortsMetric from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) Marshal() marshalCollectiveCommunicationsMixOfCollectivesPortsMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsMixOfCollectivesPortsMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesPortsMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsMixOfCollectivesPortsMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesPortsMetric) ToProto() (*otg.CollectiveCommunicationsMixOfCollectivesPortsMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesPortsMetric) FromProto(msg *otg.CollectiveCommunicationsMixOfCollectivesPortsMetric) (CollectiveCommunicationsMixOfCollectivesPortsMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsMixOfCollectivesPortsMetric) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesPortsMetric) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesPortsMetric) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesPortsMetric) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsMixOfCollectivesPortsMetric) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsMixOfCollectivesPortsMetric) FromJson(value string) error {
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

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) Clone() (CollectiveCommunicationsMixOfCollectivesPortsMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsMixOfCollectivesPortsMetric()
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

// CollectiveCommunicationsMixOfCollectivesPortsMetric is one row of port metrics.
type CollectiveCommunicationsMixOfCollectivesPortsMetric interface {
	Validation
	// msg marshals CollectiveCommunicationsMixOfCollectivesPortsMetric to protobuf object *otg.CollectiveCommunicationsMixOfCollectivesPortsMetric
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsMixOfCollectivesPortsMetric
	// setMsg unmarshals CollectiveCommunicationsMixOfCollectivesPortsMetric from protobuf object *otg.CollectiveCommunicationsMixOfCollectivesPortsMetric
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsMixOfCollectivesPortsMetric) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsMixOfCollectivesPortsMetric
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsMixOfCollectivesPortsMetric
	// validate validates CollectiveCommunicationsMixOfCollectivesPortsMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsMixOfCollectivesPortsMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	Name() string
	// SetName assigns string provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetName(value string) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasName checks if Name has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasName() bool
	// Location returns string, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	Location() string
	// SetLocation assigns string provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetLocation(value string) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasLocation checks if Location has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasLocation() bool
	// Ranks returns []uint32, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	Ranks() []uint32
	// SetRanks assigns []uint32 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetRanks(value []uint32) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// Speed returns float32, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	Speed() float32
	// SetSpeed assigns float32 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetSpeed(value float32) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasSpeed checks if Speed has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasSpeed() bool
	// FramesTx returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	FramesTx() uint64
	// SetFramesTx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetFramesTx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasFramesTx checks if FramesTx has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasFramesTx() bool
	// FramesRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	FramesRx() uint64
	// SetFramesRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetFramesRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasFramesRx checks if FramesRx has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasFramesRx() bool
	// BytesTx returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	BytesTx() uint64
	// SetBytesTx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetBytesTx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasBytesTx checks if BytesTx has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasBytesTx() bool
	// BytesRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	BytesRx() uint64
	// SetBytesRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetBytesRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasBytesRx checks if BytesRx has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasBytesRx() bool
	// PauseFramesRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	PauseFramesRx() uint64
	// SetPauseFramesRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetPauseFramesRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasPauseFramesRx checks if PauseFramesRx has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasPauseFramesRx() bool
	// EcnCeRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	EcnCeRx() uint64
	// SetEcnCeRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetEcnCeRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasEcnCeRx checks if EcnCeRx has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasEcnCeRx() bool
	// CnpTx returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	CnpTx() uint64
	// SetCnpTx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetCnpTx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasCnpTx checks if CnpTx has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasCnpTx() bool
	// CnpRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	CnpRx() uint64
	// SetCnpRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetCnpRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasCnpRx checks if CnpRx has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasCnpRx() bool
	// CrcErrors returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	CrcErrors() uint64
	// SetCrcErrors assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetCrcErrors(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasCrcErrors checks if CrcErrors has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasCrcErrors() bool
	// RoceV2QpsConfigured returns uint32, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	RoceV2QpsConfigured() uint32
	// SetRoceV2QpsConfigured assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetRoceV2QpsConfigured(value uint32) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasRoceV2QpsConfigured checks if RoceV2QpsConfigured has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasRoceV2QpsConfigured() bool
	// RoceV2QpsReady returns uint32, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	RoceV2QpsReady() uint32
	// SetRoceV2QpsReady assigns uint32 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetRoceV2QpsReady(value uint32) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasRoceV2QpsReady checks if RoceV2QpsReady has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasRoceV2QpsReady() bool
	// RoceV2DataFramesTx returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	RoceV2DataFramesTx() uint64
	// SetRoceV2DataFramesTx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetRoceV2DataFramesTx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasRoceV2DataFramesTx checks if RoceV2DataFramesTx has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasRoceV2DataFramesTx() bool
	// RoceV2DataFramesRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	RoceV2DataFramesRx() uint64
	// SetRoceV2DataFramesRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetRoceV2DataFramesRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasRoceV2DataFramesRx checks if RoceV2DataFramesRx has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasRoceV2DataFramesRx() bool
	// RoceV2AckTx returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	RoceV2AckTx() uint64
	// SetRoceV2AckTx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetRoceV2AckTx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasRoceV2AckTx checks if RoceV2AckTx has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasRoceV2AckTx() bool
	// RoceV2AckRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	RoceV2AckRx() uint64
	// SetRoceV2AckRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetRoceV2AckRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasRoceV2AckRx checks if RoceV2AckRx has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasRoceV2AckRx() bool
	// RoceV2NackTx returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	RoceV2NackTx() uint64
	// SetRoceV2NackTx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetRoceV2NackTx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasRoceV2NackTx checks if RoceV2NackTx has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasRoceV2NackTx() bool
	// RoceV2NackRx returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	RoceV2NackRx() uint64
	// SetRoceV2NackRx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetRoceV2NackRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasRoceV2NackRx checks if RoceV2NackRx has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasRoceV2NackRx() bool
	// RoceV2FrameSequenceErrors returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	RoceV2FrameSequenceErrors() uint64
	// SetRoceV2FrameSequenceErrors assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetRoceV2FrameSequenceErrors(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasRoceV2FrameSequenceErrors checks if RoceV2FrameSequenceErrors has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasRoceV2FrameSequenceErrors() bool
	// FramesRetx returns uint64, set in CollectiveCommunicationsMixOfCollectivesPortsMetric.
	FramesRetx() uint64
	// SetFramesRetx assigns uint64 provided by user to CollectiveCommunicationsMixOfCollectivesPortsMetric
	SetFramesRetx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric
	// HasFramesRetx checks if FramesRetx has been set in CollectiveCommunicationsMixOfCollectivesPortsMetric
	HasFramesRetx() bool
}

// The port name.
//
// x-constraint:
// - /components/schemas/Port/properties/name
//
// Name returns a string
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) Name() string {

	return *obj.obj.Name

}

// The port name.
//
// x-constraint:
// - /components/schemas/Port/properties/name
//
// Name returns a string
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasName() bool {
	return obj.obj.Name != nil
}

// The port name.
//
// x-constraint:
// - /components/schemas/Port/properties/name
//
// SetName sets the string value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetName(value string) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.Name = &value
	return obj
}

// The port location.
// Location returns a string
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) Location() string {

	return *obj.obj.Location

}

// The port location.
// Location returns a string
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasLocation() bool {
	return obj.obj.Location != nil
}

// The port location.
// SetLocation sets the string value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetLocation(value string) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.Location = &value
	return obj
}

// IDs of the ranks associated with this port. A single physical test port can carry several ranks; the list is empty when the port carries none.
// Ranks returns a []uint32
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) Ranks() []uint32 {
	if obj.obj.Ranks == nil {
		obj.obj.Ranks = make([]uint32, 0)
	}
	return obj.obj.Ranks
}

// IDs of the ranks associated with this port. A single physical test port can carry several ranks; the list is empty when the port carries none.
// SetRanks sets the []uint32 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetRanks(value []uint32) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	if obj.obj.Ranks == nil {
		obj.obj.Ranks = make([]uint32, 0)
	}
	obj.obj.Ranks = value

	return obj
}

// Physical link speed, in Gigabits/second.
// Speed returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) Speed() float32 {

	return *obj.obj.Speed

}

// Physical link speed, in Gigabits/second.
// Speed returns a float32
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasSpeed() bool {
	return obj.obj.Speed != nil
}

// Physical link speed, in Gigabits/second.
// SetSpeed sets the float32 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetSpeed(value float32) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.Speed = &value
	return obj
}

// Total frames transmitted.
// FramesTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) FramesTx() uint64 {

	return *obj.obj.FramesTx

}

// Total frames transmitted.
// FramesTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasFramesTx() bool {
	return obj.obj.FramesTx != nil
}

// Total frames transmitted.
// SetFramesTx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetFramesTx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.FramesTx = &value
	return obj
}

// Total frames received.
// FramesRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) FramesRx() uint64 {

	return *obj.obj.FramesRx

}

// Total frames received.
// FramesRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasFramesRx() bool {
	return obj.obj.FramesRx != nil
}

// Total frames received.
// SetFramesRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetFramesRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.FramesRx = &value
	return obj
}

// Total bytes transmitted.
// BytesTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) BytesTx() uint64 {

	return *obj.obj.BytesTx

}

// Total bytes transmitted.
// BytesTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasBytesTx() bool {
	return obj.obj.BytesTx != nil
}

// Total bytes transmitted.
// SetBytesTx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetBytesTx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.BytesTx = &value
	return obj
}

// Total bytes received.
// BytesRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) BytesRx() uint64 {

	return *obj.obj.BytesRx

}

// Total bytes received.
// BytesRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasBytesRx() bool {
	return obj.obj.BytesRx != nil
}

// Total bytes received.
// SetBytesRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetBytesRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.BytesRx = &value
	return obj
}

// Priority Pause Frames received.
// PauseFramesRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) PauseFramesRx() uint64 {

	return *obj.obj.PauseFramesRx

}

// Priority Pause Frames received.
// PauseFramesRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasPauseFramesRx() bool {
	return obj.obj.PauseFramesRx != nil
}

// Priority Pause Frames received.
// SetPauseFramesRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetPauseFramesRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.PauseFramesRx = &value
	return obj
}

// Frames received with ECN congestion encountered (Explicit Congestion Notification - Congestion Experienced).
// EcnCeRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) EcnCeRx() uint64 {

	return *obj.obj.EcnCeRx

}

// Frames received with ECN congestion encountered (Explicit Congestion Notification - Congestion Experienced).
// EcnCeRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasEcnCeRx() bool {
	return obj.obj.EcnCeRx != nil
}

// Frames received with ECN congestion encountered (Explicit Congestion Notification - Congestion Experienced).
// SetEcnCeRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetEcnCeRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.EcnCeRx = &value
	return obj
}

// Congestion notification packets transmitted.
// CnpTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) CnpTx() uint64 {

	return *obj.obj.CnpTx

}

// Congestion notification packets transmitted.
// CnpTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasCnpTx() bool {
	return obj.obj.CnpTx != nil
}

// Congestion notification packets transmitted.
// SetCnpTx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetCnpTx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.CnpTx = &value
	return obj
}

// Congestion notification packets received.
// CnpRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) CnpRx() uint64 {

	return *obj.obj.CnpRx

}

// Congestion notification packets received.
// CnpRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasCnpRx() bool {
	return obj.obj.CnpRx != nil
}

// Congestion notification packets received.
// SetCnpRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetCnpRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.CnpRx = &value
	return obj
}

// Number of CRC errors detected.
// CrcErrors returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) CrcErrors() uint64 {

	return *obj.obj.CrcErrors

}

// Number of CRC errors detected.
// CrcErrors returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasCrcErrors() bool {
	return obj.obj.CrcErrors != nil
}

// Number of CRC errors detected.
// SetCrcErrors sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetCrcErrors(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.CrcErrors = &value
	return obj
}

// RoCEv2 Queue Pairs configured.
// RoceV2QpsConfigured returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) RoceV2QpsConfigured() uint32 {

	return *obj.obj.RoceV2QpsConfigured

}

// RoCEv2 Queue Pairs configured.
// RoceV2QpsConfigured returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasRoceV2QpsConfigured() bool {
	return obj.obj.RoceV2QpsConfigured != nil
}

// RoCEv2 Queue Pairs configured.
// SetRoceV2QpsConfigured sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetRoceV2QpsConfigured(value uint32) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.RoceV2QpsConfigured = &value
	return obj
}

// RoCEv2 Queue Pairs ready.
// RoceV2QpsReady returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) RoceV2QpsReady() uint32 {

	return *obj.obj.RoceV2QpsReady

}

// RoCEv2 Queue Pairs ready.
// RoceV2QpsReady returns a uint32
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasRoceV2QpsReady() bool {
	return obj.obj.RoceV2QpsReady != nil
}

// RoCEv2 Queue Pairs ready.
// SetRoceV2QpsReady sets the uint32 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetRoceV2QpsReady(value uint32) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.RoceV2QpsReady = &value
	return obj
}

// RoCEv2 frames transmitted.
// RoceV2DataFramesTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) RoceV2DataFramesTx() uint64 {

	return *obj.obj.RoceV2DataFramesTx

}

// RoCEv2 frames transmitted.
// RoceV2DataFramesTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasRoceV2DataFramesTx() bool {
	return obj.obj.RoceV2DataFramesTx != nil
}

// RoCEv2 frames transmitted.
// SetRoceV2DataFramesTx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetRoceV2DataFramesTx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.RoceV2DataFramesTx = &value
	return obj
}

// RoCEv2 frames received.
// RoceV2DataFramesRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) RoceV2DataFramesRx() uint64 {

	return *obj.obj.RoceV2DataFramesRx

}

// RoCEv2 frames received.
// RoceV2DataFramesRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasRoceV2DataFramesRx() bool {
	return obj.obj.RoceV2DataFramesRx != nil
}

// RoCEv2 frames received.
// SetRoceV2DataFramesRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetRoceV2DataFramesRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.RoceV2DataFramesRx = &value
	return obj
}

// RoCEv2 Acknowledgement frames transmitted.
// RoceV2AckTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) RoceV2AckTx() uint64 {

	return *obj.obj.RoceV2AckTx

}

// RoCEv2 Acknowledgement frames transmitted.
// RoceV2AckTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasRoceV2AckTx() bool {
	return obj.obj.RoceV2AckTx != nil
}

// RoCEv2 Acknowledgement frames transmitted.
// SetRoceV2AckTx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetRoceV2AckTx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.RoceV2AckTx = &value
	return obj
}

// RoCEv2 Acknowledgement frames received.
// RoceV2AckRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) RoceV2AckRx() uint64 {

	return *obj.obj.RoceV2AckRx

}

// RoCEv2 Acknowledgement frames received.
// RoceV2AckRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasRoceV2AckRx() bool {
	return obj.obj.RoceV2AckRx != nil
}

// RoCEv2 Acknowledgement frames received.
// SetRoceV2AckRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetRoceV2AckRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.RoceV2AckRx = &value
	return obj
}

// RoCEv2 Negative Acknowledgement frames transmitted.
// RoceV2NackTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) RoceV2NackTx() uint64 {

	return *obj.obj.RoceV2NackTx

}

// RoCEv2 Negative Acknowledgement frames transmitted.
// RoceV2NackTx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasRoceV2NackTx() bool {
	return obj.obj.RoceV2NackTx != nil
}

// RoCEv2 Negative Acknowledgement frames transmitted.
// SetRoceV2NackTx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetRoceV2NackTx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.RoceV2NackTx = &value
	return obj
}

// RoCEv2 Negative Acknowledgement frames received.
// RoceV2NackRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) RoceV2NackRx() uint64 {

	return *obj.obj.RoceV2NackRx

}

// RoCEv2 Negative Acknowledgement frames received.
// RoceV2NackRx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasRoceV2NackRx() bool {
	return obj.obj.RoceV2NackRx != nil
}

// RoCEv2 Negative Acknowledgement frames received.
// SetRoceV2NackRx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetRoceV2NackRx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.RoceV2NackRx = &value
	return obj
}

// RoCEv2 Sequence Error Frames.
// RoceV2FrameSequenceErrors returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) RoceV2FrameSequenceErrors() uint64 {

	return *obj.obj.RoceV2FrameSequenceErrors

}

// RoCEv2 Sequence Error Frames.
// RoceV2FrameSequenceErrors returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasRoceV2FrameSequenceErrors() bool {
	return obj.obj.RoceV2FrameSequenceErrors != nil
}

// RoCEv2 Sequence Error Frames.
// SetRoceV2FrameSequenceErrors sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetRoceV2FrameSequenceErrors(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.RoceV2FrameSequenceErrors = &value
	return obj
}

// Frames Retransmitted count.
// FramesRetx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) FramesRetx() uint64 {

	return *obj.obj.FramesRetx

}

// Frames Retransmitted count.
// FramesRetx returns a uint64
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) HasFramesRetx() bool {
	return obj.obj.FramesRetx != nil
}

// Frames Retransmitted count.
// SetFramesRetx sets the uint64 value in the CollectiveCommunicationsMixOfCollectivesPortsMetric object
func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) SetFramesRetx(value uint64) CollectiveCommunicationsMixOfCollectivesPortsMetric {

	obj.obj.FramesRetx = &value
	return obj
}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Speed != nil {

		if *obj.obj.Speed < 0 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= CollectiveCommunicationsMixOfCollectivesPortsMetric.Speed <= max(float32) but Got %f", *obj.obj.Speed))
		}

	}

}

func (obj *collectiveCommunicationsMixOfCollectivesPortsMetric) setDefault() {

}
