package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimLanPruneDelay *****
type pimLanPruneDelay struct {
	validation
	obj          *otg.PimLanPruneDelay
	marshaller   marshalPimLanPruneDelay
	unMarshaller unMarshalPimLanPruneDelay
}

func NewPimLanPruneDelay() PimLanPruneDelay {
	obj := pimLanPruneDelay{obj: &otg.PimLanPruneDelay{}}
	obj.setDefault()
	return &obj
}

func (obj *pimLanPruneDelay) msg() *otg.PimLanPruneDelay {
	return obj.obj
}

func (obj *pimLanPruneDelay) setMsg(msg *otg.PimLanPruneDelay) PimLanPruneDelay {

	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimLanPruneDelay struct {
	obj *pimLanPruneDelay
}

type marshalPimLanPruneDelay interface {
	// ToProto marshals PimLanPruneDelay to protobuf object *otg.PimLanPruneDelay
	ToProto() (*otg.PimLanPruneDelay, error)
	// ToPbText marshals PimLanPruneDelay to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimLanPruneDelay to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimLanPruneDelay to JSON text
	ToJson() (string, error)
}

type unMarshalpimLanPruneDelay struct {
	obj *pimLanPruneDelay
}

type unMarshalPimLanPruneDelay interface {
	// FromProto unmarshals PimLanPruneDelay from protobuf object *otg.PimLanPruneDelay
	FromProto(msg *otg.PimLanPruneDelay) (PimLanPruneDelay, error)
	// FromPbText unmarshals PimLanPruneDelay from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimLanPruneDelay from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimLanPruneDelay from JSON text
	FromJson(value string) error
}

func (obj *pimLanPruneDelay) Marshal() marshalPimLanPruneDelay {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimLanPruneDelay{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimLanPruneDelay) Unmarshal() unMarshalPimLanPruneDelay {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimLanPruneDelay{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimLanPruneDelay) ToProto() (*otg.PimLanPruneDelay, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimLanPruneDelay) FromProto(msg *otg.PimLanPruneDelay) (PimLanPruneDelay, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimLanPruneDelay) ToPbText() (string, error) {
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

func (m *unMarshalpimLanPruneDelay) FromPbText(value string) error {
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

func (m *marshalpimLanPruneDelay) ToYaml() (string, error) {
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

func (m *unMarshalpimLanPruneDelay) FromYaml(value string) error {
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

func (m *marshalpimLanPruneDelay) ToJson() (string, error) {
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

func (m *unMarshalpimLanPruneDelay) FromJson(value string) error {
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

func (obj *pimLanPruneDelay) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimLanPruneDelay) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimLanPruneDelay) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimLanPruneDelay) Clone() (PimLanPruneDelay, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimLanPruneDelay()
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

// PimLanPruneDelay is the LAN Prune Delay Hello option (option type 2, RFC 7761 Section 4.9.2), which sets the join suppression behaviour of a LAN.
type PimLanPruneDelay interface {
	Validation
	// msg marshals PimLanPruneDelay to protobuf object *otg.PimLanPruneDelay
	// and doesn't set defaults
	msg() *otg.PimLanPruneDelay
	// setMsg unmarshals PimLanPruneDelay from protobuf object *otg.PimLanPruneDelay
	// and doesn't set defaults
	setMsg(*otg.PimLanPruneDelay) PimLanPruneDelay
	// provides marshal interface
	Marshal() marshalPimLanPruneDelay
	// provides unmarshal interface
	Unmarshal() unMarshalPimLanPruneDelay
	// validate validates PimLanPruneDelay
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimLanPruneDelay, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// PropagationDelay returns uint32, set in PimLanPruneDelay.
	PropagationDelay() uint32
	// SetPropagationDelay assigns uint32 provided by user to PimLanPruneDelay
	SetPropagationDelay(value uint32) PimLanPruneDelay
	// HasPropagationDelay checks if PropagationDelay has been set in PimLanPruneDelay
	HasPropagationDelay() bool
	// OverrideInterval returns uint32, set in PimLanPruneDelay.
	OverrideInterval() uint32
	// SetOverrideInterval assigns uint32 provided by user to PimLanPruneDelay
	SetOverrideInterval(value uint32) PimLanPruneDelay
	// HasOverrideInterval checks if OverrideInterval has been set in PimLanPruneDelay
	HasOverrideInterval() bool
	// TrackingDisabled returns bool, set in PimLanPruneDelay.
	TrackingDisabled() bool
	// SetTrackingDisabled assigns bool provided by user to PimLanPruneDelay
	SetTrackingDisabled(value bool) PimLanPruneDelay
	// HasTrackingDisabled checks if TrackingDisabled has been set in PimLanPruneDelay
	HasTrackingDisabled() bool
}

// Propagation_Delay in milliseconds, the expected delay of messages on the link. It is a 15-bit field (RFC 7761 Section 4.9.2); 500 is the default of RFC 7761 Section 4.11.
// PropagationDelay returns a uint32
func (obj *pimLanPruneDelay) PropagationDelay() uint32 {

	return *obj.obj.PropagationDelay

}

// Propagation_Delay in milliseconds, the expected delay of messages on the link. It is a 15-bit field (RFC 7761 Section 4.9.2); 500 is the default of RFC 7761 Section 4.11.
// PropagationDelay returns a uint32
func (obj *pimLanPruneDelay) HasPropagationDelay() bool {
	return obj.obj.PropagationDelay != nil
}

// Propagation_Delay in milliseconds, the expected delay of messages on the link. It is a 15-bit field (RFC 7761 Section 4.9.2); 500 is the default of RFC 7761 Section 4.11.
// SetPropagationDelay sets the uint32 value in the PimLanPruneDelay object
func (obj *pimLanPruneDelay) SetPropagationDelay(value uint32) PimLanPruneDelay {

	obj.obj.PropagationDelay = &value
	return obj
}

// Override_Interval in milliseconds, the time over which a router randomizes a Join sent to override a Prune. It is a 16-bit field (RFC 7761 Section 4.9.2); 2500 is the default of RFC 7761 Section 4.11.
// OverrideInterval returns a uint32
func (obj *pimLanPruneDelay) OverrideInterval() uint32 {

	return *obj.obj.OverrideInterval

}

// Override_Interval in milliseconds, the time over which a router randomizes a Join sent to override a Prune. It is a 16-bit field (RFC 7761 Section 4.9.2); 2500 is the default of RFC 7761 Section 4.11.
// OverrideInterval returns a uint32
func (obj *pimLanPruneDelay) HasOverrideInterval() bool {
	return obj.obj.OverrideInterval != nil
}

// Override_Interval in milliseconds, the time over which a router randomizes a Join sent to override a Prune. It is a 16-bit field (RFC 7761 Section 4.9.2); 2500 is the default of RFC 7761 Section 4.11.
// SetOverrideInterval sets the uint32 value in the PimLanPruneDelay object
func (obj *pimLanPruneDelay) SetOverrideInterval(value uint32) PimLanPruneDelay {

	obj.obj.OverrideInterval = &value
	return obj
}

// The T bit of the option (RFC 7761 Section 4.9.2). When true the bit is set, which tells the neighbors that this router can disable Join suppression.
// TrackingDisabled returns a bool
func (obj *pimLanPruneDelay) TrackingDisabled() bool {

	return *obj.obj.TrackingDisabled

}

// The T bit of the option (RFC 7761 Section 4.9.2). When true the bit is set, which tells the neighbors that this router can disable Join suppression.
// TrackingDisabled returns a bool
func (obj *pimLanPruneDelay) HasTrackingDisabled() bool {
	return obj.obj.TrackingDisabled != nil
}

// The T bit of the option (RFC 7761 Section 4.9.2). When true the bit is set, which tells the neighbors that this router can disable Join suppression.
// SetTrackingDisabled sets the bool value in the PimLanPruneDelay object
func (obj *pimLanPruneDelay) SetTrackingDisabled(value bool) PimLanPruneDelay {

	obj.obj.TrackingDisabled = &value
	return obj
}

func (obj *pimLanPruneDelay) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.PropagationDelay != nil {

		if *obj.obj.PropagationDelay < 1 || *obj.obj.PropagationDelay > 32767 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimLanPruneDelay.PropagationDelay <= 32767 but Got %d", *obj.obj.PropagationDelay))
		}

	}

	if obj.obj.OverrideInterval != nil {

		if *obj.obj.OverrideInterval < 1 || *obj.obj.OverrideInterval > 65535 {
			vObj.validationErrors = append(
				vObj.validationErrors,
				fmt.Sprintf("1 <= PimLanPruneDelay.OverrideInterval <= 65535 but Got %d", *obj.obj.OverrideInterval))
		}

	}

}

func (obj *pimLanPruneDelay) setDefault() {
	if obj.obj.PropagationDelay == nil {
		obj.SetPropagationDelay(500)
	}
	if obj.obj.OverrideInterval == nil {
		obj.SetOverrideInterval(2500)
	}
	if obj.obj.TrackingDisabled == nil {
		obj.SetTrackingDisabled(false)
	}

}
