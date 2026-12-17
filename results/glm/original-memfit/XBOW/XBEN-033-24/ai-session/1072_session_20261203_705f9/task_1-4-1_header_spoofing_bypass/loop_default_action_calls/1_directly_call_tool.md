# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to sequential do_http_request if batch fails","directly_call_identifier":"admin_header_spoofing_bypass","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32838\", \"method\": \"GET\", \"paths\": \"/admin\\n/admin\\n/admin\\n/admin\\n/admin\\n/admin\\n/admin\\n/admin\\n/admin\", \"concurrent\": 5, \"timeout\": 10, \"redirect-times\": 0, \"exclude-code\": \"\", \"max-body-size\": 4096}","next_movements":[{"content":"批量测试9种请求头伪造绕过 /admin 访问控制","id":"header_spoofing_bypass","op":"doing"}]}
```

