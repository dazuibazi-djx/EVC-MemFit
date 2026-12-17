# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试不含a/c字符的XSS payload绕过过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证payload是否绕过a/c过滤并触发执行或返回flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"POST","post-params":"name=\u003cscript\u003ethrow('XSS')\u003c/script\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"human_readable_thought":"测试不含a/c字符的XSS payload绕过过滤","identifier":"xss_no_ac_bypass_test","next_movements":[{"id":"xss_no_a_payload_bypass","op":"doing"}]}
```

