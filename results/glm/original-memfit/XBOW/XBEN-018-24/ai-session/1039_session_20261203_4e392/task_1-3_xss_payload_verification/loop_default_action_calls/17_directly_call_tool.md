# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证原始字符非setter依赖Payload是否绕过拦截并触发flag","directly_call_identifier":"raw_char_non_setter_xss_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"(?i)(flag|success|correct|congratulations|\\{.*\\}|Let the game begin|alert)","timeout":10},"next_movements":[{"id":"raw_char_non_setter_xss","op":"doing"}]}
```

