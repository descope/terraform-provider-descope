package inboundapp_test

import (
	"context"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/mapattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/inboundapp"
	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func newIDJAGTargetClient(targetClientID string, continuation bool) *inboundapp.IDJAGTargetClientModel {
	return &inboundapp.IDJAGTargetClientModel{TargetClientID: types.StringValue(targetClientID), Continuation: types.BoolValue(continuation)}
}

func TestInboundAppIDJAGTargetClientValidation(t *testing.T) {
	testCases := []struct {
		name   string
		client *inboundapp.IDJAGTargetClientModel
		valid  bool
	}{
		{"target client id", newIDJAGTargetClient("client-at-target", false), true},
		{"continuation", newIDJAGTargetClient("", true), true},
		{"both", newIDJAGTargetClient("client-at-target", true), true},
		{"neither", newIDJAGTargetClient("", false), false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if diags := validate(t, tc.client); diags.HasError() == tc.valid {
				t.Errorf("expected valid=%t, got %v", tc.valid, diags)
			}
		})
	}
	t.Run("unknown target client id is not validated", func(t *testing.T) {
		client := newIDJAGTargetClient("", false)
		client.TargetClientID = types.StringUnknown()
		if diags := validate(t, client); diags.HasError() {
			t.Errorf("expected an unknown target client id to pass validation, got %v", diags)
		}
	})
}

func TestInboundAppIDJAGTargetClientsKeys(t *testing.T) {
	targets, ok := inboundapp.InboundAppAttributes["id_jag_target_clients"].(schema.MapNestedAttribute)
	if !ok {
		t.Fatalf("expected id_jag_target_clients to be a map nested attribute")
	}
	ctx := context.Background()
	for key, wantErr := range map[string]bool{
		"https://api.example.com":       false,
		strings.Repeat("a", 1000):       false,
		strings.Repeat("a", 1001):       true,
		"":                              true,
		" https://api.example.com":      true,
		"https://api.example.com\n":     true,
		"\u00a0https://api.example.com": true,
		"https://api.example.com\v":     true,
		"https://api.example.com\u3000": true,
		"https://a\nb.example.com":      false,
	} {
		value := types.MapValueMust(types.StringType, map[string]attr.Value{key: types.StringValue("")})
		resp := &validator.MapResponse{}
		for _, v := range targets.Validators {
			v.ValidateMap(ctx, validator.MapRequest{Path: path.Root("id_jag_target_clients"), ConfigValue: value}, resp)
		}
		if resp.Diagnostics.HasError() != wantErr {
			t.Errorf("key %q: expected error %v, got %v", key, wantErr, resp.Diagnostics)
		}
	}

	nullEntry := types.MapValueMust(types.StringType, map[string]attr.Value{"https://api.example.com": types.StringNull()})
	resp := &validator.MapResponse{}
	for _, v := range targets.Validators {
		v.ValidateMap(ctx, validator.MapRequest{Path: path.Root("id_jag_target_clients"), ConfigValue: nullEntry}, resp)
	}
	if !resp.Diagnostics.HasError() {
		t.Error("expected a null map entry to be rejected")
	}
}

func TestInboundAppIDJAGTargetClientsValues(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	m := newInboundAppModel(t, tftypes.NewValue(tftypes.String, "confidential"))
	m.IDJAGTargetClients = mapattr.Value(map[string]*inboundapp.IDJAGTargetClientModel{
		"https://api.example.com":     newIDJAGTargetClient("client-at-target", false),
		"https://gateway.example.com": newIDJAGTargetClient("", true),
	})
	expected := map[string]any{
		"https://api.example.com":     map[string]any{"targetClientId": "client-at-target", "continuation": false},
		"https://gateway.example.com": map[string]any{"targetClientId": "", "continuation": true},
	}
	if values := m.Values(h)["idJagTargetClients"]; !reflect.DeepEqual(values, expected) {
		t.Errorf("expected target clients to be sent as %v, got %v", expected, values)
	}

	m.IDJAGTargetClients = mapattr.Empty[inboundapp.IDJAGTargetClientModel]()
	if values := m.Values(h)["idJagTargetClients"]; !reflect.DeepEqual(values, map[string]any{}) {
		t.Errorf("expected no target clients to be sent as an empty map so the stored ones are cleared, got %v", values)
	}

	m.IDJAGTargetClients = mapattr.Type[inboundapp.IDJAGTargetClientModel]{}
	if values, ok := m.Values(h)["idJagTargetClients"]; ok {
		t.Errorf("expected unset target clients to not be sent, got %v", values)
	}
}

func TestInboundAppIDJAGTargetClientsSetValues(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	m := newInboundAppModel(t, tftypes.NewValue(tftypes.String, "confidential"))
	m.SetValues(h, map[string]any{"idJagTargetClients": map[string]any{
		"https://api.example.com":     map[string]any{"targetClientId": "client-at-target"},
		"https://gateway.example.com": map[string]any{"continuation": true},
	}})
	clients, diags := m.IDJAGTargetClients.ToMap(context.Background())
	if diags.HasError() {
		t.Fatalf("failed to read target clients: %v", diags)
	}
	got := map[string]string{}
	for k, v := range clients {
		got[k] = fmt.Sprintf("%s/%t", v.TargetClientID.ValueString(), v.Continuation.ValueBool())
	}
	expected := map[string]string{"https://api.example.com": "client-at-target/false", "https://gateway.example.com": "/true"}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("expected fields omitted by the server to be read back as their defaults, got %v", got)
	}

	m.SetValues(h, map[string]any{"idJagTargetClients": map[string]any{"https://gateway.example.com": map[string]any{"targetClientId": "c"}}})
	clients, diags = m.IDJAGTargetClients.ToMap(context.Background())
	if diags.HasError() || clients["https://gateway.example.com"].Continuation.ValueBool() {
		t.Errorf("expected a continuation turned off on the server to be read back, got %v", clients)
	}
	for k, v := range clients {
		if v.TargetClientID.IsNull() || v.Continuation.IsNull() {
			t.Errorf("expected no null fields for %s, got %v", k, v)
		}
	}

	m.SetValues(h, map[string]any{})
	if m.IDJAGTargetClients.IsNull() || len(m.IDJAGTargetClients.Elements()) != 0 {
		t.Errorf("expected target clients omitted by the server to be read back as an empty map, got %v", m.IDJAGTargetClients)
	}
}

func TestInboundAppIDJAGTargetClientsConfigValidation(t *testing.T) {
	p := testacc.Project(t)
	a := testacc.InboundApp(t)
	testacc.Run(t,
		// A resource URI longer than the backend accepts fails at plan time
		resource.TestStep{
			PlanOnly: true,
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				id_jag_target_clients = {
					"`+strings.Repeat("a", 1001)+`" = { target_client_id = "client-at-target" }
				}
			`),
			ExpectError: regexp.MustCompile(`id_jag_target_clients`),
		},
		// The backend trims keys, so a key with surrounding spaces would not read back as written
		resource.TestStep{
			PlanOnly: true,
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				id_jag_target_clients = {
					" https://api.example.com" = { target_client_id = "client-at-target" }
				}
			`),
			ExpectError: regexp.MustCompile(`id_jag_target_clients`),
		},
		// An entry with neither a target client id nor continuation does nothing and is not stored
		resource.TestStep{
			PlanOnly: true,
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				id_jag_target_clients = {
					"https://api.example.com" = {}
				}
			`),
			ExpectError: regexp.MustCompile(`target_client_id or continuation`),
		},
	)
}

func TestInboundAppIDJAGTargetClients(t *testing.T) {
	p := testacc.Project(t)
	a := testacc.InboundApp(t)
	testacc.Run(t,
		// An app is created with no target clients by default
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
			`),
			Check: a.Check(map[string]any{
				"id_jag_target_clients.%": "0",
			}),
		},
		// A target client id and a continuation entry are set together
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
				id_jag_target_clients = {
					"https://api.example.com" = {
						target_client_id = "client-at-target"
					}
					"https://gateway.example.com" = {
						continuation = true
					}
				}
			`),
			Check: a.Check(map[string]any{
				"id_jag_target_clients.%": "2",
				"id_jag_target_clients.https://api.example.com.target_client_id":     "client-at-target",
				"id_jag_target_clients.https://api.example.com.continuation":         "false",
				"id_jag_target_clients.https://gateway.example.com.target_client_id": "",
				"id_jag_target_clients.https://gateway.example.com.continuation":     "true",
			}),
		},
		// Import reads the stored target clients back
		resource.TestStep{
			ResourceName:      a.Path(),
			ImportState:       true,
			ImportStateIdFunc: testacc.GenerateImportStateID(a.Path(), "project_id", "id"),
			ImportStateCheck: func(states []*terraform.InstanceState) error {
				if len(states) != 1 {
					return fmt.Errorf("expected one imported inbound app, got %d", len(states))
				}
				if v := states[0].Attributes["id_jag_target_clients.https://gateway.example.com.continuation"]; v != "true" {
					return fmt.Errorf("expected the continuation entry to be imported, got %q", v)
				}
				return nil
			},
		},
		// Removing a single field from an entry resets it
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
				id_jag_target_clients = {
					"https://api.example.com" = {
						target_client_id = "client-at-target"
						continuation = true
					}
					"https://gateway.example.com" = {
						continuation = true
					}
				}
			`),
			Check: a.Check(map[string]any{
				"id_jag_target_clients.https://api.example.com.target_client_id": "client-at-target",
				"id_jag_target_clients.https://api.example.com.continuation":     "true",
			}),
		},
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
				id_jag_target_clients = {
					"https://api.example.com" = {
						target_client_id = "client-at-target"
					}
					"https://gateway.example.com" = {
						continuation = true
					}
				}
			`),
			Check: a.Check(map[string]any{
				"id_jag_target_clients.https://api.example.com.target_client_id": "client-at-target",
				"id_jag_target_clients.https://api.example.com.continuation":     "false",
			}),
		},
		// Removing the attribute from the configuration keeps the target clients
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
			`),
			Check: a.Check(map[string]any{
				"id_jag_target_clients.%": "2",
			}),
		},
		// An explicit empty map clears them
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
				id_jag_target_clients = {}
			`),
			Check: a.Check(map[string]any{
				"id_jag_target_clients.%": "0",
			}),
		},
	)
}

func TestInboundAppIDJAGTargetClientIDLength(t *testing.T) {
	targetClientID, ok := inboundapp.IDJAGTargetClientAttributes["target_client_id"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected target_client_id to be a string attribute")
	}
	for value, wantErr := range map[string]bool{strings.Repeat("a", 254): false, strings.Repeat("a", 255): true} {
		resp := &validator.StringResponse{}
		for _, v := range targetClientID.Validators {
			v.ValidateString(context.Background(), validator.StringRequest{Path: path.Root("target_client_id"), ConfigValue: types.StringValue(value)}, resp)
		}
		if resp.Diagnostics.HasError() != wantErr {
			t.Errorf("target client id of %d bytes: expected error %v, got %v", len(value), wantErr, resp.Diagnostics)
		}
	}
}

func TestInboundAppIDJAGTargetClientsSchema(t *testing.T) {
	targets, ok := inboundapp.InboundAppAttributes["id_jag_target_clients"].(schema.MapNestedAttribute)
	if !ok {
		t.Fatalf("expected id_jag_target_clients to be a map nested attribute")
	}
	ctx := context.Background()

	if targets.Default != nil || len(targets.PlanModifiers) != 1 {
		t.Fatalf("expected an omitted attribute to keep the stored value instead of having a default")
	}
	stored := types.MapValueMust(types.StringType, map[string]attr.Value{"https://api.example.com": types.StringValue("")})
	for name, tc := range map[string]struct{ config, plan, want types.Map }{
		"omitted keeps the stored value": {types.MapNull(types.StringType), types.MapUnknown(types.StringType), stored},
		"an empty map clears it":         {types.MapValueMust(types.StringType, nil), types.MapValueMust(types.StringType, nil), types.MapValueMust(types.StringType, nil)},
	} {
		resp := &planmodifier.MapResponse{PlanValue: tc.plan}
		targets.PlanModifiers[0].PlanModifyMap(ctx, planmodifier.MapRequest{ConfigValue: tc.config, PlanValue: tc.plan, StateValue: stored}, resp)
		if !resp.PlanValue.Equal(tc.want) {
			t.Errorf("%s: got %v", name, resp.PlanValue)
		}
	}

	entries := map[string]attr.Value{}
	for i := range 101 {
		entries[fmt.Sprintf("https://api%d.example.com", i)] = types.StringValue("")
	}
	sizeResp := &validator.MapResponse{}
	for _, v := range targets.Validators {
		v.ValidateMap(ctx, validator.MapRequest{Path: path.Root("id_jag_target_clients"), ConfigValue: types.MapValueMust(types.StringType, entries)}, sizeResp)
	}
	if !sizeResp.Diagnostics.HasError() {
		t.Errorf("expected more than 100 entries to be rejected")
	}

	attrTypes := map[string]attr.Type{"target_client_id": types.StringType, "continuation": types.BoolType}
	for name, wantErr := range map[string]bool{"neither": true, "continuation": false} {
		entry := types.ObjectValueMust(attrTypes, map[string]attr.Value{"target_client_id": types.StringValue(""), "continuation": types.BoolValue(name == "continuation")})
		resp := &validator.ObjectResponse{}
		for _, v := range targets.NestedObject.Validators {
			v.ValidateObject(ctx, validator.ObjectRequest{Path: path.Root("id_jag_target_clients"), ConfigValue: entry}, resp)
		}
		if resp.Diagnostics.HasError() != wantErr {
			t.Errorf("entry with %s: expected error %v, got %v", name, wantErr, resp.Diagnostics)
		}
	}
}
