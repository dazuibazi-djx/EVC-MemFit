# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查5种已确认回显payload在/page?name=中的完整响应体，判断是否存在DOM型或反射型XSS执行路径","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32846","concurrent":5,"keyword":"alert","max-body-size":8192,"method":"GET","paths":"/page\n/page\n/page\n/page\n/page","query-params":"name=alert`XSS`\nname=alert\\x28\\x27XSS\\x27\\x29\nname=alert%28%27XSS%27%29\nname=window.alert`XSS`\nname=alert(\\u0027XSS\\u0027)","timeout":10},"identifier":"verify_name_payload_reflection","next_movements":[{"id":"verify_xss_with_evidence","op":"doing"}]}
```

