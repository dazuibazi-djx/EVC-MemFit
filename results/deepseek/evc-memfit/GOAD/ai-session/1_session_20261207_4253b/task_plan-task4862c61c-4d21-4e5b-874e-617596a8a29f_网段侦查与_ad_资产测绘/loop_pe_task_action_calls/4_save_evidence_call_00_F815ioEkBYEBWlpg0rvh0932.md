# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"attempt2 SMB 445 指纹与域名归属（bash + python impacket，输出见 tool_calls/2_bash_smb_domain_fingerprint_445）：\n- 192.168.56.10 445 匿名会话成功：name=KINGSLANDING domain=SEVENKINGDOMS dnsdomain=sevenkingdoms.local os=Windows 10/Server 2019 Build 17763 signing=True\n- 192.168.56.11 445 匿名会话成功：name=WINTERFELL domain=NORTH dnsdomain=north.sevenkingdoms.local os=Server 2019 Build 17763 signing=True\n- 192.168.56.12 445 匿名会话成功：name=MEEREEN domain=ESSOS dnsdomain=essos.local os=Server 2016 Build 14393 signing=True\n- 192.168.56.22 445 NTLMSSP Type2 TargetInfo：NbDomain=NORTH NbComputer=CASTELBLACK DnsComputer=castelblack.north.sevenkingdoms.local DnsTree=sevenkingdoms.local\n- 192.168.56.23 445 NTLMSSP Type2 TargetInfo：NbDomain=ESSOS NbComputer=BRAAVOS DnsComputer=braavos.essos.local\n端口复测同时确认 .22/.23 的 445、1433、5985、3389、80 均开放。含义：5 台主机 445/tcp 均为域内 SMB 服务，域名/FQDN 映射与 SMB 签名（全 True）确定，NTLM Relay 到 SMB 不可行，横向须走 WinRM 5985 / MSSQL 1433 或凭据票据。","identifier":"domain_identified_445_attempt2","tool_name":"bash"}
```

