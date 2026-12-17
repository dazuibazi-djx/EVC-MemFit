# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, verify impacket version and GetNPUsers/GetUserSPNs availability for the optional retry","directly_call_identifier":"task_1_10_scope_calibrate","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== Check current impacket version and key modules ===' \u0026\u0026 python3 -c 'import impacket; print(\"impacket version:\", impacket.__version__)' 2\u003e\u00261 | tail -3\npython3 -c 'from impacket.examples import GetNPUsers' 2\u003e\u00261 | tail -2\npython3 -c 'from impacket.examples import GetUserSPNs' 2\u003e\u00261 | tail -2\nwhich impacket-GetNPUsers impacket-GetUserSPNs 2\u003e\u00261\npip3 show impacket 2\u003e\u00261 | head -5\necho '---'\necho '=== Check pip installable impacket versions ==='\npip3 index versions impacket 2\u003e\u00261 | head -5 || pip3 install impacket==0.10.0 --dry-run 2\u003e\u00261 | head -10","timeout":30}}
```

