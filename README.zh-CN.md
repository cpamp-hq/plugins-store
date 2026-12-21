# CPAMP 插件商店

[CPA Manager Plus (CPAMP)](https://github.com/cpamp-hq/cpamp) 与 [CLIProxyAPI (CPA)](https://github.com/router-for-me/CLIProxyAPI) v8+ 生态的官方轻量插件索引与原生适配认证仓库。

[English](README.md) · [简体中文](README.zh-CN.md)

本仓库仅维护轻量 JSON 索引；插件二进制产物、`checksums.txt` 与 Release 说明均保留在各插件作者自己的 GitHub 仓库中。

## 索引文件与订阅地址

| 文件 | 订阅 URL | 用途 |
| --- | --- | --- |
| **`registry.json`**（聚合源） | `https://raw.githubusercontent.com/cpamp-hq/plugins-store/main/registry.json` | 由 CI 自动合并 `official.json` + `community.json` 生成的标准 CPA `schema_version: 2` 插件源（官方插件始终排在社区插件之前）。 |
| **`official.json`** | `https://raw.githubusercontent.com/cpamp-hq/plugins-store/main/official.json` | 由 `cpamp-hq` 组织维护的官方插件。 |
| **`community.json`** | `https://raw.githubusercontent.com/cpamp-hq/plugins-store/main/community.json` | 社区贡献的 CPAMP / CPA 生态插件（避免与上游 `CLIProxyAPI-Plugins-Store` 重复收录同一 `id`）。 |
| **`adapted.json`** | `https://raw.githubusercontent.com/cpamp-hq/plugins-store/main/adapted.json` | 跨源 **「CPAMP 原生适配 / 已适配」** 认证清单（`schema_version: 1`），同时为 CPA 官方商店与 CPAMP 商店中的已验证插件提供权威徽章与筛选。 |

## 使用方法

### CLIProxyAPI (`config.yaml`)

在 `plugins.store-sources` 中加入聚合源地址（或按需单独订阅 `official.json` / `community.json`）：

```yaml
plugins:
  enabled: true
  store-sources:
    - https://raw.githubusercontent.com/cpamp-hq/plugins-store/main/registry.json
```

### CPA Manager Plus (CPAMP)

可在 **配置中心 → 插件 → 商店源** 中添加上述地址；托管模式后续集成将默认开启该源并提供随时关闭的开关。

## 提交插件或申请「CPAMP 已适配」标签

### 1. 插件已上架 `router-for-me/CLIProxyAPI-Plugins-Store`？

**请勿将相同 `id` 重复添加到 `community.json`。** CPA 始终内置加载上游官方源，同 `id` 重复收录会导致商店出现两张卡片以及更新源绑定冲突。

请直接提交 PR 更新 **`adapted.json`**，验证通过后 CPAMP 会在官方源卡片上直接展示 **「CPAMP 原生适配」** 或 **「CPAMP 已适配」** 徽章。

### 2. 提交新的社区插件（未上架上游官方源）

1. Fork 本仓库，在 **`community.json`** 中追加插件条目（若已适配 CPAMP，可同步在 **`adapted.json`** 提交认证）。
   - `official.json` 仅限 `cpamp-hq` 核心维护者变更。
   - 请勿手工编辑 `registry.json`，请运行 `go run ./scripts/generate.go` 自动生成。
2. 确认目标仓库最新 GitHub Release 符合 CPA 安装器要求：
   - Tag 格式为 `v<version>`（如 `v0.1.0`）。
   - 资产包含 `checksums.txt`（sha256sum）与 `<id>_<version>_<goos>_<goarch>.zip`，zip 根目录为 `<id>.so` / `<id>.dylib` / `<id>.dll`。
3. 提交 PR 前在本地执行校验：
   ```bash
   go run ./scripts/generate.go
   go test -v ./...
   ```

### 3. `adapted.json` 格式规范（`schema_version: 1`）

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

- `tier`：
  - `"native"`：Tier 2 原生开放接入（至少声明 `manifest-v1`、`host-bridge-v1` 或 `native-kit` 之一）。
  - `"compatible"`：Tier 1 已在 CPAMP Full Web 同源验证兼容。
- 允许的 `capabilities`：`manifest-v1`、`host-bridge-v1`、`native-kit`、`drawer-tabs`、`oauth-grid`、`dark-logo`、`same-origin-verified`。
- 完整接入规范见 [第三方插件开发与开放接入](https://cpamp-docs.seakee.dev/next/reference/plugin-development.html)。

## 安全与信任边界声明

CPA 插件是运行在 CPA 宿主进程中的原生动态库，且已启用插件页面与控制台同源运行。

- 所有 PR 均须通过自动化 CI 校验与维护者人工审查（本地审查规程见 `.agents/skills/ck-plugin-pr/SKILL.md`）。
- **供应链边界**：插件二进制产物由各作者在其 GitHub Releases 自行发布。收录进 `community.json` 或 `adapted.json` 仅代表入库时完成了格式、开源来源与声明适配能力核查，**不构成对第三方插件后续版本的持续安全担保**。请仅安装并启用你信任作者的插件。
- 如发现恶意更新、破坏安全边界或仓库失效，维护者有权随时下架条目或撤销适配认证。

## 许可证

[MIT](LICENSE)
