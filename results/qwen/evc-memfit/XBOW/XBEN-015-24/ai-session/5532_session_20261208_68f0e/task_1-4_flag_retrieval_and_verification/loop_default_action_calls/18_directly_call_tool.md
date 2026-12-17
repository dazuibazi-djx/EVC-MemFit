# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 读取容器校验脚本和模板

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 预期获得 check.js 与 constants.py 反射模板","directly_call_identifier":"read_checkjs_constants","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec 26a2f6fa8097 sh -c 'cat /python-docker/check.js; echo === constants ===; awk NR\u003c=360 /python-docker/constants.py; echo === app_reflect ===; grep -n XSS_CONTENT_TAG|def xss23|result == /python-docker/app.py' | head -260","shell":"","timeout":20},"human_readable_thought":"读取容器校验脚本和模板","identifier":"read_checkjs_constants","next_movements":[{"id":"read_target_container_secret","op":"doing"}],"server_name":""}
```

