# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"shares","outcome":"resolved","reason":"空会话 login('','') 在三台 DC 登录成功但 listShares 返回 STATUS_ACCESS_DENIED(0xc0000022)，.22/.23 直接拒绝；Guest 空口令 login('Guest','') 在 .10/.11/.12 返回 STATUS_ACCOUNT_DISABLED(0xc0000072)，在 .22 与 .23 登录成功并完整列出共享：.22 = ADMIN$/all/C$/IPC$/public，.23 = ADMIN$/all/C$/CertEnroll/IPC$/public；进一步读取 \\\\all 得到 lsass.dmp、sam.hive、security.hive、system.hive、PrintSpoofer64.exe 等文件清单。","refs":["item_id:753","item_id:1047","item_id:1060","goad.enum.shares"]},{"id":"samr","outcome":"resolved","reason":"DC02(192.168.56.11) 匿名 hSamrConnect5 成功，枚举出域 NORTH(SID S-1-5-21-2985325735-2902278494-1472173463) 与 Builtin；用户 10 个(arya.stark/sansa.stark/brandon.stark/rickon.stark/hodor/jon.snow/samwell.tarly/jeor.mormont/sql_svc/Guest)、机器账号 WINTERFELL$(1001)/CASTELBLACK$(1106)/SEVENKINGDOMS$(1105)、组 11 个(Stark/Night Watch/Mormont 等)；DC01/DC03 及 .22/.23 在掩码 0x1/0x2/0x10/0x20 均返回 0xc0000022 不可用。","refs":["item_id:911","item_id:966","item_id:986","goad.enum.samr"]},{"id":"trusts","outcome":"resolved","reason":"三台 DC 匿名 LsarOpenPolicy2(0x1)+LsarEnumerateTrustedDomainsEx 成功：.10 信任 essos.local(双向,attrs=0x48) 与 north.sevenkingdoms.local(双向,attrs=0x20)；.11 信任 sevenkingdoms.local(双向,attrs=0x20)；.12 信任 sevenkingdoms.local(双向,attrs=0x8)；PolicyDnsDomainInfo 给出 3 个域的 netbios/DNS/forest 名与三个域 SID。","refs":["item_id:947","item_id:1020","goad.enum.trusts"]},{"id":"ldap","outcome":"resolved","reason":"匿名 bind 在三台 DC 成功且 rootDSE 可读(dnsHostName/defaultNamingContext/rootDomainNamingContext/configurationNamingContext/domainFunctionality)；对 user/computer/group/trustedDomain 四类对象的匿名搜索在三台 DC 均返回 result=1(operationsError) entries=0，证明目录对象匿名不可读，需认证后重试。","refs":["item_id:832","item_id:1052","goad.enum.ldap_dns"]},{"id":"dns","outcome":"dismissed","reason":"对 .10/.11/.12/.100 的 53 端口查询 SOA/NS/A/SRV 全部返回 NXDOMAIN(flags 0x8483)，AXFR 返回 NOTAUTH，仅 .12 对 version.bind 返回 9.20.26-rec1-p1 → DNS 端口不提供可用 AD 区域数据，无法作为域名/DC 定位通道；域名与 DC 已由 LDAP rootDSE 与 LSA PolicyDnsDomainInfo 一手取得，该路径有区分力地排除，不再投入。","refs":["item_id:827","item_id:871","goad.enum.ldap_dns"]}],"current":null}}
```

