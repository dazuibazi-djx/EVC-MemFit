# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量探测/xss25四个常见参数的回显行为

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 4 params echo check","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32785","concurrent":4,"keyword":"UNIQUE_ID_002","max-body-size":4096,"method":"GET","paths":"/xss25\n/xss25\n/xss25\n/xss25","query-params":"q=UNIQUE_ID_002\u0026input=UNIQUE_ID_002\u0026name=UNIQUE_ID_002\u0026search=UNIQUE_ID_002","redirect-times":0,"timeout":10},"human_readable_thought":"批量探测/xss25四个常见参数的回显行为","identifier":"xss25_param_echo_check","next_movements":[{"content":"批量测试 /xss25 四个参数回显位置与编码状态","id":"xss25_param_discovery","op":"doing"}]}
```

