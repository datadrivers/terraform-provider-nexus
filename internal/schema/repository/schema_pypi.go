package repository

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var (
	ResourcePypi = &schema.Schema{
		Description: "PyPI-specific proxy configuration. When omitted, the value configured in Nexus Repository is left untouched and read back into state. Requires Nexus Repository >= 3.91.",
		Type:        schema.TypeList,
		Optional:    true,
		Computed:    true,
		MaxItems:    1,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"index_path": {
					Description: "Path on the remote where the PEP 503 simple API is served. Nexus Repository defaults to `/simple`. Set to an empty string when the remote serves the index from its root URL (e.g. https://pypi.nvidia.com); clients must then use the repository URL without `/simple` as index URL.",
					Type:        schema.TypeString,
					Required:    true,
				},
			},
		},
	}
	DataSourcePypi = &schema.Schema{
		Description: "PyPI-specific proxy configuration",
		Type:        schema.TypeList,
		Computed:    true,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"index_path": {
					Description: "Path on the remote where the PEP 503 simple API is served. An empty string means the remote serves the index from its root URL.",
					Type:        schema.TypeString,
					Computed:    true,
				},
			},
		},
	}
)
