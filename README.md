# Xray-core (huzf Edition)

> Official runtime release repository of **Xray-core** for the [huzf panel](https://github.com/Mr-huzhifei/vpn).
> Prebuilt binaries of upstream [XTLS/Xray-core](https://github.com/XTLS/Xray-core), repackaged under versioned tags.

## 📦 Latest Release

| | |
| :--- | :--- |
| **Current** | [v1.0](https://github.com/Mr-huzhifei/Xray-core/releases/tag/v1.0) |
| **Upstream base** | Xray v26.11.9 |
| **License** | [MPL-2.0](./LICENSE) |

## 🖥️ Available Assets

The release ships prebuilt binaries for all common platforms:

| Platform | Asset |
| :--- | :--- |
| Linux | `Xray-linux-64.zip` · `Xray-linux-32.zip` · `Xray-linux-arm64-v8a.zip` · `Xray-linux-arm32-v7a.zip` · `Xray-linux-arm32-v6.zip` · `Xray-linux-arm32-v5.zip` · `Xray-linux-s390x.zip` |
| macOS | `Xray-macos-64.zip` · `Xray-macos-arm64-v8a.zip` |
| Windows | `Xray-windows-64.zip` · `Xray-windows-32.zip` · `Xray-windows-arm64-v8a.zip` |

## 🔗 Relationship with the huzf panel

This repository is the **version source** for the panel's Xray update system:

- The panel's `getXrayVersion` endpoint lists tags from this repo and offers one-click install/rollback.
- Each release tag (`v1.0`, `v2.0`, ...) maps to a tested upstream Xray-core build.

## 📜 License

Xray-core is licensed under the [Mozilla Public License 2.0](./LICENSE).
This repository redistributes unmodified upstream binaries; the MPL-2.0 applies to the code, and this packaging repository adds no new code of its own.
