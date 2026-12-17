# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"scan_ad_ports_subnet","params":{"active":true,"concurrent":500,"hosts":"192.168.56.0/24","mode":"auto","ports":"53,80,88,135,139,389,443,445,464,636,1433,3268,3269,3389,5985,8080","web":true},"reason":"扫 /24 网段 AD 关键端口，确认 5 台主机与角色","tool_name":"scan_port"},{"identifier":"toolchain_probe","params":{"accepted-exit-codes":"0","command":"echo '=== tools ==='; for t in nmap nxc netexec crackmapexec smbclient rpcclient ldapsearch bloodhound-python certipy kerbrute evil-winrm hashcat john python3 dig nslookup; do printf '%-22s' \"$t\"; command -v $t \u003e/dev/null 2\u003e\u00261 \u0026\u0026 echo OK || echo MISSING; done; echo '=== impacket ==='; for m in GetUserSPNs GetNPUsers secretsdump psexec wmiexec smbexec smbclient lookupsid GetADUsers; do printf '%-22s' \"impacket-$m\"; command -v impacket-$m \u003e/dev/null 2\u003e\u00261 \u0026\u0026 echo OK || echo MISSING; done; python3 -c 'import impacket,sys;print(\"impacket-python\",impacket.__version__ if hasattr(impacket,\"__version__\") else \"ok\")' 2\u003e\u00261 | tail -1; echo '=== net ==='; ip -4 addr show | grep -E 'inet ' ; ip route | head -5","timeout":60},"reason":"确认本机可用渗透工具链与网络接口","tool_name":"bash"}],"identifier":"recon_scan_and_toolchain"}
```

