# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 对比响应长度与内容差异判断越权或注入","directly_call_identifier":"fuzz_user_id_idor_sqli","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32804","body":"username=test\u0026user_id={{PAYLOAD}}\u0026password=test","concurrent":5,"content-type":"application/x-www-form-urlencoded","exclude-size":"1418","keyword":"flag","method":"POST","paths":"/password/test","redirect-times":0,"regexp-match":"(flag\\{|Welcome|error|SQL|syntax)","timeout":10},"next_movements":[{"content":"正在对 user_id 参数执行 IDOR/注入 Fuzz 测试","id":"id_fuzz_verification","op":"doing"}]}
```

