# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"基线验证 /greet?name 是否存在 Jinja2 SSTI（{{7*7}} 期望输出 49）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"name":"{{7*7}}-{{7*'7'}}"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32984/greet"},"identifier":"ssti_baseline_49"}
```

