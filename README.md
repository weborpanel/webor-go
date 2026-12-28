# webor-go

[![Go Reference](https://pkg.go.dev/badge/github.com/weborpanel/webor-go.svg)](https://pkg.go.dev/github.com/weborpanel/webor-go)
[![Module](https://img.shields.io/github/v/tag/weborpanel/webor-go?sort=semver&label=module)](https://github.com/weborpanel/webor-go/tags)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue)](LICENSE)
[![Docs](https://img.shields.io/badge/docs-webor.dev-2b3fd6)](https://webor.dev/docs/sdk/go/)

Go client for the Webor **site-manage** Unix socket. Intended for apps running as the per-site Linux user on the VPS.

```go
import webor "github.com/weborpanel/webor-go"

c := webor.DefaultClient()
_, _ = c.AddSubdomain("bakingo")                 // static site (default)
_, _ = c.AddSubdomain("shop", "proxy")           // whole host → manager API port
_, _ = c.AddSubdomainOpts("fern-valley", webor.AddSubdomainOpts{
    Serve:        "proxy",
    UpstreamSite: "guest.example.com", // requires dashboard proxy_targets grant
})
_, _ = c.RemoveSubdomain("fern-valley")
_, _ = c.SetMaintenance(true, "Upgrading", "bakingo.example.com")
```

Default socket: `/run/webor/panel/site-manage.sock` (or `WEBOR_MANAGE_SOCKET`).

Auth is `SO_PEERCRED`. You may only mutate **yourself** or tenants stamped `managed_by` you. Zones (`zone: true`) are created in the Webor dashboard, not via this SDK. New subdomains are created with HTTPS off; call `DNSCheck` then `SetHTTPS` after DNS is green. Turning HTTPS off, changing one route, cron, processes, secrets, and reading logs are panel-only.

See [protocol.json](protocol.json) for the full op list.

## Release

```bash
git tag v0.1.1
git push origin v0.1.1
```

Consumers install with `go get github.com/weborpanel/webor-go@v0.1.1`. The tag is the module version; `.github/workflows/release.yml` runs tests and opens a GitHub release. No extra registry publish.
