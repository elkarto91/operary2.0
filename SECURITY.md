# Security

Report suspected vulnerabilities privately to [the maintainer](mailto:karthik@systemsignal.dev). Include the affected commit, a short impact summary, and reproduction details using synthetic data. Remove credentials, tokens, customer data, and infrastructure identifiers from attachments and logs.

The public repository provides a loopback development preview. It uses signed development tokens, restricted database roles, and tenant and site scope checks. The public examples use synthetic fixtures. Review the [architecture](docs/architecture.md) and [local setup](docs/development.md) before configuring a test environment.
