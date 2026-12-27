package datasources

import (
	"context"
	"fmt"

	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/internal/models/gateway"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type readFunc func(ctx context.Context, c *infra.Client, projectID string, data map[string]any) (map[string]any, error)

func newDataSource[T any, M helpers.DataSourceModel[T]](name string, sc schema.Schema, read readFunc) datasource.DataSource {
	return &baseDataSource[T, M]{name: name, schema: sc, read: read}
}

var (
	_ datasource.DataSource              = &baseDataSource[gateway.GatewayConfigModel, *gateway.GatewayConfigModel]{}
	_ datasource.DataSourceWithConfigure = &baseDataSource[gateway.GatewayConfigModel, *gateway.GatewayConfigModel]{}
)

type baseDataSource[T any, M helpers.DataSourceModel[T]] struct {
	name   string
	schema schema.Schema
	read   readFunc
	client *infra.Client
}

func (d *baseDataSource[T, M]) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if client, ok := req.ProviderData.(*infra.Client); ok {
		d.client = client
	}
}

func (d *baseDataSource[T, M]) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.name
}

func (d *baseDataSource[T, M]) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = toDataSourceSchema(d.schema)
}

func (d *baseDataSource[T, M]) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	tflog.Info(ctx, "Reading "+d.name+" data source")

	model := M(new(T))
	resp.Diagnostics.Append(req.Config.Get(ctx, model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	handler := helpers.NewHandler(ctx, &resp.Diagnostics)
	values := model.Values(handler)
	if resp.Diagnostics.HasError() {
		return
	}

	data, err := d.read(ctx, d.client, model.GetProjectID().ValueString(), values)
	if err != nil {
		resp.Diagnostics.AddError("Error reading "+d.name, err.Error())
		return
	}

	model.SetValues(handler, data)
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)

	tflog.Info(ctx, "Read "+d.name+" data source")
}

// Models declare a resource schema because that is the only kind terragen documents. Its defaults and plan modifiers are dropped,
// as data sources have neither, and an unsupported type panics so that an attribute is never silently lost.
func toDataSourceSchema(sc schema.Schema) dsschema.Schema {
	attributes := make(map[string]dsschema.Attribute, len(sc.Attributes))
	for name, attribute := range sc.Attributes {
		switch a := attribute.(type) {
		case schema.StringAttribute:
			attributes[name] = dsschema.StringAttribute{Required: a.Required, Optional: a.Optional, Computed: a.Computed, Sensitive: a.Sensitive, MarkdownDescription: a.MarkdownDescription, Validators: a.Validators}
		case schema.BoolAttribute:
			attributes[name] = dsschema.BoolAttribute{Required: a.Required, Optional: a.Optional, Computed: a.Computed, Sensitive: a.Sensitive, MarkdownDescription: a.MarkdownDescription, Validators: a.Validators}
		case schema.Int64Attribute:
			attributes[name] = dsschema.Int64Attribute{Required: a.Required, Optional: a.Optional, Computed: a.Computed, Sensitive: a.Sensitive, MarkdownDescription: a.MarkdownDescription, Validators: a.Validators}
		default:
			panic(fmt.Sprintf("unsupported data source attribute type for %s: %T", name, attribute))
		}
	}
	return dsschema.Schema{MarkdownDescription: sc.MarkdownDescription, Attributes: attributes}
}
