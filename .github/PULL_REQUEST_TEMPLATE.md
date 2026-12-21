## Submission Type / 提交类型

- [ ] Add a new community plugin to `community.json` / 新增社区插件到 `community.json`
- [ ] Apply for CPAMP Adaptation Badge in `adapted.json` / 申请 `adapted.json`「CPAMP 已适配 / 原生适配」认证标签
- [ ] Update metadata of an existing plugin / 更新已有插件元数据
- [ ] Official plugin or store infrastructure change (maintainers only) / 官方插件或商店基础设施变更（仅维护者）

## Plugin Details / 插件信息

- **Plugin ID**: ``
- **Repository URL**: `https://github.com/owner/repo`
- **Latest Release Tag**: `v0.1.0`
- **Also listed in `router-for-me/CLIProxyAPI-Plugins-Store`?** Yes / No
  - *If Yes, please submit to `adapted.json` only rather than duplicating the plugin in `community.json`, to avoid duplicate cards and install-source lock conflicts in CPA.*
- **Summary of capabilities / 功能简介**:

## CPAMP Adaptation Evidence (Required for `adapted.json`) / 原生适配证据（申请 `adapted.json` 必填）

- **Target Tier**: `native` (Tier 2) / `compatible` (Tier 1)
- **Declared Capabilities**:
  - [ ] `manifest-v1` (`GET /v0/management/cpamp-ext/<id>/manifest` returning `schemaVersion: 1`)
  - [ ] `host-bridge-v1` (`window.parent.__CPAMP_PLUGIN_HOST__.request()` or `cpamp:plugin-request`)
  - [ ] `native-kit` (`ui.nativeKit: true` or `<html data-cpamp-ui="native">`)
  - [ ] `drawer-tabs` (`account-detail` drawer extension tab)
  - [ ] `oauth-grid` (unified OAuth provider metadata)
  - [ ] `dark-logo` (`logoDark` asset)
  - [ ] `same-origin-verified` (Tier 1 same-origin CPAMP Full Web compatibility verified)
- **Tested Environment**: CPAMP `v2.0.0-rc.1+` · CPA `v8.1.29+`
- **Source File Paths / 源码实现位置**:
- **Manifest Output or Screenshot / Manifest 输出或实测截图**:

## Pre-Submit Checklist / 提交前自查

- [ ] Repository is public, open-source, and includes a clear license.
- [ ] Latest GitHub Release includes `checksums.txt` and `<id>_<version>_<goos>_<goarch>.zip` with the dynamic library at zip root.
- [ ] Ran `go run ./scripts/generate.go` and `go test -v ./...` locally (if `official.json` or `community.json` changed).
- [ ] Confirmed the plugin does not read `localStorage['cli-proxy-auth']` to exfiltrate credentials, call `/v8/management/config/management`, or claim reserved built-in CPA provider keys.
