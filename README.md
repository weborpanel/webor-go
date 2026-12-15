# webor-go

Go client for the Webor **site-manage** Unix socket. Intended for apps running as the per-site Linux user on the VPS.

```go
import webor "github.com/weborpanel/webor-go"

c := webor.DefaultClient()
_, _ = c.AddSubdomain("bakingo") // creates bakingo.<zoneRoot>, managed_by=self
_, _ = c.SetMaintenance(true, "Upgrading", "bakingo.example.com")
```

Default socket: `/run/webor/site-manage.sock` (or `WEBOR_MANAGE_SOCKET`).

Auth is `SO_PEERCRED`. You may only mutate **yourself** or tenants stamped `managed_by` you. Zones (`zone: true`) are created in the Webor dashboard, not via this SDK.

See [protocol.json](protocol.json) for the full op list.
