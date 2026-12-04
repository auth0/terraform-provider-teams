package common

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestDataSourceSchemaFromResource(t *testing.T) {
	res := schema.Schema{
		MarkdownDescription: "desc",
		Attributes: map[string]schema.Attribute{
			"id":      schema.StringAttribute{Computed: true},
			"name":    schema.StringAttribute{Optional: true},
			"count":   schema.Int64Attribute{Computed: true},
			"ratio":   schema.Float64Attribute{Computed: true},
			"enabled": schema.BoolAttribute{Computed: true},
			"num":     schema.NumberAttribute{Computed: true},
			"tags":    schema.ListAttribute{ElementType: types.StringType, Computed: true},
			"ids":     schema.SetAttribute{ElementType: types.StringType, Computed: true},
			"labels":  schema.MapAttribute{ElementType: types.StringType, Computed: true},
			"secret":  schema.StringAttribute{Computed: true, Sensitive: true},
			"obj":     schema.ObjectAttribute{AttributeTypes: map[string]attr.Type{"k": types.StringType}, Computed: true},
			"nested": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"inner": schema.StringAttribute{Computed: true},
				},
			},
			"list_nested": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{"x": schema.StringAttribute{Computed: true}},
				},
			},
		},
	}

	ds := DataSourceSchemaFromResource(res, DataSourceSchemaOpts{
		Required: []string{"id"},
		Optional: []string{"name"},
		Exclude:  []string{"secret"},
	})

	if ds.MarkdownDescription != "desc" {
		t.Errorf("description not carried over: %q", ds.MarkdownDescription)
	}

	// Excluded attribute must be gone.
	if _, ok := ds.Attributes["secret"]; ok {
		t.Errorf("excluded attribute 'secret' should not be present")
	}

	// id is Required.
	id, ok := ds.Attributes["id"].(dsschema.StringAttribute)
	if !ok || !id.Required || id.Computed {
		t.Errorf("id should be a required string attribute, got %#v", ds.Attributes["id"])
	}

	// name is Optional.
	name, ok := ds.Attributes["name"].(dsschema.StringAttribute)
	if !ok || !name.Optional || name.Computed {
		t.Errorf("name should be an optional string attribute, got %#v", ds.Attributes["name"])
	}

	// Everything else defaults to Computed.
	count, ok := ds.Attributes["count"].(dsschema.Int64Attribute)
	if !ok || !count.Computed {
		t.Errorf("count should be a computed int64 attribute")
	}

	// Nested types convert.
	if _, ok := ds.Attributes["nested"].(dsschema.SingleNestedAttribute); !ok {
		t.Errorf("nested should convert to SingleNestedAttribute")
	}
	if _, ok := ds.Attributes["list_nested"].(dsschema.ListNestedAttribute); !ok {
		t.Errorf("list_nested should convert to ListNestedAttribute")
	}
}
