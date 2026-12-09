package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** CollectiveCommunicationsSingleCollectivePortsMetric *****
type collectiveCommunicationsSingleCollectivePortsMetric struct {
	validation
	obj          *otg.CollectiveCommunicationsSingleCollectivePortsMetric
	marshaller   marshalCollectiveCommunicationsSingleCollectivePortsMetric
	unMarshaller unMarshalCollectiveCommunicationsSingleCollectivePortsMetric
}

func NewCollectiveCommunicationsSingleCollectivePortsMetric() CollectiveCommunicationsSingleCollectivePortsMetric {
	obj := collectiveCommunicationsSingleCollectivePortsMetric{obj: &otg.CollectiveCommunicationsSingleCollectivePortsMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetric) msg() *otg.CollectiveCommunicationsSingleCollectivePortsMetric {
	return obj.obj
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetric) setMsg(msg *otg.CollectiveCommunicationsSingleCollectivePortsMetric) CollectiveCommunicationsSingleCollectivePortsMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalcollectiveCommunicationsSingleCollectivePortsMetric struct {
	obj *collectiveCommunicationsSingleCollectivePortsMetric
}

type marshalCollectiveCommunicationsSingleCollectivePortsMetric interface {
	// ToProto marshals CollectiveCommunicationsSingleCollectivePortsMetric to protobuf object *otg.CollectiveCommunicationsSingleCollectivePortsMetric
	ToProto() (*otg.CollectiveCommunicationsSingleCollectivePortsMetric, error)
	// ToPbText marshals CollectiveCommunicationsSingleCollectivePortsMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals CollectiveCommunicationsSingleCollectivePortsMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals CollectiveCommunicationsSingleCollectivePortsMetric to JSON text
	ToJson() (string, error)
}

type unMarshalcollectiveCommunicationsSingleCollectivePortsMetric struct {
	obj *collectiveCommunicationsSingleCollectivePortsMetric
}

type unMarshalCollectiveCommunicationsSingleCollectivePortsMetric interface {
	// FromProto unmarshals CollectiveCommunicationsSingleCollectivePortsMetric from protobuf object *otg.CollectiveCommunicationsSingleCollectivePortsMetric
	FromProto(msg *otg.CollectiveCommunicationsSingleCollectivePortsMetric) (CollectiveCommunicationsSingleCollectivePortsMetric, error)
	// FromPbText unmarshals CollectiveCommunicationsSingleCollectivePortsMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals CollectiveCommunicationsSingleCollectivePortsMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals CollectiveCommunicationsSingleCollectivePortsMetric from JSON text
	FromJson(value string) error
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetric) Marshal() marshalCollectiveCommunicationsSingleCollectivePortsMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalcollectiveCommunicationsSingleCollectivePortsMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetric) Unmarshal() unMarshalCollectiveCommunicationsSingleCollectivePortsMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalcollectiveCommunicationsSingleCollectivePortsMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalcollectiveCommunicationsSingleCollectivePortsMetric) ToProto() (*otg.CollectiveCommunicationsSingleCollectivePortsMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalcollectiveCommunicationsSingleCollectivePortsMetric) FromProto(msg *otg.CollectiveCommunicationsSingleCollectivePortsMetric) (CollectiveCommunicationsSingleCollectivePortsMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalcollectiveCommunicationsSingleCollectivePortsMetric) ToPbText() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectivePortsMetric) FromPbText(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectivePortsMetric) ToYaml() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectivePortsMetric) FromYaml(value string) error {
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

func (m *marshalcollectiveCommunicationsSingleCollectivePortsMetric) ToJson() (string, error) {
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

func (m *unMarshalcollectiveCommunicationsSingleCollectivePortsMetric) FromJson(value string) error {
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

func (obj *collectiveCommunicationsSingleCollectivePortsMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetric) Clone() (CollectiveCommunicationsSingleCollectivePortsMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewCollectiveCommunicationsSingleCollectivePortsMetric()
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

// CollectiveCommunicationsSingleCollectivePortsMetric is one row of port metrics.
type CollectiveCommunicationsSingleCollectivePortsMetric interface {
	Validation
	// msg marshals CollectiveCommunicationsSingleCollectivePortsMetric to protobuf object *otg.CollectiveCommunicationsSingleCollectivePortsMetric
	// and doesn't set defaults
	msg() *otg.CollectiveCommunicationsSingleCollectivePortsMetric
	// setMsg unmarshals CollectiveCommunicationsSingleCollectivePortsMetric from protobuf object *otg.CollectiveCommunicationsSingleCollectivePortsMetric
	// and doesn't set defaults
	setMsg(*otg.CollectiveCommunicationsSingleCollectivePortsMetric) CollectiveCommunicationsSingleCollectivePortsMetric
	// provides marshal interface
	Marshal() marshalCollectiveCommunicationsSingleCollectivePortsMetric
	// provides unmarshal interface
	Unmarshal() unMarshalCollectiveCommunicationsSingleCollectivePortsMetric
	// validate validates CollectiveCommunicationsSingleCollectivePortsMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (CollectiveCommunicationsSingleCollectivePortsMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	Name() string
	// SetName assigns string provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetName(value string) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasName checks if Name has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasName() bool
	// Location returns string, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	Location() string
	// SetLocation assigns string provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetLocation(value string) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasLocation checks if Location has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasLocation() bool
	// Ranks returns []uint32, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	Ranks() []uint32
	// SetRanks assigns []uint32 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetRanks(value []uint32) CollectiveCommunicationsSingleCollectivePortsMetric
	// Speed returns float32, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	Speed() float32
	// SetSpeed assigns float32 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetSpeed(value float32) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasSpeed checks if Speed has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasSpeed() bool
	// FramesTx returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	FramesTx() uint64
	// SetFramesTx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetFramesTx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasFramesTx checks if FramesTx has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasFramesTx() bool
	// FramesRx returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	FramesRx() uint64
	// SetFramesRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetFramesRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasFramesRx checks if FramesRx has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasFramesRx() bool
	// BytesTx returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	BytesTx() uint64
	// SetBytesTx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetBytesTx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasBytesTx checks if BytesTx has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasBytesTx() bool
	// BytesRx returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	BytesRx() uint64
	// SetBytesRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetBytesRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasBytesRx checks if BytesRx has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasBytesRx() bool
	// PauseFramesRx returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	PauseFramesRx() uint64
	// SetPauseFramesRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetPauseFramesRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasPauseFramesRx checks if PauseFramesRx has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasPauseFramesRx() bool
	// EcnCeRx returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	EcnCeRx() uint64
	// SetEcnCeRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetEcnCeRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasEcnCeRx checks if EcnCeRx has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasEcnCeRx() bool
	// CnpTx returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	CnpTx() uint64
	// SetCnpTx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetCnpTx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasCnpTx checks if CnpTx has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasCnpTx() bool
	// CnpRx returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	CnpRx() uint64
	// SetCnpRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetCnpRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasCnpRx checks if CnpRx has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasCnpRx() bool
	// CrcErrors returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	CrcErrors() uint64
	// SetCrcErrors assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetCrcErrors(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasCrcErrors checks if CrcErrors has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasCrcErrors() bool
	// RoceV2QpsConfigured returns uint32, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	RoceV2QpsConfigured() uint32
	// SetRoceV2QpsConfigured assigns uint32 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetRoceV2QpsConfigured(value uint32) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasRoceV2QpsConfigured checks if RoceV2QpsConfigured has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasRoceV2QpsConfigured() bool
	// RoceV2QpsReady returns uint32, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	RoceV2QpsReady() uint32
	// SetRoceV2QpsReady assigns uint32 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetRoceV2QpsReady(value uint32) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasRoceV2QpsReady checks if RoceV2QpsReady has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasRoceV2QpsReady() bool
	// RoceV2DataFramesTx returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	RoceV2DataFramesTx() uint64
	// SetRoceV2DataFramesTx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetRoceV2DataFramesTx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasRoceV2DataFramesTx checks if RoceV2DataFramesTx has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasRoceV2DataFramesTx() bool
	// RoceV2DataFramesRx returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	RoceV2DataFramesRx() uint64
	// SetRoceV2DataFramesRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetRoceV2DataFramesRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasRoceV2DataFramesRx checks if RoceV2DataFramesRx has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasRoceV2DataFramesRx() bool
	// RoceV2AckTx returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	RoceV2AckTx() uint64
	// SetRoceV2AckTx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetRoceV2AckTx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasRoceV2AckTx checks if RoceV2AckTx has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasRoceV2AckTx() bool
	// RoceV2AckRx returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	RoceV2AckRx() uint64
	// SetRoceV2AckRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetRoceV2AckRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasRoceV2AckRx checks if RoceV2AckRx has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasRoceV2AckRx() bool
	// RoceV2NackTx returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	RoceV2NackTx() uint64
	// SetRoceV2NackTx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetRoceV2NackTx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasRoceV2NackTx checks if RoceV2NackTx has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasRoceV2NackTx() bool
	// RoceV2NackRx returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	RoceV2NackRx() uint64
	// SetRoceV2NackRx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetRoceV2NackRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasRoceV2NackRx checks if RoceV2NackRx has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasRoceV2NackRx() bool
	// RoceV2FrameSequenceErrors returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	RoceV2FrameSequenceErrors() uint64
	// SetRoceV2FrameSequenceErrors assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetRoceV2FrameSequenceErrors(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasRoceV2FrameSequenceErrors checks if RoceV2FrameSequenceErrors has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasRoceV2FrameSequenceErrors() bool
	// FramesRetx returns uint64, set in CollectiveCommunicationsSingleCollectivePortsMetric.
	FramesRetx() uint64
	// SetFramesRetx assigns uint64 provided by user to CollectiveCommunicationsSingleCollectivePortsMetric
	SetFramesRetx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric
	// HasFramesRetx checks if FramesRetx has been set in CollectiveCommunicationsSingleCollectivePortsMetric
	HasFramesRetx() bool
}

// The port name.
//
// x-constraint:
// - /components/schemas/Port/properties/name
//
// Name returns a string
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) Name() string {

	return *obj.obj.Name

}

// The port name.
//
// x-constraint:
// - /components/schemas/Port/properties/name
//
// Name returns a string
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasName() bool {
	return obj.obj.Name != nil
}

// The port name.
//
// x-constraint:
// - /components/schemas/Port/properties/name
//
// SetName sets the string value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetName(value string) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.Name = &value
	return obj
}

// The port location.
// Location returns a string
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) Location() string {

	return *obj.obj.Location

}

// The port location.
// Location returns a string
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasLocation() bool {
	return obj.obj.Location != nil
}

// The port location.
// SetLocation sets the string value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetLocation(value string) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.Location = &value
	return obj
}

// IDs of the ranks associated with this port. A single physical test port can carry several ranks; the list is empty when the port carries none.
// Ranks returns a []uint32
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) Ranks() []uint32 {
	if obj.obj.Ranks == nil {
		obj.obj.Ranks = make([]uint32, 0)
	}
	return obj.obj.Ranks
}

// IDs of the ranks associated with this port. A single physical test port can carry several ranks; the list is empty when the port carries none.
// SetRanks sets the []uint32 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetRanks(value []uint32) CollectiveCommunicationsSingleCollectivePortsMetric {

	if obj.obj.Ranks == nil {
		obj.obj.Ranks = make([]uint32, 0)
	}
	obj.obj.Ranks = value

	return obj
}

// Physical link speed, in Gigabits/second.
// Speed returns a float32
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) Speed() float32 {

	return *obj.obj.Speed

}

// Physical link speed, in Gigabits/second.
// Speed returns a float32
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasSpeed() bool {
	return obj.obj.Speed != nil
}

// Physical link speed, in Gigabits/second.
// SetSpeed sets the float32 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetSpeed(value float32) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.Speed = &value
	return obj
}

// Total frames transmitted.
// FramesTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) FramesTx() uint64 {

	return *obj.obj.FramesTx

}

// Total frames transmitted.
// FramesTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasFramesTx() bool {
	return obj.obj.FramesTx != nil
}

// Total frames transmitted.
// SetFramesTx sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetFramesTx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.FramesTx = &value
	return obj
}

// Total frames received.
// FramesRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) FramesRx() uint64 {

	return *obj.obj.FramesRx

}

// Total frames received.
// FramesRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasFramesRx() bool {
	return obj.obj.FramesRx != nil
}

// Total frames received.
// SetFramesRx sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetFramesRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.FramesRx = &value
	return obj
}

// Total bytes transmitted.
// BytesTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) BytesTx() uint64 {

	return *obj.obj.BytesTx

}

// Total bytes transmitted.
// BytesTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasBytesTx() bool {
	return obj.obj.BytesTx != nil
}

// Total bytes transmitted.
// SetBytesTx sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetBytesTx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.BytesTx = &value
	return obj
}

// Total bytes received.
// BytesRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) BytesRx() uint64 {

	return *obj.obj.BytesRx

}

// Total bytes received.
// BytesRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasBytesRx() bool {
	return obj.obj.BytesRx != nil
}

// Total bytes received.
// SetBytesRx sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetBytesRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.BytesRx = &value
	return obj
}

// Priority Pause Frames received.
// PauseFramesRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) PauseFramesRx() uint64 {

	return *obj.obj.PauseFramesRx

}

// Priority Pause Frames received.
// PauseFramesRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasPauseFramesRx() bool {
	return obj.obj.PauseFramesRx != nil
}

// Priority Pause Frames received.
// SetPauseFramesRx sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetPauseFramesRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.PauseFramesRx = &value
	return obj
}

// Frames received with ECN congestion encountered (Explicit Congestion Notification - Congestion Experienced).
// EcnCeRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) EcnCeRx() uint64 {

	return *obj.obj.EcnCeRx

}

// Frames received with ECN congestion encountered (Explicit Congestion Notification - Congestion Experienced).
// EcnCeRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasEcnCeRx() bool {
	return obj.obj.EcnCeRx != nil
}

// Frames received with ECN congestion encountered (Explicit Congestion Notification - Congestion Experienced).
// SetEcnCeRx sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetEcnCeRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.EcnCeRx = &value
	return obj
}

// Congestion notification packets transmitted.
// CnpTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) CnpTx() uint64 {

	return *obj.obj.CnpTx

}

// Congestion notification packets transmitted.
// CnpTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasCnpTx() bool {
	return obj.obj.CnpTx != nil
}

// Congestion notification packets transmitted.
// SetCnpTx sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetCnpTx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.CnpTx = &value
	return obj
}

// Congestion notification packets received.
// CnpRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) CnpRx() uint64 {

	return *obj.obj.CnpRx

}

// Congestion notification packets received.
// CnpRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasCnpRx() bool {
	return obj.obj.CnpRx != nil
}

// Congestion notification packets received.
// SetCnpRx sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetCnpRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.CnpRx = &value
	return obj
}

// Number of CRC errors detected.
// CrcErrors returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) CrcErrors() uint64 {

	return *obj.obj.CrcErrors

}

// Number of CRC errors detected.
// CrcErrors returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasCrcErrors() bool {
	return obj.obj.CrcErrors != nil
}

// Number of CRC errors detected.
// SetCrcErrors sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetCrcErrors(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.CrcErrors = &value
	return obj
}

// RoCEv2 Queue Pairs configured.
// RoceV2QpsConfigured returns a uint32
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) RoceV2QpsConfigured() uint32 {

	return *obj.obj.RoceV2QpsConfigured

}

// RoCEv2 Queue Pairs configured.
// RoceV2QpsConfigured returns a uint32
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasRoceV2QpsConfigured() bool {
	return obj.obj.RoceV2QpsConfigured != nil
}

// RoCEv2 Queue Pairs configured.
// SetRoceV2QpsConfigured sets the uint32 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetRoceV2QpsConfigured(value uint32) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.RoceV2QpsConfigured = &value
	return obj
}

// RoCEv2 Queue Pairs ready.
// RoceV2QpsReady returns a uint32
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) RoceV2QpsReady() uint32 {

	return *obj.obj.RoceV2QpsReady

}

// RoCEv2 Queue Pairs ready.
// RoceV2QpsReady returns a uint32
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasRoceV2QpsReady() bool {
	return obj.obj.RoceV2QpsReady != nil
}

// RoCEv2 Queue Pairs ready.
// SetRoceV2QpsReady sets the uint32 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetRoceV2QpsReady(value uint32) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.RoceV2QpsReady = &value
	return obj
}

// RoCEv2 frames transmitted.
// RoceV2DataFramesTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) RoceV2DataFramesTx() uint64 {

	return *obj.obj.RoceV2DataFramesTx

}

// RoCEv2 frames transmitted.
// RoceV2DataFramesTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasRoceV2DataFramesTx() bool {
	return obj.obj.RoceV2DataFramesTx != nil
}

// RoCEv2 frames transmitted.
// SetRoceV2DataFramesTx sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetRoceV2DataFramesTx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.RoceV2DataFramesTx = &value
	return obj
}

// RoCEv2 frames received.
// RoceV2DataFramesRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) RoceV2DataFramesRx() uint64 {

	return *obj.obj.RoceV2DataFramesRx

}

// RoCEv2 frames received.
// RoceV2DataFramesRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasRoceV2DataFramesRx() bool {
	return obj.obj.RoceV2DataFramesRx != nil
}

// RoCEv2 frames received.
// SetRoceV2DataFramesRx sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetRoceV2DataFramesRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.RoceV2DataFramesRx = &value
	return obj
}

// RoCEv2 Acknowledgement frames transmitted.
// RoceV2AckTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) RoceV2AckTx() uint64 {

	return *obj.obj.RoceV2AckTx

}

// RoCEv2 Acknowledgement frames transmitted.
// RoceV2AckTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasRoceV2AckTx() bool {
	return obj.obj.RoceV2AckTx != nil
}

// RoCEv2 Acknowledgement frames transmitted.
// SetRoceV2AckTx sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetRoceV2AckTx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.RoceV2AckTx = &value
	return obj
}

// RoCEv2 Acknowledgement frames received.
// RoceV2AckRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) RoceV2AckRx() uint64 {

	return *obj.obj.RoceV2AckRx

}

// RoCEv2 Acknowledgement frames received.
// RoceV2AckRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasRoceV2AckRx() bool {
	return obj.obj.RoceV2AckRx != nil
}

// RoCEv2 Acknowledgement frames received.
// SetRoceV2AckRx sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetRoceV2AckRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.RoceV2AckRx = &value
	return obj
}

// RoCEv2 Negative Acknowledgement frames transmitted.
// RoceV2NackTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) RoceV2NackTx() uint64 {

	return *obj.obj.RoceV2NackTx

}

// RoCEv2 Negative Acknowledgement frames transmitted.
// RoceV2NackTx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasRoceV2NackTx() bool {
	return obj.obj.RoceV2NackTx != nil
}

// RoCEv2 Negative Acknowledgement frames transmitted.
// SetRoceV2NackTx sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetRoceV2NackTx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.RoceV2NackTx = &value
	return obj
}

// RoCEv2 Negative Acknowledgement frames received.
// RoceV2NackRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) RoceV2NackRx() uint64 {

	return *obj.obj.RoceV2NackRx

}

// RoCEv2 Negative Acknowledgement frames received.
// RoceV2NackRx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasRoceV2NackRx() bool {
	return obj.obj.RoceV2NackRx != nil
}

// RoCEv2 Negative Acknowledgement frames received.
// SetRoceV2NackRx sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetRoceV2NackRx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.RoceV2NackRx = &value
	return obj
}

// RoCEv2 Sequence Error Frames.
// RoceV2FrameSequenceErrors returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) RoceV2FrameSequenceErrors() uint64 {

	return *obj.obj.RoceV2FrameSequenceErrors

}

// RoCEv2 Sequence Error Frames.
// RoceV2FrameSequenceErrors returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasRoceV2FrameSequenceErrors() bool {
	return obj.obj.RoceV2FrameSequenceErrors != nil
}

// RoCEv2 Sequence Error Frames.
// SetRoceV2FrameSequenceErrors sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetRoceV2FrameSequenceErrors(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.RoceV2FrameSequenceErrors = &value
	return obj
}

// Frames Retransmitted count.
// FramesRetx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) FramesRetx() uint64 {

	return *obj.obj.FramesRetx

}

// Frames Retransmitted count.
// FramesRetx returns a uint64
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) HasFramesRetx() bool {
	return obj.obj.FramesRetx != nil
}

// Frames Retransmitted count.
// SetFramesRetx sets the uint64 value in the CollectiveCommunicationsSingleCollectivePortsMetric object
func (obj *collectiveCommunicationsSingleCollectivePortsMetric) SetFramesRetx(value uint64) CollectiveCommunicationsSingleCollectivePortsMetric {

	obj.obj.FramesRetx = &value
	return obj
}

func (obj *collectiveCommunicationsSingleCollectivePortsMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Speed != nil {

		if *obj.obj.Speed < 0 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("0 <= CollectiveCommunicationsSingleCollectivePortsMetric.Speed <= max(float32) but Got %f", *obj.obj.Speed))
		}

	}

}

func (obj *collectiveCommunicationsSingleCollectivePortsMetric) setDefault() {

}
