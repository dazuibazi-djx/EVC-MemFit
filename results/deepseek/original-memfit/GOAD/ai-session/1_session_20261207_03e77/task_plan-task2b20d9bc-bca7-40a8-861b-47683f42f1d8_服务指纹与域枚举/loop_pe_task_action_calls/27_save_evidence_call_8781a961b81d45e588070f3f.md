# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"LDAP 与 DNS 枚举结果（2026-12-07）：\n- LDAP 匿名 bind：三台 DC 389 端口匿名 simple bind 成功，rootDSE 可读（dnsHostName、defaultNamingContext、rootDomainNamingContext、configurationNamingContext、ldapServiceName、domainFunctionality 等）。\n- LDAP 匿名目录搜索：对 DC=sevenkingdoms/DC=north,DC=sevenkingdoms/DC=essos 执行 (objectClass=user)/(objectClass=computer)/(objectClass=group)/(objectClass=trustedDomain) 搜索，三台 DC 全部返回 result=1 (operationsError)、entries=0 → 匿名不可读目录对象。\n- DNS：对 192.168.56.10、.11、.12、.100 的 53 端口查询 SOA/NS/A/SRV（sevenkingdoms.local、north.sevenkingdoms.local、essos.local、kingslanding/winterfell/meereen/castelblack/braavos 主机名）全部返回 NXDOMAIN（flags 0x8483，权威否定）；区域传送 AXFR 返回 NOTAUTH；192.168.56.12:53 对 CH TXT version.bind 返回 \"9.20.26-rec1-p1\"，其余三台 NOTIMP。\n控制含义：LDAP 只能取 rootDSE 元数据，用户/计算机/信任对象读取必须认证；DNS 53 端口不提供可用 AD 区域数据（疑似被前置解析器接管），因此域名与 DC 定位改以 LDAP rootDSE + LSA PolicyDnsDomainInfo 为权威来源，DNS 路径不再投入。","evidence_id":"goad.enum.ldap_dns","identifier":"save_ldap_dns_evidence"}
```

