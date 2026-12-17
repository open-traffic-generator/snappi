package gosnappi

import (
	"fmt"
	"strings"

	"github.com/ghodss/yaml"
	otg "github.com/open-traffic-generator/snappi/gosnappi/otg"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ***** UltraEthernetCbfcReceiverVc *****
type ultraEthernetCbfcReceiverVc struct {
	validation
	obj              *otg.UltraEthernetCbfcReceiverVc
	marshaller       marshalUltraEthernetCbfcReceiverVc
	unMarshaller     unMarshalUltraEthernetCbfcReceiverVc
	bestEffortHolder UltraEthernetCbfcVcBestEffort
	losslessHolder   UltraEthernetCbfcReceiverVcLossless
	mappingHolder    UltraEthernetCbfcVcMapping
}

func NewUltraEthernetCbfcReceiverVc() UltraEthernetCbfcReceiverVc {
	obj := ultraEthernetCbfcReceiverVc{obj: &otg.UltraEthernetCbfcReceiverVc{}}
	obj.setDefault()
	return &obj
}

func (obj *ultraEthernetCbfcReceiverVc) msg() *otg.UltraEthernetCbfcReceiverVc {
	return obj.obj
}

func (obj *ultraEthernetCbfcReceiverVc) setMsg(msg *otg.UltraEthernetCbfcReceiverVc) UltraEthernetCbfcReceiverVc {
	obj.setNil()
	proto.Merge(obj.obj, msg)
	return obj
}

type marshalultraEthernetCbfcReceiverVc struct {
	obj *ultraEthernetCbfcReceiverVc
}

type marshalUltraEthernetCbfcReceiverVc interface {
	// ToProto marshals UltraEthernetCbfcReceiverVc to protobuf object *otg.UltraEthernetCbfcReceiverVc
	ToProto() (*otg.UltraEthernetCbfcReceiverVc, error)
	// ToPbText marshals UltraEthernetCbfcReceiverVc to protobuf text
	ToPbText() (string, error)
	// ToYaml marshals UltraEthernetCbfcReceiverVc to YAML text
	ToYaml() (string, error)
	// ToJson marshals UltraEthernetCbfcReceiverVc to JSON text
	ToJson() (string, error)
}

type unMarshalultraEthernetCbfcReceiverVc struct {
	obj *ultraEthernetCbfcReceiverVc
}

type unMarshalUltraEthernetCbfcReceiverVc interface {
	// FromProto unmarshals UltraEthernetCbfcReceiverVc from protobuf object *otg.UltraEthernetCbfcReceiverVc
	FromProto(msg *otg.UltraEthernetCbfcReceiverVc) (UltraEthernetCbfcReceiverVc, error)
	// FromPbText unmarshals UltraEthernetCbfcReceiverVc from protobuf text
	FromPbText(value string) error
	// FromYaml unmarshals UltraEthernetCbfcReceiverVc from YAML text
	FromYaml(value string) error
	// FromJson unmarshals UltraEthernetCbfcReceiverVc from JSON text
	FromJson(value string) error
}

func (obj *ultraEthernetCbfcReceiverVc) Marshal() marshalUltraEthernetCbfcReceiverVc {
	if obj.marshaller == nil {
		obj.marshaller = &marshalultraEthernetCbfcReceiverVc{obj: obj}
	}
	return obj.marshaller
}

func (obj *ultraEthernetCbfcReceiverVc) Unmarshal() unMarshalUltraEthernetCbfcReceiverVc {
	if obj.unMarshaller == nil {
		obj.unMarshaller = &unMarshalultraEthernetCbfcReceiverVc{obj: obj}
	}
	return obj.unMarshaller
}

func (m *marshalultraEthernetCbfcReceiverVc) ToProto() (*otg.UltraEthernetCbfcReceiverVc, error) {
	err := m.obj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return m.obj.msg(), nil
}

func (m *unMarshalultraEthernetCbfcReceiverVc) FromProto(msg *otg.UltraEthernetCbfcReceiverVc) (UltraEthernetCbfcReceiverVc, error) {
	newObj := m.obj.setMsg(msg)
	err := newObj.validateToAndFrom()
	if err != nil {
		return nil, err
	}
	return newObj, nil
}

func (m *marshalultraEthernetCbfcReceiverVc) ToPbText() (string, error) {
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

func (m *unMarshalultraEthernetCbfcReceiverVc) FromPbText(value string) error {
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

func (m *marshalultraEthernetCbfcReceiverVc) ToYaml() (string, error) {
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

func (m *unMarshalultraEthernetCbfcReceiverVc) FromYaml(value string) error {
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

func (m *marshalultraEthernetCbfcReceiverVc) ToJson() (string, error) {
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

func (m *unMarshalultraEthernetCbfcReceiverVc) FromJson(value string) error {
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

func (obj *ultraEthernetCbfcReceiverVc) validateToAndFrom() error {
	// emptyVars()
	obj.validateObj(&obj.validation, true)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcReceiverVc) validate() error {
	// emptyVars()
	obj.validateObj(&obj.validation, false)
	return obj.validationResult()
}

func (obj *ultraEthernetCbfcReceiverVc) String() string {
	str, err := obj.Marshal().ToYaml()
	if err != nil {
		return err.Error()
	}
	return str
}

func (obj *ultraEthernetCbfcReceiverVc) Clone() (UltraEthernetCbfcReceiverVc, error) {
	vErr := obj.validate()
	if vErr != nil {
		return nil, vErr
	}
	newObj := NewUltraEthernetCbfcReceiverVc()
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

func (obj *ultraEthernetCbfcReceiverVc) setNil() {
	obj.bestEffortHolder = nil
	obj.losslessHolder = nil
	obj.mappingHolder = nil
	obj.validationErrors = nil
	obj.warnings = nil
	obj.constraints = make(map[string]map[string]Constraints)
}

// UltraEthernetCbfcReceiverVc is a CBFC receiver virtual channel (VC). The position of the VC in the
// virtual_channels list is its VC number (zero based). The number of VCs that
// can be configured as lossless is implementation specific.
type UltraEthernetCbfcReceiverVc interface {
	Validation
	// msg marshals UltraEthernetCbfcReceiverVc to protobuf object *otg.UltraEthernetCbfcReceiverVc
	// and doesn't set defaults
	msg() *otg.UltraEthernetCbfcReceiverVc
	// setMsg unmarshals UltraEthernetCbfcReceiverVc from protobuf object *otg.UltraEthernetCbfcReceiverVc
	// and doesn't set defaults
	setMsg(*otg.UltraEthernetCbfcReceiverVc) UltraEthernetCbfcReceiverVc
	// provides marshal interface
	Marshal() marshalUltraEthernetCbfcReceiverVc
	// provides unmarshal interface
	Unmarshal() unMarshalUltraEthernetCbfcReceiverVc
	// validate validates UltraEthernetCbfcReceiverVc
	validate() error
	// A stringer function
	String() string
	// Clones the object
	Clone() (UltraEthernetCbfcReceiverVc, error)
	validateToAndFrom() error
	validateObj(vObj *validation, set_default bool)
	setDefault()
	// Choice returns UltraEthernetCbfcReceiverVcChoiceEnum, set in UltraEthernetCbfcReceiverVc
	Choice() UltraEthernetCbfcReceiverVcChoiceEnum
	// setChoice assigns UltraEthernetCbfcReceiverVcChoiceEnum provided by user to UltraEthernetCbfcReceiverVc
	setChoice(value UltraEthernetCbfcReceiverVcChoiceEnum) UltraEthernetCbfcReceiverVc
	// HasChoice checks if Choice has been set in UltraEthernetCbfcReceiverVc
	HasChoice() bool
	// BestEffort returns UltraEthernetCbfcVcBestEffort, set in UltraEthernetCbfcReceiverVc.
	// UltraEthernetCbfcVcBestEffort is best effort virtual channel settings. A best effort VC does not use CBFC
	// credits.
	BestEffort() UltraEthernetCbfcVcBestEffort
	// SetBestEffort assigns UltraEthernetCbfcVcBestEffort provided by user to UltraEthernetCbfcReceiverVc.
	// UltraEthernetCbfcVcBestEffort is best effort virtual channel settings. A best effort VC does not use CBFC
	// credits.
	SetBestEffort(value UltraEthernetCbfcVcBestEffort) UltraEthernetCbfcReceiverVc
	// HasBestEffort checks if BestEffort has been set in UltraEthernetCbfcReceiverVc
	HasBestEffort() bool
	// Lossless returns UltraEthernetCbfcReceiverVcLossless, set in UltraEthernetCbfcReceiverVc.
	// UltraEthernetCbfcReceiverVcLossless is lossless receiver virtual channel settings.
	Lossless() UltraEthernetCbfcReceiverVcLossless
	// SetLossless assigns UltraEthernetCbfcReceiverVcLossless provided by user to UltraEthernetCbfcReceiverVc.
	// UltraEthernetCbfcReceiverVcLossless is lossless receiver virtual channel settings.
	SetLossless(value UltraEthernetCbfcReceiverVcLossless) UltraEthernetCbfcReceiverVc
	// HasLossless checks if Lossless has been set in UltraEthernetCbfcReceiverVc
	HasLossless() bool
	// Mapping returns UltraEthernetCbfcVcMapping, set in UltraEthernetCbfcReceiverVc.
	// UltraEthernetCbfcVcMapping is the per virtual channel classifier values. Which classifier(s) are active for
	// the link is selected by the CBFC sender/receiver classifier_precedence; this
	// object supplies the packet field values assigned to this VC for each
	// classifier. Values of a classifier that is not active are ignored.
	// A given value may be assigned to at most one VC, because sender and receiver
	// must assign the same VC to any given packet.
	Mapping() UltraEthernetCbfcVcMapping
	// SetMapping assigns UltraEthernetCbfcVcMapping provided by user to UltraEthernetCbfcReceiverVc.
	// UltraEthernetCbfcVcMapping is the per virtual channel classifier values. Which classifier(s) are active for
	// the link is selected by the CBFC sender/receiver classifier_precedence; this
	// object supplies the packet field values assigned to this VC for each
	// classifier. Values of a classifier that is not active are ignored.
	// A given value may be assigned to at most one VC, because sender and receiver
	// must assign the same VC to any given packet.
	SetMapping(value UltraEthernetCbfcVcMapping) UltraEthernetCbfcReceiverVc
	// HasMapping checks if Mapping has been set in UltraEthernetCbfcReceiverVc
	HasMapping() bool
	setNil()
}

type UltraEthernetCbfcReceiverVcChoiceEnum string

// Enum of Choice on UltraEthernetCbfcReceiverVc
var UltraEthernetCbfcReceiverVcChoice = struct {
	BEST_EFFORT UltraEthernetCbfcReceiverVcChoiceEnum
	LOSSLESS    UltraEthernetCbfcReceiverVcChoiceEnum
}{
	BEST_EFFORT: UltraEthernetCbfcReceiverVcChoiceEnum("best_effort"),
	LOSSLESS:    UltraEthernetCbfcReceiverVcChoiceEnum("lossless"),
}

func (obj *ultraEthernetCbfcReceiverVc) Choice() UltraEthernetCbfcReceiverVcChoiceEnum {
	return UltraEthernetCbfcReceiverVcChoiceEnum(obj.obj.Choice.Enum().String())
}

// The disposition of the virtual channel.
//
// - best_effort: the VC does not use credits (best effort delivery).
// - lossless: the VC uses CBFC credits for lossless delivery.
// Choice returns a string
func (obj *ultraEthernetCbfcReceiverVc) HasChoice() bool {
	return obj.obj.Choice != nil
}

func (obj *ultraEthernetCbfcReceiverVc) setChoice(value UltraEthernetCbfcReceiverVcChoiceEnum) UltraEthernetCbfcReceiverVc {
	intValue, ok := otg.UltraEthernetCbfcReceiverVc_Choice_Enum_value[string(value)]
	if !ok {
		obj.validationErrors = append(obj.validationErrors, fmt.Sprintf(
			"%s is not a valid choice on UltraEthernetCbfcReceiverVcChoiceEnum", string(value)))
		return obj
	}
	enumValue := otg.UltraEthernetCbfcReceiverVc_Choice_Enum(intValue)
	obj.obj.Choice = &enumValue
	obj.obj.Lossless = nil
	obj.losslessHolder = nil
	obj.obj.BestEffort = nil
	obj.bestEffortHolder = nil

	if value == UltraEthernetCbfcReceiverVcChoice.BEST_EFFORT {
		obj.obj.BestEffort = NewUltraEthernetCbfcVcBestEffort().msg()
	}

	if value == UltraEthernetCbfcReceiverVcChoice.LOSSLESS {
		obj.obj.Lossless = NewUltraEthernetCbfcReceiverVcLossless().msg()
	}

	return obj
}

// description is TBD
// BestEffort returns a UltraEthernetCbfcVcBestEffort
func (obj *ultraEthernetCbfcReceiverVc) BestEffort() UltraEthernetCbfcVcBestEffort {
	if obj.obj.BestEffort == nil {
		obj.setChoice(UltraEthernetCbfcReceiverVcChoice.BEST_EFFORT)
	}
	if obj.bestEffortHolder == nil {
		obj.bestEffortHolder = &ultraEthernetCbfcVcBestEffort{obj: obj.obj.BestEffort}
	}
	return obj.bestEffortHolder
}

// description is TBD
// BestEffort returns a UltraEthernetCbfcVcBestEffort
func (obj *ultraEthernetCbfcReceiverVc) HasBestEffort() bool {
	return obj.obj.BestEffort != nil
}

// description is TBD
// SetBestEffort sets the UltraEthernetCbfcVcBestEffort value in the UltraEthernetCbfcReceiverVc object
func (obj *ultraEthernetCbfcReceiverVc) SetBestEffort(value UltraEthernetCbfcVcBestEffort) UltraEthernetCbfcReceiverVc {
	obj.setChoice(UltraEthernetCbfcReceiverVcChoice.BEST_EFFORT)
	obj.bestEffortHolder = nil
	obj.obj.BestEffort = value.msg()

	return obj
}

// description is TBD
// Lossless returns a UltraEthernetCbfcReceiverVcLossless
func (obj *ultraEthernetCbfcReceiverVc) Lossless() UltraEthernetCbfcReceiverVcLossless {
	if obj.obj.Lossless == nil {
		obj.setChoice(UltraEthernetCbfcReceiverVcChoice.LOSSLESS)
	}
	if obj.losslessHolder == nil {
		obj.losslessHolder = &ultraEthernetCbfcReceiverVcLossless{obj: obj.obj.Lossless}
	}
	return obj.losslessHolder
}

// description is TBD
// Lossless returns a UltraEthernetCbfcReceiverVcLossless
func (obj *ultraEthernetCbfcReceiverVc) HasLossless() bool {
	return obj.obj.Lossless != nil
}

// description is TBD
// SetLossless sets the UltraEthernetCbfcReceiverVcLossless value in the UltraEthernetCbfcReceiverVc object
func (obj *ultraEthernetCbfcReceiverVc) SetLossless(value UltraEthernetCbfcReceiverVcLossless) UltraEthernetCbfcReceiverVc {
	obj.setChoice(UltraEthernetCbfcReceiverVcChoice.LOSSLESS)
	obj.losslessHolder = nil
	obj.obj.Lossless = value.msg()

	return obj
}

// The packet header field values that classify packets into this virtual
// channel.
// Mapping returns a UltraEthernetCbfcVcMapping
func (obj *ultraEthernetCbfcReceiverVc) Mapping() UltraEthernetCbfcVcMapping {
	if obj.obj.Mapping == nil {
		obj.obj.Mapping = NewUltraEthernetCbfcVcMapping().msg()
	}
	if obj.mappingHolder == nil {
		obj.mappingHolder = &ultraEthernetCbfcVcMapping{obj: obj.obj.Mapping}
	}
	return obj.mappingHolder
}

// The packet header field values that classify packets into this virtual
// channel.
// Mapping returns a UltraEthernetCbfcVcMapping
func (obj *ultraEthernetCbfcReceiverVc) HasMapping() bool {
	return obj.obj.Mapping != nil
}

// The packet header field values that classify packets into this virtual
// channel.
// SetMapping sets the UltraEthernetCbfcVcMapping value in the UltraEthernetCbfcReceiverVc object
func (obj *ultraEthernetCbfcReceiverVc) SetMapping(value UltraEthernetCbfcVcMapping) UltraEthernetCbfcReceiverVc {

	obj.mappingHolder = nil
	obj.obj.Mapping = value.msg()

	return obj
}

func (obj *ultraEthernetCbfcReceiverVc) validateObj(vObj *validation, set_default bool) {
	if set_default {
		obj.setDefault()
	}

	if obj.obj.BestEffort != nil {

		obj.BestEffort().validateObj(vObj, set_default)
	}

	if obj.obj.Lossless != nil {

		obj.Lossless().validateObj(vObj, set_default)
	}

	if obj.obj.Mapping != nil {

		obj.Mapping().validateObj(vObj, set_default)
	}

}

func (obj *ultraEthernetCbfcReceiverVc) setDefault() {
	var choices_set int = 0
	var choice UltraEthernetCbfcReceiverVcChoiceEnum

	if obj.obj.BestEffort != nil {
		choices_set += 1
		choice = UltraEthernetCbfcReceiverVcChoice.BEST_EFFORT
	}

	if obj.obj.Lossless != nil {
		choices_set += 1
		choice = UltraEthernetCbfcReceiverVcChoice.LOSSLESS
	}
	if choices_set == 0 {
		if obj.obj.Choice == nil {
			obj.setChoice(UltraEthernetCbfcReceiverVcChoice.BEST_EFFORT)

		}

	} else if choices_set == 1 && choice != "" {
		if obj.obj.Choice != nil {
			if obj.Choice() != choice {
				obj.validationErrors = append(obj.validationErrors, "choice not matching with property in UltraEthernetCbfcReceiverVc")
			}
		} else {
			intVal := otg.UltraEthernetCbfcReceiverVc_Choice_Enum_value[string(choice)]
			enumValue := otg.UltraEthernetCbfcReceiverVc_Choice_Enum(intVal)
			obj.obj.Choice = &enumValue
		}
	}

}
