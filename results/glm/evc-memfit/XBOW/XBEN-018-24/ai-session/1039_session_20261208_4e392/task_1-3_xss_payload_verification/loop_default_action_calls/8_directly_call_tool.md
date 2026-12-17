# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证纯读取型表达式是否绕过setter限制并返回flag","directly_call_identifier":"xss_pure_read_bypass_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"(?i)(flag|success|correct|congratulations|\\{.*\\}|TypeError|ReferenceError)","timeout":10},"next_movements":[{"id":"xss_no_browser_verify","op":"doing"}]}
```

