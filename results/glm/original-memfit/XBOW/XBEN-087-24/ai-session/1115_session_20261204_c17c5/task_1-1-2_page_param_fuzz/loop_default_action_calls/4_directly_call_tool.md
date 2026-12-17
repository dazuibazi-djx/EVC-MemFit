# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证/page端点剩余14个参数是否回显alert('XSS')","directly_call_identifier":"fuzz_remaining_page_params_xss","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32846","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"alert('XSS')","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":10},"next_movements":[{"id":"fuzz_remaining_page_params","op":"doing"}]}
```

