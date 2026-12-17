# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"https":"no","keyword":"Welcome","max-requests":6,"packet":"GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0\r\n{{params::row(h)}}: {{params::row(v)}}\r\n\r\n","variables":{"h":["X-User-Id","X-Userid","X-UID","X-User","X-UserId","X-UserId"],"v":["10032","10032","10032","10032","10032 ","010032"]}},"identifier":"xuserid_header_variants"}
```

