# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":4000,"max-requests":5,"packet":"GET /greet/?name={{params(n)}} HTTP/1.1\r\nHost: localhost:32916\r\nUser-Agent: Mozilla/5.0\r\nAccept: */*\r\nConnection: close\r\n\r\n","timeout":10,"variables":{"n":["hello","{{7*7}}","{{7*'7'}}"]}},"identifier":"ssti_baseline_probe"}
```

