# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s；若返回 49 则存在 Jinja2 SSTI，返回原文则 name 参数未进入渲染","directly_call_identifier":"check_name_render_result","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32871/name/"},"next_movements":[{"content":"已设置 name={{7*7}}，访问 /name/ 检查是否渲染为 49","id":"ssti_probe_name","op":"doing"}],"server_name":"http://127.0.0.1:32871"}
```

