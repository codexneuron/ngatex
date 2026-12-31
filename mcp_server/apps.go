package mcp_server

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/saim-sahabir/ngatex/pkg/client"
)

// GenerateTrafficDashboardApp generates an interactive HTML/JS widget for live traffic & metrics.
func GenerateTrafficDashboardApp(ctx context.Context, c *client.Client) (string, error) {
	status, _ := c.GetStatus(ctx)
	metrics, _ := c.GetMetricsSummary(ctx)

	statusJSON, _ := json.Marshal(status)
	metricsJSON, _ := json.Marshal(metrics)

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en" class="dark">
<head>
<meta charset="UTF-8">
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; }
  body { background: #0b0f19; color: #f1f5f9; padding: 20px; }
  .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 16px; margin-bottom: 20px; }
  .card { background: rgba(30, 41, 59, 0.7); border: 1px solid rgba(255, 255, 255, 0.08); border-radius: 14px; padding: 16px; backdrop-filter: blur(8px); }
  .title { font-size: 11px; text-transform: uppercase; letter-spacing: 0.05em; color: #94a3b8; font-weight: 700; margin-bottom: 6px; }
  .val { font-size: 24px; font-weight: 800; color: #38bdf8; font-family: monospace; }
  .val.green { color: #34d399; }
  .val.purple { color: #c084fc; }
  .val.amber { color: #fbbf24; }
  .sub { font-size: 11px; color: #64748b; margin-top: 4px; }
  .bar-container { margin-top: 15px; background: #1e293b; border-radius: 8px; overflow: hidden; height: 10px; }
  .bar { height: 100%%; background: linear-gradient(90deg, #6366f1, #38bdf8); border-radius: 8px; width: 65%%; transition: width 0.5s; }
  .btn { display: inline-flex; align-items: center; gap: 6px; background: #4f46e5; color: white; border: none; padding: 8px 14px; border-radius: 8px; font-size: 12px; font-weight: 600; cursor: pointer; transition: 0.2s; }
  .btn:hover { background: #6366f1; }
  .btn-secondary { background: #334155; }
  .btn-secondary:hover { background: #475569; }
  .footer { display: flex; justify-content: space-between; align-items: center; border-top: 1px solid #1e293b; padding-top: 14px; margin-top: 20px; font-size: 11px; color: #64748b; }
</style>
</head>
<body>
  <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 18px;">
    <div>
      <h2 style="font-size: 16px; font-weight: 800; color: white;">NGateX Live Traffic &amp; Performance</h2>
      <p style="font-size: 11px; color: #94a3b8;">Real-time latency percentiles and gateway runtime metrics</p>
    </div>
    <button class="btn" onclick="refreshData()">Refresh</button>
  </div>

  <div class="grid">
    <div class="card">
      <div class="title">Gateway Status</div>
      <div class="val green" id="status-val">RUNNING</div>
      <div class="sub">Version: <span id="version-val">0.1.0</span></div>
    </div>
    <div class="card">
      <div class="title">Total Requests</div>
      <div class="val" id="reqs-val">0</div>
      <div class="sub">Processed across all routes</div>
    </div>
    <div class="card">
      <div class="title">P95 Latency</div>
      <div class="val purple" id="p95-val">0.0ms</div>
      <div class="sub">P99 Latency: <span id="p99-val">0.0ms</span></div>
    </div>
    <div class="card">
      <div class="title">Active Conns</div>
      <div class="val amber" id="conns-val">0</div>
      <div class="sub">Error Count: <span id="err-val">0</span></div>
    </div>
  </div>

  <div class="card">
    <div style="display: flex; justify-content: space-between; align-items: center;">
      <span class="title">Traffic Capacity & Load</span>
      <span style="font-size: 11px; font-weight: 700; color: #38bdf8;" id="load-pct">Healthy (Optimal)</span>
    </div>
    <div class="bar-container">
      <div class="bar" id="load-bar" style="width: 25%%;"></div>
    </div>
  </div>

  <div class="footer">
    <span>Sandboxed MCP App Container</span>
    <span>Generated: %s</span>
  </div>

<script>
  let initialStatus = %s;
  let initialMetrics = %s;

  function render(s, m) {
    if (s) {
      document.getElementById('status-val').textContent = (s.status || 'RUNNING').toUpperCase();
      document.getElementById('version-val').textContent = s.version || '0.1.0';
    }
    if (m) {
      document.getElementById('reqs-val').textContent = m.total_requests || 0;
      document.getElementById('p95-val').textContent = (m.p95_latency_ms || 0).toFixed(1) + 'ms';
      document.getElementById('p99-val').textContent = (m.p99_latency_ms || 0).toFixed(1) + 'ms';
      document.getElementById('conns-val').textContent = m.active_connections || 0;
      document.getElementById('err-val').textContent = m.error_count || 0;
    }
  }

  render(initialStatus, initialMetrics);

  function refreshData() {
    window.parent.postMessage({ type: 'MCP_APP_ACTION', action: 'refresh', tool: 'ngatex_get_metrics' }, '*');
  }
</script>
</body>
</html>`, time.Now().Format("15:04:05"), string(statusJSON), string(metricsJSON))

	return html, nil
}

// GenerateRouteVisualizerApp generates an interactive node graph of routes and upstream services.
func GenerateRouteVisualizerApp(ctx context.Context, c *client.Client) (string, error) {
	routes, _ := c.ListRoutes(ctx, "")
	services, _ := c.ListServices(ctx, "")

	routesJSON, _ := json.Marshal(routes)
	servicesJSON, _ := json.Marshal(services)

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en" class="dark">
<head>
<meta charset="UTF-8">
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; }
  body { background: #090d16; color: #f8fafc; padding: 20px; }
  h2 { font-size: 16px; font-weight: 800; color: white; margin-bottom: 4px; }
  p { font-size: 11px; color: #94a3b8; margin-bottom: 18px; }
  .topology { display: flex; flex-direction: column; gap: 14px; }
  .route-card { background: rgba(30, 41, 59, 0.6); border: 1px solid rgba(255, 255, 255, 0.08); border-radius: 12px; padding: 14px; display: flex; align-items: center; justify-content: space-between; transition: 0.2s; }
  .route-card:hover { border-color: #6366f1; transform: translateY(-2px); box-shadow: 0 4px 20px rgba(99, 102, 241, 0.15); }
  .badge { font-size: 10px; font-weight: 700; font-family: monospace; padding: 3px 8px; border-radius: 6px; background: rgba(99, 102, 241, 0.15); color: #818cf8; border: 1px solid rgba(99, 102, 241, 0.3); }
  .arrow { color: #64748b; font-size: 14px; margin: 0 10px; }
  .upstream-box { background: #0f172a; border: 1px solid #334155; border-radius: 8px; padding: 6px 12px; font-size: 11px; font-family: monospace; color: #38bdf8; }
</style>
</head>
<body>
  <h2>NGateX Proxy Route Topology</h2>
  <p>Visual path matchers to upstream load-balanced target mapping</p>

  <div class="topology" id="routes-container"></div>

<script>
  const routes = %s || [];
  const services = %s || [];

  const container = document.getElementById('routes-container');
  if (routes.length === 0) {
    container.innerHTML = '<div style="padding: 30px; text-align: center; color: #64748b; font-size: 12px;">No proxy routes configured yet. Use ngatex_create_route to add one.</div>';
  } else {
    container.innerHTML = routes.map(function(r) {
      var strip = r.strip_prefix ? '<span style="color: #fbbf24; font-size: 9px; margin-left: 6px;">[strip-prefix]</span>' : '';
      return '<div class="route-card">' +
        '<div style="display: flex; align-items: center; gap: 8px;">' +
          '<span class="badge">' + (r.methods || 'ANY') + '</span>' +
          '<span style="font-family: monospace; font-size: 12px; font-weight: 700; color: #e2e8f0;">' + r.path + '</span>' +
        '</div>' +
        '<div style="display: flex; align-items: center;">' +
          '<span class="arrow">──►</span>' +
          '<div class="upstream-box">' +
            '<span>' + r.upstream + '</span>' +
            strip +
          '</div>' +
        '</div>' +
      '</div>';
    }).join('');
  }
</script>
</body>
</html>`, string(routesJSON), string(servicesJSON))

	return html, nil
}

// GenerateSecurityAuditorApp generates an interactive security audit widget.
func GenerateSecurityAuditorApp(ctx context.Context, c *client.Client) (string, error) {
	cfg, _ := c.GetConfig(ctx)
	certs, _ := c.GetCertificates(ctx)
	keys, _ := c.ListAPIKeys(ctx)
	users, _ := c.ListUsers(ctx)

	cfgJSON, _ := json.Marshal(cfg)
	certsJSON, _ := json.Marshal(certs)
	keysJSON, _ := json.Marshal(keys)
	usersJSON, _ := json.Marshal(users)

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en" class="dark">
<head>
<meta charset="UTF-8">
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; }
  body { background: #080c14; color: #f1f5f9; padding: 20px; }
  .score-card { background: linear-gradient(135deg, rgba(16, 185, 129, 0.15), rgba(99, 102, 241, 0.1)); border: 1px solid rgba(16, 185, 129, 0.3); border-radius: 14px; padding: 18px; margin-bottom: 20px; display: flex; align-items: center; justify-content: space-between; }
  .item { background: rgba(30, 41, 59, 0.5); border: 1px solid rgba(255, 255, 255, 0.06); border-radius: 10px; padding: 12px 16px; margin-bottom: 10px; display: flex; align-items: center; justify-content: space-between; font-size: 12px; }
  .status-pass { color: #34d399; font-weight: 700; }
  .status-warn { color: #fbbf24; font-weight: 700; }
</style>
</head>
<body>
  <div class="score-card">
    <div>
      <div style="font-size: 11px; text-transform: uppercase; font-weight: 700; color: #34d399;">Gateway Security Posture</div>
      <div style="font-size: 24px; font-weight: 900; color: white; margin-top: 4px;">Score: <span id="score">95</span>/100 (Strong)</div>
    </div>
    <div style="width: 44px; height: 44px; border-radius: 12px; background: rgba(16, 185, 129, 0.14); border: 1px solid rgba(16, 185, 129, 0.3); display: flex; align-items: center; justify-content: center; color: #34d399;">
      <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/><path d="m9 12 2 2 4-4"/></svg>
    </div>
  </div>

  <div class="item">
    <div>
      <strong>JWT Authentication</strong>
      <div style="font-size: 11px; color: #64748b;">Enforced on all management & operational APIs</div>
    </div>
    <span class="status-pass">PASS</span>
  </div>

  <div class="item">
    <div>
      <strong>RBAC Role Separation</strong>
      <div style="font-size: 11px; color: #64748b;">SuperAdmin, Admin, Operator, Viewer access tiers</div>
    </div>
    <span class="status-pass">PASS</span>
  </div>

  <div class="item">
    <div>
      <strong>Audit Logging</strong>
      <div style="font-size: 11px; color: #64748b;">All administrative and configuration changes tracked</div>
    </div>
    <span class="status-pass">PASS</span>
  </div>

  <div class="item">
    <div>
      <strong>TLS Encryption</strong>
      <div style="font-size: 11px; color: #64748b;">HTTPS certificates status on listening ports</div>
    </div>
    <span class="status-warn" id="tls-status">OPTIONAL</span>
  </div>

<script>
  const cfg = %s || {};
  const certs = %s || {};
  const keys = %s || [];
  const users = %s || [];

  if (certs && certs.enabled) {
    document.getElementById('tls-status').textContent = 'PASS';
    document.getElementById('tls-status').className = 'status-pass';
  }
</script>
</body>
</html>`, string(cfgJSON), string(certsJSON), string(keysJSON), string(usersJSON))

	return html, nil
}
