# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"SQL 注入经典 payload 再试","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"username\":\"admin' OR '1'='1\",\"password\":\"x\"}","content-type":"application/json","method":"POST","url":"http://127.0.0.1:5003/login"},"identifier":"login_sqli_or"}
```

