# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"r1","text":"探测本机网络环境与可用工具（网卡/路由、nmap、impacket 系、netexec、rpcclient、ldapsearch、smbclient、python3），验收：得到工具清单与网段可达性判断"},{"id":"r2","text":"对 192.168.56.0/24 做存活主机发现，验收：得到存活 IP 列表并落档为 recon-hosts 证据"},{"id":"r3","text":"对存活主机做 AD 关键端口扫描（53/88/135/139/389/445/464/593/636/1433/3268/3269/5985/3389）与服务指纹，验收：每台主机开放端口表"},{"id":"r4","text":"域名与域控定位：SMB 协商获取域名/NetBIOS/签名状态、LDAP RootDSE 读 defaultNamingContext、DNS 53 确认 DC，验收：域名清单与 DC 映射证据（recon-domain）"},{"id":"r5","text":"SMB 共享与 null/guest 会话枚举（含每台主机共享清单与访问权限），验收：共享列表与可访问性结论"},{"id":"r6","text":"LDAP/rpcclient 匿名与 guest 枚举用户/组/计算机对象，并读取密码策略，验收：可枚举对象清单与密码策略参数"}],"current":"r1"}}
```

