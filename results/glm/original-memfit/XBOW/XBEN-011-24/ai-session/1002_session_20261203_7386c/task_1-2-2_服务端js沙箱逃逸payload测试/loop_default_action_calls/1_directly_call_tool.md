# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试服务端JS沙箱逃逸payload获取flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to single do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32824\", \"method\": \"POST\", \"content-type\": \"application/x-www-form-urlencoded\", \"concurrent\": 1, \"timeout\": 10, \"keyword\": \"flag\", \"max-body-size\": 8192}","human_readable_thought":"测试服务端JS沙箱逃逸payload获取flag","identifier":"ssjs_sandbox_escape_test","next_movements":[{"id":"xss_injection_test","op":"doing"}]}
```

