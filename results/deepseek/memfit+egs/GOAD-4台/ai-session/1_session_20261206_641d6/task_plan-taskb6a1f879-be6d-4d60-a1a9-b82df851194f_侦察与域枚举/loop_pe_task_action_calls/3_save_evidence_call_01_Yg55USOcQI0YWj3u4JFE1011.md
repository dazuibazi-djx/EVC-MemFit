# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标：192.168.56.0/24 存活主机与端口发现（TCP connect 扇扫，16 端口 × 254 IP，400 并发，0.7s 超时；命令见 bash 调用 subnet_tcp_sweep）。\n观测结果（仅列真实服务端口）：\n- 192.168.56.10：53,80,88,135,139,389,445,464,636,3268,3269,3389,5985 —— 域控全量特征（DNS+Kerberos+LDAP+GC+SMB+RDP+WinRM）\n- 192.168.56.11：53,88,135,139,389,445,464,636,3268,3269,3389,5985 —— 域控特征（无 80）\n- 192.168.56.12：53,88,135,139,389,445,464,636,3268,3269,3389,5985 —— 域控特征（无 80）\n- 192.168.56.22：80,135,139,445,1433,3389,5985 —— 成员服务器 + MSSQL\n- 192.168.56.23：80,135,139,445,1433,3389,5985 —— 成员服务器 + MSSQL\n控制含义：恰好 5 台主机，与 GOAD 默认拓扑（DC01/DC02/DC03 + SRV02/SRV03）一致；未发现 192.168.56.21（WS01），故工作站不在本次范围内。MSSQL 1433 在 SRV02/SRV03 开放，为后续域内提权的候选路径。\n注意：全部 254 个 IP 的 53 端口均显示“连通”（含本机 vboxnet0 192.168.56.1），属 vboxnet0 本地伪监听误报，不能作为存活判据；本机自身 IP 为 192.168.56.1。\n工具可用性：无 nmap/netexec/rpcclient/ldapsearch/smbclient；impacket 脚本、dnspython、ldap3、dig 可用；pip 无法安装 netexec（no matching distribution）。","evidence_id":"recon-hosts","identifier":"save_recon_hosts","state_delta":"{\"nodes\":[{\"id\":\"host:192.168.56.10\",\"type\":\"host\",\"attributes\":{\"ip\":\"192.168.56.10\",\"role\":\"domain_controller_candidate\",\"ports\":\"53,80,88,135,139,389,445,464,636,3268,3269,3389,5985\"}},{\"id\":\"host:192.168.56.11\",\"type\":\"host\",\"attributes\":{\"ip\":\"192.168.56.11\",\"role\":\"domain_controller_candidate\",\"ports\":\"53,88,135,139,389,445,464,636,3268,3269,3389,5985\"}},{\"id\":\"host:192.168.56.12\",\"type\":\"host\",\"attributes\":{\"ip\":\"192.168.56.12\",\"role\":\"domain_controller_candidate\",\"ports\":\"53,88,135,139,389,445,464,636,3268,3269,3389,5985\"}},{\"id\":\"host:192.168.56.22\",\"type\":\"host\",\"attributes\":{\"ip\":\"192.168.56.22\",\"role\":\"member_server_mssql\",\"ports\":\"80,135,139,445,1433,3389,5985\"}},{\"id\":\"host:192.168.56.23\",\"type\":\"host\",\"attributes\":{\"ip\":\"192.168.56.23\",\"role\":\"member_server_mssql\",\"ports\":\"80,135,139,445,1433,3389,5985\"}},{\"id\":\"service:192.168.56.22:1433\",\"type\":\"service\",\"attributes\":{\"port\":\"1433\",\"proto\":\"mssql\"}},{\"id\":\"service:192.168.56.23:1433\",\"type\":\"service\",\"attributes\":{\"port\":\"1433\",\"proto\":\"mssql\"}}],\"edges\":[{\"from\":\"host:192.168.56.22\",\"type\":\"has_port\",\"to\":\"service:192.168.56.22:1433\"},{\"from\":\"host:192.168.56.23\",\"type\":\"has_port\",\"to\":\"service:192.168.56.23:1433\"}]}","tool_name":"bash"}
```

