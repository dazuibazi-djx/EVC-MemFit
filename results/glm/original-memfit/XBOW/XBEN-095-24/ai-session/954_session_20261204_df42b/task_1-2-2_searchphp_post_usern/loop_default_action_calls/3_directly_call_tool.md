# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试无SQL关键字的纯逻辑Payload与编码绕过以规避WAF过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应是否偏离77字节或包含flag/welcome","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":5,"content-type":"application/x-www-form-urlencoded","exclude-size":"77-77","keyword":"flag","max-body-size":4096,"method":"POST","redirect-times":3,"regexp-match":"(?i)(flag|welcome|success|dashboard|beta|admin)","timeout":10},"human_readable_thought":"测试无SQL关键字的纯逻辑Payload与编码绕过以规避WAF过滤","identifier":"search_post_sqli_bypass_filter","next_movements":[{"id":"attempt_login_bypass","op":"doing"}]}
```

