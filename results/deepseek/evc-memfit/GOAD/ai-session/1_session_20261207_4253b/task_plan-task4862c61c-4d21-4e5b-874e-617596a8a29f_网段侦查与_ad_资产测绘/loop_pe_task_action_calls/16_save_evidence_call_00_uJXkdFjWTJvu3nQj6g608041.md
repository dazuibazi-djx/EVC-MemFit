# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"GOAD 网段 192.168.56.0/24 存活主机与开放端口（scan_port TCP-connect 全段扫描 open=13/4096，因无 pcap 权限 SYN 不可用；python socket 复测补齐 445/88/389/636 等端口）：\n- 192.168.56.10 KINGSLANDING.sevenkingdoms.local（NetBIOS 域 SEVENKINGDOMS）：53,80,88,135,139,389,445,464,636,3268,3269,3389,5985；80 为 Microsoft-IIS/10.0 默认页；SMB signing=True；OS Windows 10/Server 2019 Build 17763\n- 192.168.56.11 WINTERFELL.north.sevenkingdoms.local（NORTH）：53,88,135,139,389,445,464,636,3268,3269,3389,5985；SMB signing=True；Server 2019 Build 17763\n- 192.168.56.12 MEEREEN.essos.local（ESSOS）：53,88,135,139,389,445,464,636,3268,3269,3389,5985；SMB signing=True；Server 2016 Build 14393\n- 192.168.56.22 CASTELBLACK.north.sevenkingdoms.local（NORTH）：53,80,135,139,445,1433,3389,5985；IIS 10 匿名 200（/ 提示 upload files 链接 /Default.aspx）；MSSQL 1433 开放；SMB signing=True\n- 192.168.56.23 BRAAVOS.essos.local（ESSOS）：53,80,135,139,445,1433,3389,5985；IIS 10 匿名 200；MSSQL 1433 开放；SMB signing=True\n含义：3 台域控（.10/.11/.12）+ 2 台成员服务器（.22/.23，含 MSSQL 与 IIS），共 5 台，与 GOAD 拓扑一致；全网段 SMB 强制签名，NTLM Relay 到 SMB 不可行，横向需走凭据/票据（WinRM 5985、MSSQL 1433 可用）。","identifier":"host_inventory_5hosts","tool_name":"scan_port,bash"}
```

