package common

import (
	"slices"

	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

type DataSourceSchemaOpts struct {
	Required []string
	Optional []string
	Exclude  []string
}

func DataSourceSchemaFromResource(resourceSchema schema.Schema, opts DataSourceSchemaOpts) dsschema.Schema {
	dsAttrs := make(map[string]dsschema.Attribute, len(resourceSchema.Attributes))

	for name, attr := range resourceSchema.Attributes {
		if slices.Contains(opts.Exclude, name) {
			continue
		}

		isRequired := slices.Contains(opts.Required, name)
		isOptional := slices.Contains(opts.Optional, name)

		dsAttrs[name] = convertAttribute(attr, isRequired, isOptional)
	}

	return dsschema.Schema{
		MarkdownDescription: resourceSchema.MarkdownDescription,
		Attributes:          dsAttrs,
	}
}

func convertAttribute(attr schema.Attribute, isRequired, isOptional bool) dsschema.Attribute {
	computed := !isRequired && !isOptional

	switch a := attr.(type) {
	case schema.StringAttribute:
		return dsschema.StringAttribute{
			MarkdownDescription: a.MarkdownDescription,
			Required:            isRequired,
			Optional:            isOptional,
			Computed:            computed,
			Sensitive:           a.Sensitive,
		}
	case schema.Int64Attribute:
		return dsschema.Int64Attribute{
			MarkdownDescription: a.MarkdownDescription,
			Required:            isRequired,
			Optional:            isOptional,
			Computed:            computed,
		}
	case schema.Float64Attribute:
		return dsschema.Float64Attribute{
			MarkdownDescription: a.MarkdownDescription,
			Required:            isRequired,
			Optional:            isOptional,
			Computed:            computed,
		}
	case schema.BoolAttribute:
		return dsschema.BoolAttribute{
			MarkdownDescription: a.MarkdownDescription,
			Required:            isRequired,
			Optional:            isOptional,
			Computed:            computed,
		}
	case schema.ListAttribute:
		return dsschema.ListAttribute{
			MarkdownDescription: a.MarkdownDescription,
			Required:            isRequired,
			Optional:            isOptional,
			Computed:            computed,
			ElementType:         a.ElementType,
		}
	case schema.SetAttribute:
		return dsschema.SetAttribute{
			MarkdownDescription: a.MarkdownDescription,
			Required:            isRequired,
			Optional:            isOptional,
			Computed:            computed,
			ElementType:         a.ElementType,
		}
	case schema.MapAttribute:
		return dsschema.MapAttribute{
			MarkdownDescription: a.MarkdownDescription,
			Required:            isRequired,
			Optional:            isOptional,
			Computed:            computed,
			ElementType:         a.ElementType,
		}
	case schema.NumberAttribute:
		return dsschema.NumberAttribute{
			MarkdownDescription: a.MarkdownDescription,
			Required:            isRequired,
			Optional:            isOptional,
			Computed:            computed,
		}
	case schema.ObjectAttribute:
		return dsschema.ObjectAttribute{
			MarkdownDescription: a.MarkdownDescription,
			Required:            isRequired,
			Optional:            isOptional,
			Computed:            computed,
			AttributeTypes:      a.AttributeTypes,
		}
	case schema.ListNestedAttribute:
		return dsschema.ListNestedAttribute{
			MarkdownDescription: a.MarkdownDescription,
			Required:            isRequired,
			Optional:            isOptional,
			Computed:            computed,
			NestedObject:        convertNestedObject(a.NestedObject),
		}
	case schema.SetNestedAttribute:
		return dsschema.SetNestedAttribute{
			MarkdownDescription: a.MarkdownDescription,
			Required:            isRequired,
			Optional:            isOptional,
			Computed:            computed,
			NestedObject:        convertNestedObject(a.NestedObject),
		}
	case schema.SingleNestedAttribute:
		return dsschema.SingleNestedAttribute{
			MarkdownDescription: a.MarkdownDescription,
			Required:            isRequired,
			Optional:            isOptional,
			Computed:            computed,
			Attributes:          convertNestedAttributes(a.Attributes),
		}
	case schema.MapNestedAttribute:
		return dsschema.MapNestedAttribute{
			MarkdownDescription: a.MarkdownDescription,
			Required:            isRequired,
			Optional:            isOptional,
			Computed:            computed,
			NestedObject:        convertNestedObject(a.NestedObject),
		}
	default:
		return dsschema.StringAttribute{
			MarkdownDescription: "",
			Computed:            true,
		}
	}
}

func convertNestedObject(obj schema.NestedAttributeObject) dsschema.NestedAttributeObject {
	return dsschema.NestedAttributeObject{
		Attributes: convertNestedAttributes(obj.Attributes),
	}
}

func convertNestedAttributes(attrs map[string]schema.Attribute) map[string]dsschema.Attribute {
	result := make(map[string]dsschema.Attribute, len(attrs))
	for name, attr := range attrs {
		result[name] = convertAttribute(attr, false, false)
	}
	return result
}
