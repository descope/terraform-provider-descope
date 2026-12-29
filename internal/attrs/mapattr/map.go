package mapattr

import (
	"context"
	"fmt"

	"github.com/descope/terraform-provider-descope/internal/attrs/types/maptype"
	"github.com/descope/terraform-provider-descope/internal/attrs/types/objtype"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

type Type[T any] = maptype.MapValueOf[T]

func Value[T any](values map[string]*T) Type[T] {
	return valueOf(context.Background(), values)
}

func Empty[T any]() Type[T] {
	return valueOf(context.Background(), map[string]*T{})
}

func valueOf[T any](ctx context.Context, values map[string]*T) Type[T] {
	return helpers.Require(maptype.NewValue(ctx, values))
}

// Optional keeps the stored value when the attribute is omitted, so an explicit empty map is what clears it
func Optional[T any](attributes map[string]schema.Attribute, extras ...any) schema.MapNestedAttribute {
	mapValidators, objectValidators := parseExtras(extras)
	return schema.MapNestedAttribute{
		Optional:      true,
		Computed:      true,
		NestedObject:  schema.NestedAttributeObject{Attributes: attributes, Validators: objectValidators},
		CustomType:    maptype.NewType[T](context.Background()),
		Validators:    mapValidators,
		PlanModifiers: []planmodifier.Map{helpers.UseValidStateForUnknown()},
	}
}

func parseExtras(extras []any) (mapValidators []validator.Map, objectValidators []validator.Object) {
	for _, e := range extras {
		switch v := e.(type) {
		case validator.Map:
			mapValidators = append(mapValidators, v)
		case validator.Object:
			objectValidators = append(objectValidators, v)
		default:
			panic(fmt.Sprintf("unexpected extra value of type %T in map attribute", e))
		}
	}
	return
}

func Get[T any, M helpers.Model[T]](s Type[T], data map[string]any, key string, h *helpers.Handler) {
	if s.IsNull() || s.IsUnknown() {
		return
	}

	elems, diags := s.ToMap(h.Ctx)
	h.Diagnostics.Append(diags...)
	if diags.HasError() {
		return
	}

	result := map[string]any{}
	for k, v := range elems {
		var m M = v
		result[k] = m.Values(h)
	}

	data[key] = result
}

func Set[T any, M helpers.Model[T]](s *Type[T], data map[string]any, key string, h *helpers.Handler) {
	values, _ := data[key].(map[string]any)

	elems := map[string]*T{}
	current := s.Elements()
	for k, v := range values {
		var element M
		if c, ok := current[k]; ok && !c.IsNull() && !c.IsUnknown() {
			element, _ = objtype.NewObjectWith[T](h.Ctx, c)
		}
		if element == nil {
			element = new(T)
		}
		if modelData, ok := v.(map[string]any); ok {
			element.SetValues(h, modelData)
		}
		elems[k] = element
	}

	*s = valueOf(h.Ctx, elems)
}
