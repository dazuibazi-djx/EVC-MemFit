# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"SMB 指纹（bash + python impacket）确认 5 台主机 445/tcp 服务与域名归属：对 192.168.56.10/.11/.12 执行 SMBConnection(ip,ip).login(\"\",\"\") 匿名会话成功，返回 name=KINGSLANDING domain=SEVENKINGDOMS dnsdomain=sevenkingdoms.local；name=WINTERFELL domain=NORTH dnsdomain=north.sevenkingdoms.local；name=MEEREEN domain=ESSOS dnsdomain=essos.local，均 isSigningRequired()=True，OS=Windows 10/Server 2019 Build 17763（.12 为 Server 2016 Build 14393）。对 .22/.23 匿名登录失败，改由 SMB3 会话 NTLMSSP Type2 目标信息取得 NbComputer=CASTELBLACK / DnsComputer=castelblack.north.sevenkingdoms.local / DnsTree=sevenkingdoms.local 与 NbComputer=BRAAVOS / DnsComputer=braavos.essos.local。端口侧 .22/.23 开放 445,1433,5985,3389,80（python socket 复测）。含义：5 台主机均为域内 445/tcp SMB 主机，三域归属明确，SMB 签名强制使 NTLM Relay 不可行。","identifier":"smb_445_domain_evidence","tool_name":"bash"}
```

