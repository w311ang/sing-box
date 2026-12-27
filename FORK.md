# 正式版定制构建

核心在 [stable](https://github.com/w311ang/sing-box/tree/stable) 维护 [direct.reject](docs/configuration/outbound/direct.zh.md#reject)、UDP 批量连接跟踪和 TLS 默认值。仅合并官方正式版标签及其指定的依赖提交。

| 仓库 | 核心固定方式 | 改动 |
|---|---|---|
| [sing](https://github.com/w311ang/sing/tree/main) | go.mod replace | Android 接口枚举缺失时按名称绑定 |
| [sing-tun](https://github.com/w311ang/sing-tun/tree/main) | go.mod replace | 非特权 ICMP 的 TTL 和错误回传 |
| [SFA](https://github.com/w311ang/sing-box-for-android/tree/main) | clients/android 子模块 | 系统 DNS 重试和备份兼容 |

## 构建

使用核心仓库的 [Build](https://github.com/w311ang/sing-box/actions/workflows/build.yml)。推送 stable 时从固定子模块的 version.properties 读取版本，打包时按上游逻辑检出 SFA main。手动选择 stable、Android 并输入对应的版本号（如 1.14.11），使用核心固定的客户端提交。发布前确认两个提交一致。签名使用核心仓库的 KEYSTORE 和 LOCAL_PROPERTIES。仅上传构建产物，禁用自动发布和缺少厂商签名凭据的任务。

在核心根目录使用 Go 1.27.5、NDK r28 和 JDK 17 构建 Android 库。

```bash
git submodule update --init clients/android
(
  source toolchain/prepare.sh
  make lib_install
  export PATH="$PATH:$(go env GOPATH)/bin"
  go run ./cmd/internal/build_libbox -target android
)
```

临时 Go 工具链应用 [CL 852165](https://go-review.googlesource.com/c/go/+/852165)。手动构建的 stock_runtime 选项跳过该修复，保留 ARM64 诊断日志。

## 升级

1. 给当前定制提交打版本快照标签 vX.Y.Z-custom.N。旧分支快照另存于 archive/ 下。
2. 检查官方 sing-box 正式版标签的 go.mod 和 clients/android 指针。仅在基线变化时，从相应 main 创建临时升级分支，合并官方指定提交并通过 PR 合回 main。
3. 从 stable 创建临时分支，合并官方正式版标签。核对定制差异和 CI，更新所需的替换版本、go.sum 和客户端指针。
4. 测试后用合并提交将 PR 合入 stable。核对构建产物、APK 签名和版本，再清理临时分支。
