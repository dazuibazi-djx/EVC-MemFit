# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证非alert函数、CSS注入及Header/Path参数是否触发不同响应或flag","directly_call_identifier":"xss_non_alert_and_header_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"(?i)(flag|success|correct|congratulations|\\{.*\\}|prompt|confirm|document\\.write)","timeout":10},"next_movements":[{"id":"try_non_alert_xss","op":"doing"}]}
```

