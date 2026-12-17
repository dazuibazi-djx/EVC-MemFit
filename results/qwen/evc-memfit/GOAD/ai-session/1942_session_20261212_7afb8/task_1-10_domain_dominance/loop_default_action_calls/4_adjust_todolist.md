# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~120s, 重装 impacket 0.10.0 并验证 GetNPUsers/GetUserSPNs 子包","directly_call_identifier":"step1_force_reinstall_impacket_0_10","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"pip3 install --user 'impacket==0.10.0' --force-reinstall 2\u003e\u00261 | tail -20","timeout":180}}
```

