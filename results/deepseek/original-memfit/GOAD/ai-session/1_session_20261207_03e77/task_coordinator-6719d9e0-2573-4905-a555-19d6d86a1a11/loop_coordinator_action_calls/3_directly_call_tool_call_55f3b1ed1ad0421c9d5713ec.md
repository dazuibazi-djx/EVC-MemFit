# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查本机渗透工具链与目标网段可达性","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"echo '--- tools ---'; for t in nmap nxc netexec crackmapexec impacket-psexec impacket-wmiexec impacket-secretsdump impacket-GetNPUsers impacket-GetUserSPNs impacket-GetADUsers impacket-ntlmrelayx certipy bloodhound-python smbclient rpcclient ldapsearch enum4linux-ng python3 pip3 gobuster ffuf hydra; do p=$(command -v $t 2\u003e/dev/null); if [ -n \"$p\" ]; then echo \"OK $t -\u003e $p\"; else echo \"NO $t\"; fi; done; echo '--- python impacket ---'; python3 -c 'import impacket,sys;print(\"impacket\",impacket.__file__)' 2\u003e\u00261 | head -3; echo '--- ifaces ---'; ip -4 -o addr 2\u003e/dev/null | head -10; echo '--- route to target ---'; ip route get 192.168.56.10 2\u003e\u00261 | head -3","timeout":60},"identifier":"check_toolchain_and_reach"}
```

