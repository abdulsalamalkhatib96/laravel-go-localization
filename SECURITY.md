# Security

Report suspected vulnerabilities privately via the repository's security advisory feature if available. Do not post exploit data, credentials or customer information publicly.

Catalog roots must be trusted, preferably embedded or opened through os.Root.FS. Generic fs.FS is a trust boundary. Catalog reads are bounded and filenames are allowlisted; no lookup I/O or remote fetching. Translations are plain text, never trusted HTML. Use html/template, json.Encoder or another context-appropriate encoder. Do not place arbitrary translations in HTTP headers. Never log interpolation values or attacker-controlled keys. Tenant IDs must originate from authenticated authorization context. Reloads are atomic; the old snapshot stays live on error. Report the affected v1 version and adapter revision.
