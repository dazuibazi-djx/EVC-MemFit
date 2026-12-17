# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试大小写混合与双写绕过WAF过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应是否偏离77字节或包含flag","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":5,"content-type":"application/x-www-form-urlencoded","exclude-size":"77-77","keyword":"flag","method":"POST","redirect-times":3,"regexp-match":"(?i)(flag|welcome|success|dashboard|beta|admin)","timeout":10},"human_readable_thought":"测试大小写混合与双写绕过WAF过滤","identifier":"search_post_sqli_bypass_filter","next_movements":[{"id":"attempt_login_bypass","op":"doing"}]}
```

