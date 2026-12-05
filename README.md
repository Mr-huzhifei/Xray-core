<div align="center">

# Xray-core 内核发布仓库

为 [huzf 面板](https://github.com/Mr-huzhifei/vpn) 提供按版本下载的 Xray-core 运行文件。

[当前版本](#当前发布版本) · [下载内核](#下载内核) · [版本清单](#版本清单) · [维护与发版](#维护与发版) · [许可证与声明](#许可证与声明)

</div>

## 仓库用途

本仓库用于发布供 huzf 面板安装或切换的 **Xray-core 预编译二进制文件**。它不是面板本身，也不包含面板配置、用户数据或独立的图形界面。

上游项目：[XTLS/Xray-core](https://github.com/XTLS/Xray-core)。二进制从上游对应版本的官方 Release 下载，再由本仓库工作流重新命名并上传至本仓库的版本 Release；请以具体上游版本、发布资产和许可证文件为准，不要将“重新打包”理解为已经重新编译或独立审计。

## 当前发布版本

| 项目 | 当前值 |
|---|---|
| 面板版本标识 | `v1.0.0` |
| 对应上游版本 | `v26.4.25` |
| 当前版本清单 | [`xray-version-list.json`](./xray-version-list.json) |
| 本仓库 Release | [下载 `v1.0.0`](https://github.com/Mr-huzhifei/Xray-core/releases/tag/v1.0.0) |
| 上游 Release | [查看 Xray-core `v26.4.25`](https://github.com/XTLS/Xray-core/releases/tag/v26.4.25) |

**版本标识说明：** `v1.0.0` 是本仓库/面板侧的发布标识，`v26.4.25` 才是对应的上游 Xray-core 版本。两者属于不同版本号，不要互相替换。下载前建议核对版本清单与 Release 页面是否一致。

## 下载内核

进入[本仓库 Release 页面](https://github.com/Mr-huzhifei/Xray-core/releases)并选择所需版本，再按目标系统与 CPU 架构下载相应的独立可执行文件。本仓库发布的是扁平二进制文件，不是 zip 压缩包。

| 目标平台 | Release 文件名 |
|---|---|
| Linux x86-64 | `xray-linux-amd64` |
| Linux ARM64 | `xray-linux-arm64` |
| Linux ARMv7 | `xray-linux-armv7` |
| Linux ARMv6 | `xray-linux-armv6` |
| Linux ARMv5 | `xray-linux-armv5` |
| Linux x86 32 位 | `xray-linux-386` |
| Linux s390x | `xray-linux-s390x` |
| Windows x86-64 | `xray-windows-amd64.exe` |

选择与你的**操作系统和 CPU 架构**相符的资产。Linux 下载后如文件没有执行权限，可在你有权管理的目录中运行：

```bash
chmod +x ./xray-linux-amd64
```

上例仅适用于 Linux x86-64；其他架构请替换为对应文件名。运行前应先核对 Release 版本和文件来源。**当前仓库 Release 未提供校验和清单**，不要把文件名或 TLS 下载本身当作独立的完整性校验。

> 面板自动安装和切换的具体步骤、服务管理及配置文件位置，请参阅 [huzf 面板文档与发布页](https://github.com/Mr-huzhifei/vpn)。本仓库只负责内核版本清单和二进制资产分发。

## 版本清单

`xray-version-list.json` 是面板读取的版本索引。每个版本条目包含本仓库发布标识、对应的上游 tag、当前版本标记，以及各个平台的下载 URL。

目前清单中的条目形状如下：

```json
{
  "versions": [
    {
      "version": "v1.0.0",
      "current": true,
      "upstream": "v26.4.25",
      "assets": {
        "linux-amd64": "https://github.com/Mr-huzhifei/Xray-core/releases/download/v1.0.0/xray-linux-amd64",
        "windows-amd64": "https://github.com/Mr-huzhifei/Xray-core/releases/download/v1.0.0/xray-windows-amd64.exe"
      }
    }
  ]
}
```

示例只展示部分平台。完整平台列表和 URL 请以仓库内的 [`xray-version-list.json`](./xray-version-list.json) 为准。

### 面板如何使用清单

根据当前项目说明与面板实现，面板安装脚本、Docker 初始化和版本接口会读取这份清单来发现可用版本。各下载 URL 应指向本仓库对应 tag 的 Release 资产，并与资产文件名完全匹配。

- **新增版本**：保留既有版本条目，增加一个新的版本对象。
- **标记当前版本**：确保 `current: true` 只出现在一个版本上，并指向准备提供给用户的版本。
- **更新上游基线**：将 `upstream` 设置为该次发布准备打包的上游 tag。
- **更新资产 URL**：`assets` 中每个平台的 URL 都应指向该版本 Release 中实际存在的文件。
- **发布后复核**：确认 tag、Release 资产、文件名和清单链接彼此一致，再让面板使用新版本。

不要只改版本号或 `current` 标记而不检查资产是否已成功上传。面板会根据清单提供下载链接；坏链会直接影响安装或切换流程。

## 与其他仓库的关系

| 仓库 | 职责 |
|---|---|
| [huzf 面板](https://github.com/Mr-huzhifei/vpn) | 面板应用、安装流程与内核管理 |
| [本仓库](https://github.com/Mr-huzhifei/Xray-core) | 面板读取的 Xray 版本清单及版本化二进制 Release |
| [XTLS/Xray-core](https://github.com/XTLS/Xray-core) | 上游源码、官方构建与上游版本发布 |

历史仓库 `Mr-huzhifei/huzf-Xray` 仅用于备份；请使用当前仓库提供的清单和 Release，不要在面板配置中继续引用历史下载地址。

## 维护与发版

本仓库通过 GitHub Actions 中的 [发布工作流](./.github/workflows/release.yml) 获取上游 Release 资产、重新命名并上传。**该工作流不在此仓库编译 Xray-core 源码**；它会解压上游资产并复制出面板使用的扁平文件名。

标准发布流程：

1. 在 `xray-version-list.json` 中新增版本条目，填写本仓库版本、对应上游 tag 和该 tag 下的目标资产 URL，并确保 `current` 唯一。
2. 检查工作流使用的上游平台压缩包和内部文件名与目标上游版本一致。
3. 创建并推送与清单 `version` 一致的版本 tag，例如 `v1.1.0`；tag push 会触发发布工作流。
4. 等待 Actions 完成，打开对应 Release 核对各架构资产均已上传。
5. 逐项检查清单 URL 可以对应 Release 中的文件名，然后再将面板切换到新版本。

### 手动运行工作流

工作流支持手动输入 `upstream_tag`：填写时按指定的上游 tag 获取资产；留空时先从清单查找与本仓库触发 tag 对应的 `upstream`，找不到才回退到上游 latest。

**注意运行分支/标签：**手动从 `main` 分支运行时，工作流会构建资产但不发布 Release。若要发布，请推送符合 `v*.*.*` 格式的版本 tag 来触发工作流，或在 GitHub Actions 中明确选择目标版本 tag 运行，再检查最终 Release。生产发布不建议依赖未锁定的 `latest`；应在清单中固定对应上游 tag，确保同一面板版本可复现。

当前工作流会在 Linux x86-64 runner 上验证 `xray-linux-amd64 -version`，但这不代表所有架构的二进制都经过运行测试。发布后仍应逐项确认资产存在、体积合理且与对应上游版本一致。

## 许可证与声明

上游 Xray-core 的许可信息及原始版权声明请参阅上游仓库及所发布版本中的文件。本仓库包含的 [`LICENSE`](./LICENSE) 为 Mozilla Public License 2.0（MPL-2.0）文本；具体适用范围和分发义务，应根据上游源码、二进制随附的版权/许可通知以及相关许可证条款确认。

本仓库主要重新分发上游预编译二进制。发布或再分发前，应核对 MPL-2.0 对可执行形式分发、源代码获取途径和通知的要求；不要仅凭 README 的概述替代许可证审查。本项目与上游项目、其作者及相关服务不存在当然的官方隶属或背书关系。

请仅在你有权使用的系统和网络环境中部署，并自行确认符合所在地法律法规、服务条款及组织政策。项目内容按“现状”提供；使用者自行评估安全、兼容性与合规风险。
