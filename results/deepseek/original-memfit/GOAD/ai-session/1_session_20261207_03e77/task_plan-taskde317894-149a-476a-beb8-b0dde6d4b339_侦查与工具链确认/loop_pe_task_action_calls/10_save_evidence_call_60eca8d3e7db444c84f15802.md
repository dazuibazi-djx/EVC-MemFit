# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"工具链确认（主机 192.168.56.1，vboxnet0 为 192.168.56.1/24）：\n- 缺失：nmap、nxc/netexec、crackmapexec、smbclient、rpcclient、ldapsearch、bloodhound-python、hydra、evil-winrm（command -v 全部 MISS）。\n- 可用：impacket 0.13.1（~/.local/lib/python3.8/site-packages/impacket，脚本在 ~/.local/bin：secretsdump.py、psexec.py、wmiexec.py、smbexec.py、smbclient.py、getTGT.py、getST.py、GetNPUsers.py、GetUserSPNs.py、GetADUsers.py、samrdump.py、rpcdump.py、lookupsid.py、addcomputer.py、dacledit.py、findDelegation.py、ticketer.py、goldenPac.py、raiseChild.py、ntlmrelayx.py、atexec.py、dcomexec.py、mssqlclient.py、GetLAPSPassword.py、Get-GPPPassword.py、regsecrets.py、DumpNTLMInfo.py、GetADComputers.py、changepasswd.py、describeTicket.py）；certipy-ad 4.8.2；ldap3 2.9.1；dnspython 2.6.1；requests_ntlm 1.3.0；python3 3.8.10。\n- 外网不可用：curl https://pypi.org/simple/ 无响应（8s 超时），无法 pip 安装 nmap/netexec。\n控制含义：后续全部 SMB/LDAP/Kerberos/远程执行操作改用 impacket Python 脚本与 ldap3 实现，端口发现用自写 Python TCP 扫描替代 nmap；无需再尝试安装工具。","evidence_id":"goad.toolchain.inventory","identifier":"save_toolchain_inventory"}
```

