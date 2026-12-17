# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, execute the session cookie forgery script that tests 100+ SECRET_KEYs with TaggedJSONSerializer against /admin/dashboard","directly_call_identifier":"run_forge_flask_session_script","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 /tmp/forge_flask_session.py","timeout":60},"next_movements":[{"content":"脚本已写入，正在执行SECRET_KEY爆破测试","id":"forge_flask_cookie_script","op":"doing"}]}
```

