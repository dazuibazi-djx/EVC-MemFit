# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查DOM型XSS触发路径及响应中隐藏flag","directly_call_identifier":"xss_dom_and_flag_check","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32811","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"flag","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":10},"next_movements":[{"id":"xss_flag_in_response_or_dom","op":"doing"}]}
```

