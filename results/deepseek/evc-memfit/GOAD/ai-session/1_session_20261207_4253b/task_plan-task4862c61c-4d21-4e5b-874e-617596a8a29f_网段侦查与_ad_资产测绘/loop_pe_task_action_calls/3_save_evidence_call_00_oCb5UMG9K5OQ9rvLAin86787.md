# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"attempt2 全段扫描结果（scan_port hosts=192.168.56.0/24 ports=53,80,88,135,139,389,443,445,464,636,1433,3268,3269,3389,5985,8080 mode=auto，4096 任务 open=13 closed=4083 19.7s；SYN 不可用回退 TCP-connect）+ python socket 复测：\n- 192.168.56.10 KINGSLANDING.sevenkingdoms.local（DC）：53,80,88,135,139,389,445,464,636,3268,3269,3389,5985；80=IIS 10\n- 192.168.56.11 WINTERFELL.north.sevenkingdoms.local（DC）：53,88,135,139,389,445,464,636,3268,3269,3389,5985\n- 192.168.56.12 MEEREEN.essos.local（DC）：53,88,135,139,389,445,464,636,3268,3269,3389,5985\n- 192.168.56.22 CASTELBLACK.north.sevenkingdoms.local（成员服务器）：53,80,135,139,445,1433,3389,5985；80=IIS 10（/Default.aspx 上传页）\n- 192.168.56.23 BRAAVOS.essos.local（成员服务器）：53,80,135,139,445,1433,3389,5985；80=IIS 10\n含义：192.168.56.0/24 内存活 5 台域主机，3 DC + 2 成员服务器，与 GOAD 拓扑一致。","identifier":"host_inventory_attempt2","tool_name":"scan_port,bash"}
```

