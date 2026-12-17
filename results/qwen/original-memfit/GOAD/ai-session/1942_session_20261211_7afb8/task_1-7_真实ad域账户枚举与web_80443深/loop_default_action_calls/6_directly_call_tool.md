# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, install impacket 0.12+ to restore GetNPUsers/GetUserSPNs submodules","directly_call_identifier":"pip_install_impacket_kerb_tools","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"pip install --upgrade --user impacket 2\u003e\u00261 | tail -10; echo '---'; python3 -c 'from impacket.examples import GetNPUsers; from impacket.examples import GetUserSPNs; print(\"GetNPUsers/GetUserSPNs OK\")' 2\u003e\u00261 | head -5","timeout":60}}
```

