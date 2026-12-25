// Package webor is the site-local manage client for apps running as the site user.
package webor

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

// DefaultSocketPath matches the panel site-manage listener.
const DefaultSocketPath = "/run/webor/panel/site-manage.sock"

// EnvSocket is the environment variable injected into site units.
const EnvSocket = "WEBOR_MANAGE_SOCKET"

// Client talks to the site-manage Unix socket.
type Client struct {
	SocketPath string
	Timeout    time.Duration
}

// DefaultClient uses WEBOR_MANAGE_SOCKET or the default path.
func DefaultClient() *Client {
	path := os.Getenv(EnvSocket)
	if path == "" {
		path = DefaultSocketPath
	}
	return &Client{SocketPath: path, Timeout: 10 * time.Second}
}

// Call sends one request and returns the raw result map.
func (c *Client) Call(op string, args any) (map[string]any, error) {
	if c == nil {
		return nil, fmt.Errorf("nil client")
	}
	path := c.SocketPath
	if path == "" {
		path = DefaultSocketPath
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	conn, err := net.DialTimeout("unix", path, timeout)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))

	req := map[string]any{"v": 1, "op": op}
	if args != nil {
		req["args"] = args
	}
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return nil, err
	}
	var resp struct {
		OK     bool           `json:"ok"`
		Error  string         `json:"error"`
		Result map[string]any `json:"result"`
	}
	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		return nil, err
	}
	if !resp.OK {
		if resp.Error == "" {
			resp.Error = "request failed"
		}
		return resp.Result, fmt.Errorf("%s", resp.Error)
	}
	if resp.Result == nil {
		resp.Result = map[string]any{}
	}
	return resp.Result, nil
}

func withSite(args map[string]any, site string) map[string]any {
	if args == nil {
		args = map[string]any{}
	}
	if site != "" {
		args["site"] = site
	}
	return args
}

// Status returns status for self or a managed tenant (site optional).
func (c *Client) Status(site ...string) (map[string]any, error) {
	s := ""
	if len(site) > 0 {
		s = site[0]
	}
	return c.Call("Status", withSite(nil, s))
}

// SetMaintenance toggles maintenance on self or a managed tenant.
func (c *Client) SetMaintenance(enabled bool, message string, site ...string) (map[string]any, error) {
	s := ""
	if len(site) > 0 {
		s = site[0]
	}
	return c.Call("SetMaintenance", withSite(map[string]any{"enabled": enabled, "message": message}, s))
}

// SetEnabled soft-enables or disables self or a managed tenant.
// Per-route changes are panel-only.
func (c *Client) SetEnabled(enabled bool, route string, site ...string) (map[string]any, error) {
	if strings.TrimSpace(route) != "" {
		return nil, fmt.Errorf("change a route from the panel")
	}
	s := ""
	if len(site) > 0 {
		s = site[0]
	}
	return c.Call("SetEnabled", withSite(map[string]any{"enabled": enabled}, s))
}

// AddSubdomainOpts are optional AddSubdomain fields.
type AddSubdomainOpts struct {
	Serve        string
	UpstreamSite string
}

// AddSubdomain creates a tenant under the caller's zone root (stamps managed_by).
// serve is "static" (default, Caddy files) or "proxy" (whole host → manager API port).
func (c *Client) AddSubdomain(name string, serve ...string) (map[string]any, error) {
	opts := AddSubdomainOpts{}
	if len(serve) > 0 {
		opts.Serve = serve[0]
	}
	return c.AddSubdomainOpts(name, opts)
}

// AddSubdomainOpts creates a tenant. Set UpstreamSite with Serve "proxy" to
// reverse-proxy to another granted site instead of the caller.
func (c *Client) AddSubdomainOpts(name string, opts AddSubdomainOpts) (map[string]any, error) {
	args := map[string]any{"name": name}
	if strings.TrimSpace(opts.Serve) != "" {
		args["serve"] = strings.TrimSpace(opts.Serve)
	}
	if strings.TrimSpace(opts.UpstreamSite) != "" {
		args["upstream_site"] = strings.TrimSpace(opts.UpstreamSite)
	}
	return c.Call("AddSubdomain", args)
}

// RemoveSubdomain drops a tenant this caller created.
func (c *Client) RemoveSubdomain(name string) (map[string]any, error) {
	return c.Call("RemoveSubdomain", map[string]any{"name": name})
}

// ListSubdomains lists manageable children under the caller's zone root.
func (c *Client) ListSubdomains() (map[string]any, error) {
	return c.Call("ListSubdomains", nil)
}

// DNSCheck runs the DNS checklist for self or a managed tenant.
func (c *Client) DNSCheck(site ...string) (map[string]any, error) {
	s := ""
	if len(site) > 0 {
		s = site[0]
	}
	return c.Call("DNSCheck", withSite(nil, s))
}

// SetHTTPS turns HTTPS on after DNS is green. Turning it off is panel-only.
func (c *Client) SetHTTPS(enabled bool, site ...string) (map[string]any, error) {
	if !enabled {
		return nil, fmt.Errorf("disable HTTPS from the panel")
	}
	s := ""
	if len(site) > 0 {
		s = site[0]
	}
	return c.Call("SetHTTPS", withSite(map[string]any{"enabled": true}, s))
}
