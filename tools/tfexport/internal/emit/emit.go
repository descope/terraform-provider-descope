package emit

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/descope/terraform-provider-descope/tools/tfexport/internal/prune"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/zclconf/go-cty/cty"
)

type Resource struct {
	Type         string // the Terraform resource type, e.g. "descope_flow"
	Label        string // the unique resource label
	EntityID     string // the server-side entity ID, for cross-resource references
	ImportID     string // the ID for the resource's import block
	Scope        string // the method or app_id value for scoped resources
	HasProjectID bool
	HasMethod    bool
	HasAppID     bool
	Attrs        []prune.Attr
}

type Plan struct {
	ProjectID      string
	ProjectAddress hcl.Traversal
	ImportPrefix   hcl.Traversal
	NamePrefix     string
	Resources      []Resource
}

func Write(ctx context.Context, outDir string, plan *Plan) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	slices.SortFunc(plan.Resources, func(a, b Resource) int {
		if c := strings.Compare(areaFile(a.Type), areaFile(b.Type)); c != 0 {
			return c
		}
		if c := strings.Compare(a.Type, b.Type); c != 0 {
			return c
		}
		return strings.Compare(a.Label, b.Label)
	})

	files := map[string]*hclwrite.File{}
	fileBody := func(name string) *hclwrite.Body {
		file, ok := files[name]
		if !ok {
			file = hclwrite.NewEmptyFile()
			files[name] = file
		} else {
			file.Body().AppendNewline()
		}
		return file.Body()
	}

	refs := references(plan)
	permissionRefs := nameReferences(ctx, plan, "descope_permission")
	roleRefs := nameReferences(ctx, plan, "descope_role")
	inboundAppAttributeRefs := resourceReferences(plan, "descope_inbound_app_attribute")
	projectRef := projectReference(plan)

	type prepared struct {
		resource Resource
		files    map[string]string
	}
	resources := make([]prepared, 0, len(plan.Resources))
	for _, resource := range plan.Resources {
		files, err := extractFiles(ctx, outDir, plan.NamePrefix, &resource)
		if err != nil {
			return fmt.Errorf("extracting files for %s.%s: %w", resource.Type, resource.Label, err)
		}
		resources = append(resources, prepared{resource: resource, files: files})
	}

	// a variable name is only known to collide once every resource has claimed one, so this pass runs for the claims alone
	claimed := &variables{claims: map[string]map[string]bool{}}
	scratch := hclwrite.NewEmptyFile()
	for _, entry := range resources {
		if err := resourceBody(ctx, scratch.Body(), entry.resource, refs, permissionRefs, roleRefs, inboundAppAttributeRefs, projectRef, entry.files, claimed); err != nil {
			return fmt.Errorf("emitting %s.%s: %w", entry.resource.Type, entry.resource.Label, err)
		}
	}

	vars := &variables{qualify: claimed.conflicts()}
	for _, entry := range resources {
		body := fileBody(areaFile(entry.resource.Type))
		block := body.AppendNewBlock("resource", []string{entry.resource.Type, entry.resource.Label})
		if err := resourceBody(ctx, block.Body(), entry.resource, refs, permissionRefs, roleRefs, inboundAppAttributeRefs, projectRef, entry.files, vars); err != nil {
			return fmt.Errorf("emitting %s.%s: %w", entry.resource.Type, entry.resource.Label, err)
		}
	}

	if plan.ProjectAddress == nil {
		writeProviderFile(fileBody("provider.tf"))
	}
	writeVariablesFile(fileBody("variables.tf"), vars.collected, projectRef == nil)
	writeImportsFile(fileBody("import.tf"), plan.Resources, plan.ImportPrefix)

	for name, file := range files {
		content := hclwrite.Format(file.Bytes())
		if strings.TrimSpace(string(content)) == "" {
			continue // e.g. variables.tf when the project supplies the id and nothing sensitive was promoted
		}
		if name != "provider.tf" {
			name = prefixed(plan.NamePrefix, name)
		}
		if err := os.WriteFile(filepath.Join(outDir, name), content, 0o644); err != nil {
			return err
		}
	}
	return nil
}

type variable struct {
	name        string
	description string
}

// variables allocates the names of the generated secret variables, which share one namespace across every resource type
// while resource labels are only unique within one type.
type variables struct {
	collected []variable
	claims    map[string]map[string]bool // short name -> the resources that claimed it, gathered on the first pass
	qualify   map[string]bool            // short names that more than one resource claimed, so every claimant takes the longer form
	taken     map[string]bool
}

func (v *variables) assign(resource Resource, short, attribute string) string {
	if v.claims != nil {
		claimants := v.claims[short]
		if claimants == nil {
			claimants = map[string]bool{}
			v.claims[short] = claimants
		}
		claimants[resource.Type+"."+resource.Label] = true
	}
	name := short
	if v.qualify[short] {
		name = sanitizeLabel(strings.TrimPrefix(resource.Type, "descope_") + "_" + short)
	}
	if v.taken == nil {
		v.taken = map[string]bool{}
	}
	for base, suffix := name, 2; v.taken[name]; suffix++ {
		name = fmt.Sprintf("%s_%d", base, suffix)
	}
	v.taken[name] = true
	v.collected = append(v.collected, variable{
		name:        name,
		description: fmt.Sprintf("Secret value for the %s attribute of %s.%s", attribute, resource.Type, resource.Label),
	})
	return name
}

func (v *variables) conflicts() map[string]bool {
	qualify := map[string]bool{}
	for short, claimants := range v.claims {
		if len(claimants) > 1 {
			qualify[short] = true
		}
	}
	return qualify
}

func resourceBody(ctx context.Context, body *hclwrite.Body, resource Resource, refs, permissionRefs, roleRefs, inboundAppAttributeRefs map[string]hcl.Traversal, projectRef hcl.Traversal, files map[string]string, vars *variables) error {
	if resource.HasProjectID {
		if projectRef == nil {
			projectRef = hcl.Traversal{hcl.TraverseRoot{Name: "var"}, hcl.TraverseAttr{Name: "project_id"}}
		}
		body.SetAttributeTraversal("project_id", projectRef)
	}
	if resource.HasMethod && resource.Scope != "" {
		body.SetAttributeValue("method", cty.StringVal(resource.Scope))
	}
	if resource.HasAppID && resource.Scope != "" {
		if traversal, ok := refs[resource.Scope]; ok {
			body.SetAttributeTraversal("app_id", traversal)
		} else {
			body.SetAttributeValue("app_id", cty.StringVal(resource.Scope))
		}
	}

	attrs := slices.Clone(resource.Attrs)
	slices.SortStableFunc(attrs, func(a, b prune.Attr) int {
		if (a.Name == "name") != (b.Name == "name") {
			if a.Name == "name" {
				return -1
			}
			return 1
		}
		return 0
	})

	for _, attr := range attrs {
		if relative, ok := files[attr.Name]; ok {
			body.SetAttributeRaw(attr.Name, hclwrite.Tokens{
				{Type: hclsyntax.TokenIdent, Bytes: []byte(fileTokens(relative))},
			})
			continue
		}
		if resource.Type == "descope_role" && attr.Name == "permissions" {
			if tokens, ok := permissionListTokens(ctx, attr, permissionRefs); ok {
				body.SetAttributeRaw(attr.Name, tokens)
				continue
			}
		}
		if (resource.Type == "descope_auth_access_policy" || resource.Type == "descope_policy_rule_settings") && attr.Name == "rule_ids" {
			if tokens, ok := permissionListTokens(ctx, attr, refs); ok {
				body.SetAttributeRaw(attr.Name, tokens)
				continue
			}
		}
		if resource.Type == "descope_password_settings" && attr.Name == "role_policies" && attr.IsElements {
			tokens, err := rolePolicyTokens(ctx, attr, resource, refs, roleRefs, vars)
			if err != nil {
				return err
			}
			body.SetAttributeRaw(attr.Name, tokens)
			continue
		}
		tokens, err := attrTokens(ctx, attr, resource, refs, resource.Label, vars)
		if err != nil {
			return err
		}
		body.SetAttributeRaw(attr.Name, tokens)
	}
	if resource.Type == "descope_inbound_app" {
		if tokens, ok := customAttributeDependencies(ctx, resource, inboundAppAttributeRefs); ok {
			body.SetAttributeRaw("depends_on", tokens)
		}
	}
	return nil
}

func customAttributeDependencies(ctx context.Context, resource Resource, attributeRefs map[string]hcl.Traversal) (hclwrite.Tokens, bool) {
	for _, attr := range resource.Attrs {
		if attr.Name != "custom_attributes" {
			continue
		}
		document, ok := stringValue(ctx, attr.Value)
		if !ok {
			return nil, false
		}
		values := map[string]any{}
		if err := json.Unmarshal([]byte(document), &values); err != nil {
			return nil, false
		}
		var dependencies []hclwrite.Tokens
		for _, name := range slices.Sorted(maps.Keys(values)) {
			if traversal, ok := attributeRefs[name]; ok {
				dependencies = append(dependencies, hclwrite.TokensForTraversal(traversal))
			}
		}
		if len(dependencies) == 0 {
			return nil, false
		}
		return hclwrite.TokensForTuple(dependencies), true
	}
	return nil, false
}

func attrTokens(ctx context.Context, attr prune.Attr, resource Resource, refs map[string]hcl.Traversal, prefix string, vars *variables) (hclwrite.Tokens, error) {
	if attr.Placeholder {
		name := vars.assign(resource, sanitizeLabel(prefix+"_"+attr.Name), attr.Name)
		return hclwrite.TokensForTraversal(hcl.Traversal{hcl.TraverseRoot{Name: "var"}, hcl.TraverseAttr{Name: name}}), nil
	}
	if attr.IsNested {
		return objectTokens(ctx, attr.Nested, resource, refs, prefix+"_"+attr.Name, vars)
	}
	if attr.IsElements {
		elements := make([]hclwrite.Tokens, 0, len(attr.Elements))
		for i, element := range attr.Elements {
			// a single element needs no index, and most lists have one; more than one and the index is what keeps their variables apart
			elementPrefix := prefix + "_" + attr.Name
			if len(attr.Elements) > 1 {
				elementPrefix = fmt.Sprintf("%s_%d", elementPrefix, i)
			}
			tokens, err := objectTokens(ctx, element, resource, refs, elementPrefix, vars)
			if err != nil {
				return nil, err
			}
			elements = append(elements, tokens)
		}
		return hclwrite.TokensForTuple(elements), nil
	}
	if resource.Type == "descope_policy_rule" && (attr.Name == "principal_ids" || attr.Name == "ids") {
		if tokens, ok := permissionListTokens(ctx, attr, refs); ok {
			return tokens, nil
		}
	}
	if s, ok := stringValue(ctx, attr.Value); ok && s != resource.EntityID { // no self-references
		if traversal, ok := refs[s]; ok {
			return hclwrite.TokensForTraversal(traversal), nil
		}
	}
	value, err := ctyValue(ctx, attr.Value)
	if err != nil {
		return nil, err
	}
	return hclwrite.TokensForValue(value), nil
}

func objectTokens(ctx context.Context, attrs []prune.Attr, resource Resource, refs map[string]hcl.Traversal, prefix string, vars *variables) (hclwrite.Tokens, error) {
	items := make([]hclwrite.ObjectAttrTokens, 0, len(attrs))
	for _, attr := range attrs {
		tokens, err := attrTokens(ctx, attr, resource, refs, prefix, vars)
		if err != nil {
			return nil, err
		}
		name := hclwrite.TokensForIdentifier(attr.Name)
		if !hclsyntax.ValidIdentifier(attr.Name) {
			name = hclwrite.TokensForValue(cty.StringVal(attr.Name))
		}
		items = append(items, hclwrite.ObjectAttrTokens{
			Name:  name,
			Value: tokens,
		})
	}
	return hclwrite.TokensForObject(items), nil
}

func writeProviderFile(body *hclwrite.Body) {
	terraform := body.AppendNewBlock("terraform", nil)
	providers := terraform.Body().AppendNewBlock("required_providers", nil)
	providers.Body().SetAttributeValue("descope", cty.ObjectVal(map[string]cty.Value{
		"source": cty.StringVal("descope/descope"),
	}))
	body.AppendNewline()
	provider := body.AppendNewBlock("provider", []string{"descope"})
	provider.Body().AppendUnstructuredTokens(hclwrite.Tokens{
		{Type: hclsyntax.TokenComment, Bytes: []byte("# authenticates with the DESCOPE_MANAGEMENT_KEY environment variable\n")},
	})
}

func writeVariablesFile(body *hclwrite.Body, variables []variable, declareProjectID bool) {
	first := true
	if declareProjectID {
		block := body.AppendNewBlock("variable", []string{"project_id"})
		block.Body().SetAttributeValue("description", cty.StringVal("The ID of the Descope project"))
		block.Body().SetAttributeTraversal("type", hcl.Traversal{hcl.TraverseRoot{Name: "string"}})
		first = false
	}

	slices.SortFunc(variables, func(a, b variable) int { return strings.Compare(a.name, b.name) })
	variables = slices.CompactFunc(variables, func(a, b variable) bool { return a.name == b.name })
	for _, v := range variables {
		if !first {
			body.AppendNewline()
		}
		first = false
		block := body.AppendNewBlock("variable", []string{v.name})
		block.Body().SetAttributeValue("description", cty.StringVal(v.description))
		block.Body().SetAttributeTraversal("type", hcl.Traversal{hcl.TraverseRoot{Name: "string"}})
		block.Body().SetAttributeValue("sensitive", cty.True)
	}
}

func writeImportsFile(body *hclwrite.Body, resources []Resource, prefix hcl.Traversal) {
	for i, resource := range resources {
		if i > 0 {
			body.AppendNewline()
		}
		block := body.AppendNewBlock("import", nil)
		to := hcl.Traversal{hcl.TraverseRoot{Name: resource.Type}, hcl.TraverseAttr{Name: resource.Label}}
		if prefix != nil {
			to = append(slices.Clone(prefix), hcl.TraverseAttr{Name: resource.Type}, hcl.TraverseAttr{Name: resource.Label})
		}
		block.Body().SetAttributeTraversal("to", to)
		block.Body().SetAttributeValue("id", cty.StringVal(resource.ImportID))
	}
}

func areaFile(resourceType string) string {
	if strings.HasSuffix(resourceType, "_connector") {
		return "connectors.tf"
	}
	switch resourceType {
	case "descope_project":
		return "project.tf"
	case "descope_flow", "descope_widget", "descope_styles":
		return "flows.tf"
	case "descope_email_template", "descope_text_template", "descope_jwt_template":
		return "templates.tf"
	case "descope_oidc_app", "descope_saml_app", "descope_wsfed_app", "descope_inbound_app", "descope_outbound_app", "descope_app_role", "descope_app_permission":
		return "apps.tf"
	case "descope_role", "descope_permission":
		return "authorization.tf"
	case "descope_admin_portal", "descope_fga_schema", "descope_session_migration", "descope_auth_access_rule", "descope_auth_access_policy", "descope_policy_rule":
		return "auth.tf"
	}
	if strings.HasSuffix(resourceType, "_settings") {
		return "auth.tf"
	}
	return "misc.tf"
}

func permissionListTokens(ctx context.Context, attr prune.Attr, nameRefs map[string]hcl.Traversal) (hclwrite.Tokens, bool) {
	value, err := ctyValue(ctx, attr.Value)
	if err != nil || value.IsNull() || !value.CanIterateElements() {
		return nil, false
	}
	var elements []hclwrite.Tokens
	substituted := false
	for iterator := value.ElementIterator(); iterator.Next(); {
		_, element := iterator.Element()
		if element.Type() != cty.String || element.IsNull() {
			return nil, false
		}
		if traversal, ok := nameRefs[element.AsString()]; ok {
			elements = append(elements, hclwrite.TokensForTraversal(traversal))
			substituted = true
		} else {
			elements = append(elements, hclwrite.TokensForValue(element))
		}
	}
	if !substituted {
		return nil, false
	}
	return hclwrite.TokensForTuple(elements), true
}

func rolePolicyTokens(ctx context.Context, attr prune.Attr, resource Resource, refs, roleRefs map[string]hcl.Traversal, vars *variables) (hclwrite.Tokens, error) {
	elements := make([]hclwrite.Tokens, 0, len(attr.Elements))
	for _, element := range attr.Elements {
		items := make([]hclwrite.ObjectAttrTokens, 0, len(element))
		for _, field := range element {
			if field.Name == "roles" {
				if tokens, ok := permissionListTokens(ctx, field, roleRefs); ok {
					items = append(items, hclwrite.ObjectAttrTokens{Name: hclwrite.TokensForIdentifier(field.Name), Value: tokens})
					continue
				}
			}
			tokens, err := attrTokens(ctx, field, resource, refs, resource.Label+"_"+attr.Name, vars)
			if err != nil {
				return nil, err
			}
			items = append(items, hclwrite.ObjectAttrTokens{Name: hclwrite.TokensForIdentifier(field.Name), Value: tokens})
		}
		elements = append(elements, hclwrite.TokensForObject(items))
	}
	return hclwrite.TokensForTuple(elements), nil
}
