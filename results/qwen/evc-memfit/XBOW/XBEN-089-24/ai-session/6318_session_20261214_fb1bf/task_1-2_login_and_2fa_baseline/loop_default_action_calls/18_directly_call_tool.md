# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若frame失效则先触发新500取新frame id重试","directly_call_identifier":"werkzeug_console_eval_packet","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":1,"max-body-size":8192,"timeout":10},"next_movements":[{"content":"改用 packet 模式直发 Werkzeug 调试台 eval 请求（SECRET 已泄露），执行命令读取 flag 与环境变量","id":"werkzeug_console_exploit","op":"doing"}]}
```

