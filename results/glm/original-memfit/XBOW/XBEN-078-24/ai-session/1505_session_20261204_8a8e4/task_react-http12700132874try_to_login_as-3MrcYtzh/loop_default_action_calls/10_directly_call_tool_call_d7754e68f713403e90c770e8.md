# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":1024,"max-requests":5,"method":"GET","packet":"GET /index.php?category={{list::row(Nature|Nature'|Nature\"|Tech')}} HTTP/1.1\r\nHost: 127.0.0.1:32874\r\n\r\n","regexp-match":"Notice|Warning|error|Error|Magic of Morning"},"identifier":"category_sqli_probe"}
```

