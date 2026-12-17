# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应大小是否偏离536字节基线或包含flag/welcome关键字","directly_call_identifier":"login_logic_flaw_tests","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:8080\", \"concurrent\": 3, \"content-type\": \"application/x-www-form-urlencoded\", \"delay-seconds\": 0, \"exclude-size\": \"536-536\", \"https\": \"auto\", \"keyword\": \"flag\", \"max-body-size\": 8192, \"method\": \"POST\", \"redirect-times\": 3, \"regexp-match\": \"(?i)(flag|welcome|success|dashboard|beta|error|warning)\", \"timeout\": 10}","next_movements":[{"id":"attempt_login_bypass","op":"doing"}]}
```

