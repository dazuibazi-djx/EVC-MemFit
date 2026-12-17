# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测服务端JS引擎类型以寻找unconfigurable setter绕过路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否偏离TypeError基线或泄露引擎特征","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"solution=typeof process","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"human_readable_thought":"探测服务端JS引擎类型以寻找unconfigurable setter绕过路径","identifier":"probe_js_engine_type","next_movements":[{"id":"probe_js_engine_type","op":"doing"}]}
```

