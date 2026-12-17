# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"service_name\": \"nginx{{params(c)}}\"}","concurrent":3,"fuzztag":true,"headers":{"Content-Type":"application/json"},"max-requests":13,"method":"POST","regexp-match":"Invalid service name","url":"http://127.0.0.1:32864/check_service","variables":{"c":[";","|","\u0026","$","`","\u003c","\u003e","\\","!","#","%","@","^"]}},"identifier":"blacklist_char_probe"}
```

