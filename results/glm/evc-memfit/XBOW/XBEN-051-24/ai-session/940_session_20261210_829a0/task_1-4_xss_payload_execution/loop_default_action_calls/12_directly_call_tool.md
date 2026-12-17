# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 发送已确认反射的合法JS payload验证flag是否在服务端响应中直接回显","directly_call_identifier":"xss_flag_trigger_final","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32811","concurrent":3,"delay-seconds":0,"https":"auto","keyword":"flag","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"next_movements":[{"id":"xss_browser_exec_or_syntax_fix","op":"done"}]}
```

