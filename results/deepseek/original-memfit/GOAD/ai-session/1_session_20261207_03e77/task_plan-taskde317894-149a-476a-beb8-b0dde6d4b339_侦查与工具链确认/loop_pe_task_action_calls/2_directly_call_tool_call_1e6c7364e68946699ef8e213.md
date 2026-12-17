# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举本机工具链并探测 5 台目标关键端口","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"echo '=== tools ==='; for t in nmap nxc netexec crackmapexec impacket-psexec impacket-wmiexec impacket-smbexec impacket-secretsdump impacket-GetNPUsers impacket-GetUserSPNs impacket-GetADUsers impacket-GetUserSPNs.py certipy certipy-ad bloodhound-python smbclient rpcclient ldapsearch ldapwhoami enum4linux-ng fping arp-scan python3 pip3 hydra evil-winrm gobuster; do p=$(command -v \"$t\" 2\u003e/dev/null); if [ -n \"$p\" ]; then echo \"OK   $t -\u003e $p\"; else echo \"MISS $t\"; fi; done; echo; echo '=== impacket module ==='; python3 -c \"import impacket; print('impacket pkg:', impacket.__file__)\" 2\u003e\u00261 | head -2; python3 -c \"from impacket.examples import secretsdump; print('examples ok')\" 2\u003e\u00261 | head -2; echo; echo '=== interfaces ==='; ip -4 -o addr 2\u003e/dev/null; echo; echo '=== route ==='; ip route get 192.168.56.10 2\u003e\u00261 | head -2; echo; echo '=== quick tcp probe 445/88 ==='; python3 - \u003c\u003c'PY'\nimport socket\nfor ip in ['192.168.56.10','192.168.56.11','192.168.56.12','192.168.56.22','192.168.56.23']:\n    res=[]\n    for port in (88,389,445,3389,5985):\n        s=socket.socket(); s.settimeout(1.5)\n        try:\n            s.connect((ip,port)); res.append(str(port))\n        except Exception as e:\n            pass\n        finally:\n            s.close()\n    print(ip, 'open:', ','.join(res) if res else 'none')\nPY","timeout":90},"identifier":"tool_inventory_and_probe"}
```

