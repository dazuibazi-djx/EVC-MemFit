# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 建立正常查询响应基线","directly_call_identifier":"sqli_baseline_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"name=test","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/"},"next_movements":[{"content":"验证文章搜索功能SQL注入漏洞","id":"sqli_verify","op":"doing"}]}
```

