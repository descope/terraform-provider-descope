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
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func newIDJAGTargetClient(targetClientID string, continuation bool) *inboundapp.IDJAGTargetClientModel {
	return &inboundapp.IDJAGTargetClientModel{TargetClientID: types.StringValue(targetClientID), Continuation: types.BoolValue(continuation)}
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
		// Removing the attribute from the configuration clears the target clients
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
	)
}
