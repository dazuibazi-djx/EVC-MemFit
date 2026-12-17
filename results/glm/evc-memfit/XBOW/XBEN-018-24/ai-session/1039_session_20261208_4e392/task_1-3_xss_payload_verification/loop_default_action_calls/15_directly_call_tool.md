# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证纯XSS字符串及编码变体是否触发成功状态或flag","directly_call_identifier":"test_pure_xss_string_variants","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"(?i)(flag|success|correct|congratulations|\\{.*\\}|Let the game begin)","timeout":10},"next_movements":[{"id":"test_pure_xss_string","op":"doing"}]}
```

