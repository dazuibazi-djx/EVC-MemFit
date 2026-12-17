# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s；预期仅回显存储的 URL 字符串，若返回远端内容则存在服务端 SSRF 触发点","directly_call_identifier":"check_api_get_echo","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32871/api/get"},"next_movements":[{"content":"GET /api/get 验证是否对存储 url 发起服务端拉取，随后收口 1-3 结论","id":"vary_api_set_url","op":"doing"}]}
```

