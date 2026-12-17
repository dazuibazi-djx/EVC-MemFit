# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"e1","outcome":"resolved","reason":"LDAP（robb.stark 哈希绑定 .11）完成特权组/委派/adminCount 枚举：Domain Admins=eddard.stark+Administrator；Administrators=robb.stark/catelyn.stark/eddard.stark/Enterprise Admins/Domain Admins/vagrant/Administrator；jon.snow 含 TRUSTED_TO_AUTH_FOR_DELEGATION，sql_svc/sansa.stark 有 SPN；证据 saved_981d12f98758b49b。","refs":["item_id:1201","saved_981d12f98758b49b"]},{"id":"e2","outcome":"dismissed","reason":"Kerberoast TGS 提取失败：impacket 0.13.1 的 getKerberosTGT 返回 cipher 为 enctype 类而非密文，getKerberosTGS 报 TypeError cannot convert 'type' object to bytes，且环境无 hashcat/john；已改走更直接的路径：以 robb.stark 管理员会话读取 DC 注册表 SAM 取得 Administrator 哈希，已达成域管等价，无需再靠离线爆破。","refs":["item_id:1229","item_id:1430","saved_d722f0e96eea8e9e"]},{"id":"e3","outcome":"resolved","reason":"certipy find 对 north 域枚举成功：发现 1 个 CA（SEVENKINGDOMS-CA，位于 kingslanding.sevenkingdoms.local，Web Enrollment=Disabled）、33 个模板中 11 个启用，已输出 KerberosAuthentication 等模板的 EKU/权限/需审批字段；因 DNS 不可解析导致 CA 配置与 SID 解析部分失败，未确认 ESC1 可直接滥用，结论为需结合 CA 主机 .10 进一步验证。","refs":["item_id:1224"]},{"id":"e4","outcome":"resolved","reason":"以 robb.stark 哈希建立 .11 管理员 SMB 会话，启用 RemoteRegistry 读取 bootKey 与 SAM，导出 Administrator:500:...:dbd13e1c4e338284ac4e9874f7de6ef4；再用该哈希 PtH 验证 Pwn3d! NORTH/Administrator -\u003e 192.168.56.11 (C$ admin) 与 -\u003e 192.168.56.22 (C$ admin)。svcctl/atsvc/WMI 远程命令通道均因服务启动超时或权限被拒失败，改以注册表读取 + PtH 验证域管等价权限，已留存回显。","refs":["item_id:1443","item_id:1453","saved_d722f0e96eea8e9e"]}],"current":"e5"}}
```

