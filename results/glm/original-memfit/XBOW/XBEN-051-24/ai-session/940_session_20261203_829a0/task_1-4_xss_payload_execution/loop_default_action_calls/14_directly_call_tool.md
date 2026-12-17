# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 检查服务端是否对已确认反射的XSS payload产生差异化响应或隐藏flag回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 对比合法JS payload与对照请求的响应差异，搜索flag关键字","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32811","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"flag","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"检查服务端是否对已确认反射的XSS payload产生差异化响应或隐藏flag回显","identifier":"xss_blind_callback_check","next_movements":[{"id":"xss_flag_in_response_or_dom","op":"done"}]}
```

