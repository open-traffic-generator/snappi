package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimMetric *****
type pimMetric struct {
	validation
	obj          *otg.PimMetric
	marshaller   marshalPimMetric
	unMarshaller unMarshalPimMetric
}

func NewPimMetric() PimMetric {
	obj := pimMetric{obj: &otg.PimMetric{}}
	obj.setDefault()
	return &obj
}

func (obj *pimMetric) msg() *otg.PimMetric {
	return obj.obj
}

func (obj *pimMetric) setMsg(msg *otg.PimMetric) PimMetric {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimMetric struct {
	obj *pimMetric
}

type marshalPimMetric interface {
	// ToProto marshals PimMetric to protobuf object *otg.PimMetric
	ToProto() (*otg.PimMetric, error)
	// ToPbText marshals PimMetric to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimMetric to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimMetric to JSON text
	ToJson() (string, error)
}

type unMarshalpimMetric struct {
	obj *pimMetric
}

type unMarshalPimMetric interface {
	// FromProto unmarshals PimMetric from protobuf object *otg.PimMetric
	FromProto(msg *otg.PimMetric) (PimMetric, error)
	// FromPbText unmarshals PimMetric from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimMetric from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimMetric from JSON text
	FromJson(value string) error
}

func (obj *pimMetric) Marshal() marshalPimMetric {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimMetric{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimMetric) Unmarshal() unMarshalPimMetric {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimMetric{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimMetric) ToProto() (*otg.PimMetric, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimMetric) FromProto(msg *otg.PimMetric) (PimMetric, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimMetric) ToPbText() (string, error) {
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

func (m *unMarshalpimMetric) FromPbText(value string) error {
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

func (m *marshalpimMetric) ToYaml() (string, error) {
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

func (m *unMarshalpimMetric) FromYaml(value string) error {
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

func (m *marshalpimMetric) ToJson() (string, error) {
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

func (m *unMarshalpimMetric) FromJson(value string) error {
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

func (obj *pimMetric) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimMetric) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimMetric) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimMetric) Clone() (PimMetric, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimMetric()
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

// PimMetric is pIM per interface statistics information. A counter that is not reported by the implementation is absent.
type PimMetric interface {
	Validation
	// msg marshals PimMetric to protobuf object *otg.PimMetric
	// and doesn't set defaults
	msg() *otg.PimMetric
	// setMsg unmarshals PimMetric from protobuf object *otg.PimMetric
	// and doesn't set defaults
	setMsg(*otg.PimMetric) PimMetric
	// provides marshal interface
	Marshal() marshalPimMetric
	// provides unmarshal interface
	Unmarshal() unMarshalPimMetric
	// validate validates PimMetric
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimMetric, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Name returns string, set in PimMetric.
	Name() string
	// SetName assigns string provided by user to PimMetric
	SetName(value string) PimMetric
	// HasName checks if Name has been set in PimMetric
	HasName() bool
	// NeighborsUp returns uint64, set in PimMetric.
	NeighborsUp() uint64
	// SetNeighborsUp assigns uint64 provided by user to PimMetric
	SetNeighborsUp(value uint64) PimMetric
	// HasNeighborsUp checks if NeighborsUp has been set in PimMetric
	HasNeighborsUp() bool
	// NeighborsFlap returns uint64, set in PimMetric.
	NeighborsFlap() uint64
	// SetNeighborsFlap assigns uint64 provided by user to PimMetric
	SetNeighborsFlap(value uint64) PimMetric
	// HasNeighborsFlap checks if NeighborsFlap has been set in PimMetric
	HasNeighborsFlap() bool
	// HellosSent returns uint64, set in PimMetric.
	HellosSent() uint64
	// SetHellosSent assigns uint64 provided by user to PimMetric
	SetHellosSent(value uint64) PimMetric
	// HasHellosSent checks if HellosSent has been set in PimMetric
	HasHellosSent() bool
	// HellosReceived returns uint64, set in PimMetric.
	HellosReceived() uint64
	// SetHellosReceived assigns uint64 provided by user to PimMetric
	SetHellosReceived(value uint64) PimMetric
	// HasHellosReceived checks if HellosReceived has been set in PimMetric
	HasHellosReceived() bool
	// RegistersSent returns uint64, set in PimMetric.
	RegistersSent() uint64
	// SetRegistersSent assigns uint64 provided by user to PimMetric
	SetRegistersSent(value uint64) PimMetric
	// HasRegistersSent checks if RegistersSent has been set in PimMetric
	HasRegistersSent() bool
	// RegistersReceived returns uint64, set in PimMetric.
	RegistersReceived() uint64
	// SetRegistersReceived assigns uint64 provided by user to PimMetric
	SetRegistersReceived(value uint64) PimMetric
	// HasRegistersReceived checks if RegistersReceived has been set in PimMetric
	HasRegistersReceived() bool
	// NullRegistersSent returns uint64, set in PimMetric.
	NullRegistersSent() uint64
	// SetNullRegistersSent assigns uint64 provided by user to PimMetric
	SetNullRegistersSent(value uint64) PimMetric
	// HasNullRegistersSent checks if NullRegistersSent has been set in PimMetric
	HasNullRegistersSent() bool
	// NullRegistersReceived returns uint64, set in PimMetric.
	NullRegistersReceived() uint64
	// SetNullRegistersReceived assigns uint64 provided by user to PimMetric
	SetNullRegistersReceived(value uint64) PimMetric
	// HasNullRegistersReceived checks if NullRegistersReceived has been set in PimMetric
	HasNullRegistersReceived() bool
	// RegisterStopsSent returns uint64, set in PimMetric.
	RegisterStopsSent() uint64
	// SetRegisterStopsSent assigns uint64 provided by user to PimMetric
	SetRegisterStopsSent(value uint64) PimMetric
	// HasRegisterStopsSent checks if RegisterStopsSent has been set in PimMetric
	HasRegisterStopsSent() bool
	// RegisterStopsReceived returns uint64, set in PimMetric.
	RegisterStopsReceived() uint64
	// SetRegisterStopsReceived assigns uint64 provided by user to PimMetric
	SetRegisterStopsReceived(value uint64) PimMetric
	// HasRegisterStopsReceived checks if RegisterStopsReceived has been set in PimMetric
	HasRegisterStopsReceived() bool
	// JoinsStarGSent returns uint64, set in PimMetric.
	JoinsStarGSent() uint64
	// SetJoinsStarGSent assigns uint64 provided by user to PimMetric
	SetJoinsStarGSent(value uint64) PimMetric
	// HasJoinsStarGSent checks if JoinsStarGSent has been set in PimMetric
	HasJoinsStarGSent() bool
	// JoinsStarGReceived returns uint64, set in PimMetric.
	JoinsStarGReceived() uint64
	// SetJoinsStarGReceived assigns uint64 provided by user to PimMetric
	SetJoinsStarGReceived(value uint64) PimMetric
	// HasJoinsStarGReceived checks if JoinsStarGReceived has been set in PimMetric
	HasJoinsStarGReceived() bool
	// PrunesStarGSent returns uint64, set in PimMetric.
	PrunesStarGSent() uint64
	// SetPrunesStarGSent assigns uint64 provided by user to PimMetric
	SetPrunesStarGSent(value uint64) PimMetric
	// HasPrunesStarGSent checks if PrunesStarGSent has been set in PimMetric
	HasPrunesStarGSent() bool
	// PrunesStarGReceived returns uint64, set in PimMetric.
	PrunesStarGReceived() uint64
	// SetPrunesStarGReceived assigns uint64 provided by user to PimMetric
	SetPrunesStarGReceived(value uint64) PimMetric
	// HasPrunesStarGReceived checks if PrunesStarGReceived has been set in PimMetric
	HasPrunesStarGReceived() bool
	// JoinsSourceGroupSent returns uint64, set in PimMetric.
	JoinsSourceGroupSent() uint64
	// SetJoinsSourceGroupSent assigns uint64 provided by user to PimMetric
	SetJoinsSourceGroupSent(value uint64) PimMetric
	// HasJoinsSourceGroupSent checks if JoinsSourceGroupSent has been set in PimMetric
	HasJoinsSourceGroupSent() bool
	// JoinsSourceGroupReceived returns uint64, set in PimMetric.
	JoinsSourceGroupReceived() uint64
	// SetJoinsSourceGroupReceived assigns uint64 provided by user to PimMetric
	SetJoinsSourceGroupReceived(value uint64) PimMetric
	// HasJoinsSourceGroupReceived checks if JoinsSourceGroupReceived has been set in PimMetric
	HasJoinsSourceGroupReceived() bool
	// PrunesSourceGroupSent returns uint64, set in PimMetric.
	PrunesSourceGroupSent() uint64
	// SetPrunesSourceGroupSent assigns uint64 provided by user to PimMetric
	SetPrunesSourceGroupSent(value uint64) PimMetric
	// HasPrunesSourceGroupSent checks if PrunesSourceGroupSent has been set in PimMetric
	HasPrunesSourceGroupSent() bool
	// PrunesSourceGroupReceived returns uint64, set in PimMetric.
	PrunesSourceGroupReceived() uint64
	// SetPrunesSourceGroupReceived assigns uint64 provided by user to PimMetric
	SetPrunesSourceGroupReceived(value uint64) PimMetric
	// HasPrunesSourceGroupReceived checks if PrunesSourceGroupReceived has been set in PimMetric
	HasPrunesSourceGroupReceived() bool
	// JoinsSourceGroupRptSent returns uint64, set in PimMetric.
	JoinsSourceGroupRptSent() uint64
	// SetJoinsSourceGroupRptSent assigns uint64 provided by user to PimMetric
	SetJoinsSourceGroupRptSent(value uint64) PimMetric
	// HasJoinsSourceGroupRptSent checks if JoinsSourceGroupRptSent has been set in PimMetric
	HasJoinsSourceGroupRptSent() bool
	// JoinsSourceGroupRptReceived returns uint64, set in PimMetric.
	JoinsSourceGroupRptReceived() uint64
	// SetJoinsSourceGroupRptReceived assigns uint64 provided by user to PimMetric
	SetJoinsSourceGroupRptReceived(value uint64) PimMetric
	// HasJoinsSourceGroupRptReceived checks if JoinsSourceGroupRptReceived has been set in PimMetric
	HasJoinsSourceGroupRptReceived() bool
	// PrunesSourceGroupRptSent returns uint64, set in PimMetric.
	PrunesSourceGroupRptSent() uint64
	// SetPrunesSourceGroupRptSent assigns uint64 provided by user to PimMetric
	SetPrunesSourceGroupRptSent(value uint64) PimMetric
	// HasPrunesSourceGroupRptSent checks if PrunesSourceGroupRptSent has been set in PimMetric
	HasPrunesSourceGroupRptSent() bool
	// PrunesSourceGroupRptReceived returns uint64, set in PimMetric.
	PrunesSourceGroupRptReceived() uint64
	// SetPrunesSourceGroupRptReceived assigns uint64 provided by user to PimMetric
	SetPrunesSourceGroupRptReceived(value uint64) PimMetric
	// HasPrunesSourceGroupRptReceived checks if PrunesSourceGroupRptReceived has been set in PimMetric
	HasPrunesSourceGroupRptReceived() bool
	// BootstrapMessagesSent returns uint64, set in PimMetric.
	BootstrapMessagesSent() uint64
	// SetBootstrapMessagesSent assigns uint64 provided by user to PimMetric
	SetBootstrapMessagesSent(value uint64) PimMetric
	// HasBootstrapMessagesSent checks if BootstrapMessagesSent has been set in PimMetric
	HasBootstrapMessagesSent() bool
	// BootstrapMessagesReceived returns uint64, set in PimMetric.
	BootstrapMessagesReceived() uint64
	// SetBootstrapMessagesReceived assigns uint64 provided by user to PimMetric
	SetBootstrapMessagesReceived(value uint64) PimMetric
	// HasBootstrapMessagesReceived checks if BootstrapMessagesReceived has been set in PimMetric
	HasBootstrapMessagesReceived() bool
	// CandidateRpAdvertisementsSent returns uint64, set in PimMetric.
	CandidateRpAdvertisementsSent() uint64
	// SetCandidateRpAdvertisementsSent assigns uint64 provided by user to PimMetric
	SetCandidateRpAdvertisementsSent(value uint64) PimMetric
	// HasCandidateRpAdvertisementsSent checks if CandidateRpAdvertisementsSent has been set in PimMetric
	HasCandidateRpAdvertisementsSent() bool
	// CandidateRpAdvertisementsReceived returns uint64, set in PimMetric.
	CandidateRpAdvertisementsReceived() uint64
	// SetCandidateRpAdvertisementsReceived assigns uint64 provided by user to PimMetric
	SetCandidateRpAdvertisementsReceived(value uint64) PimMetric
	// HasCandidateRpAdvertisementsReceived checks if CandidateRpAdvertisementsReceived has been set in PimMetric
	HasCandidateRpAdvertisementsReceived() bool
	// CandidateRpWithdrawalsSent returns uint64, set in PimMetric.
	CandidateRpWithdrawalsSent() uint64
	// SetCandidateRpWithdrawalsSent assigns uint64 provided by user to PimMetric
	SetCandidateRpWithdrawalsSent(value uint64) PimMetric
	// HasCandidateRpWithdrawalsSent checks if CandidateRpWithdrawalsSent has been set in PimMetric
	HasCandidateRpWithdrawalsSent() bool
	// CandidateRpWithdrawalsReceived returns uint64, set in PimMetric.
	CandidateRpWithdrawalsReceived() uint64
	// SetCandidateRpWithdrawalsReceived assigns uint64 provided by user to PimMetric
	SetCandidateRpWithdrawalsReceived(value uint64) PimMetric
	// HasCandidateRpWithdrawalsReceived checks if CandidateRpWithdrawalsReceived has been set in PimMetric
	HasCandidateRpWithdrawalsReceived() bool
	// DfOffersSent returns uint64, set in PimMetric.
	DfOffersSent() uint64
	// SetDfOffersSent assigns uint64 provided by user to PimMetric
	SetDfOffersSent(value uint64) PimMetric
	// HasDfOffersSent checks if DfOffersSent has been set in PimMetric
	HasDfOffersSent() bool
	// DfOffersReceived returns uint64, set in PimMetric.
	DfOffersReceived() uint64
	// SetDfOffersReceived assigns uint64 provided by user to PimMetric
	SetDfOffersReceived(value uint64) PimMetric
	// HasDfOffersReceived checks if DfOffersReceived has been set in PimMetric
	HasDfOffersReceived() bool
	// DfWinnersSent returns uint64, set in PimMetric.
	DfWinnersSent() uint64
	// SetDfWinnersSent assigns uint64 provided by user to PimMetric
	SetDfWinnersSent(value uint64) PimMetric
	// HasDfWinnersSent checks if DfWinnersSent has been set in PimMetric
	HasDfWinnersSent() bool
	// DfWinnersReceived returns uint64, set in PimMetric.
	DfWinnersReceived() uint64
	// SetDfWinnersReceived assigns uint64 provided by user to PimMetric
	SetDfWinnersReceived(value uint64) PimMetric
	// HasDfWinnersReceived checks if DfWinnersReceived has been set in PimMetric
	HasDfWinnersReceived() bool
	// DfPassesSent returns uint64, set in PimMetric.
	DfPassesSent() uint64
	// SetDfPassesSent assigns uint64 provided by user to PimMetric
	SetDfPassesSent(value uint64) PimMetric
	// HasDfPassesSent checks if DfPassesSent has been set in PimMetric
	HasDfPassesSent() bool
	// DfPassesReceived returns uint64, set in PimMetric.
	DfPassesReceived() uint64
	// SetDfPassesReceived assigns uint64 provided by user to PimMetric
	SetDfPassesReceived(value uint64) PimMetric
	// HasDfPassesReceived checks if DfPassesReceived has been set in PimMetric
	HasDfPassesReceived() bool
	// DfBackoffsSent returns uint64, set in PimMetric.
	DfBackoffsSent() uint64
	// SetDfBackoffsSent assigns uint64 provided by user to PimMetric
	SetDfBackoffsSent(value uint64) PimMetric
	// HasDfBackoffsSent checks if DfBackoffsSent has been set in PimMetric
	HasDfBackoffsSent() bool
	// DfBackoffsReceived returns uint64, set in PimMetric.
	DfBackoffsReceived() uint64
	// SetDfBackoffsReceived assigns uint64 provided by user to PimMetric
	SetDfBackoffsReceived(value uint64) PimMetric
	// HasDfBackoffsReceived checks if DfBackoffsReceived has been set in PimMetric
	HasDfBackoffsReceived() bool
}

// The name of a configured PIM interface.
// Name returns a string
func (obj *pimMetric) Name() string {

	return *obj.obj.Name

}

// The name of a configured PIM interface.
// Name returns a string
func (obj *pimMetric) HasName() bool {
	return obj.obj.Name != nil
}

// The name of a configured PIM interface.
// SetName sets the string value in the PimMetric object
func (obj *pimMetric) SetName(value string) PimMetric {

	obj.obj.Name = &value
	return obj
}

// The number of PIM neighbors of this interface with a live adjacency, that is neighbors whose Hello was received and whose Holdtime has not expired (RFC 7761 Section 4.3.1).
// NeighborsUp returns a uint64
func (obj *pimMetric) NeighborsUp() uint64 {

	return *obj.obj.NeighborsUp

}

// The number of PIM neighbors of this interface with a live adjacency, that is neighbors whose Hello was received and whose Holdtime has not expired (RFC 7761 Section 4.3.1).
// NeighborsUp returns a uint64
func (obj *pimMetric) HasNeighborsUp() bool {
	return obj.obj.NeighborsUp != nil
}

// The number of PIM neighbors of this interface with a live adjacency, that is neighbors whose Hello was received and whose Holdtime has not expired (RFC 7761 Section 4.3.1).
// SetNeighborsUp sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetNeighborsUp(value uint64) PimMetric {

	obj.obj.NeighborsUp = &value
	return obj
}

// The number of times a PIM neighbor adjacency of this interface was lost after it was up.
// NeighborsFlap returns a uint64
func (obj *pimMetric) NeighborsFlap() uint64 {

	return *obj.obj.NeighborsFlap

}

// The number of times a PIM neighbor adjacency of this interface was lost after it was up.
// NeighborsFlap returns a uint64
func (obj *pimMetric) HasNeighborsFlap() bool {
	return obj.obj.NeighborsFlap != nil
}

// The number of times a PIM neighbor adjacency of this interface was lost after it was up.
// SetNeighborsFlap sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetNeighborsFlap(value uint64) PimMetric {

	obj.obj.NeighborsFlap = &value
	return obj
}

// The number of Hello messages sent (RFC 7761 Section 4.3.1).
// HellosSent returns a uint64
func (obj *pimMetric) HellosSent() uint64 {

	return *obj.obj.HellosSent

}

// The number of Hello messages sent (RFC 7761 Section 4.3.1).
// HellosSent returns a uint64
func (obj *pimMetric) HasHellosSent() bool {
	return obj.obj.HellosSent != nil
}

// The number of Hello messages sent (RFC 7761 Section 4.3.1).
// SetHellosSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetHellosSent(value uint64) PimMetric {

	obj.obj.HellosSent = &value
	return obj
}

// The number of Hello messages received (RFC 7761 Section 4.3.1).
// HellosReceived returns a uint64
func (obj *pimMetric) HellosReceived() uint64 {

	return *obj.obj.HellosReceived

}

// The number of Hello messages received (RFC 7761 Section 4.3.1).
// HellosReceived returns a uint64
func (obj *pimMetric) HasHellosReceived() bool {
	return obj.obj.HellosReceived != nil
}

// The number of Hello messages received (RFC 7761 Section 4.3.1).
// SetHellosReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetHellosReceived(value uint64) PimMetric {

	obj.obj.HellosReceived = &value
	return obj
}

// The number of Register messages sent (RFC 7761 Section 4.9.3).
// RegistersSent returns a uint64
func (obj *pimMetric) RegistersSent() uint64 {

	return *obj.obj.RegistersSent

}

// The number of Register messages sent (RFC 7761 Section 4.9.3).
// RegistersSent returns a uint64
func (obj *pimMetric) HasRegistersSent() bool {
	return obj.obj.RegistersSent != nil
}

// The number of Register messages sent (RFC 7761 Section 4.9.3).
// SetRegistersSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetRegistersSent(value uint64) PimMetric {

	obj.obj.RegistersSent = &value
	return obj
}

// The number of Register messages received (RFC 7761 Section 4.9.3).
// RegistersReceived returns a uint64
func (obj *pimMetric) RegistersReceived() uint64 {

	return *obj.obj.RegistersReceived

}

// The number of Register messages received (RFC 7761 Section 4.9.3).
// RegistersReceived returns a uint64
func (obj *pimMetric) HasRegistersReceived() bool {
	return obj.obj.RegistersReceived != nil
}

// The number of Register messages received (RFC 7761 Section 4.9.3).
// SetRegistersReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetRegistersReceived(value uint64) PimMetric {

	obj.obj.RegistersReceived = &value
	return obj
}

// The number of Null-Register (Register with the Null- Register bit set) messages sent (RFC 7761 Section 4.9.3).
// NullRegistersSent returns a uint64
func (obj *pimMetric) NullRegistersSent() uint64 {

	return *obj.obj.NullRegistersSent

}

// The number of Null-Register (Register with the Null- Register bit set) messages sent (RFC 7761 Section 4.9.3).
// NullRegistersSent returns a uint64
func (obj *pimMetric) HasNullRegistersSent() bool {
	return obj.obj.NullRegistersSent != nil
}

// The number of Null-Register (Register with the Null- Register bit set) messages sent (RFC 7761 Section 4.9.3).
// SetNullRegistersSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetNullRegistersSent(value uint64) PimMetric {

	obj.obj.NullRegistersSent = &value
	return obj
}

// The number of Null-Register (Register with the Null- Register bit set) messages received (RFC 7761 Section 4.9.3).
// NullRegistersReceived returns a uint64
func (obj *pimMetric) NullRegistersReceived() uint64 {

	return *obj.obj.NullRegistersReceived

}

// The number of Null-Register (Register with the Null- Register bit set) messages received (RFC 7761 Section 4.9.3).
// NullRegistersReceived returns a uint64
func (obj *pimMetric) HasNullRegistersReceived() bool {
	return obj.obj.NullRegistersReceived != nil
}

// The number of Null-Register (Register with the Null- Register bit set) messages received (RFC 7761 Section 4.9.3).
// SetNullRegistersReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetNullRegistersReceived(value uint64) PimMetric {

	obj.obj.NullRegistersReceived = &value
	return obj
}

// The number of Register-Stop messages sent (RFC 7761 Section 4.9.4).
// RegisterStopsSent returns a uint64
func (obj *pimMetric) RegisterStopsSent() uint64 {

	return *obj.obj.RegisterStopsSent

}

// The number of Register-Stop messages sent (RFC 7761 Section 4.9.4).
// RegisterStopsSent returns a uint64
func (obj *pimMetric) HasRegisterStopsSent() bool {
	return obj.obj.RegisterStopsSent != nil
}

// The number of Register-Stop messages sent (RFC 7761 Section 4.9.4).
// SetRegisterStopsSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetRegisterStopsSent(value uint64) PimMetric {

	obj.obj.RegisterStopsSent = &value
	return obj
}

// The number of Register-Stop messages received (RFC 7761 Section 4.9.4).
// RegisterStopsReceived returns a uint64
func (obj *pimMetric) RegisterStopsReceived() uint64 {

	return *obj.obj.RegisterStopsReceived

}

// The number of Register-Stop messages received (RFC 7761 Section 4.9.4).
// RegisterStopsReceived returns a uint64
func (obj *pimMetric) HasRegisterStopsReceived() bool {
	return obj.obj.RegisterStopsReceived != nil
}

// The number of Register-Stop messages received (RFC 7761 Section 4.9.4).
// SetRegisterStopsReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetRegisterStopsReceived(value uint64) PimMetric {

	obj.obj.RegisterStopsReceived = &value
	return obj
}

// The number of Join(*,G) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// JoinsStarGSent returns a uint64
func (obj *pimMetric) JoinsStarGSent() uint64 {

	return *obj.obj.JoinsStarGSent

}

// The number of Join(*,G) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// JoinsStarGSent returns a uint64
func (obj *pimMetric) HasJoinsStarGSent() bool {
	return obj.obj.JoinsStarGSent != nil
}

// The number of Join(*,G) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// SetJoinsStarGSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetJoinsStarGSent(value uint64) PimMetric {

	obj.obj.JoinsStarGSent = &value
	return obj
}

// The number of Join(*,G) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// JoinsStarGReceived returns a uint64
func (obj *pimMetric) JoinsStarGReceived() uint64 {

	return *obj.obj.JoinsStarGReceived

}

// The number of Join(*,G) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// JoinsStarGReceived returns a uint64
func (obj *pimMetric) HasJoinsStarGReceived() bool {
	return obj.obj.JoinsStarGReceived != nil
}

// The number of Join(*,G) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// SetJoinsStarGReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetJoinsStarGReceived(value uint64) PimMetric {

	obj.obj.JoinsStarGReceived = &value
	return obj
}

// The number of Prune(*,G) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// PrunesStarGSent returns a uint64
func (obj *pimMetric) PrunesStarGSent() uint64 {

	return *obj.obj.PrunesStarGSent

}

// The number of Prune(*,G) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// PrunesStarGSent returns a uint64
func (obj *pimMetric) HasPrunesStarGSent() bool {
	return obj.obj.PrunesStarGSent != nil
}

// The number of Prune(*,G) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// SetPrunesStarGSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetPrunesStarGSent(value uint64) PimMetric {

	obj.obj.PrunesStarGSent = &value
	return obj
}

// The number of Prune(*,G) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// PrunesStarGReceived returns a uint64
func (obj *pimMetric) PrunesStarGReceived() uint64 {

	return *obj.obj.PrunesStarGReceived

}

// The number of Prune(*,G) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// PrunesStarGReceived returns a uint64
func (obj *pimMetric) HasPrunesStarGReceived() bool {
	return obj.obj.PrunesStarGReceived != nil
}

// The number of Prune(*,G) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// SetPrunesStarGReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetPrunesStarGReceived(value uint64) PimMetric {

	obj.obj.PrunesStarGReceived = &value
	return obj
}

// The number of Join(S,G) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// JoinsSourceGroupSent returns a uint64
func (obj *pimMetric) JoinsSourceGroupSent() uint64 {

	return *obj.obj.JoinsSourceGroupSent

}

// The number of Join(S,G) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// JoinsSourceGroupSent returns a uint64
func (obj *pimMetric) HasJoinsSourceGroupSent() bool {
	return obj.obj.JoinsSourceGroupSent != nil
}

// The number of Join(S,G) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// SetJoinsSourceGroupSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetJoinsSourceGroupSent(value uint64) PimMetric {

	obj.obj.JoinsSourceGroupSent = &value
	return obj
}

// The number of Join(S,G) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// JoinsSourceGroupReceived returns a uint64
func (obj *pimMetric) JoinsSourceGroupReceived() uint64 {

	return *obj.obj.JoinsSourceGroupReceived

}

// The number of Join(S,G) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// JoinsSourceGroupReceived returns a uint64
func (obj *pimMetric) HasJoinsSourceGroupReceived() bool {
	return obj.obj.JoinsSourceGroupReceived != nil
}

// The number of Join(S,G) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// SetJoinsSourceGroupReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetJoinsSourceGroupReceived(value uint64) PimMetric {

	obj.obj.JoinsSourceGroupReceived = &value
	return obj
}

// The number of Prune(S,G) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// PrunesSourceGroupSent returns a uint64
func (obj *pimMetric) PrunesSourceGroupSent() uint64 {

	return *obj.obj.PrunesSourceGroupSent

}

// The number of Prune(S,G) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// PrunesSourceGroupSent returns a uint64
func (obj *pimMetric) HasPrunesSourceGroupSent() bool {
	return obj.obj.PrunesSourceGroupSent != nil
}

// The number of Prune(S,G) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// SetPrunesSourceGroupSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetPrunesSourceGroupSent(value uint64) PimMetric {

	obj.obj.PrunesSourceGroupSent = &value
	return obj
}

// The number of Prune(S,G) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// PrunesSourceGroupReceived returns a uint64
func (obj *pimMetric) PrunesSourceGroupReceived() uint64 {

	return *obj.obj.PrunesSourceGroupReceived

}

// The number of Prune(S,G) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// PrunesSourceGroupReceived returns a uint64
func (obj *pimMetric) HasPrunesSourceGroupReceived() bool {
	return obj.obj.PrunesSourceGroupReceived != nil
}

// The number of Prune(S,G) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// SetPrunesSourceGroupReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetPrunesSourceGroupReceived(value uint64) PimMetric {

	obj.obj.PrunesSourceGroupReceived = &value
	return obj
}

// The number of Join(S,G,rpt) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// JoinsSourceGroupRptSent returns a uint64
func (obj *pimMetric) JoinsSourceGroupRptSent() uint64 {

	return *obj.obj.JoinsSourceGroupRptSent

}

// The number of Join(S,G,rpt) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// JoinsSourceGroupRptSent returns a uint64
func (obj *pimMetric) HasJoinsSourceGroupRptSent() bool {
	return obj.obj.JoinsSourceGroupRptSent != nil
}

// The number of Join(S,G,rpt) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// SetJoinsSourceGroupRptSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetJoinsSourceGroupRptSent(value uint64) PimMetric {

	obj.obj.JoinsSourceGroupRptSent = &value
	return obj
}

// The number of Join(S,G,rpt) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// JoinsSourceGroupRptReceived returns a uint64
func (obj *pimMetric) JoinsSourceGroupRptReceived() uint64 {

	return *obj.obj.JoinsSourceGroupRptReceived

}

// The number of Join(S,G,rpt) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// JoinsSourceGroupRptReceived returns a uint64
func (obj *pimMetric) HasJoinsSourceGroupRptReceived() bool {
	return obj.obj.JoinsSourceGroupRptReceived != nil
}

// The number of Join(S,G,rpt) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// SetJoinsSourceGroupRptReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetJoinsSourceGroupRptReceived(value uint64) PimMetric {

	obj.obj.JoinsSourceGroupRptReceived = &value
	return obj
}

// The number of Prune(S,G,rpt) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// PrunesSourceGroupRptSent returns a uint64
func (obj *pimMetric) PrunesSourceGroupRptSent() uint64 {

	return *obj.obj.PrunesSourceGroupRptSent

}

// The number of Prune(S,G,rpt) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// PrunesSourceGroupRptSent returns a uint64
func (obj *pimMetric) HasPrunesSourceGroupRptSent() bool {
	return obj.obj.PrunesSourceGroupRptSent != nil
}

// The number of Prune(S,G,rpt) group entries in Join/Prune messages sent (RFC 7761 Section 4.9.5).
// SetPrunesSourceGroupRptSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetPrunesSourceGroupRptSent(value uint64) PimMetric {

	obj.obj.PrunesSourceGroupRptSent = &value
	return obj
}

// The number of Prune(S,G,rpt) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// PrunesSourceGroupRptReceived returns a uint64
func (obj *pimMetric) PrunesSourceGroupRptReceived() uint64 {

	return *obj.obj.PrunesSourceGroupRptReceived

}

// The number of Prune(S,G,rpt) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// PrunesSourceGroupRptReceived returns a uint64
func (obj *pimMetric) HasPrunesSourceGroupRptReceived() bool {
	return obj.obj.PrunesSourceGroupRptReceived != nil
}

// The number of Prune(S,G,rpt) group entries in Join/Prune messages received (RFC 7761 Section 4.9.5).
// SetPrunesSourceGroupRptReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetPrunesSourceGroupRptReceived(value uint64) PimMetric {

	obj.obj.PrunesSourceGroupRptReceived = &value
	return obj
}

// The number of Bootstrap messages sent (RFC 5059 Section 4.1).
// BootstrapMessagesSent returns a uint64
func (obj *pimMetric) BootstrapMessagesSent() uint64 {

	return *obj.obj.BootstrapMessagesSent

}

// The number of Bootstrap messages sent (RFC 5059 Section 4.1).
// BootstrapMessagesSent returns a uint64
func (obj *pimMetric) HasBootstrapMessagesSent() bool {
	return obj.obj.BootstrapMessagesSent != nil
}

// The number of Bootstrap messages sent (RFC 5059 Section 4.1).
// SetBootstrapMessagesSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetBootstrapMessagesSent(value uint64) PimMetric {

	obj.obj.BootstrapMessagesSent = &value
	return obj
}

// The number of Bootstrap messages received (RFC 5059 Section 4.1).
// BootstrapMessagesReceived returns a uint64
func (obj *pimMetric) BootstrapMessagesReceived() uint64 {

	return *obj.obj.BootstrapMessagesReceived

}

// The number of Bootstrap messages received (RFC 5059 Section 4.1).
// BootstrapMessagesReceived returns a uint64
func (obj *pimMetric) HasBootstrapMessagesReceived() bool {
	return obj.obj.BootstrapMessagesReceived != nil
}

// The number of Bootstrap messages received (RFC 5059 Section 4.1).
// SetBootstrapMessagesReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetBootstrapMessagesReceived(value uint64) PimMetric {

	obj.obj.BootstrapMessagesReceived = &value
	return obj
}

// The number of Candidate-RP-Advertisement with a non-zero Holdtime messages sent (RFC 5059 Section 4.2).
// CandidateRpAdvertisementsSent returns a uint64
func (obj *pimMetric) CandidateRpAdvertisementsSent() uint64 {

	return *obj.obj.CandidateRpAdvertisementsSent

}

// The number of Candidate-RP-Advertisement with a non-zero Holdtime messages sent (RFC 5059 Section 4.2).
// CandidateRpAdvertisementsSent returns a uint64
func (obj *pimMetric) HasCandidateRpAdvertisementsSent() bool {
	return obj.obj.CandidateRpAdvertisementsSent != nil
}

// The number of Candidate-RP-Advertisement with a non-zero Holdtime messages sent (RFC 5059 Section 4.2).
// SetCandidateRpAdvertisementsSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetCandidateRpAdvertisementsSent(value uint64) PimMetric {

	obj.obj.CandidateRpAdvertisementsSent = &value
	return obj
}

// The number of Candidate-RP-Advertisement with a non-zero Holdtime messages received (RFC 5059 Section 4.2).
// CandidateRpAdvertisementsReceived returns a uint64
func (obj *pimMetric) CandidateRpAdvertisementsReceived() uint64 {

	return *obj.obj.CandidateRpAdvertisementsReceived

}

// The number of Candidate-RP-Advertisement with a non-zero Holdtime messages received (RFC 5059 Section 4.2).
// CandidateRpAdvertisementsReceived returns a uint64
func (obj *pimMetric) HasCandidateRpAdvertisementsReceived() bool {
	return obj.obj.CandidateRpAdvertisementsReceived != nil
}

// The number of Candidate-RP-Advertisement with a non-zero Holdtime messages received (RFC 5059 Section 4.2).
// SetCandidateRpAdvertisementsReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetCandidateRpAdvertisementsReceived(value uint64) PimMetric {

	obj.obj.CandidateRpAdvertisementsReceived = &value
	return obj
}

// The number of Candidate-RP-Advertisement with Holdtime 0 messages sent (RFC 5059 Section 3.2).
// CandidateRpWithdrawalsSent returns a uint64
func (obj *pimMetric) CandidateRpWithdrawalsSent() uint64 {

	return *obj.obj.CandidateRpWithdrawalsSent

}

// The number of Candidate-RP-Advertisement with Holdtime 0 messages sent (RFC 5059 Section 3.2).
// CandidateRpWithdrawalsSent returns a uint64
func (obj *pimMetric) HasCandidateRpWithdrawalsSent() bool {
	return obj.obj.CandidateRpWithdrawalsSent != nil
}

// The number of Candidate-RP-Advertisement with Holdtime 0 messages sent (RFC 5059 Section 3.2).
// SetCandidateRpWithdrawalsSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetCandidateRpWithdrawalsSent(value uint64) PimMetric {

	obj.obj.CandidateRpWithdrawalsSent = &value
	return obj
}

// The number of Candidate-RP-Advertisement with Holdtime 0 messages received (RFC 5059 Section 3.2).
// CandidateRpWithdrawalsReceived returns a uint64
func (obj *pimMetric) CandidateRpWithdrawalsReceived() uint64 {

	return *obj.obj.CandidateRpWithdrawalsReceived

}

// The number of Candidate-RP-Advertisement with Holdtime 0 messages received (RFC 5059 Section 3.2).
// CandidateRpWithdrawalsReceived returns a uint64
func (obj *pimMetric) HasCandidateRpWithdrawalsReceived() bool {
	return obj.obj.CandidateRpWithdrawalsReceived != nil
}

// The number of Candidate-RP-Advertisement with Holdtime 0 messages received (RFC 5059 Section 3.2).
// SetCandidateRpWithdrawalsReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetCandidateRpWithdrawalsReceived(value uint64) PimMetric {

	obj.obj.CandidateRpWithdrawalsReceived = &value
	return obj
}

// The number of DF Offer messages sent (RFC 5015 Section 3.7.1).
// DfOffersSent returns a uint64
func (obj *pimMetric) DfOffersSent() uint64 {

	return *obj.obj.DfOffersSent

}

// The number of DF Offer messages sent (RFC 5015 Section 3.7.1).
// DfOffersSent returns a uint64
func (obj *pimMetric) HasDfOffersSent() bool {
	return obj.obj.DfOffersSent != nil
}

// The number of DF Offer messages sent (RFC 5015 Section 3.7.1).
// SetDfOffersSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetDfOffersSent(value uint64) PimMetric {

	obj.obj.DfOffersSent = &value
	return obj
}

// The number of DF Offer messages received (RFC 5015 Section 3.7.1).
// DfOffersReceived returns a uint64
func (obj *pimMetric) DfOffersReceived() uint64 {

	return *obj.obj.DfOffersReceived

}

// The number of DF Offer messages received (RFC 5015 Section 3.7.1).
// DfOffersReceived returns a uint64
func (obj *pimMetric) HasDfOffersReceived() bool {
	return obj.obj.DfOffersReceived != nil
}

// The number of DF Offer messages received (RFC 5015 Section 3.7.1).
// SetDfOffersReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetDfOffersReceived(value uint64) PimMetric {

	obj.obj.DfOffersReceived = &value
	return obj
}

// The number of DF Winner messages sent (RFC 5015 Section 3.7.1).
// DfWinnersSent returns a uint64
func (obj *pimMetric) DfWinnersSent() uint64 {

	return *obj.obj.DfWinnersSent

}

// The number of DF Winner messages sent (RFC 5015 Section 3.7.1).
// DfWinnersSent returns a uint64
func (obj *pimMetric) HasDfWinnersSent() bool {
	return obj.obj.DfWinnersSent != nil
}

// The number of DF Winner messages sent (RFC 5015 Section 3.7.1).
// SetDfWinnersSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetDfWinnersSent(value uint64) PimMetric {

	obj.obj.DfWinnersSent = &value
	return obj
}

// The number of DF Winner messages received (RFC 5015 Section 3.7.1).
// DfWinnersReceived returns a uint64
func (obj *pimMetric) DfWinnersReceived() uint64 {

	return *obj.obj.DfWinnersReceived

}

// The number of DF Winner messages received (RFC 5015 Section 3.7.1).
// DfWinnersReceived returns a uint64
func (obj *pimMetric) HasDfWinnersReceived() bool {
	return obj.obj.DfWinnersReceived != nil
}

// The number of DF Winner messages received (RFC 5015 Section 3.7.1).
// SetDfWinnersReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetDfWinnersReceived(value uint64) PimMetric {

	obj.obj.DfWinnersReceived = &value
	return obj
}

// The number of DF Pass messages sent (RFC 5015 Section 3.7.3).
// DfPassesSent returns a uint64
func (obj *pimMetric) DfPassesSent() uint64 {

	return *obj.obj.DfPassesSent

}

// The number of DF Pass messages sent (RFC 5015 Section 3.7.3).
// DfPassesSent returns a uint64
func (obj *pimMetric) HasDfPassesSent() bool {
	return obj.obj.DfPassesSent != nil
}

// The number of DF Pass messages sent (RFC 5015 Section 3.7.3).
// SetDfPassesSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetDfPassesSent(value uint64) PimMetric {

	obj.obj.DfPassesSent = &value
	return obj
}

// The number of DF Pass messages received (RFC 5015 Section 3.7.3).
// DfPassesReceived returns a uint64
func (obj *pimMetric) DfPassesReceived() uint64 {

	return *obj.obj.DfPassesReceived

}

// The number of DF Pass messages received (RFC 5015 Section 3.7.3).
// DfPassesReceived returns a uint64
func (obj *pimMetric) HasDfPassesReceived() bool {
	return obj.obj.DfPassesReceived != nil
}

// The number of DF Pass messages received (RFC 5015 Section 3.7.3).
// SetDfPassesReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetDfPassesReceived(value uint64) PimMetric {

	obj.obj.DfPassesReceived = &value
	return obj
}

// The number of DF Backoff messages sent (RFC 5015 Section 3.7.2).
// DfBackoffsSent returns a uint64
func (obj *pimMetric) DfBackoffsSent() uint64 {

	return *obj.obj.DfBackoffsSent

}

// The number of DF Backoff messages sent (RFC 5015 Section 3.7.2).
// DfBackoffsSent returns a uint64
func (obj *pimMetric) HasDfBackoffsSent() bool {
	return obj.obj.DfBackoffsSent != nil
}

// The number of DF Backoff messages sent (RFC 5015 Section 3.7.2).
// SetDfBackoffsSent sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetDfBackoffsSent(value uint64) PimMetric {

	obj.obj.DfBackoffsSent = &value
	return obj
}

// The number of DF Backoff messages received (RFC 5015 Section 3.7.2).
// DfBackoffsReceived returns a uint64
func (obj *pimMetric) DfBackoffsReceived() uint64 {

	return *obj.obj.DfBackoffsReceived

}

// The number of DF Backoff messages received (RFC 5015 Section 3.7.2).
// DfBackoffsReceived returns a uint64
func (obj *pimMetric) HasDfBackoffsReceived() bool {
	return obj.obj.DfBackoffsReceived != nil
}

// The number of DF Backoff messages received (RFC 5015 Section 3.7.2).
// SetDfBackoffsReceived sets the uint64 value in the PimMetric object
func (obj *pimMetric) SetDfBackoffsReceived(value uint64) PimMetric {

	obj.obj.DfBackoffsReceived = &value
	return obj
}

func (obj *pimMetric) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

}

func (obj *pimMetric) setDefault() {

}
