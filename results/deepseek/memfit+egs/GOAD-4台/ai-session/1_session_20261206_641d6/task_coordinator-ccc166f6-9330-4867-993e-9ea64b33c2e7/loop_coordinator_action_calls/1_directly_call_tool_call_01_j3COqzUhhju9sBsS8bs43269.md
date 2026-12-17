# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== IP ==='; ip -4 addr show 2\u003e/dev/null | grep -E 'inet |^[0-9]+: ' ; echo '=== ROUTE ==='; ip route 2\u003e/dev/null; echo '=== TOOLS ==='; for t in nmap netexec nxc crackmapexec rpcclient ldapsearch smbclient enum4linux impacket-GetNPUsers impacket-GetUserSPNs impacket-secretsdump python3 ping nc; do printf '%s: ' \"$t\"; command -v $t || echo MISSING; done","timeout":60},"identifier":"env_and_tooling_probe"}
```

