# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback retry","directly_call_identifier":"probe_api_endpoint_fetch_behavior","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"timeout":10,"url":"http://127.0.0.1:32871/api/"},"next_movements":[{"content":"已确认 /api/set 仅存储 url 不触发请求，正在验证 /api/ 是否对存储的 url 发起服务端请求（SSRF 触发点）","id":"ssrf_positive_negative_test","op":"doing"}]}
```

