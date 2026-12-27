# 1.14.11 定制构建

核心分支为 `sfa-1.14.11`。基于 SagerNet/sing-box v1.14.11，保留上游模块路径。直接在核心维护 [direct.reject](docs/configuration/outbound/direct.zh.md#reject)、UDP 连接跟踪和 TLS 默认值。应用层改动分别保存在以下仓库。

| 仓库 | 固定方式 | 改动 |
|---|---|---|
| [sing](https://github.com/w311ang/sing/tree/sfa-1.14.10) | go.mod replace | Android 接口枚举缺失时尝试按名称绑定 |
| [sing-tun](https://github.com/w311ang/sing-tun/tree/sfa-1.14.10) | go.mod replace | 非特权 ICMP 的 TTL 和错误回传 |
| [SFA](https://github.com/w311ang/sing-box-for-android/tree/sfa-1.14.11) | clients/android 子模块 | 系统 DNS 重试和备份兼容 |

## 构建

推送核心分支会运行 fork.yml 的测试和 Linux amd64 构建。上游 build.yml 仍保留。签名 APK 由 [SFA 签名入口](https://github.com/w311ang/sing-box-for-android/tree/ci-sfa-1.14.11) 调用核心的 sfa.yml。入口固定工作流和源码的完整提交号，签名凭据留在 SFA 仓库。只向受信任、经过审阅的提交传入凭据。更新核心时将入口中的两个提交号一起更新并推送。旧 icmp-recverr-1.14.10-go127 分支保持独立。

本地 Android 构建使用 Go 1.27.5、NDK r28 和 JDK 17，在核心根目录运行以下命令。工具链脚本使用 Bash，建议在子 shell 里执行。

```bash
git submodule update --init clients/android
(
  source toolchain/prepare.sh
  make lib_install
  export PATH="$PATH:$(go env GOPATH)/bin"
  go run ./cmd/internal/build_libbox -target android
)
```

只有 Go 运行时的 [CL 852165](https://go-review.googlesource.com/c/go/+/852165) 需要在临时工具链上应用补丁。设置 STOCK_RUNTIME=true 可跳过运行时修复，同时保留 ARM64 特性日志。一般 CLI 构建无需这个步骤。

## 升级

先在各仓库对应基线上移植仍需要的提交并测试。更新 go.mod 中的两个伪版本与 go.sum，再检出所需的 Android 提交并提交子模块指针。检查上游是否已包含批量收发和 Go 运行时修复，避免重复移植。最后更新签名入口，验证 APK 证书后再安装。
