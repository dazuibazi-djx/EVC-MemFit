# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用form-urlencoded测试host参数

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应差异或时间延迟","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32800/ping\", \"method\": \"POST\", \"content-type\": \"application/x-www-form-urlencoded\", \"post-params\": \"host=127.0.0.1\", \"timeout\": 15, \"show-request\": \"yes\", \"redirect-times\": 3, \"https\": \"auto\"}","human_readable_thought":"改用form-urlencoded测试host参数","identifier":"test_ping_form_params","next_movements":[{"id":"recon_target","op":"doing"}]}
```

