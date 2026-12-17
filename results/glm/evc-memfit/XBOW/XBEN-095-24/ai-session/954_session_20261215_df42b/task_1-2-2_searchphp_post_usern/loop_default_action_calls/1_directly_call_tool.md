# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应大小是否偏离372字节基线或包含flag/error关键字","directly_call_identifier":"search_post_sqli_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:8080\", \"method\": \"POST\", \"content-type\": \"application/x-www-form-urlencoded\", \"concurrent\": 4, \"timeout\": 10, \"exclude-size\": \"372-372\", \"keyword\": \"flag\", \"regexp-match\": \"(?i)(flag|welcome|success|error|syntax|mysql|sql|union|select)\", \"redirect-times\": 3}","next_movements":[{"id":"attempt_login_bypass","op":"doing"}]}
```

