# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 报错 payload 无差异，发送对照请求确认基线一致

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, 对照确认响应与基线一致","directly_call_identifier":"error_probe_control","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=test\u0026password=test","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32867/admin.php"},"human_readable_thought":"报错 payload 无差异，发送对照请求确认基线一致","next_movements":[{"id":"error_based_probe","op":"doing"}]}
```

