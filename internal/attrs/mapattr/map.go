package mapattr

import (
	"context"

	"github.com/descope/terraform-provider-descope/internal/attrs/types/maptype"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapdefault"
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

func Default[T any](attributes map[string]schema.Attribute, validators ...validator.Map) schema.MapNestedAttribute {
	return schema.MapNestedAttribute{
		Optional:     true,
		Computed:     true,
		NestedObject: schema.NestedAttributeObject{Attributes: attributes},
		CustomType:   maptype.NewType[T](context.Background()),
		Validators:   validators,
		Default:      mapdefault.StaticValue(Empty[T]().MapValue),
	}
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
	for k, v := range values {
		var element M = new(T)
		if modelData, ok := v.(map[string]any); ok {
			element.SetValues(h, modelData)
		}
		elems[k] = element
	}

	*s = valueOf(h.Ctx, elems)
}
