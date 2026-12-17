# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"echo '=== WHOAMI ==='; id; hostname; echo '=== NET ==='; ip -4 addr show 2\u003e/dev/null | grep -E '^[0-9]+: |inet '; echo '--- route ---'; ip route 2\u003e/dev/null; echo '=== TOOLS ==='; for t in nmap nxc netexec crackmapexec rpcclient ldapsearch ldap-utils smbclient smbmap enum4linux enum4linux-ng responder GetNPUsers.py GetUserSPNs.py secretsdump.py wmiexec.py psexec.py python3 python pip3 nmblookup nbtscan dig nslookup host; do printf '%-18s ' \"$t\"; command -v $t \u003e/dev/null 2\u003e\u00261 \u0026\u0026 echo OK || echo MISSING; done; echo '=== PY IMPACKET ==='; python3 -c 'import impacket,sys;print(\"impacket\",impacket.__version__ if hasattr(impacket,\"__version__\") else \"ok\")' 2\u003e\u00261 | tail -2","timeout":90},"identifier":"env_and_tooling_probe"}
```

