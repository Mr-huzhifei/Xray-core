# Xray-core (huzf Edition)

> Xray 内核发布仓库，供 [huzf 面板](https://github.com/Mr-huzhifei/vpn) 安装与切换内核使用。
> 内容为上游 [XTLS/Xray-core](https://github.com/XTLS/Xray-core) 的未修改官方构建，按版本 tag 重新打包发布。

## 📦 当前版本

| 项目 | 值 |
| :--- | :--- |
| 当前版本 | `v1.0.0` |
| 上游基线 | Xray v26.11.9 |
| 许可证 | [MPL-2.0](./LICENSE) |

## 🖥️ 资产命名

面板直接下载扁平的二进制文件，不下载 zip：

| 平台 | 资产 |
| :--- | :--- |
| Linux | `xray-linux-amd64` · `xray-linux-arm64` · `xray-linux-armv7` · `xray-linux-armv6` · `xray-linux-armv5` · `xray-linux-386` · `xray-linux-s390x` |
| Windows | `xray-windows-amd64.exe` |

## 🔗 与面板的关系

本仓库是面板 Xray 更新系统的**唯一版本源**：

- 面板 `<panel>/panel/api/server/getXrayVersion` 会读取仓库根的 [`xray-version-list.json`](./xray-version-list.json)；
- 安装脚本 `install.sh`、Docker 构建 `DockerInit.sh` 也读取同一份清单；
- 每个 tag（`v1.0.0`、`v1.1.0`…）对应一个经过验证的上游内核版本。

`Mr-huzhifei/huzf-Xray` 保留为历史备份源，面板不再引用。

## 🚀 发版流程

1. 修改 `xray-version-list.json`：新增或升级版本条目，把 `assets` 指向新 tag，并保证只有一个条目 `current: true`；
2. 推送 `vX.Y.Z` tag，`.github/workflows/release.yml` 会拉取上游同名/指定版本，解压后以扁平文件名上传到该 tag 的 Release；
3. 如需固定上游版本，在手动触发 workflow 时设置 `XRAY_UPSTREAM_TAG`，默认取上游 latest。

## 📜 许可证

Xray-core 采用 [Mozilla Public License 2.0](./LICENSE)。本仓库仅重新分发未修改的上游二进制，MPL-2.0 适用于上游代码。
