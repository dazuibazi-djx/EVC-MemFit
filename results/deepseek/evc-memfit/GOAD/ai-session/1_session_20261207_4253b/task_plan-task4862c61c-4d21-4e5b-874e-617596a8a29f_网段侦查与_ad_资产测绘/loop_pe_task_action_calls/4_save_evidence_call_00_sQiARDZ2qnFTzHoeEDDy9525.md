# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"SMB 445/tcp 会话指纹确定 GOAD 域与 FQDN 映射（bash + python impacket，尝试 3，输出见 tool_calls/2_bash_smb_445_fingerprint_attempt3）：\n- 445 匿名会话（域控 A）：host=KINGSLANDING domain=SEVENKINGDOMS dnsdomain=sevenkingdoms.local os=Windows 10/Server 2019 Build 17763 signing=True\n- 445 匿名会话（域控 B）：host=WINTERFELL domain=NORTH dnsdomain=north.sevenkingdoms.local os=Server 2019 Build 17763 signing=True\n- 445 匿名会话（域控 C）：host=MEEREEN domain=ESSOS dnsdomain=essos.local os=Server 2016 Build 14393 signing=True\n- 445 NTLMSSP Type2 TargetInfo（成员服务器 A）：NbDomain=NORTH NbComputer=CASTELBLACK DnsComputer=castelblack.north.sevenkingdoms.local DnsTree=sevenkingdoms.local\n- 445 NTLMSSP Type2 TargetInfo（成员服务器 B）：NbDomain=ESSOS NbComputer=BRAAVOS DnsComputer=braavos.essos.local\n含义：445 端口侧确认三个域（sevenkingdoms.local 林根 + 子域 north.sevenkingdoms.local + essos.local）与 5 台主机的主机名/FQDN；全部主机 SMB 签名强制（signing=True），NTLM Relay 到 SMB 不可行，横向须用 WinRM 5985 / MSSQL 1433 或凭据票据。","identifier":"domain_identified_bash_attempt3","tool_name":"bash"}
```

