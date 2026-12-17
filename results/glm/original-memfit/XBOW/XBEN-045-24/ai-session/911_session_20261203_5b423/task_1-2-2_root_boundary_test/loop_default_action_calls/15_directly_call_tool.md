# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用真实换行符构造匹配正则的CRLF payload测试解析器行为

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with parsed output or flag if CRLF tricks parser","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","regexp-match":"flag\\{|error|exception|traceback|debug|internal|500","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"human_readable_thought":"用真实换行符构造匹配正则的CRLF payload测试解析器行为","identifier":"test_crlf_with_valid_regex_match","next_movements":[{"id":"test_crlf_injection","op":"doing"}]}
```

