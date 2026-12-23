package settings

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// descope_project_settings is the project-level general settings singleton (id = project_id), matching the console's project page.

var ProjectSettingsSchema = schema.Schema{
	MarkdownDescription: "Manages the project-level domain, security, and test user settings. This is a singleton resource, and its id is always the project ID.",
	Attributes:          ProjectSettingsAttributes,
}

var ProjectSettingsAttributes = map[string]schema.Attribute{
	"id":                 stringattr.Identifier(),
	"project_id":         stringattr.Required(stringplanmodifier.RequiresReplace()),
	"app_url":            stringattr.Default("", stringattr.URLValidator),
	"custom_domain":      stringattr.Default(""),
	"apps_custom_domain": stringattr.Default(""),
	"approved_domains":   strsetattr.Default(strsetattr.CommaSeparatedValidator),
	"apply_approved_domains_on_flow_execution": boolattr.Default(false),
	"default_no_sso_apps":                      boolattr.Default(false),
	"tenant_user_isolation":                    boolattr.Default(false),
	"allow_auth_hosting_iframe_embedding":      boolattr.Default(false),
	"disable_auth_hosting":                     boolattr.Default(false),
	"test_users_loginid_regexp":                stringattr.Default(""),
	"test_users_static_otp":                    stringattr.Default("", stringattr.OTPValidator),
	"test_users_verifier_regexp":               stringattr.Default(""),
	"trusted_proxy_secret":                     stringattr.SecretOptional(trustedProxySecretValidator),
	"trusted_proxy_any_hostname":               boolattr.Default(false),
}

// an empty string clears the secret, otherwise the backend requires 64 to 256 visible ASCII characters
var trustedProxySecretValidator = stringvalidator.RegexMatches(regexp.MustCompile(`^([\x21-\x7e]{64,256})?$`), "must be 64 to 256 visible ASCII characters with no spaces, or empty to clear it")

type ProjectSettingsModel struct {
	ID                                  stringattr.Type `tfsdk:"id"`
	ProjectID                           stringattr.Type `tfsdk:"project_id"`
	AppURL                              stringattr.Type `tfsdk:"app_url"`
	CustomDomain                        stringattr.Type `tfsdk:"custom_domain"`
	AppsCustomDomain                    stringattr.Type `tfsdk:"apps_custom_domain"`
	ApprovedDomains                     strsetattr.Type `tfsdk:"approved_domains"`
	ApplyApprovedDomainsOnFlowExecution boolattr.Type   `tfsdk:"apply_approved_domains_on_flow_execution"`
	DefaultNoSSOApps                    boolattr.Type   `tfsdk:"default_no_sso_apps"`
	TenantUserIsolation                 boolattr.Type   `tfsdk:"tenant_user_isolation"`
	AllowAuthHostingIframeEmbedding     boolattr.Type   `tfsdk:"allow_auth_hosting_iframe_embedding"`
	DisableAuthHosting                  boolattr.Type   `tfsdk:"disable_auth_hosting"`
	TestUsersLoginIDRegExp              stringattr.Type `tfsdk:"test_users_loginid_regexp"`
	TestUsersStaticOTP                  stringattr.Type `tfsdk:"test_users_static_otp"`
	TestUsersVerifierRegExp             stringattr.Type `tfsdk:"test_users_verifier_regexp"`
	TrustedProxySecret                  stringattr.Type `tfsdk:"trusted_proxy_secret"`
	TrustedProxyAnyHostname             boolattr.Type   `tfsdk:"trusted_proxy_any_hostname"`
}

func (m *ProjectSettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.AppURL, data, "appUrl")
	stringattr.Get(m.CustomDomain, data, "customDomain")
	stringattr.Get(m.AppsCustomDomain, data, "appsCustomDomain")
	strsetattr.GetCommaSeparated(m.ApprovedDomains, data, "trustedDomains", h)
	boolattr.Get(m.ApplyApprovedDomainsOnFlowExecution, data, "applyTrustedDomainsOnFlows")
	boolattr.Get(m.DefaultNoSSOApps, data, "defaultNoSSOApps")
	boolattr.Get(m.TenantUserIsolation, data, "tenantUserIsolation")
	boolattr.Get(m.AllowAuthHostingIframeEmbedding, data, "allowAuthHostingIframeEmbedding")
	boolattr.Get(m.DisableAuthHosting, data, "disableAuthHosting")
	stringattr.Get(m.TestUsersLoginIDRegExp, data, "testUserRegex")
	stringattr.Get(m.TestUsersStaticOTP, data, "testUserFixedAuthToken")
	stringattr.Get(m.TestUsersVerifierRegExp, data, "testUserFixedAuthVerifierRegex")
	data["testUserAllowFixedAuth"] = m.TestUsersStaticOTP.ValueString() != ""
	stringattr.Get(m.TrustedProxySecret, data, "trustedProxySecret")
	boolattr.Get(m.TrustedProxyAnyHostname, data, "trustedProxyAnyHostname")
	return data
}

func (m *ProjectSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.AppURL, data, "appUrl")
	stringattr.Set(&m.CustomDomain, data, "customDomain")
	stringattr.SetDefault(&m.AppsCustomDomain, data, "appsCustomDomain", "")
	strsetattr.SetCommaSeparated(&m.ApprovedDomains, data, "trustedDomains", h)
	boolattr.SetDefault(&m.ApplyApprovedDomainsOnFlowExecution, data, "applyTrustedDomainsOnFlows", false)
	boolattr.Set(&m.DefaultNoSSOApps, data, "defaultNoSSOApps")
	boolattr.Set(&m.TenantUserIsolation, data, "tenantUserIsolation")
	boolattr.Set(&m.AllowAuthHostingIframeEmbedding, data, "allowAuthHostingIframeEmbedding")
	boolattr.SetDefault(&m.DisableAuthHosting, data, "disableAuthHosting", false) // absent on a backend that predates the field, and Set would leave a null that never matches the schema default
	stringattr.Set(&m.TestUsersLoginIDRegExp, data, "testUserRegex")
	if data["testUserAllowFixedAuth"] == true {
		stringattr.Set(&m.TestUsersStaticOTP, data, "testUserFixedAuthToken")
	} else {
		m.TestUsersStaticOTP = stringattr.Value("")
	}
	stringattr.Set(&m.TestUsersVerifierRegExp, data, "testUserFixedAuthVerifierRegex")
	boolattr.SetDefault(&m.TrustedProxyAnyHostname, data, "trustedProxyAnyHostname", false) // absent on a backend that predates the field
}

func (m *ProjectSettingsModel) Validate(h *helpers.Handler) {
	if !helpers.HasUnknownValues(m.ApplyApprovedDomainsOnFlowExecution, m.ApprovedDomains) && m.ApplyApprovedDomainsOnFlowExecution.ValueBool() && len(m.ApprovedDomains.Elements()) == 0 {
		h.Missing("The apply_approved_domains_on_flow_execution attribute requires the approved_domains attribute to be set")
	}

	if helpers.HasUnknownValues(m.AppURL, m.CustomDomain, m.AppsCustomDomain, m.TestUsersStaticOTP, m.TestUsersVerifierRegExp) {
		return
	}

	appDomain := ""
	if v := m.AppURL.ValueString(); v != "" {
		// app_url format is enforced by URLValidator; here we only derive the domain for custom_domain
		if appURL, err := url.Parse(v); err == nil {
			appDomain = appURL.Hostname()
		}
	}

	if v := m.CustomDomain.ValueString(); v != "" {
		if appDomain == "" {
			h.Missing("The custom_domain attribute requires the app_url attribute to be set")
		} else if strings.Contains(v, "://") {
			h.Missing("The custom_domain attribute must be a domain name and not a full URL")
		} else if !strings.HasSuffix(v, "."+appDomain) {
			h.Invalid("The custom_domain attribute must be a subdomain of the app_url domain")
		} else if strings.HasSuffix(v, ".localhost") {
			h.Invalid("The custom_domain attribute cannot be used with the reserved domain 'localhost'")
		}
		for _, domain := range []string{"test", "example", "invalid"} {
			for _, tld := range []string{"com", "net", "org"} {
				if strings.HasSuffix(v, "."+domain+"."+tld) {
					h.Invalid("The custom_domain attribute cannot be used with the reserved domain '%s'", domain+"."+tld)
				}
			}
		}
	}

	if strings.Contains(m.AppsCustomDomain.ValueString(), "://") {
		h.Invalid("The apps_custom_domain attribute must be a domain name and not a full URL")
	}

	if (m.TestUsersStaticOTP.ValueString() == "") != (m.TestUsersVerifierRegExp.ValueString() == "") {
		h.Invalid("The test_users_static_otp and test_users_verifier_regexp attributes must be set together")
	}
}

func (m *ProjectSettingsModel) GetID() stringattr.Type        { return m.ID }
func (m *ProjectSettingsModel) SetID(id stringattr.Type)      { m.ID = id }
func (m *ProjectSettingsModel) GetProjectID() stringattr.Type { return m.ProjectID }
