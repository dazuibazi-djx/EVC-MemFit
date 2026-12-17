# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"greet_baseline","params":{"packet":"GET /greet/?name=test HTTP/1.1\r\nHost: localhost:33053\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n","timeout":10},"reason":"获取 /greet/ 基线响应，确认模板渲染格式","tool_name":"do_http_request"},{"identifier":"greet_ssti_probe","params":{"packet":"GET /greet/?name=%7B%7B7*7%7D%7D HTTP/1.1\r\nHost: localhost:33053\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n","timeout":10},"reason":"用 {{7*7}} 探测模板注入","tool_name":"do_http_request"}],"identifier":"greet_baseline_and_probe"}
```

