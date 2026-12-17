# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"启用 fuzztag 探测新发现 HTTP 端口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":1200,"max-requests":7,"redirect-times":0,"regexp":"flag|FLAG|ctf|CTF|script|eval|exec|run","url":"{{params(target)}}","variables":{"target":["http://127.0.0.1:34091/","http://127.0.0.1:45313/","http://127.0.0.1:37195/","http://127.0.0.1:7863/","http://127.0.0.1:7890/","http://127.0.0.1:7897/","http://127.0.0.1:9999/"]}},"identifier":"probe_new_http_ports_v2"}
```

