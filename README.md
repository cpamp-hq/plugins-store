# CPAMP Plugins Store

Official plugin registry and CPAMP adaptation index for [CPA Manager Plus (CPAMP)](https://github.com/cpamp-hq/cpamp) and [CLIProxyAPI (CPA)](https://github.com/router-for-me/CLIProxyAPI) v8+.

[English](README.md) · [简体中文](README.zh-CN.md)

This repository maintains lightweight JSON indexes only. Plugin binaries, checksums, and release notes remain in each plugin author's own GitHub repository.

## Registry Files

| File | URL | Purpose |
| --- | --- | --- |
| **`registry.json`** (aggregated) | `https://raw.githubusercontent.com/cpamp-hq/plugins-store/main/registry.json` | Combined CPA `schema_version: 2` plugin source generated from `official.json` + `community.json` (official entries always first). |
| **`official.json`** | `https://raw.githubusercontent.com/cpamp-hq/plugins-store/main/official.json` | First-party plugins maintained under the `cpamp-hq` GitHub organization. |
| **`community.json`** | `https://raw.githubusercontent.com/cpamp-hq/plugins-store/main/community.json` | Community plugins for the CPAMP / CPA ecosystem (avoid duplicating IDs already listed in upstream `CLIProxyAPI-Plugins-Store`). |
| **`adapted.json`** | `https://raw.githubusercontent.com/cpamp-hq/plugins-store/main/adapted.json` | Cross-source CPAMP adaptation registry (`schema_version: 1`) used to display verified **CPAMP Native / Adapted** badges across both CPA's built-in official store and CPAMP's store. |

## Usage

### CLIProxyAPI (`config.yaml`)

Add the aggregated registry URL (or `official.json` / `community.json` individually) to `plugins.store-sources`:

```yaml
plugins:
  enabled: true
  store-sources:
    - https://raw.githubusercontent.com/cpamp-hq/plugins-store/main/registry.json
```

### CPA Manager Plus (CPAMP)

CPAMP v2 supports adding store sources in **Configuration → Plugins → Store Sources** (and managed CPAMP deployments will integrate this source with an explicit opt-out switch).

## Contributing a Plugin or Applying for the CPAMP Adapted Badge

### 1. Already listed in `router-for-me/CLIProxyAPI-Plugins-Store`?

**Do not duplicate the same plugin `id` into `community.json`.** CPA always loads its built-in `official` store first; duplicating the same `id` creates duplicate cards and install-source update lock conflicts.

Instead, submit a PR updating **`adapted.json`** only so CPAMP highlights your plugin with a verified **CPAMP Native / Adapted** badge directly on its official store card.

### 2. New community plugin (not in upstream official store)

1. Fork this repository and add your plugin entry to **`community.json`** (and optionally **`adapted.json`** if adapted for CPAMP).
   - `official.json` is reserved for `cpamp-hq/*` repositories maintained by core maintainers.
   - Do not hand-edit `registry.json`; regenerate it with `go run ./scripts/generate.go`.
2. Ensure your latest GitHub Release meets CPA installer requirements:
   - Release tag: `v<version>` (e.g., `v0.1.0`).
   - Assets: `checksums.txt` (sha256sum) and `<id>_<version>_<goos>_<goarch>.zip` with `<id>.so` / `<id>.dylib` / `<id>.dll` at the zip root.
3. Run local validation before opening your PR:
   ```bash
   go run ./scripts/generate.go
   go test -v ./...
   ```

### 3. `adapted.json` Schema (`schema_version: 1`)

```json
{
  "schema_version": 1,
  "plugins": [
    {
      "id": "example-provider",
      "repository": "https://github.com/author/cpa-plugin-example",
      "tier": "native",
      "capabilities": ["manifest-v1", "host-bridge-v1", "native-kit", "drawer-tabs", "oauth-grid"],
      "verified_version": "1.2.0",
      "min_cpamp_version": "2.0.0-rc.1",
      "min_cpa_version": "8.1.29",
      "verified_at": "2026-12-21"
    }
  ]
}
```

- `tier`:
  - `"native"`: Tier 2 CPAMP native open integration (must include at least one of `manifest-v1`, `host-bridge-v1`, or `native-kit`).
  - `"compatible"`: Tier 1 same-origin compatibility verified on CPAMP Full Web.
- Allowed `capabilities`: `manifest-v1`, `host-bridge-v1`, `native-kit`, `drawer-tabs`, `oauth-grid`, `dark-logo`, `same-origin-verified`.
- Adaptation verification details: see [CPAMP Third-Party Plugin Development & Open Integration](https://cpamp-docs.seakee.dev/next/en/reference/plugin-development.html).

## Security & Trust Boundary

CPA plugins are native dynamic libraries executing inside the CPA host process, and enabled plugin UI pages run same-origin inside the console.

- Every PR undergoes automated CI validation **plus** mandatory maintainer review (see `.agents/skills/ck-plugin-pr/SKILL.md`).
- **Supply-chain notice**: Because plugin binaries are published directly via each author's GitHub Releases, listing in `community.json` or `adapted.json` verifies submission-time metadata and declared adaptation only. It is **not** a continuous security guarantee for future third-party releases. Only install and enable plugins from authors you trust.
- Maintainers reserve the right to delist or revoke adaptation badges immediately if a plugin becomes malicious, unmaintained/broken, or violates CPAMP security boundaries.

## License

[MIT](LICENSE)
