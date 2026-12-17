# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"tools","outcome":"resolved","reason":"bash 逐工具 command -v 输出已得：nmap/nxc/crackmapexec/smbclient/rpcclient/ldapsearch/bloodhound-python/hydra/evil-winrm 均 MISS；impacket 0.13.1 已装且 ~/.local/bin 提供 secretsdump/psexec/wmiexec/getTGT/getST/GetNPUsers/GetUserSPNs/samrdump/rpcdump 等 127 个脚本；certipy-ad 4.8.2、ldap3 2.9.1 可用；curl pypi 无响应证明外网不可用。接口 vboxnet0=192.168.56.1/24，路由 192.168.56.10 dev vboxnet0 正常。","refs":["item_id:552","item_id:584","goad.toolchain.inventory"]},{"id":"sweep","outcome":"resolved","reason":"Python TCP 探测 + ip neigh dev vboxnet0 得到 5 台目标全部存活及 MAC（.10 08:00:27:37:5c:2c、.11 08:00:27:52:04:4f、.12 08:00:27:32:94:91、.22 08:00:27:e2:3e:a6、.23 08:00:27:27:db:bb），额外发现 192.168.56.100 仅开 53。","refs":["item_id:566","item_id:589","goad.hosts.portmatrix"]},{"id":"ports","outcome":"resolved","reason":"17 端口矩阵扫描得出 .10/.11/.12 开 88/389/636/3268/3269/9389 → 三台 DC；.22/.23 开 445/1433/5985 无 LDAP/Kerberos → 成员服务器；并用 LDAP rootDSE 与 DumpNTLMInfo 确认 KINGSLANDING(sevenkingdoms.local)、WINTERFELL(north.sevenkingdoms.local)、MEEREEN(essos.local)、CASTELBLACK(north 域)、BRAAVOS(essos 域) 及 OS/签名/空会话状态。","refs":["item_id:597","item_id:635","goad.hosts.identity"]}],"current":null}}
```

