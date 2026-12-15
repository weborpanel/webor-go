// Package webor is the site-local manage client for apps running as the site user.
package webor

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"time"
)

// DefaultSocketPath matches the panel site-manage listener.
const DefaultSocketPath = "/run/webor/site-manage.sock"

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

// Status returns the caller's site status.
func (c *Client) Status() (map[string]any, error) {
	return c.Call("Status", nil)
}

// SetMaintenance toggles maintenance mode.
func (c *Client) SetMaintenance(enabled bool, message string) (map[string]any, error) {
	return c.Call("SetMaintenance", map[string]any{"enabled": enabled, "message": message})
}

// SetEnabled soft-enables/disables the site or one route.
func (c *Client) SetEnabled(enabled bool, route string) (map[string]any, error) {
	args := map[string]any{"enabled": enabled}
	if route != "" {
		args["route"] = route
	}
	return c.Call("SetEnabled", args)
}

// AddSubdomain creates a child under the caller's apex (apex site user only).
func (c *Client) AddSubdomain(name string) (map[string]any, error) {
	return c.Call("AddSubdomain", map[string]any{"name": name})
}

// ListSubdomains lists children of the caller's apex.
func (c *Client) ListSubdomains() (map[string]any, error) {
	return c.Call("ListSubdomains", nil)
}

// DNSCheck runs the DNS checklist for the caller's hosts.
func (c *Client) DNSCheck() (map[string]any, error) {
	return c.Call("DNSCheck", nil)
}

// SetHTTPS flips https after DNS is green.
func (c *Client) SetHTTPS(enabled bool) (map[string]any, error) {
	return c.Call("SetHTTPS", map[string]any{"enabled": enabled})
}

// CronEnable enables a cron timer.
func (c *Client) CronEnable(job string) (map[string]any, error) {
	return c.Call("CronEnable", map[string]any{"job": job})
}

// CronDisable disables a cron timer.
func (c *Client) CronDisable(job string) (map[string]any, error) {
	return c.Call("CronDisable", map[string]any{"job": job})
}

// CronStatus returns cron timer status.
func (c *Client) CronStatus(job string) (map[string]any, error) {
	return c.Call("CronStatus", map[string]any{"job": job})
}

// ProcessStart starts a long-running process.
func (c *Client) ProcessStart(job string) (map[string]any, error) {
	return c.Call("ProcessStart", map[string]any{"job": job})
}

// ProcessStop stops a long-running process.
func (c *Client) ProcessStop(job string) (map[string]any, error) {
	return c.Call("ProcessStop", map[string]any{"job": job})
}

// ProcessRestart restarts a long-running process.
func (c *Client) ProcessRestart(job string) (map[string]any, error) {
	return c.Call("ProcessRestart", map[string]any{"job": job})
}

// ProcessStatus returns process unit status.
func (c *Client) ProcessStatus(job string) (map[string]any, error) {
	return c.Call("ProcessStatus", map[string]any{"job": job})
}

// SetSecret appends a secret key (values are never returned).
func (c *Client) SetSecret(key, value string) (map[string]any, error) {
	return c.Call("SetSecret", map[string]any{"key": key, "value": value})
}

// TailLogs reads up to bytes from the end of a site log file.
func (c *Client) TailLogs(file string, bytes int) (map[string]any, error) {
	return c.Call("TailLogs", map[string]any{"file": file, "bytes": bytes})
}
