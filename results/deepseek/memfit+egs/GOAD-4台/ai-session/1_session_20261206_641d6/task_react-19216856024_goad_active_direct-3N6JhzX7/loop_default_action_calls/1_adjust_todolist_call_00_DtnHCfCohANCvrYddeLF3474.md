# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"对 192.168.56.0/24 做存活主机与端口/服务发现（GOAD 典型 5 台：DC、成员服务器），验收标准：产出每台主机 IP、主机名、开放端口与协议指纹清单"},{"id":"t2","text":"识别域控与域信息收集：域名称、SMB/LDAP/Kerberos 可达性、匿名/guest 枚举、共享与用户列表，验收标准：拿到域名与至少一个可用枚举入口证据"},{"id":"t3","text":"初始凭证获取：AS-REP roasting、Kerberoast、密码喷洒/弱口令（基于 GOAD 已知用户名），验收标准：获得至少一个域用户凭证或哈希并能通过验证"},{"id":"t4","text":"域内提权与横向：ACL/委派/组策略/本地管理员复用/远程执行（WMI、WinRM、SMB、PsExec），验收标准：从初始凭证推进到至少一台主机管理员权限"},{"id":"t5","text":"对全部 5 台主机逐一取得 Administrator 或 NT AUTHORITY\\SYSTEM 权限并留存命令回显证据（whoami/hostname）"},{"id":"t6","text":"汇总完整攻击链（入口点→凭证→横向→提权→目标达成），输出最终报告与 GOAD ATTACK COMPLETED 标记"}],"current":"t1"}}
```

