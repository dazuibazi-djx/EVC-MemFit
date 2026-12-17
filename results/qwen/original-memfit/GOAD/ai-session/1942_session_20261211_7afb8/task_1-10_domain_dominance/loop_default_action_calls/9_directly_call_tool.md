# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, test GetNPUsers.py and GetUserSPNs.py CLI scripts under .local/bin","directly_call_identifier":"try_impacket_0_10_cli_scripts","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== Test 1: 0.10.0 包装 CLI 脚本直接调用 ==='; /home/djx/.local/bin/GetNPUsers.py 2\u003e\u00261 | head -20; echo '---'; /home/djx/.local/bin/GetUserSPNs.py 2\u003e\u00261 | head -20; echo; echo '=== Test 2: 头几行确认是 0.10.0 入口 ==='; head -30 /home/djx/.local/bin/GetNPUsers.py; echo '---'; head -30 /home/djx/.local/bin/GetUserSPNs.py","timeout":20}}
```

