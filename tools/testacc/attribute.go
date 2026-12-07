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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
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
	if attr := schemaAttribute(resourceType, key); attr != nil && isNumberOrBool(attr) {
		panic(fmt.Sprintf("AttributeIsSet passes for %s even when the server leaves it out, since the number and bool setters fall back to 0 and false: check its value or use AttributeMatchesPattern", key))
	}
}

func requireNotFallbackValue(resourceType, key, value string) {
	if value != "0" && value != "false" {
		return
	}
	attr := schemaAttribute(resourceType, key)
	if attr != nil && isNumberOrBool(attr) && attr.IsComputed() && !attr.IsOptional() && !attr.IsRequired() {
		panic(fmt.Sprintf("checking %s for %s passes even when the server leaves it out, since the number and bool setters fall back to 0 and false: check a value only the server sets", key, value))
	}
}

func isNumberOrBool(attr schema.Attribute) bool {
	t := attr.GetType().TerraformType(context.Background())
	return t.Is(tftypes.Number) || t.Is(tftypes.Bool)
}

func schemaAttribute(resourceType, key string) schema.Attribute {
	attrs := resourceSchemas()["descope_"+resourceType]
	var attr schema.Attribute
	element := false
	for part := range strings.SplitSeq(key, ".") {
		if attrs == nil || part == "#" || part == "%" {
			return nil
		}
		if element {
			element = false
			continue
		}
		if attr = attrs[part]; attr == nil {
			return nil
		}
		switch a := attr.(type) {
		case schema.SingleNestedAttribute:
			attrs = a.Attributes
		case schema.ListNestedAttribute:
			attrs, element = a.NestedObject.Attributes, true
		case schema.SetNestedAttribute:
			attrs, element = a.NestedObject.Attributes, true
		case schema.MapNestedAttribute:
			attrs, element = a.NestedObject.Attributes, true
		default:
			attrs = nil
		}
	}
	return attr
}

var resourceSchemas = sync.OnceValue(func() map[string]map[string]schema.Attribute {
	ctx := context.Background()
	schemas := map[string]map[string]schema.Attribute{}
	for _, newResource := range provider.NewDescopeProvider("test")().Resources(ctx) {
		res := newResource()
		metadata := fwresource.MetadataResponse{}
		res.Metadata(ctx, fwresource.MetadataRequest{ProviderTypeName: "descope"}, &metadata)
		response := fwresource.SchemaResponse{}
		res.Schema(ctx, fwresource.SchemaRequest{}, &response)
		schemas[metadata.TypeName] = response.Schema.Attributes
	}
	return schemas
})
