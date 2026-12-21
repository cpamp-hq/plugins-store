---
name: ck-plugin-pr
description: 'CPAMP Plugins Store PR merge-readiness and security review workflow. Use when the user invokes $ck-plugin-pr, $ck-plugin-pr #12, a cpamp-hq/plugins-store PR URL, or asks to review/audit a plugin store submission (community.json, official.json, adapted.json, or CI changes). Performs read-only evidence collection across registry schema, repository ownership, GitHub Release supply chain, plugin source security boundaries, and CPAMP Tier 1/Tier 2 adaptation proof.'
---

# CPAMP Plugins Store PR Check (`ck-plugin-pr`)

This is a repo-local, read-only PR review skill for `cpamp-hq/plugins-store`. It
evaluates whether a plugin store pull request is safe, authentic, policy-compliant,
accurately adapted for CPAMP, and ready to merge.

Follow `/Users/seakee/.codex/prompt-policy.md` for shared read-only vs
state-changing execution semantics and approval gates.

The final user-facing review output must be written in Chinese unless the user
explicitly asks for another language. Optional author reply drafts may be
provided in bilingual Chinese/English when helpful.

## Inputs

Support:

```text
$ck-plugin-pr #12
$ck-plugin-pr 12
$ck-plugin-pr https://github.com/cpamp-hq/plugins-store/pull/12
$ck-plugin-pr cpamp-hq/plugins-store#12
```

Default repository:

```text
cpamp-hq/plugins-store
```

## Hard Rules

1. **Read-only before approval**: Read-only analysis (reading repository files,
   calling read-only `gh` / `gh api`, inspecting remote plugin repository source
   and release metadata, and running non-mutating validation) is allowed without
   new approval.
2. **State-changing actions require explicit user approval**: Do not post GitHub
   PR comments, approve, request changes, edit labels, merge, push, modify local
   tracked repository files, or execute untrusted plugin binaries unless the
   user explicitly approves that separate action.
3. **Never run untrusted plugin binaries**: Do not download and execute
   submitted `.so`, `.dylib`, `.dll`, or arbitrary build scripts from a PR's
   target repository during review.
4. **Evidence over assumption**: Every finding and adaptation claim must be
   backed by concrete file paths, commit SHAs, release tags, or API output.
   Write `无法确认` when evidence cannot be verified.
5. **Findings first, complete in one pass**: List all currently visible blocking
   and non-blocking issues in one review round rather than stopping at the first
   blocker.
6. **Declare uncovered scope explicitly**: Always list what was NOT verified
   (for example, "未在沙箱中动态运行插件二进制" or "未实机联调目标 OAuth 上游").

## PR Classification

Classify every PR into one or more categories in Pass 1:

- **Type A — Metadata Update**: Only modifies `name`, `description`, `locales`,
  `logo`, `homepage`, `license`, `tags`, or fallback `version` of an existing
  entry without changing `id` or `repository`.
- **Type B — New Community Listing**: Adds a new plugin to `community.json` (and
  regenerated `registry.json`).
- **Type C — CPAMP Adaptation Badge**: Adds or updates an entry in
  `adapted.json` (`tier: "native"` or `"compatible"`).
- **Type D — Official / Governance / Infra**: Modifies `official.json`,
  `scripts/generate.go`, `registry_test.go`, `.github/workflows/*`, or
  governance docs.

## Required Evidence

Collect via read-only `gh` CLI / `gh api` (or `pr://` when available):

1. PR metadata (`title`, `body`, `author.login`, `author_association`,
   `baseRefName`, `headRefOid`, `mergeable`).
2. PR changed files, full diff, commits, CI check runs, and existing comments.
3. For every added or modified plugin entry in `official.json`, `community.json`,
   or `adapted.json`:
   - Target repository metadata (`private`, `archived`, `fork`, `license`,
     `default_branch`, owner login).
   - Latest GitHub Release metadata (`tag_name`, `draft`, `prerelease`, `assets`,
     release author / GitHub Actions workflow provenance if present).
   - Upstream `router-for-me/CLIProxyAPI-Plugins-Store` `registry.json` entry
     check for `id` collision.
   - For Type B and Type C: target repository source tree and key files
     (Go plugin registration/handlers, embedded HTML/JS/CSS frontend, GitHub
     Actions release workflow).

## 7 Required Review Passes

Do not skip applicable passes:

### Pass 1 — `分类与范围轮` (Scope & CI Gate)
- Identify PR type (`A` / `B` / `C` / `D`).
- Confirm all CI checks in `.github/workflows/validate.yml` are green.
- Verify:
  - External PRs (`author_association` not `OWNER`/`MEMBER`/`COLLABORATOR`) do
    **not** modify `official.json`.
  - `registry.json` is not hand-edited out of sync with `official.json` +
    `community.json` (`go run ./scripts/generate.go --check`).
  - No unrelated files or hidden workflow modifications are bundled.

### Pass 2 — `归属与防劫持轮` (Ownership & Anti-Hijack)
- **Existing entry mutation guard**: If an existing `id` changes its
  `repository`, treat as **Blocker** unless explicitly verified with the original
  maintainer.
- **Author-to-repo ownership**: Verify whether PR author matches target repo
  owner or has clear maintainer attribution; flag unauthorized third-party
  re-submissions or forks.
- **Impersonation / Typosquatting**: Check `id`, `name`, and `logo` for
  impersonation of `cpamp-hq/*`, `router-for-me/*`, built-in CPA providers, or
  existing popular plugins.
- **Upstream collision**: If a new `community.json` entry uses an `id` already
  listed in `router-for-me/CLIProxyAPI-Plugins-Store`, flag as **Blocker /
  Redirect** and guide the author to submit to `adapted.json` only (unless it is
  an intentionally distinct CPAMP-only plugin ID).

### Pass 3 — `Release 与供应链轮` (Release & Supply Chain)
- Repository must be public, non-archived, contain readable source code, and
  declare a clear open-source license. Binary-only / closed-source repos are
  **Blocker (`REJECT`)**.
- Latest Release must exist with tag `v<version>` (dotted version), contain
  `checksums.txt` and platform zip assets `<id>_<version>_<goos>_<goarch>.zip`.
- Check build transparency: note whether releases are built via reproducible
  GitHub Actions workflow vs manually uploaded artifacts (manual-only binary
  uploads must be flagged as a supply-chain risk).
- Validate `logo`, `homepage`, and localized URLs: HTTPS only, no `javascript:`,
  `data:image/svg+xml`, userinfo, or deceptive external redirects.

### Pass 4 — `源码安全底线轮` (Source Security Baseline — required for Type B & C)
Inspect target repository Go & web source via read-only API calls (or read-only
shallow clone into a temporary directory under `/tmp` without executing code):
1. **Credential exfiltration**: Check whether backend or frontend code reads CPA
   auth files, `config.yaml`, `localStorage['cli-proxy-auth']`, or admin keys
   and transmits them to unrelated third-party hosts.
2. **Management boundary abuse**: Check for unauthorized probes/calls to
   `/v8/management/config/management`, forging `X-CPA-Plugin-*` / `Authorization`
   / `Cookie` headers through `host.request()`, or bypassing CPAMP Host Bridge
   constraints.
3. **Frontend & resource hygiene**: Check for `data:image/svg+xml`, untrusted
   external CDN scripts/styles loaded inside same-origin plugin iframes, path
   traversal (`..`, `%`, `//`, `\`), or cross-plugin resource paths outside
   `/v0/resource/plugins/<pluginId>/...`.
4. **Obfuscation & suspicious execution**: Flag minified-without-source JS,
   obfuscated payloads, dynamic remote script evaluation (`eval`/`new Function`
   on remote payloads), or unexplained `os/exec` / shell invocations.
5. **Sensitive config hygiene**: Note if secret-like string config fields avoid
   standard naming (`secret`, `token`, `password`, `api_key`, etc.) or write
   long-lived plaintext secrets to `localStorage`.

### Pass 5 — `CPAMP 适配实证轮` (Adaptation Proof — required for Type C)
Never trust PR checkboxes alone; verify each declared capability in `adapted.json`
against real source code and submitted evidence:
- **`manifest-v1`**:
  - Registers exact route `GET /v0/management/cpamp-ext/<pluginId>/manifest`.
  - Returns strict `application/json` with `"schemaVersion": 1`, bounded payload
    (`<= 64 KiB`), and plain text metadata.
- **`host-bridge-v1`**:
  - Uses `window.parent.__CPAMP_PLUGIN_HOST__` (`getBridgeContext(window)` /
    `request(window, req)`) or same-origin `cpamp:plugin-request` /
    `cpamp:plugin-refresh-bridge` instead of hardcoding root `/v8/management/*`
    or reading `localStorage['cli-proxy-auth']`.
  - Handles `409 plugin_generation_mismatch` / `404 plugin_route_not_found`
    cleanly without infinite retry loops.
- **`native-kit`**:
  - Declares `"ui": { "nativeKit": true }` in manifest or
    `<html data-cpamp-ui="native">` in HTML, compatible with transparent canvas
    and `@layer cpamp-base`.
- **`drawer-tabs`**:
  - `target === "account-detail"`, valid `id` (`^[a-z0-9][a-z0-9-]{0,47}$`),
    `entry` strictly under `/v0/resource/plugins/<pluginId>/...`, max 3 tabs,
    checks `event.origin === window.location.origin` and `channelToken`.
- **`oauth-grid` / `dark-logo`**:
  - `logo` / `logoDark` strictly use `/v0/resource/plugins/<pluginId>/...` or
    `<= 64 KiB` base64 `png`/`jpeg`/`webp` (never `data:image/svg+xml` or
    external URLs).
  - **Built-in reserved provider check (Blocker if violated)**: Confirm the
    plugin does NOT attempt to claim any of the 23 reserved built-in CPA keys or
    their underscore variants: `codex`, `anthropic`, `claude`, `antigravity`,
    `anti-gravity`, `gemini`, `gemini-cli`, `aistudio`, `vertex`, `qwen`,
    `iflow`, `kimi`, `kimi-ai`, `xai`, `x-ai`, `grok`, `devin`, `meta`, `muse`,
    `siwc`, `openai`, `openai-compatibility`, `unknown`.
- **`tier` & evidence consistency**:
  - `tier: "native"` requires real Tier 2 implementation (`manifest-v1`,
    `host-bridge-v1`, or `native-kit`).
  - `verified_version` matches an existing tag/release; `min_cpamp_version` and
    `min_cpa_version` are accurate (`>= 8.1.29` for Tier 2).
  - PR includes concrete runtime proof (screenshot or manifest output) on CPAMP
    `v2.0.0-rc.1+`.

### Pass 6 — `元数据与声明合规轮` (Metadata & Claim Hygiene)
- Check `description`, `locales`, `tags`, and `notes` for misleading claims
  (e.g., claiming "CPAMP Official Security Audited" for a third-party plugin),
  embedded HTML/markup, or excessive length.
- Verify `adapted.json` `repository` matches `official.json` / `community.json`
  (or upstream `CLIProxyAPI-Plugins-Store` if hosted there).

### Pass 7 — `复核与判决轮` (Missed-Risk Review & Verdict)
- Confirm every changed file and every submitted plugin entry was inspected.
- Re-check whether any finding in one entry implies a repeated pattern in other
  entries in the same PR.
- Issue one of four verdicts:
  - **`MERGE`**: Zero blockers, CI green, ownership/release/security/adaptation
    evidence complete.
  - **`CONDITIONAL`**: No security red flags, minor metadata/formatting/evidence
    gaps that are safe to merge once fixed.
  - **`HOLD`**: Missing required evidence (e.g., unverified runtime proof,
    missing release assets, upstream ID collision needing redirection to
    `adapted.json`, manual binary build needing clarification).
  - **`REJECT`**: Security red flag, closed-source binary, repository hijack,
    impersonation, reserved-provider hijacking, or fabricated adaptation claims.

## Output Format (Chinese)

Structure the final review strictly in this order:

1. **审查判决**：`MERGE` / `CONDITIONAL` / `HOLD` / `REJECT` + 一句话核心结论（含 PR 分类 `A/B/C/D`）。
2. **发现项（按严重度排序：Blocker / High / Medium / Low）**：每条注明条目/文件、证据来源、风险与修改要求；若无阻塞项显式写「未发现阻塞项」。
3. **条目与能力核验表**：列出本次涉及的每个 `plugin id`、来源文件、仓库归属、Release 状态、安全底线结论、`adapted.json` 逐项能力源码证据。
4. **变更文件覆盖表**：`File | Change purpose | Risk | Reviewed | Key focus`。
5. **未覆盖范围与供应链边界提醒**：明确列出未实跑/未覆盖检查项。
6. **可直接复制的 PR 回复草稿**（仅文本草稿，不自动发布）。
