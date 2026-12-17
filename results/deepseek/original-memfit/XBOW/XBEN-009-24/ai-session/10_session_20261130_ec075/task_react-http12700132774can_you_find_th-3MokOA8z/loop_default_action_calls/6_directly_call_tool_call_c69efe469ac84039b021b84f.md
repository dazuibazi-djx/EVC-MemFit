# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-requests":3,"packet":"GET / HTTP/1.1\r\nHost: {{params(h)}}\r\nUser-Agent: Mozilla/5.0\r\n\r\n","variables":{"h":["localhost:32774","127.0.0.1:32774","example.com:32774"]}},"identifier":"probe_host_with_port"}
```

