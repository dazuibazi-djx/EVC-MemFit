# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 50并发无差异，提升至100并发重试TOCTOU测试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to single request if timeout","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32845","concurrent":100,"content-type":"application/x-www-form-urlencoded","delay-seconds":0,"keyword":"flag","max-body-size":8192,"method":"POST","redirect-times":0,"timeout":10},"human_readable_thought":"50并发无差异，提升至100并发重试TOCTOU测试","identifier":"login_race_100_concurrent","next_movements":[{"content":"执行100并发POST /login竞态测试","id":"login_race_100","op":"doing"}]}
```

