---
icon: material/alert-decagram
---

!!! quote "sing-box 1.11.0 中的更改"

    :material-delete-clock: [override_address](#override_address)  
    :material-delete-clock: [override_port](#override_port)

`direct` 出站直接发送请求。

### 结构

```json
{
  "type": "direct",
  "tag": "direct-out",
  
  "override_address": "1.0.0.1",
  "override_port": 53,

  ... // 拨号字段
}
```

### 字段

#### reject

可选。目标地址满足任一条件时禁止直连。`ip_is_private` 与路由规则同名字段含义一致，包含回环和链路本地地址。`ip_cidr` 接受 IP 地址和网段。仅使用允许的 DNS 结果拨号，全部被拒绝时请求失败。不会检查公网地址是否属于本机。

```json
{
  "type": "direct",
  "tag": "direct",
  "reject": {
    "ip_is_private": true,
    "ip_cidr": ["100.64.0.0/10"]
  }
}
```

#### override_address

!!! failure "已在 sing-box 1.11.0 废弃"

    目标覆盖字段在 sing-box 1.11.0 中已废弃，并将在 sing-box 1.13.0 中被移除，参阅 [迁移指南](/zh/migration/#迁移-direct-出站中的目标地址覆盖字段到路由字段)。

覆盖连接目标地址。

#### override_port

!!! failure "已在 sing-box 1.11.0 废弃"

    目标覆盖字段在 sing-box 1.11.0 中已废弃，并将在 sing-box 1.13.0 中被移除，参阅 [迁移指南](/zh/migration/#迁移-direct-出站中的目标地址覆盖字段到路由字段)。

覆盖连接目标端口。

### 拨号字段

参阅 [拨号字段](/zh/configuration/shared/dial/)。
