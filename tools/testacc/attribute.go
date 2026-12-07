package testacc

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/descope/terraform-provider-descope/internal/provider"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var AttributeIsSet = struct{ int }{1}
var AttributeIsNotSet = struct{ int }{-1}

func AttributeMatchesPattern(pattern string) func(string) error {
	re := regexp.MustCompile(pattern)
	return func(s string) error {
		if !re.MatchString(s) {
			return fmt.Errorf("expected value to match pattern '%s', got '%s'", pattern, s)
		}
		return nil
	}
}

func AttributeMatchesJSON(object string) func(string) error {
	expected, err := convertJSON(object)
	if err != nil {
		panic(err.Error())
	}
	return func(s string) error {
		actual, err := convertJSON(s)
		if err != nil {
			return err
		}
		if actual != expected {
			return fmt.Errorf("expected value to match JSON '%s', got '%s'", expected, actual)
		}
		return nil
	}
}

func AttributeHasPrefix(prefix string) func(string) error {
	return func(s string) error {
		if !strings.HasPrefix(s, prefix) {
			return fmt.Errorf("expected value with prefix %s, got '%s'", prefix, s)
		}
		return nil
	}
}

func convertJSON(s string) (string, error) {
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return "", fmt.Errorf("failed to unmarshal JSON attribute value: %s", err.Error())
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON attribute value: %s", err.Error())
	}
	return string(b), nil
}

func requireNotNumberOrBool(resourceType, key string) {
	t := attributeType(resourceType, key)
	if t != nil && (t.Is(tftypes.Number) || t.Is(tftypes.Bool)) {
		panic(fmt.Sprintf("AttributeIsSet passes for %s even when the server leaves it out, since the number and bool setters fall back to 0 and false: check its value or use AttributeMatchesPattern", key))
	}
}

func attributeType(resourceType, key string) tftypes.Type {
	t := resourceSchemaType(resourceType)
	for part := range strings.SplitSeq(key, ".") {
		switch v := t.(type) {
		case tftypes.Object:
			t = v.AttributeTypes[part]
		case tftypes.List:
			t = v.ElementType
		case tftypes.Set:
			t = v.ElementType
		case tftypes.Map:
			t = v.ElementType
		default:
			return nil
		}
		if t == nil || part == "#" || part == "%" {
			return nil
		}
	}
	return t
}

var resourceSchemaTypes = sync.OnceValue(func() map[string]tftypes.Type {
	ctx := context.Background()
	types := map[string]tftypes.Type{}
	for _, newResource := range provider.NewDescopeProvider("test")().Resources(ctx) {
		res := newResource()
		metadata := fwresource.MetadataResponse{}
		res.Metadata(ctx, fwresource.MetadataRequest{ProviderTypeName: "descope"}, &metadata)
		schema := fwresource.SchemaResponse{}
		res.Schema(ctx, fwresource.SchemaRequest{}, &schema)
		types[metadata.TypeName] = schema.Schema.Type().TerraformType(ctx)
	}
	return types
})

func resourceSchemaType(resourceType string) tftypes.Type {
	return resourceSchemaTypes()["descope_"+resourceType]
}
