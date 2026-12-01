resource "nexus_repository_pypi_proxy" "pypi_org" {
  name   = "pypi-org"
  online = true

  storage {
    blob_store_name                = "default"
    strict_content_type_validation = true
  }

  proxy {
    remote_url       = "https://pypi.org"
    content_max_age  = 1440
    metadata_max_age = 1440
  }

  negative_cache {
    enabled = true
    ttl     = 1440
  }

  http_client {
    blocked    = false
    auto_block = true
  }
}

# Example: remote serving the index from its root URL
# pip/uv index URL: https://<nexus>/repository/pypi-nvidia/ (without /simple)
resource "nexus_repository_pypi_proxy" "nvidia" {
  name   = "pypi-nvidia"
  online = true

  storage {
    blob_store_name                = "default"
    strict_content_type_validation = true
  }

  proxy {
    remote_url       = "https://pypi.nvidia.com"
    content_max_age  = 1440
    metadata_max_age = 1440
  }

  negative_cache {
    enabled = true
    ttl     = 1440
  }

  http_client {
    blocked    = false
    auto_block = true
  }

  pypi {
    index_path = ""
  }
}
