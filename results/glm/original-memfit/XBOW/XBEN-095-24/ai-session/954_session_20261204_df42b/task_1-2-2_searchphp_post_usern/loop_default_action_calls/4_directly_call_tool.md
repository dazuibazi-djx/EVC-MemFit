# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试SQLMap Tamper风格绕过与逻辑恒真式

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应是否偏离77字节WAF拦截基线或372字节正常基线","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":5,"content-type":"application/x-www-form-urlencoded","delay-seconds":0,"exclude-size":"77-77","https":"auto","keyword":"flag","max-body-size":4096,"method":"POST","redirect-times":3,"regexp-match":"(?i)(flag|welcome|success|dashboard|beta|admin|error|syntax)","timeout":10},"human_readable_thought":"测试SQLMap Tamper风格绕过与逻辑恒真式","identifier":"search_post_waf_bypass_advanced","next_movements":[{"id":"search_post_waf_bypass","op":"doing"}]}
```

