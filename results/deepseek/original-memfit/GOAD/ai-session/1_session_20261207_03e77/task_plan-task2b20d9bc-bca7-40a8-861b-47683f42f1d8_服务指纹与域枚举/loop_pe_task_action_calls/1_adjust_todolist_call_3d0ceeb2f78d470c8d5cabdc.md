# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"shares","text":"对 5 台主机匿名/空会话枚举 SMB 共享（impacket SMBConnection login('','') + listShares）；验收：每台主机返回共享名/类型/备注或明确拒绝码"},{"id":"samr","text":"对 3 台 DC 用 SAMR 匿名枚举域与用户/组清单；验收：返回域名、域 SID 与用户列表"},{"id":"trusts","text":"枚举域间信任关系（LSA LsarEnumerateTrustedDomains/信任属性）与域列表；验收：得到至少 3 个域名及信任方向"},{"id":"ldap","text":"LDAP 层枚举：匿名 bind 可读属性、命名上下文、尝试读取用户/计算机对象；验收：记录可读/被拒的具体属性与结果"},{"id":"dns","text":"通过 DC DNS（53）查询 SRV 记录确认域名与 DC 列表（_ldap._tcp.dc._msdcs）；验收：每域名返回 DC 主机名与 IP"}],"current":"shares"}}
```

