# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"r1","outcome":"resolved","reason":"已探测：本机 vboxnet0=192.168.56.1/24 直连目标网段；nmap/netexec/rpcclient/ldapsearch/smbclient 均缺失，impacket 脚本（GetNPUsers/GetUserSPNs/secretsdump/wmiexec/psexec）+ dnspython + ldap3 + dig 可用；pip 无法获取 netexec（No matching distribution），改用 impacket/ldap3 自写脚本。","refs":["item_id:492","item_id:510"]},{"id":"r2","outcome":"resolved","reason":"全 /24 TCP connect 扇扫（16 个端口 × 254 IP）结果：真存活主机 5 台 — 192.168.56.10/11/12（DC 特征端口集）、192.168.56.22/23（含 1433 MSSQL）；其余 IP 仅 53 端口“通”，与 vboxnet0 本地伪监听相关，属误报（含本机 .1），不计入存活。","refs":["item_id:502"]}],"current":"r3"}}
```

