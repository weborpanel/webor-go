# webor-go

Go client for the Webor **site-manage** Unix socket. Intended for apps running as the per-site Linux user on the VPS.

```go
import webor "github.com/weborpanel/webor-go"

c := webor.DefaultClient()
st, err := c.Status()
if err != nil { /* ... */ }
err = c.SetMaintenance(true, "Upgrading")
```

Default socket: `/run/webor/site-manage.sock` (or `WEBOR_MANAGE_SOCKET`).

Auth is `SO_PEERCRED` (no tokens). This module stays separate from `github.com/weborpanel/webor` so site apps do not pull panel internals.

See [protocol.json](protocol.json) for the full op list and security boundary.
