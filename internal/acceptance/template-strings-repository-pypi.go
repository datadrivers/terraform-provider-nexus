package acceptance

const (
	TemplateStringRepositoryPypiHosted = `
resource "nexus_repository_pypi_hosted" "acceptance" {
` + TemplateStringHostedRepository

	TemplateStringRepositoryPypiGroup = `
resource "nexus_repository_pypi_group" "acceptance" {
	depends_on = [
		nexus_repository_pypi_hosted.acceptance
	]
` + TemplateStringGroupRepository

	TemplateStringRepositoryPypiProxy = `
resource "nexus_repository_pypi_proxy" "acceptance" {
` + TemplateStringNameOnline +
		TemplateStringCleanup +
		TemplateStringHTTPClient +
		TemplateStringNegativeCache +
		TemplateStringProxy +
		TemplateStringRoutingRule +
		TemplateStringStorage +
		TemplateStringPypiProxy +
		TemplateStringEnd

	TemplateStringPypiProxy = `
{{ if .Pypi }}
	pypi {
		index_path = "{{ deref .Pypi.IndexPath }}"
	}
{{ end }}
`
)
