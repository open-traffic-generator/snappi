package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv6Bidir *****
type pimIpv6Bidir struct {
	validation
	obj             *otg.PimIpv6Bidir
	marshaller      marshalPimIpv6Bidir
	unMarshaller    unMarshalPimIpv6Bidir
	timersHolder    PimBidirTimers
	rpMetricsHolder PimIpv6BidirPimIpv6BidirRpMetricIter
}

func NewPimIpv6Bidir() PimIpv6Bidir {
	obj := pimIpv6Bidir{obj: &otg.PimIpv6Bidir{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv6Bidir) msg() *otg.PimIpv6Bidir {
	return obj.obj
}

func (obj *pimIpv6Bidir) setMsg(msg *otg.PimIpv6Bidir) PimIpv6Bidir {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv6Bidir struct {
	obj *pimIpv6Bidir
}

type marshalPimIpv6Bidir interface {
	// ToProto marshals PimIpv6Bidir to protobuf object *otg.PimIpv6Bidir
	ToProto() (*otg.PimIpv6Bidir, error)
	// ToPbText marshals PimIpv6Bidir to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv6Bidir to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv6Bidir to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv6Bidir struct {
	obj *pimIpv6Bidir
}

type unMarshalPimIpv6Bidir interface {
	// FromProto unmarshals PimIpv6Bidir from protobuf object *otg.PimIpv6Bidir
	FromProto(msg *otg.PimIpv6Bidir) (PimIpv6Bidir, error)
	// FromPbText unmarshals PimIpv6Bidir from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv6Bidir from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv6Bidir from JSON text
	FromJson(value string) error
}

func (obj *pimIpv6Bidir) Marshal() marshalPimIpv6Bidir {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv6Bidir{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv6Bidir) Unmarshal() unMarshalPimIpv6Bidir {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv6Bidir{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv6Bidir) ToProto() (*otg.PimIpv6Bidir, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv6Bidir) FromProto(msg *otg.PimIpv6Bidir) (PimIpv6Bidir, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv6Bidir) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv6Bidir) FromPbText(value string) error {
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

func (m *marshalpimIpv6Bidir) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv6Bidir) FromYaml(value string) error {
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

func (m *marshalpimIpv6Bidir) ToJson() (string, error) {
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

func (m *unMarshalpimIpv6Bidir) FromJson(value string) error {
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

func (obj *pimIpv6Bidir) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv6Bidir) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv6Bidir) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv6Bidir) Clone() (PimIpv6Bidir, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv6Bidir()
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

func (obj *pimIpv6Bidir) setNil() {
	obj.timersHolder = nil
	obj.rpMetricsHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PimIpv6Bidir is bidirectional PIM (RFC 5015) on an IPv6 interface.
type PimIpv6Bidir interface {
	Validation
	// msg marshals PimIpv6Bidir to protobuf object *otg.PimIpv6Bidir
	// and doesn't set defaults
	msg() *otg.PimIpv6Bidir
	// setMsg unmarshals PimIpv6Bidir from protobuf object *otg.PimIpv6Bidir
	// and doesn't set defaults
	setMsg(*otg.PimIpv6Bidir) PimIpv6Bidir
	// provides marshal interface
	Marshal() marshalPimIpv6Bidir
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv6Bidir
	// validate validates PimIpv6Bidir
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv6Bidir, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Timers returns PimBidirTimers, set in PimIpv6Bidir.
	// PimBidirTimers is the Designated Forwarder election timers of bidirectional PIM. The values are from RFC 5015 Section 3.6 and the election is Section 3.5.
	Timers() PimBidirTimers
	// SetTimers assigns PimBidirTimers provided by user to PimIpv6Bidir.
	// PimBidirTimers is the Designated Forwarder election timers of bidirectional PIM. The values are from RFC 5015 Section 3.6 and the election is Section 3.5.
	SetTimers(value PimBidirTimers) PimIpv6Bidir
	// HasTimers checks if Timers has been set in PimIpv6Bidir
	HasTimers() bool
	// RpMetrics returns PimIpv6BidirPimIpv6BidirRpMetricIterIter, set in PimIpv6Bidir
	RpMetrics() PimIpv6BidirPimIpv6BidirRpMetricIter
	setNil()
}

// The DF election timers. Omit to use the defaults.
// Timers returns a PimBidirTimers
func (obj *pimIpv6Bidir) Timers() PimBidirTimers {
	if obj.obj.Timers == nil {
		obj.obj.Timers = NewPimBidirTimers().msg()
	}
	if obj.timersHolder == nil {
		obj.timersHolder = &pimBidirTimers{obj: obj.obj.Timers}
	}
	return obj.timersHolder
}

// The DF election timers. Omit to use the defaults.
// Timers returns a PimBidirTimers
func (obj *pimIpv6Bidir) HasTimers() bool {
	return obj.obj.Timers != nil
}

// The DF election timers. Omit to use the defaults.
// SetTimers sets the PimBidirTimers value in the PimIpv6Bidir object
func (obj *pimIpv6Bidir) SetTimers(value PimBidirTimers) PimIpv6Bidir {

	obj.timersHolder = nil
	obj.obj.Timers = value.msg()

	return obj
}

// The metric this router offers in the DF election for a BIDIR RP Address (RFC 5015 Section 3.5). The RPAs themselves come from the ranges of this router, so an entry is only needed for an RPA whose metric should differ from the implementation's own. The comparison uses the PIM-SM Assert rules: the lowest metric_preference wins, then the lowest metric, and if both are equal the highest IP address wins (RFC 7761 Section 4.6.3).
// RpMetrics returns a []PimIpv6BidirRpMetric
func (obj *pimIpv6Bidir) RpMetrics() PimIpv6BidirPimIpv6BidirRpMetricIter {
	if len(obj.obj.RpMetrics) == 0 {
		obj.obj.RpMetrics = []*otg.PimIpv6BidirRpMetric{}
	}
	if obj.rpMetricsHolder == nil {
		obj.rpMetricsHolder = newPimIpv6BidirPimIpv6BidirRpMetricIter(&obj.obj.RpMetrics).setMsg(obj)
	}
	return obj.rpMetricsHolder
}

type pimIpv6BidirPimIpv6BidirRpMetricIter struct {
	obj                       *pimIpv6Bidir
	pimIpv6BidirRpMetricSlice []PimIpv6BidirRpMetric
	fieldPtr                  *[]*otg.PimIpv6BidirRpMetric
}

func newPimIpv6BidirPimIpv6BidirRpMetricIter(ptr *[]*otg.PimIpv6BidirRpMetric) PimIpv6BidirPimIpv6BidirRpMetricIter {
	return &pimIpv6BidirPimIpv6BidirRpMetricIter{fieldPtr: ptr}
}

type PimIpv6BidirPimIpv6BidirRpMetricIter interface {
	setMsg(*pimIpv6Bidir) PimIpv6BidirPimIpv6BidirRpMetricIter
	Items() []PimIpv6BidirRpMetric
	Add() PimIpv6BidirRpMetric
	Append(items ...PimIpv6BidirRpMetric) PimIpv6BidirPimIpv6BidirRpMetricIter
	Set(index int, newObj PimIpv6BidirRpMetric) PimIpv6BidirPimIpv6BidirRpMetricIter
	Clear() PimIpv6BidirPimIpv6BidirRpMetricIter
	clearHolderSlice() PimIpv6BidirPimIpv6BidirRpMetricIter
	appendHolderSlice(item PimIpv6BidirRpMetric) PimIpv6BidirPimIpv6BidirRpMetricIter
}

func (obj *pimIpv6BidirPimIpv6BidirRpMetricIter) setMsg(msg *pimIpv6Bidir) PimIpv6BidirPimIpv6BidirRpMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&pimIpv6BidirRpMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *pimIpv6BidirPimIpv6BidirRpMetricIter) Items() []PimIpv6BidirRpMetric {
	return obj.pimIpv6BidirRpMetricSlice
}

func (obj *pimIpv6BidirPimIpv6BidirRpMetricIter) Add() PimIpv6BidirRpMetric {
	newObj := &otg.PimIpv6BidirRpMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &pimIpv6BidirRpMetric{obj: newObj}
	newLibObj.setDefault()
	obj.pimIpv6BidirRpMetricSlice = append(obj.pimIpv6BidirRpMetricSlice, newLibObj)
	return newLibObj
}

func (obj *pimIpv6BidirPimIpv6BidirRpMetricIter) Append(items ...PimIpv6BidirRpMetric) PimIpv6BidirPimIpv6BidirRpMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.pimIpv6BidirRpMetricSlice = append(obj.pimIpv6BidirRpMetricSlice, item)
	}
	return obj
}

func (obj *pimIpv6BidirPimIpv6BidirRpMetricIter) Set(index int, newObj PimIpv6BidirRpMetric) PimIpv6BidirPimIpv6BidirRpMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.pimIpv6BidirRpMetricSlice[index] = newObj
	return obj
}
func (obj *pimIpv6BidirPimIpv6BidirRpMetricIter) Clear() PimIpv6BidirPimIpv6BidirRpMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.PimIpv6BidirRpMetric{}
		obj.pimIpv6BidirRpMetricSlice = []PimIpv6BidirRpMetric{}
	}
	return obj
}
func (obj *pimIpv6BidirPimIpv6BidirRpMetricIter) clearHolderSlice() PimIpv6BidirPimIpv6BidirRpMetricIter {
	if len(obj.pimIpv6BidirRpMetricSlice) > 0 {
		obj.pimIpv6BidirRpMetricSlice = []PimIpv6BidirRpMetric{}
	}
	return obj
}
func (obj *pimIpv6BidirPimIpv6BidirRpMetricIter) appendHolderSlice(item PimIpv6BidirRpMetric) PimIpv6BidirPimIpv6BidirRpMetricIter {
	obj.pimIpv6BidirRpMetricSlice = append(obj.pimIpv6BidirRpMetricSlice, item)
	return obj
}

func (obj *pimIpv6Bidir) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.Timers != nil {

		obj.Timers().validateObj(vObj, set_default)
	}

	if len(obj.obj.RpMetrics) != 0 {

		if set_default {
			obj.RpMetrics().clearHolderSlice()
			for _, item := range obj.obj.RpMetrics {
				obj.RpMetrics().appendHolderSlice(&pimIpv6BidirRpMetric{obj: item})
			}
		}
		for _, item := range obj.RpMetrics().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *pimIpv6Bidir) setDefault() {

}
