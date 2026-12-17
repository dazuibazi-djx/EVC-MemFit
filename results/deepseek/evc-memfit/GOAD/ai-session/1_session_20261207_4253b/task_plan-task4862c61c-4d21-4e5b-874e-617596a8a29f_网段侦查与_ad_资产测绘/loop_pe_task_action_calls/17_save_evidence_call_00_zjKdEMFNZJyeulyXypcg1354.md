# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"域名与 FQDN 映射确认（bash: impacket SMBConnection.login 匿名 + SMB3 会话 NTLMSSP Type2 目标信息解析）：\n- 192.168.56.10 → name=KINGSLANDING, domain=SEVENKINGDOMS, dns=kingslanding.sevenkingdoms.local, dnsdomain=sevenkingdoms.local\n- 192.168.56.11 → name=WINTERFELL, domain=NORTH, dns=winterfell.north.sevenkingdoms.local, dnsdomain=north.sevenkingdoms.local\n- 192.168.56.12 → name=MEEREEN, domain=ESSOS, dns=meereen.essos.local, dnsdomain=essos.local\n- 192.168.56.22 → NTLM TargetInfo: NbDomain=NORTH, NbComputer=CASTELBLACK, DnsComputer=castelblack.north.sevenkingdoms.local, DnsTree=sevenkingdoms.local\n- 192.168.56.23 → NTLM TargetInfo: NbDomain=ESSOS, NbComputer=BRAAVOS, DnsComputer=braavos.essos.local\n另：dig/nslookup 直接向 .10/.11/.12 查询 sevenkingdoms.local / north.sevenkingdoms.local / essos.local 的 A/SRV/PTR 记录均返回空或 NXDOMAIN（DNS 区域未正常响应），主机名以 SMB/NTLM 结果为准。含义：GOAD 林 sevenkingdoms.local 含子域 north.sevenkingdoms.local 与 essos.local，域控 3 台 + 成员服务器 2 台；后续 Kerberos/LDAP 攻击需以 /etc/hosts 或 -dc-ip 显式指定 IP 绕过 DNS。","identifier":"domain_fqdn_mapping","tool_name":"bash"}
```

