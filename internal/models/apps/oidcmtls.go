package apps

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/intattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/listattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/types/objtype"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var OIDCAppMTLSClientAuthMethodsAttributes = map[string]schema.Attribute{
	"tls_client_auth":             listattr.Default[OIDCAppMTLSCredentialModel](OIDCAppMTLSCredentialAttributes),
	"self_signed_tls_client_auth": listattr.Default[OIDCAppMTLSCredentialModel](OIDCAppMTLSCredentialAttributes),
}

type OIDCAppMTLSClientAuthMethodsModel struct {
	TLSClientAuth           listattr.Type[OIDCAppMTLSCredentialModel] `tfsdk:"tls_client_auth"`
	SelfSignedTLSClientAuth listattr.Type[OIDCAppMTLSCredentialModel] `tfsdk:"self_signed_tls_client_auth"`
}

func (m *OIDCAppMTLSClientAuthMethodsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	if len(m.TLSClientAuth.Elements()) > 0 {
		method := map[string]any{}
		listattr.Get(m.TLSClientAuth, method, "credentials", h)
		data["tlsClientAuth"] = method
	}
	if len(m.SelfSignedTLSClientAuth.Elements()) > 0 {
		method := map[string]any{}
		listattr.Get(m.SelfSignedTLSClientAuth, method, "credentials", h)
		data["selfSignedTlsClientAuth"] = method
	}
	return data
}

func (m *OIDCAppMTLSClientAuthMethodsModel) SetValues(h *helpers.Handler, data map[string]any) {
	tlsClientAuth, _ := data["tlsClientAuth"].(map[string]any)
	listattr.Set(&m.TLSClientAuth, tlsClientAuth, "credentials", h)
	selfSignedTLSClientAuth, _ := data["selfSignedTlsClientAuth"].(map[string]any)
	listattr.Set(&m.SelfSignedTLSClientAuth, selfSignedTLSClientAuth, "credentials", h)
}

func setOIDCAppMTLSClientAuthMethods(h *helpers.Handler, data map[string]any, methods *objattr.Type[OIDCAppMTLSClientAuthMethodsModel]) {
	if !methods.IsSet() && !hasMTLSCredentials(data) {
		*methods = objtype.NewNullValue[OIDCAppMTLSClientAuthMethodsModel](h.Ctx)
		return
	}
	setOIDCAppObject(h, data, "mtlsClientAuthMethods", methods)
}

func hasMTLSCredentials(data map[string]any) bool {
	methods, _ := data["mtlsClientAuthMethods"].(map[string]any)
	for _, key := range []string{"tlsClientAuth", "selfSignedTlsClientAuth"} {
		method, _ := methods[key].(map[string]any)
		if credentials, _ := method["credentials"].([]any); len(credentials) > 0 {
			return true
		}
	}
	return false
}

// Credential

var OIDCAppMTLSCredentialAttributes = map[string]schema.Attribute{
	"id":         stringattr.Default(""),
	"name":       stringattr.Required(),
	"subject_dn": stringattr.Default(""),
	"pem":        stringattr.Required(),
	"created_at": intattr.Default(0),
	"thumbprint": schema.StringAttribute{Computed: true},
}

type OIDCAppMTLSCredentialModel struct {
	ID         stringattr.Type `tfsdk:"id"`
	Name       stringattr.Type `tfsdk:"name"`
	SubjectDN  stringattr.Type `tfsdk:"subject_dn"`
	PEM        stringattr.Type `tfsdk:"pem"`
	CreatedAt  intattr.Type    `tfsdk:"created_at"`
	Thumbprint stringattr.Type `tfsdk:"thumbprint"`
}

func (m *OIDCAppMTLSCredentialModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.ID, data, "id")
	stringattr.Get(m.Name, data, "name")
	stringattr.Get(m.SubjectDN, data, "subjectDn")
	stringattr.Get(m.PEM, data, "pem")
	intattr.Get(m.CreatedAt, data, "createdAt")
	return data
}

func (m *OIDCAppMTLSCredentialModel) SetValues(h *helpers.Handler, data map[string]any) {
	setStringOrEmpty(&m.ID, data, "id")
	stringattr.Set(&m.Name, data, "name")
	setStringOrEmpty(&m.SubjectDN, data, "subjectDn")
	stringattr.Set(&m.PEM, data, "pem")
	m.CreatedAt = intattr.Value(0)
	intattr.Set(&m.CreatedAt, data, "createdAt")
	setStringOrEmpty(&m.Thumbprint, data, "thumbprint")
}
