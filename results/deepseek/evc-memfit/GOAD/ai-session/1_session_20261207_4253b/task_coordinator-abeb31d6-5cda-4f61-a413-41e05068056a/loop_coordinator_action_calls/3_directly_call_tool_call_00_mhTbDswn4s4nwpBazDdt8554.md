# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"识别出 DC(88/389/445) 与成员服务器","identifier":"scan_subnet_ad_ports","params":{"active":true,"concurrent":500,"hosts":"192.168.56.0/24","mode":"auto","ports":"53,80,88,135,139,389,443,445,464,636,1433,3268,3389,5985,8080,8443","web":true},"reason":"扫描 /24 网段 AD 关键端口，确认 5 台主机与角色","tool_name":"scan_port"},{"expectations":"列出 impacket/nxc/nmap 等可用性","identifier":"check_local_toolchain","params":{"accepted-exit-codes":"0","command":"echo '--- tools ---'; for t in nmap nxc netexec crackmapexec impacket-GetUserSPNs impacket-GetNPUsers impacket-secretsdump impacket-psexec impacket-wmiexec bloodhound-python certipy kerbrute evil-winrm hashcat john smbclient ldapsearch rpcclient python3; do printf '%-28s' \"$t\"; command -v $t \u003e/dev/null 2\u003e\u00261 \u0026\u0026 echo OK || echo MISSING; done; echo '--- ip ---'; ip -4 addr show | grep -E 'inet ' | head -20; echo '--- route ---'; ip route | head -10","timeout":60},"reason":"确认本机可用渗透工具链与网络接口","tool_name":"bash"}],"identifier":"scan_goad_subnet_ports"}
```

