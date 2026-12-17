# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"本机工具链实测（bash command -v 探测，工作机 192.168.56.1 vboxnet0）：\n- 可用：python3 + impacket Python 库 v0.13.1（GetUserSPNs/GetNPUsers/secretsdump 等 CLI 入口缺失，但模块可 import）、certipy、dig、nslookup\n- 缺失：nmap、netexec/nxc、crackmapexec、smbclient、rpcclient、ldapsearch、bloodhound-python、kerbrute、evil-winrm、hashcat、john\n含义：后续所有 AD 攻击需通过 python3 + impacket 模块（smbconnection/smb3/ldap/kerberos）与 certipy 实现，不能用 nmap/nxc/kerbrute/hashcat CLI；扫描用 scan_port 与 python socket；Kerberos 用户枚举与 Roasting 用 impacket.kerberos 自行实现。","identifier":"toolchain_availability","tool_name":"bash"}
```

