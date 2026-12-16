package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** PimIpv4Bidir *****
type pimIpv4Bidir struct {
	validation
	obj             *otg.PimIpv4Bidir
	marshaller      marshalPimIpv4Bidir
	unMarshaller    unMarshalPimIpv4Bidir
	timersHolder    PimBidirTimers
	rpMetricsHolder PimIpv4BidirPimIpv4BidirRpMetricIter
}

func NewPimIpv4Bidir() PimIpv4Bidir {
	obj := pimIpv4Bidir{obj: &otg.PimIpv4Bidir{}}
	obj.setDefault()
	return &obj
}

func (obj *pimIpv4Bidir) msg() *otg.PimIpv4Bidir {
	return obj.obj
}

func (obj *pimIpv4Bidir) setMsg(msg *otg.PimIpv4Bidir) PimIpv4Bidir {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalpimIpv4Bidir struct {
	obj *pimIpv4Bidir
}

type marshalPimIpv4Bidir interface {
	// ToProto marshals PimIpv4Bidir to protobuf object *otg.PimIpv4Bidir
	ToProto() (*otg.PimIpv4Bidir, error)
	// ToPbText marshals PimIpv4Bidir to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals PimIpv4Bidir to YAML text
	ToYaml() (string, error)
	// ToJson marshals PimIpv4Bidir to JSON text
	ToJson() (string, error)
}

type unMarshalpimIpv4Bidir struct {
	obj *pimIpv4Bidir
}

type unMarshalPimIpv4Bidir interface {
	// FromProto unmarshals PimIpv4Bidir from protobuf object *otg.PimIpv4Bidir
	FromProto(msg *otg.PimIpv4Bidir) (PimIpv4Bidir, error)
	// FromPbText unmarshals PimIpv4Bidir from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals PimIpv4Bidir from YAML text
	FromYaml(value string) error
	// FromJson unmarshals PimIpv4Bidir from JSON text
	FromJson(value string) error
}

func (obj *pimIpv4Bidir) Marshal() marshalPimIpv4Bidir {
	if obj.marshaller == nil {
		obj.marshaller = &marshalpimIpv4Bidir{obj: obj}
	}
	return obj.marshaller
}

func (obj *pimIpv4Bidir) Unmarshal() unMarshalPimIpv4Bidir {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalpimIpv4Bidir{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalpimIpv4Bidir) ToProto() (*otg.PimIpv4Bidir, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalpimIpv4Bidir) FromProto(msg *otg.PimIpv4Bidir) (PimIpv4Bidir, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalpimIpv4Bidir) ToPbText() (string, error) {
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

func (m *unMarshalpimIpv4Bidir) FromPbText(value string) error {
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

func (m *marshalpimIpv4Bidir) ToYaml() (string, error) {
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

func (m *unMarshalpimIpv4Bidir) FromYaml(value string) error {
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

func (m *marshalpimIpv4Bidir) ToJson() (string, error) {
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

func (m *unMarshalpimIpv4Bidir) FromJson(value string) error {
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

func (obj *pimIpv4Bidir) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *pimIpv4Bidir) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *pimIpv4Bidir) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *pimIpv4Bidir) Clone() (PimIpv4Bidir, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewPimIpv4Bidir()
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

func (obj *pimIpv4Bidir) setNil() {
	obj.timersHolder = nil
	obj.rpMetricsHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// PimIpv4Bidir is bidirectional PIM (RFC 5015) on an IPv4 interface.
type PimIpv4Bidir interface {
	Validation
	// msg marshals PimIpv4Bidir to protobuf object *otg.PimIpv4Bidir
	// and doesn't set defaults
	msg() *otg.PimIpv4Bidir
	// setMsg unmarshals PimIpv4Bidir from protobuf object *otg.PimIpv4Bidir
	// and doesn't set defaults
	setMsg(*otg.PimIpv4Bidir) PimIpv4Bidir
	// provides marshal interface
	Marshal() marshalPimIpv4Bidir
	// provides unmarshal interface
	Unmarshal() unMarshalPimIpv4Bidir
	// validate validates PimIpv4Bidir
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (PimIpv4Bidir, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Timers returns PimBidirTimers, set in PimIpv4Bidir.
	// PimBidirTimers is the Designated Forwarder election timers of bidirectional PIM. The values are from RFC 5015 Section 3.6 and the election is Section 3.5.
	Timers() PimBidirTimers
	// SetTimers assigns PimBidirTimers provided by user to PimIpv4Bidir.
	// PimBidirTimers is the Designated Forwarder election timers of bidirectional PIM. The values are from RFC 5015 Section 3.6 and the election is Section 3.5.
	SetTimers(value PimBidirTimers) PimIpv4Bidir
	// HasTimers checks if Timers has been set in PimIpv4Bidir
	HasTimers() bool
	// RpMetrics returns PimIpv4BidirPimIpv4BidirRpMetricIterIter, set in PimIpv4Bidir
	RpMetrics() PimIpv4BidirPimIpv4BidirRpMetricIter
	setNil()
}

// The DF election timers. Omit to use the defaults.
// Timers returns a PimBidirTimers
func (obj *pimIpv4Bidir) Timers() PimBidirTimers {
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
func (obj *pimIpv4Bidir) HasTimers() bool {
	return obj.obj.Timers != nil
}

// The DF election timers. Omit to use the defaults.
// SetTimers sets the PimBidirTimers value in the PimIpv4Bidir object
func (obj *pimIpv4Bidir) SetTimers(value PimBidirTimers) PimIpv4Bidir {

	obj.timersHolder = nil
	obj.obj.Timers = value.msg()

	return obj
}

// The metric this router offers in the DF election for a BIDIR RP Address (RFC 5015 Section 3.5). The RPAs themselves come from the ranges of this router, so an entry is only needed for an RPA whose metric should differ from the implementation's own. The comparison uses the PIM-SM Assert rules: the lowest metric_preference wins, then the lowest metric, and if both are equal the highest IP address wins (RFC 7761 Section 4.6.3).
// RpMetrics returns a []PimIpv4BidirRpMetric
func (obj *pimIpv4Bidir) RpMetrics() PimIpv4BidirPimIpv4BidirRpMetricIter {
	if len(obj.obj.RpMetrics) == 0 {
		obj.obj.RpMetrics = []*otg.PimIpv4BidirRpMetric{}
	}
	if obj.rpMetricsHolder == nil {
		obj.rpMetricsHolder = newPimIpv4BidirPimIpv4BidirRpMetricIter(&obj.obj.RpMetrics).setMsg(obj)
	}
	return obj.rpMetricsHolder
}

type pimIpv4BidirPimIpv4BidirRpMetricIter struct {
	obj                       *pimIpv4Bidir
	pimIpv4BidirRpMetricSlice []PimIpv4BidirRpMetric
	fieldPtr                  *[]*otg.PimIpv4BidirRpMetric
}

func newPimIpv4BidirPimIpv4BidirRpMetricIter(ptr *[]*otg.PimIpv4BidirRpMetric) PimIpv4BidirPimIpv4BidirRpMetricIter {
	return &pimIpv4BidirPimIpv4BidirRpMetricIter{fieldPtr: ptr}
}

type PimIpv4BidirPimIpv4BidirRpMetricIter interface {
	setMsg(*pimIpv4Bidir) PimIpv4BidirPimIpv4BidirRpMetricIter
	Items() []PimIpv4BidirRpMetric
	Add() PimIpv4BidirRpMetric
	Append(items ...PimIpv4BidirRpMetric) PimIpv4BidirPimIpv4BidirRpMetricIter
	Set(index int, newObj PimIpv4BidirRpMetric) PimIpv4BidirPimIpv4BidirRpMetricIter
	Clear() PimIpv4BidirPimIpv4BidirRpMetricIter
	clearHolderSlice() PimIpv4BidirPimIpv4BidirRpMetricIter
	appendHolderSlice(item PimIpv4BidirRpMetric) PimIpv4BidirPimIpv4BidirRpMetricIter
}

func (obj *pimIpv4BidirPimIpv4BidirRpMetricIter) setMsg(msg *pimIpv4Bidir) PimIpv4BidirPimIpv4BidirRpMetricIter {
	obj.clearHolderSlice()
	for _, val := range *obj.fieldPtr {
		obj.appendHolderSlice(&pimIpv4BidirRpMetric{obj: val})
	}
	obj.obj = msg
	return obj
}

func (obj *pimIpv4BidirPimIpv4BidirRpMetricIter) Items() []PimIpv4BidirRpMetric {
	return obj.pimIpv4BidirRpMetricSlice
}

func (obj *pimIpv4BidirPimIpv4BidirRpMetricIter) Add() PimIpv4BidirRpMetric {
	newObj := &otg.PimIpv4BidirRpMetric{}
	*obj.fieldPtr = append(*obj.fieldPtr, newObj)
	newLibObj := &pimIpv4BidirRpMetric{obj: newObj}
	newLibObj.setDefault()
	obj.pimIpv4BidirRpMetricSlice = append(obj.pimIpv4BidirRpMetricSlice, newLibObj)
	return newLibObj
}

func (obj *pimIpv4BidirPimIpv4BidirRpMetricIter) Append(items ...PimIpv4BidirRpMetric) PimIpv4BidirPimIpv4BidirRpMetricIter {
	for _, item := range items {
		newObj := item.msg()
		*obj.fieldPtr = append(*obj.fieldPtr, newObj)
		obj.pimIpv4BidirRpMetricSlice = append(obj.pimIpv4BidirRpMetricSlice, item)
	}
	return obj
}

func (obj *pimIpv4BidirPimIpv4BidirRpMetricIter) Set(index int, newObj PimIpv4BidirRpMetric) PimIpv4BidirPimIpv4BidirRpMetricIter {
	(*obj.fieldPtr)[index] = newObj.msg()
	obj.pimIpv4BidirRpMetricSlice[index] = newObj
	return obj
}
func (obj *pimIpv4BidirPimIpv4BidirRpMetricIter) Clear() PimIpv4BidirPimIpv4BidirRpMetricIter {
	if len(*obj.fieldPtr) > 0 {
		*obj.fieldPtr = []*otg.PimIpv4BidirRpMetric{}
		obj.pimIpv4BidirRpMetricSlice = []PimIpv4BidirRpMetric{}
	}
	return obj
}
func (obj *pimIpv4BidirPimIpv4BidirRpMetricIter) clearHolderSlice() PimIpv4BidirPimIpv4BidirRpMetricIter {
	if len(obj.pimIpv4BidirRpMetricSlice) > 0 {
		obj.pimIpv4BidirRpMetricSlice = []PimIpv4BidirRpMetric{}
	}
	return obj
}
func (obj *pimIpv4BidirPimIpv4BidirRpMetricIter) appendHolderSlice(item PimIpv4BidirRpMetric) PimIpv4BidirPimIpv4BidirRpMetricIter {
	obj.pimIpv4BidirRpMetricSlice = append(obj.pimIpv4BidirRpMetricSlice, item)
	return obj
}

func (obj *pimIpv4Bidir) validateObj(vObj *validation, set_default bool) {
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
				obj.RpMetrics().appendHolderSlice(&pimIpv4BidirRpMetric{obj: item})
			}
		}
		for _, item := range obj.RpMetrics().Items() {
			item.validateObj(vObj, set_default)
		}

	}

}

func (obj *pimIpv4Bidir) setDefault() {

}
