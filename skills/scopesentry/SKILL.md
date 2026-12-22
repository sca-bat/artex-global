---
name: scopesentry
description: Manage the ScopeSentry security scanning platform via MCP (projects, tasks, templates, assets, nodes). Use when the user mentions ScopeSentry, MCP, API Key, scan tasks, or asset queries.
mcps: ScopeSentry
---

# ScopeSentry MCP User Guide

> **Infra context (Butterfly Training fleet)** — before scanning, read [INFRA-CONTEXT.md](../INFRA-CONTEXT.md):
> fleet groups and scope, known-unreachable hosts, and the **2-week rule** (a host unreachable for
> 2 weeks → try another user, then consider it decommissioned and out of scan scope).

For users with a **deployed ScopeSentry instance**. Connect via Cursor (or another MCP client) to the platform, no local source code needed.

## 1. Prerequisites

### 1.1 Confirm service is reachable

- Default Web UI: `http://<host>`
- MCP endpoint: `http://<host>/mcp` (use the actual `/mcp` address if there is a reverse proxy or frontend proxy)

### 1.2 Create an API Key

1. Log in to the ScopeSentry Web UI in your browser
2. Go to the **API Key** management page to create a key (or ask an admin for one)
3. Save the returned `ssk_...` string (**shown only once**)

### 1.3 Configure Cursor MCP

Cursor → Settings → MCP → Add server:

```json
{
  "mcpServers": {
    "scopesentry": {
      "url": "http://<your-host>:8082/mcp",
      "headers": {
        "X-API-Key": "ssk_your_key"
      }
    }
  }
}
```

Alternatively use: `Authorization: Bearer ssk_your_key`

After configuration, restart the MCP server or reload Cursor and confirm tools like `list_projects`, `list_assets` appear in the tool list.

---

## 2. Tools Overview

| Tool | Purpose |
| ---- | ------- |
| `list_projects` | Project tree grouped by tags (includes project IDs) |
| `list_projects_data` | Paginated project list, searchable by name |
| `get_project` | Project details |
| `create_project` | Create a new project |
| `list_tasks` | Scan task list |
| `get_task` | Task details |
| `list_scan_templates` | Scan template list |
| `get_scan_template` | Template details |
| `list_plugin_modules` | Scan pipeline module names |
| `list_plugins` | Available plugins (with hash, default parameters) |
| `create_scan_template` | Create a scan template |
| `create_scan_task` | Create a scan task |
| `list_assets` | Query various asset types (paginated list) |
| `count_assets` | Count assets (`/api/assets/common/total`) |
| `get_asset_detail` | Asset or vulnerability details |
| `add_asset_tag` | Add a tag to an asset |
| `list_nodes` | Scan node list |

Tool parameters follow the MCP tool description (schema); `list_assets` / `count_assets` share the same search/filter syntax — read the `list_assets` description before querying assets.

Use `count_assets` when you need to know "how many total" (matches the Web pagination total endpoint); no need to repeatedly paginate `list_assets` just to count.

---

## 3. Common Workflows

### 3.1 Query assets by project

When the user or context **already has a project condition**, prefer using `filter.project` to narrow the scope and avoid slow responses from too much cross-project data. If no explicit project, project filtering is not mandatory.

1. Get the target project's **ObjectID** (`id` / `children[].value`) via `list_projects` or `list_projects_data`
2. Pass `filter.project` to `list_assets` (**must be the ID, not the project display name**)

```json
{
  "asset_type": "asset",
  "pageIndex": 1,
  "pageSize": 20,
  "search": "domain=^example.com",
  "filter": {
    "project": ["<project-ObjectID>"]
  }
}
```

### 3.2 Create a scan task

1. Get online node names via `list_nodes`
2. Get template **ObjectID** via `list_scan_templates` or `create_scan_template`
3. `create_scan_task`: `name` and `node` are required; `template` must be the template ID (not the template name)

**Target source `targetSource` (consistent with Web UI):**

| targetSource | Description | Required parameters |
| --- | --- | --- |
| `general` | Enter target directly | `target` |
| `project` | Read targets from a project | `project` (project ObjectID array) |
| `asset` | Search from Web asset library | `search`; optional `project`, `filter`, `targetNumber` |
| `RootDomain` | Search from root domain library | `search`; optional `project`, `filter`, `targetNumber` |
| `subdomain` | Search from subdomain library | `search`; optional `project`, `filter`, `targetNumber` |
| `UrlScan` | Search from URL scan results | `search`; optional `project`, `filter`, `targetNumber` |
| `*Source` (e.g. `subdomainSource`) | Create from asset page "select/search" | Use `search` when `targetTp=search`; use `targetIds` when `targetTp=select` |

**Example — scan a root domain directly:**

```json
{
  "name": "example-subdomain-collection",
  "node": ["node-1"],
  "template": "<template-ObjectID>",
  "targetSource": "general",
  "target": "example.com\nfoo.com",
  "project": ["<project-ObjectID>"]
}
```

**Example — continue scanning from subdomain library (filter by previous task name):**

```json
{
  "name": "example-ports-and-vulns",
  "node": ["node-1"],
  "template": "<later-module-template-ObjectID>",
  "targetSource": "subdomain",
  "search": "task==\"example-subdomain-collection\"",
  "project": ["<project-ObjectID>"]
}
```

### 3.3 Root domain full information collection (two-phase recommended)

When the input is a **root domain** and you want **full information collection**, it is recommended to split into two scans — do not run the entire pipeline in one go.

**Reason:** Distributed tasks are dispatched per **single target**. When a root domain is the target, subdomains discovered on a node continue to be processed by subsequent modules on that same node, causing uneven load, slow speed, and errors.

**Best practices:**

1. **Phase 1 — Subdomain collection only**
   - `targetSource`: `general`
   - `target`: all root domains (multi-line)
   - Template: only enable `SubdomainScan`, `SubdomainSecurity` (subdomain scan + subdomain takeover)
   - Use `get_task` to wait for completion

2. **Phase 2 — Later modules**
   - `targetSource`: `subdomain`
   - `search`: `task=="<phase-1-task-name>"` (exact task name match)
   - Optional `project` to narrow scope
   - Template: port scan, asset mapping, vulnerability scan, etc. (may exclude SubdomainScan)
   - Subdomains are dispatched as independent targets to each node, with higher parallel efficiency

You can also filter by task name on the Web UI "Subdomain" asset page and use "Create task from subdomains" — same effect.

```mermaid
flowchart LR
  A[Root domain list] --> B[Phase 1: general + SubdomainScan]
  B --> C[Subdomains stored]
  C --> D[Phase 2: subdomain + task==phase-1-task-name]
  D --> E[Port/asset/vuln modules]
```

### 3.4 Create a scan template

1. `list_plugin_modules` → module name list
2. `list_plugins` (filterable by `module`) → each plugin `hash` and default `parameter`
3. `create_scan_template`: use `modules` to specify "module → plugin hash array"

---

## 4. Asset Query (`list_assets` / `count_assets`)

`count_assets` and `list_assets` share the same `asset_type`, `search`, `filter`, returning `{ "total": N }`, matching the Web `/api/assets/common/total` endpoint.

```json
{
  "asset_type": "subdomain",
  "search": "task==\"some-task-name\"",
  "filter": {"project": ["<project-ObjectID>"]}
}
```

**Performance tips (apply to both `list_assets` / `count_assets`):** When you have a project condition, prefer `filter.project` to narrow scope; in `search`, for indexed fields prefer `==` exact match or `^` prefix match (see [4.3](#43-search-expressions)), avoiding large-area `=` fuzzy queries that slow responses. Without project context, project filtering is not mandatory.

Types supporting `filter.project` are listed in the [4.4](#44-filter-exact-filtering) table.

### 4.1 Asset types `asset_type`

`asset`, `RootDomain`, `subdomain`, `app`, `mp`, `UrlScan`, `SensitiveResult`, `DirScanResult`, `crawler`, `vulnerability`, `PageMonitoring`, `IPAsset`, `SubdomainTakerResult`

Alias examples: `web`→asset, `vuln`→vulnerability, `ip`→IPAsset, `url`→UrlScan

### 4.2 Parameter reference

| Parameter | Description |
| --------- | ----------- |
| `pageIndex` / `pageSize` | Pagination, default 1 / 20 |
| `search` | Search expression (see below) |
| `filter` | Exact filter JSON (see below) |
| `sort` | Only UrlScan, DirScanResult support sorting by `length` |
| `sid` | Only SensitiveResult: sensitive rule name |

`search` and `filter` **can be used together**.

### 4.3 search expressions

Custom DSL (**not SQL**):

| Operator | Meaning | Indexed | Example |
| ---- | ---- | ---- | ---- |
| `=` | Fuzzy match (regex) | No index | `domain=example` |
| `==` | Exact match | **Indexed** | `port==443` |
| `!=` | Exclude | — | `port!="80"` |
| `&&` | AND | — | `domain==example.com && port==443` |
| `||` | OR | — | `title=admin \|\| body=login` |

**Indexes and operators:** `domain`, `ip`, `port`, `title` etc. are indexed, but only **`==` exact match** or **prefix match with value starting `^`** (e.g. `domain=^example.com`) can use the index; **`=` becomes regex fuzzy match and cannot use the index**, which is slow on large datasets.

**Universal search fields for all types:** `tag`, `task` (task name), `rootDomain`

**`project` cannot be written in `search`** (invalid or errors when combined with `&&`). Use `filter.project` to filter by project.

**Common search fields by type:**

| asset_type | Fields |
| ---------- | ------ |
| asset | domain, ip, port, service, app, title, statuscode, icon, banner, type, body, header |
| RootDomain | domain, icp, company |
| subdomain | domain, ip, type, value |
| app | name, icp, company, category, description, url, apk |
| mp | name, icp, company, category, description, url |
| UrlScan | url, input, source, resultId, type |
| SensitiveResult | url, sname, body, info, md5 |
| DirScanResult | url, statuscode, redirect, length |
| vulnerability | url, vulname, matched, request, response, level |
| crawler | url, method, body, resultId |
| PageMonitoring | url, hash, diff, response |
| IPAsset | ip, domain, port, service, webServer, app |
| SubdomainTakerResult | domain, value, type, response |

**search examples:**

- `domain==www.example.com && port==443` (exact, indexed)
- `domain=^example.com` (prefix, indexed)
- `ip==192.168.1.1`
- `task=="some-task-name"`
- `level==high` (vulnerability)
- `statuscode==200` (DirScanResult)

Use `=` for fuzzy contains when needed, e.g. `title=admin` (not indexed, pair with project or other conditions to narrow scope).

### 4.4 filter exact filtering

JSON object: multiple values for the same key are **OR**, different keys are **AND**.

**When you have a project condition, prefer `project`:** if the user or context has an explicit project and the asset_type supports `project`, include it to narrow scope; if no project info, it is not mandatory.

| filter key | Meaning | Value description |
| ---------- | ------- | ----------------- |
| `project` | Belonging project | **ObjectID**, get via `list_projects` / `list_projects_data` |
| `task` | Source task | **Task name**, use `name` from `list_tasks` |
| `port` | Port | e.g. `"443"` |
| `service` | Service/protocol | e.g. `"https"` |
| `app` | Application fingerprint | e.g. `"Nginx"` |
| `icon` | Icon hash | |
| `statuscode` | HTTP status code | Mainly for asset |
| `status` | Status | UrlScan/DirScan HTTP code; vulnerability/sensitive info handling status |
| `level` | Vulnerability level | critical / high / medium / low / info |
| `type` | Type | e.g. subdomain record type A, CNAME |
| `color` | Sensitive rule color | SensitiveResult |
| `sname` | Sensitive rule name | SensitiveResult |
| `tags` | Tags | |

**Available filter keys by type:**

| asset_type | filter keys |
| ---------- | ----------- |
| asset | project, port, service, app, icon, statuscode, type, task, tags |
| RootDomain | project, tags |
| subdomain | project, type, task, tags |
| app / mp | project, tags |
| UrlScan | status, tags |
| DirScanResult | status, tags |
| SensitiveResult | status, color, sname, tags |
| crawler | project, task, tags |
| vulnerability | project, level, status, task, tags |
| PageMonitoring / SubdomainTakerResult | tags |
| IPAsset | project, port, service, app |

**filter examples:**

```json
{"project": ["<project-ObjectID>"], "port": ["443"]}
```

**Combined query example:**

```json
{
  "asset_type": "asset",
  "search": "domain=^baidu && port==443",
  "filter": {"project": ["<project-ObjectID>"]},
  "pageIndex": 1,
  "pageSize": 10
}
```

**Notes:**

- When you have a project condition, prefer `filter.project` (when supported); without project context it is not mandatory
- Do not put the project display name in `filter.project`
- Use `==` for known values, `^` for prefixes; avoid abusing `=` fuzzy match on large tables
- UrlScan HTTP status uses `filter.status`; DirScanResult can use `statuscode==200` in search
- SensitiveResult by rule name: use `sname=rule-name` in `search`, or `filter.sname`

### 4.5 sort

Only **UrlScan**, **DirScanResult** support:

```json
{"length": "ascending"}
```

Other types ignore `sort`, sorted by time by default.

---

## 5. Scan template module names

`TargetHandler`, `SubdomainScan`, `SubdomainSecurity`, `PortScanPreparation`, `PortScan`, `PortFingerprint`, `AssetMapping`, `AssetHandle`, `URLScan`, `WebCrawler`, `URLSecurity`, `DirScan`, `VulnerabilityScan`, `PassiveScan`

---

## 6. Troubleshooting

| Symptom | Fix |
| ------- | --- |
| MCP has no tools | Check URL, API Key, ScopeSentry is running |
| 401 / 403 | Recreate or replace the API Key |
| Assets not found | Confirm `filter.project` is an ObjectID; do not write project in search |
| Template/task creation fails | `template` must be a template ObjectID; `node` must be an online node name |
| Queries slow/hanging | Add `filter.project` when you have a project; use `==` or `^` prefix for indexed fields in search, use `=` sparingly; reduce `pageSize` |

---
