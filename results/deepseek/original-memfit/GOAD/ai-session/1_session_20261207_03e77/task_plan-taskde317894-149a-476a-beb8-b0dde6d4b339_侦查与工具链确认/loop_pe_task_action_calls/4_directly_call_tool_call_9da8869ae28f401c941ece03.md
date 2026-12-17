# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"列出 impacket 脚本并扫描端口矩阵","directly_call_tool_params_group":[{"identifier":"list_impacket_scripts","params":{"accepted-exit-codes":"0","command":"ls ~/.local/bin | grep -Ei 'secretsdump|psexec|wmiexec|smbexec|smbclient|getST|getTGT|ntlmrelayx|ldap_shell|samrdump|rpcdump|lookupsid|GetADUsers|addcomputer|dacledit|findDelegation|ticketer|goldenPac|raiseChild|atexec|dcomexec|mssql|GetLAPSPassword|Get-GPPPassword|regsecrets|exchanger|KrbRelay'; echo '--- count ---'; ls ~/.local/bin | wc -l; echo '--- python pkgs ---'; pip3 list 2\u003e/dev/null | grep -Ei 'impacket|certipy|ldap3|bloodhound|netexec|pyasn1|cryptography|pyOpenSSL|requests|dnspython'","timeout":60},"reason":"列出 impacket 可用脚本与关键 Python 包版本","tool_name":"bash"},{"identifier":"port_matrix_scan","params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport socket, concurrent.futures\nhosts=['192.168.56.10','192.168.56.11','192.168.56.12','192.168.56.22','192.168.56.23','192.168.56.100']\nports=[53,80,88,135,139,389,443,445,464,636,1433,3268,3269,3389,5985,5986,9389]\ndef chk(hp):\n    h,p=hp\n    s=socket.socket(); s.settimeout(1.2)\n    try:\n        s.connect((h,p)); return (h,p,True)\n    except Exception:\n        return (h,p,False)\n    finally: s.close()\nres={h:[] for h in hosts}\nwith concurrent.futures.ThreadPoolExecutor(max_workers=80) as ex:\n    for h,p,ok in ex.map(chk,[(h,p) for h in hosts for p in ports]):\n        if ok: res[h].append(p)\nfor h in hosts:\n    print(h, 'OPEN:', ','.join(str(p) for p in res[h]) or 'NONE')\nPY","timeout":90},"reason":"对 6 个候选 IP 扫描 AD 关键端口形成端口矩阵","tool_name":"bash"}],"identifier":"impacket_scripts_and_port_matrix"}
```

