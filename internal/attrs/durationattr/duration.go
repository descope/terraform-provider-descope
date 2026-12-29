package durationattr

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type Type = types.String

func Value(value string) Type {
	return types.StringValue(value)
}

func Required(validators ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{
		Required:   true,
		Validators: append([]validator.String{formatValidator}, validators...),
	}
}

func Optional(validators ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{
		Optional:      true,
		Computed:      true,
		Validators:    append([]validator.String{formatValidator}, validators...),
		PlanModifiers: []planmodifier.String{helpers.UseValidStateForUnknown()},
	}
}

func Nullable(validators ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{
		Optional:   true,
		Validators: append([]validator.String{formatValidator}, validators...),
	}
}

func Default(value string, validators ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{
		Optional:   true,
		Computed:   true,
		Validators: append([]validator.String{formatValidator}, validators...),
		Default:    stringdefault.StaticString(value),
	}
}

func Get(s Type, data map[string]any, key string) {
	if !s.IsNull() && !s.IsUnknown() {
		num, unit, _ := parseString(s.ValueString())
		data[key] = num
		data[key+"Unit"] = unit
	}
}

func Set(s *Type, data map[string]any, key string) {
	num, hasNum := getNumber(data, key)
	unit, hasUnit := data[key+"Unit"].(string)
	if !hasNum || !hasUnit || unit == "" {
		return // an empty unit means the value was never set, e.g. in a fresh project
	}
	value := composeString(num, unit)
	if value != s.ValueString()+"s" { // don't overwrite singular with plural
		*s = Value(value)
	}
}

func SetNullable(s *Type, data map[string]any, key string) {
	if unit, _ := data[key+"Unit"].(string); unit == "" {
		*s = types.StringNull()
		return
	}
	Set(s, data, key)
}

func SetDefault(s *Type, data map[string]any, key string, defaultValue string) {
	num, hasNum := getNumber(data, key)
	unit, hasUnit := data[key+"Unit"].(string)
	if !hasNum || !hasUnit || unit == "" {
		if s.IsNull() || s.IsUnknown() {
			*s = Value(defaultValue)
		}
		return
	}
	value := composeString(num, unit)
	if value != s.ValueString()+"s" {
		*s = Value(value)
	}
}

func GetMinutes(s Type, data map[string]any, key string) {
	if !s.IsNull() && !s.IsUnknown() {
		seconds, _ := getSeconds(s.ValueString())
		minutes := seconds / 60
		data[key] = minutes
	}
}

func SetMinutes(s *Type, data map[string]any, key string) {
	if num, ok := getNumber(data, key); ok {
		value := composeString(num, "minutes")
		// compare incoming value to existing value in seconds, since an existing value
		// might have a been set with different units
		a, _ := getSeconds(value)
		b, ok := getSeconds(s.ValueString())
		// only set if there's no existing value or the value is different, since in
		// the latter case we can assume it's a state refresh
		if !ok || a != b {
			*s = Value(value)
		}
	}
	if s.IsUnknown() {
		*s = Value("")
	}
}

func SetMinutesDefault(s *Type, data map[string]any, key string, defaultValue string) {
	if _, ok := getNumber(data, key); !ok && (s.IsNull() || s.IsUnknown()) {
		*s = Value(defaultValue)
		return
	}
	SetMinutes(s, data, key)
}

// GetSeconds returns the duration in seconds, for comparing two values that may use different units. Not ok when null, unknown or unparseable.
func GetSeconds(s Type) (int64, bool) {
	if s.IsNull() || s.IsUnknown() {
		return 0, false
	}
	return getSeconds(s.ValueString())
}

// IsAttribute reports whether an attribute holds a duration, so callers comparing against a schema default compare lengths of time, not
// strings: "1 week" and "1 weeks" are the same duration written two ways.
func IsAttribute(attribute schema.Attribute) bool {
	s, ok := attribute.(schema.StringAttribute)
	if !ok {
		return false
	}
	return slices.ContainsFunc(s.Validators, func(v validator.String) bool {
		_, ok := v.(*durationValidator)
		return ok
	})
}

// Utils

var units = []string{"seconds", "minutes", "hours", "days", "weeks"}

func composeString(num int64, unit string) string {
	return fmt.Sprintf("%d %s", num, unit)
}

func parseString(s string) (num int64, unit string, ok bool) {
	parts := strings.Split(s, " ")
	if len(parts) != 2 {
		return
	}
	for _, r := range parts[0] {
		if r < '0' || r > '9' {
			return
		}
	}
	num, err := strconv.ParseInt(parts[0], 10, 32)
	if err != nil || num > 1000 {
		return
	}
	unit = strings.TrimSuffix(parts[1], "s") + "s"
	if !slices.Contains(units, unit) {
		return
	}
	return num, unit, true
}

func getNumber(data map[string]any, key string) (n int64, ok bool) {
	n, ok = data[key].(int64)
	if flt, isFloat := data[key].(float64); isFloat {
		ok = true
		n = int64(flt)
	}
	return
}
