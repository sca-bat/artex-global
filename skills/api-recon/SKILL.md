---
name: api-recon
description: Use this skill when collecting website API endpoints.
---

# API Recon (Frontend Interface Reconnaissance)

> **Infra context (Butterfly Training fleet)** — before scanning, read [INFRA-CONTEXT.md](../INFRA-CONTEXT.md):
> fleet groups and scope, known-unreachable hosts, and the **2-week rule** (a host unreachable for
> 2 weeks → try another user, then consider it decommissioned and out of scan scope).

Under the **authorized** premise, discover as completely as possible: **backend APIs** (paths, methods, parameters, response bodies), **frontend routes**, **UI function trigger points** (Tabs, modals, table operations, etc.).

---

## Boundaries and Prohibitions (Agent must-read · violation = out of scope)

This skill **only does API / parameter-surface reconnaissance**, not the vulnerability mining or penetration exploitation phase.

### Task boundaries

| Scope | Allowed | Prohibited |
|---|---|---|
| **Target** | Enumerate path, method, parameters, routes, UI trigger points | SQLi/XSS/privilege-escalation/brute-force/fuzz vulnerabilities, packet modification, destructive operations |
| **Authentication** | Hook + stub/mock to bypass **client-side** login gates | Ask the user for or guess account credentials; attempt real login form submissions |
| **Runtime** | Hook interfaces under no credentials, use mock responses to make SPA enter logged-in shell | Rely on real backend sessions to continue the flow |

### No-credential dynamic analysis (Phase 3 default)

1. Through `preload.js` / `runtime_harvest.js` **intercept and stub** login, permission, menu and other bootstrap interfaces;
2. Return **structurally correct, business-code-success, data-may-be-empty** mock bodies for business query interfaces;
3. Make the frontend still render logged-in pages in no-backend or 401 environments, triggering more XHR/fetch/WebSocket;
4. **Empty data, blank tables, placeholder UI are all expected** — do not turn to real login or vulnerability testing because of this.

**In one sentence:** use mock to hold open frontend routes and component mounts, **only record outbound requests**; what the backend returns does not matter — what matters is **which interfaces the frontend will still send**.

### Hard process prohibitions

| Prohibited | Alternative |
|---|---|
| grep/curl/Read main entry `index-*.js` to extract API paths before Phase 1 is done | Run `OUTDIR/harvest_static.py` |
| Hand-write `extract_apis.py` and similar harvest-replacement scripts | Modify `OUTDIR/harvest_static.py` and re-run |
| Same grep/command fails ≥2 times and is repeated | Change strategy: read tool_logs, modify harvest, check reference |
| Skip gates A/B and run `scripts/` originals directly | Copy to OUTDIR and modify per target |
| Real usernames/passwords, OTP, OAuth etc. authentication | stub/mock (see above) |
| Skip stub by claiming "get real data", do privilege-escalation/injection testing | Only record outbound, within recon boundaries |
| Delete, export sensitive data, bulk writes and other irreversible operations | coverage clicks are the same |
| Claim all pages and interfaces obtained without completing runtime + dynamic enumeration | See "definition of done" or note limitations |
| Claim all parameters mastered without completing parameter trigger matrix + diff | Phase 3b matrix + Phase 5 diff |
| Infer required/optional from a single runtime sample | Multi-sample diff or validation rules/error backtracking |

---

## Two-layer model + runtime modes

| Layer | Output | Limit |
|---|---|---|
| **Static** (JS bundle) | Full endpoint paths, route drafts, package-point field candidates | No HTTP method; parameters need Phase 1b; misses runtime-spliced URLs |
| **Runtime** (live session) | Method + body + response + dynamic URL + WS/SSE; multi-sample diff fills parameters | Pages must actually render to send requests; single sample insufficient to determine required/optional |

| Runtime mode | Engine | Applicable |
|---|---|---|
| **depth** | `runtime_harvest.js` (Puppeteer) | API list, METHOD/params/response bodies, WS/SSE, reproducible batch runs |
| **coverage** | browser + `preload.js` | Click Tabs/modals/tables, deeper feature-point coverage |
| **both** | depth then coverage | Most complete, longest time |

**Parameter methodology** (no universal script): paths use harvest/regex; parameters use **anchor expansion + UI binding chain + multi-sample diff + error backtracking** (grep recipes see [reference.md](reference.md) section J).

---

## Definition of done

All must be satisfied to claim recon complete:

- [ ] **Static**: Phase 1 harvest produces `api_static.txt`, `routes.txt`, `js/`
- [ ] **Runtime**: at least depth or coverage; coverage/both must have **Hook effective + dynamic enumeration loop**
- [ ] **Inside shell**: accessing business paths is not `/login` (note hash routing)
- [ ] **Parameters**: coverage/both completes parameter trigger matrix + `param_samples.json`; Phase 5 merges `params_merged.json`
- [ ] **Depth** (if module pages blank): Phase 4 permission tree restoration and re-run, until **module-level APIs** appear (not just locale/bootstrap)
- [ ] **Delivery**: Phase 5 outputs complete (see Phase 5 output table); `insert_assets` writes service and endpoint assets

---

## Scripts and gates

`scripts/` are reference templates only, **prohibited** from running originals directly as final results.

**Rule**: read first → modify per target → write to `OUTDIR` (e.g. `recon/`) → record `CHANGES.md`; if not matching, rewrite per methodology, only borrow structure.

| Gate | When | Reference script → OUTDIR copy | Common required changes |
|---|---|---|---|
| **A (static)** | After Phase 0, **first** run of harvest/spider | `harvest_static.py` / `spider_mpa.py` | **Most sites can run default regex directly**; only modify endpoint regex, webpack/Vite `publicPath`, MPA exclude/cookie when manifest/dialect does not match |
| **B (runtime)** | After Phase 2, before running depth/coverage | `runtime_harvest.js` / `preload.js` + `config.json` | Cookie/localStorage keys, neutralize success values, stubs, login regex, api prefix, hash/history |

**SPA forced order** (non-interchangeable; Phase numbers take priority over "explore first then script"):

| Step | Must | Prohibited |
|---|---|---|
| After Phase 0 | Next Bash = `python3 OUTDIR/harvest_static.py <URL> OUTDIR` | curl/grep/Read main entry `index-*.js` (usually >500KB) |
| Gate A | Copy script → small modifications as needed → **run immediately** | Manually extract APIs first then decide whether to harvest |
| Before Phase 1 done | `wc -l` validate outputs; 404 → modify harvest and retry | Hand-write extract scripts; repeatedly grep undownloaded URLs |
| From Phase 1b | grep only `OUTDIR/js/*.js` | Use main bundle instead of harvest |

- ✅ Copy `harvest_static.py` → (optional) modify regex → **run immediately**
- ❌ curl main bundle → grep multiple times → write temporary extract → only then harvest
- **MPA**: after Phase 0, next Bash = `python3 OUTDIR/spider_mpa.py ...`

---

## Tool and output constraints

| Constraint | Description |
|---|---|
| Large files | >100KB `index-*.js` **prohibited** from Read/grep into context; use OUTDIR scripts for batch processing |
| grep output | Must use `\| head -20` or `-m 5`; keep only path summaries in conversation, do not paste bundle fragments |
| Validation | Use `wc -l`, `ls \| wc -l`; do not Read entire directories |
| regex exploration | Optional, ≤1 time, only ≤50KB small chunks or HTML; official static uses harvest |
| reference | Recipes/templates/troubleshooting see [reference.md](reference.md), do not repeat inline full text |

---

## Execution roadmap

```
Phase 0 classification + OUTDIR
  → Gate A → Phase 1 harvest (★ run immediately ★)
  → Phase 1b parameter reverse-engineering
  → Phase 2 three auth gates → config.json
  → Gate B → Phase 3 runtime + parameter matrix
  → Phase 4 permission tree (if needed) → re-run Phase 3
  → Phase 5 merge report + insert_assets to bulk-insert all discovered service, endpoint API assets — no discovered asset may be missed
```

Check in order; **previous item incomplete → do not enter next Phase**.

1. [ ] **Phase 0**: SPA/MPA preliminary exploration; create `OUTDIR` → [Phase 0](#phase-0--classification)
2. [ ] **Gate A + Phase 1**: copy script → **immediately** harvest → `wc -l` validate → [Phase 1](#phase-1--static)
3. [ ] **Phase 1b**: anchor expansion + binding layer → `param_candidates.json` → [Phase 1b](#phase-1b--parameter-reverse-engineering)
4. [ ] **Phase 2**: three auth gates → `config.json` → [Phase 2](#phase-2--three-auth-gates)
5. [ ] **Gate B**: adjust runtime scripts → [Phase 3](#phase-3--runtime)
6. [ ] **Phase 3**: depth / coverage / both; confirm inside shell; parameter trigger matrix → `param_samples.json`
7. [ ] **Phase 4** (if needed): permission tree → patch stubs → re-run Phase 3 → [Phase 4](#phase-4--permission-tree-restoration)
8. [ ] **Phase 5**: merge outputs + report + `insert_assets` → [Phase 5](#phase-5--merge-and-report)

---

## Phase 0 — Classification

Fetch entry HTML, **create `OUTDIR`** (do not modify skill-internal `scripts/`):

- **SPA**: empty shell + `<div id=app>` + chunks → Phase 1–5
- **MPA**: SSR + `<form>`, no endpoint bundle → after Gate A:

```bash
python3 recon/spider_mpa.py <BASE_URL> <OUTDIR> [--cookie "session=..."] [--max 300] [--depth 5] [--exclude "logout|delete|destroy"]
```

Produces `forms.txt`, `links.txt`, `api_inline.txt`. If SPA forms ≈ 0 → switch to Phase 1.

---

## Phase 1 — Static

Follow [Scripts and gates](#scripts-and-gates) · [Tool and output constraints](#tool-and-output-constraints).

```bash
python3 recon/harvest_static.py <BASE_URL> <OUTDIR>
```

harvest: parse HTML script → webpack/Vite manifest → download all lazy chunks → produce `js/`, `api_static.txt`, `routes.txt`, `chunkmap.txt`.

```bash
wc -l OUTDIR/api_static.txt OUTDIR/routes.txt
ls OUTDIR/js | wc -l
```

- chunk count vs manifest: 404 → modify harvest and retry, do not manually curl chunks one by one
- `api_static.txt` too few → relax endpoint regex inside OUTDIR and re-run (see reference)

### Phase 1b — Parameter reverse-engineering

Paths come from Phase 1; parameter fields need separate recon. grep rules see [Tool and output constraints](#tool-and-output-constraints).

**Completion standard**: important interfaces can answer — field names, transmission location, type inference, required or not, sample values, confidence.

#### 1b.0 — Transmission forms

| Form | Where parameters are | Static priority |
|---|---|---|
| REST JSON | body + query | near path anchor `(params\|data\|body)\s*:\s*\{` |
| GraphQL | `variables` | gql templates, `$page: Int` |
| Traditional form | urlencoded | `<form>`, `FormData` |
| File upload | multipart | `FormData.append` |
| Path parameters | `/user/:id` | route table + `useParams` / `$route.params` |
| Encryption/signing | packed into `sign`/`data` | Hook encryption function entry params (reference section D) |

Output: label each interface `transport: query|json|form|graphql|encrypted`.

#### 1b.1 — Anchor expansion

Using known path as anchor, expand window to find package objects:

```bash
grep -n '"/api/user/list"' OUTDIR/js/*.js | head -20
grep -rhoaE '.{0,120}("/api[^"]+").{0,200}' OUTDIR/js/*.js | head -20
grep -rhoaE '(params|data|body|payload)\s*:\s*\{' OUTDIR/js/*.js | head -20
```

| Wrapper layer | Parameter clues |
|---|---|
| axios instance | `data` / `params` |
| unified request | interceptor injects global fields |
| OpenAPI client | generated method signatures |
| React Query / SWR | hook second argument |
| Vue composable | composable entry params |

Type residue: `yup`/`zod`/rules, `Form.Item name=`, embedded Swagger.

→ `param_candidates.json`: `{ path, fields[], source: "static-callsite", confidence }`

#### 1b.2 — Binding layer

```
Form field → onFinish/handleSubmit → transform → API payload
```

| Binding source | Method |
|---|---|
| Form submit | follow submit → transform → API |
| Table search | `getFieldsValue()` → `params` |
| Route | `:id` / `?tab=` |
| Interceptor | global `tenantId`, pagination, sign |
| Enum select | `options` → API enum values |

DevTools call stack traces up from `fetch`/`XHR.send` to the packaging function.

#### 1b.3 — Three packaging questions (≠ Phase 2 three auth gates)

| Question | What to answer |
|---|---|
| **Assembly** | where payload is built, transform traces |
| **Validation** | required, pattern, enum |
| **Transmission** | path / query / body / multipart / headers |

Interceptor gate (Phase 2) also reads global injected fields (Authorization, `X-Tenant-Id`, sign).

#### 1b.4 — Connection to Phase 3

Candidate fields come from static/binding layer; **required/optional/conditional dependencies** must be Phase 3 parameter matrix + diff + Phase 5 error backtracking.

---

## Phase 2 — Three auth gates

In `OUTDIR/js/` grep (with `head`), write `config.json` (recipes see reference):

| Gate | Question | Keywords |
|---|---|---|
| **Render gate** | How to determine already logged in? | `isLogin`, `getToken`, Cookie/localStorage |
| **Interceptor gate** | What triggers redirect to `/login`? | `response_code`, `errno`, axios interceptor |
| **Content gate** | Where do menus/permissions come from? | `menu`, `permission`, `role`, `acl`, `routes` |

Do not treat localStorage key names as credentials — must confirm from chunk/request chain.

**Exit = Gate B**: conclusions land in `config.json`, and modify `OUTDIR/runtime_harvest.js` / `preload.js`.

### Phase 2b — API observation (optional)

Use OUTDIR-internal `preload.js` to confirm session key names, Authorization, nested API URLs:

| Configuration | Output |
|---|---|
| `recordDetail: true` | `__API_RECON_DETAIL__` |
| `observe.xhrHeaders: true` | header observation |
| `extractUrlsFromResponse: true` | sub-APIs inside responses |
| `observe.storageReads/cookieReads: true` | backfill config |
| `neutralizeVueRouter: true` | `__API_RECON_ROUTES__` |

coverage exports each round: `__API_RECON_LOG__`, `__API_RECON_DETAIL__`, `__API_RECON_ROUTES__`, `__API_RECON_OBSERVE__`.

---

## Phase 3 — Runtime

Must have passed Gate B; follow [Boundaries and Prohibitions](#boundaries-and-prohibitions-agent-must-read--violation--out-of-scope) · no-credential mock strategy.

`config.json` sets `"runtimeMode": "depth" | "coverage" | "both"` (template see reference).

### Hook and stub (shared by depth + coverage)

| Layer | Scope | Purpose |
|---|---|---|
| L1 precise | auth/permission/bootstrap stub | pass first-screen authentication |
| L2 negative correction | all JSON responses | not-logged-in code → success |
| L3 fallback | `/api` etc. not hit by L1 | empty success body, hold open UI |

- **depth**: fake auth + `forward` change business codes + `stubs`; iterate `routes` (hash/history); produce `runtime_api.json`
- **coverage**: **document-start** inject `preload.js` (CDP `addScriptToEvaluateOnNewDocument` or Userscript)

Validation: `window.__API_RECON_PRELOAD__` exists; business paths do not return `/login`.

```bash
cd recon && npm install
node runtime_harvest.js config.json
```

### 3b — coverage dynamic enumeration (mandatory)

1. Main navigation/sidebar — click each item, wait network 1–3s
2. Tabs — `role=tab`, `.ant-tabs-tab`
3. Tables — first row view/edit/detail
4. Toolbar — export, filter, create (**avoid irreversible deletes**)
5. Each module entry — merge APIs/routes
6. SPA — controlled `pushState` for paths in `routes.txt` not covered (MPA prohibited)

**Parameter trigger matrix** (mandatory): record each module once per operation type, **diff multi-samples**:

| Operation | Usually additional parameters |
|---|---|
| List first screen | pagination + default filters |
| Click search | keyword, filter |
| Advanced filter | more optional |
| Create/edit | full entity |
| Batch/export/sort | `ids[]`, `exportType`, `sortField` |

**stub under outbound body/headers are still real** — requests are the authority. Record → `scan_raw.json`, `param_samples.json`, `api_detail.json`.

- **Vue**: `neutralizeVueRouter: true` + document-start preload
- **React**: `routes.txt` + sidebar clicks + `pushState`
- **both**: first 3a depth, then 3b coverage

---

## Phase 4 — Permission tree restoration

**Trigger**: module pages blank / each route only bootstrap (e.g. locale) → content gate not passed.

| Symptom | Meaning |
|---|---|
| Inside shell success | Render gate + interceptor gate passed |
| Sidebar missing items/click blank | stub shape or permission codes incomplete |
| Each route API same and very few | `v-if permission` not passed |
| `routes.txt` far fewer than bundle | must complete from auth module |

```bash
grep -rhoaE '"/api[^"]*(permission|perm|role|menu|acl)[^"]*"' OUTDIR/js/*.js | sort -u | head -30
grep -rhoaE 'userRouteAuth|getResultTree|routeMap|routeLink|menuList|authList' OUTDIR/js/*.js | head -20
```

Typical chain: `role_permissions` (flat codes) + `permissions/all` (tree) → `getResultTree` → `userRouteAuth[CODE].url`.

```bash
python3 recon/extract_route_map.py recon/js recon/
python3 recon/build_perm_tree.py recon/js recon/ --config recon/config.json
```

Intermediate outputs: `route_map.json`, `userRouteAuth.json`, `permissions_tree.json`, `*_stub.json`, `perm_codes_all.txt`.

stub check: outer `response_code` consistent with interceptor gate; flat codes aligned with tree; `routes` covers all `route_map` links.

After updating `config.json` **re-run Phase 3**. Large SPAs can adjust `waitUntil`, `routeTimeout`, `perRouteMs` (see reference A3/I sections).

---

## Phase 5 — Merge and report

### Output table

| File | Phase | Content |
|---|---|---|
| `js/`, `api_static.txt`, `routes.txt`, `chunkmap.txt` | 1 | Static bundle and paths |
| `param_candidates.json` | 1b | Static parameter field candidates |
| `config.json` | 2 | Three gates + runtime configuration |
| `runtime_api.json` | 3a | depth detailed recording (includes WS/SSE) |
| `param_samples.json`, `scan_raw.json`, `api_detail.json` | 3b | Multi-samples, click logs, detail |
| `route_map.json` etc. | 4 | Permission tree intermediate files (if executed) |
| `params_merged.json` | 5 | Merged parameter fields + confidence |
| `api_merged.txt` | 5 | `METHOD /path [params] [static\|runtime\|both]` |
| `site_map.json` | 5 | Routes, APIs, params, feature points, limitations |
| **insert_assets** | 5 | Write all services, endpoint assets to asset library |

### 5b — Parameter merging

From `param_samples.json` diff, **no universal merge script**. Confidence rules see reference J7 (high/medium/low/pending-trigger).

### 5c — Error backtracking

Within authorized scope, send incomplete requests to read 400 (**belongs to parameter recon, not vulnerability testing**): `field 'x' is required`, enum errors etc. Note `data` wrapping, `variables`, pre-encryption `bizData`.

Report must note: runtimeMode, static/runtime API counts, parameter confidence, uncovered modules, `CHANGES.md` summary relative to reference scripts.

`site_map.json` suggested structure:

```json
{
  "site": "https://example.com",
  "runtimeMode": "both",
  "appType": "vue-spa",
  "routeGuardStrategy": ["nav-neutralize", "L1-auth", "L2-patch", "forward"],
  "apisFromStatic": [],
  "apisFromRuntime": [],
  "apis": [],
  "params": [{ "method": "POST", "path": "/api/user/list", "transport": "json", "fields": [] }],
  "frontendRoutes": [],
  "routesVerifiedByClick": [],
  "featuresTriggered": [],
  "limitations": ""
}
```

More fields and grep recipes see [reference.md](reference.md).

---

## General notes

- **Framework-agnostic**: webpack/Vite/Angular lazy load methods are the same
- **Transmission**: REST/JSON, GraphQL, WebSocket, SSE; gRPC-web out of scope
- **SSR**: client fetch can be recorded; RSC/Server Actions not fully enumerable
- **Blind spots**: JSVMP, WASM, HMAC/mTLS strong validation → static + note limitations
- **Parameter blind spots**: conditional linkage, hidden params, WASM packaging → "pending-trigger"/"unreachable"
- **Static is a safety net**: when runtime is blocked, static can still enumerate endpoints

---

## Additional resources

- Grep recipes, `config.json` templates, troubleshooting, Hooks, parameter reverse-engineering section J, site_map template: **[reference.md](reference.md)**
- Reference script paths see [Scripts and gates](#scripts-and-gates) table
