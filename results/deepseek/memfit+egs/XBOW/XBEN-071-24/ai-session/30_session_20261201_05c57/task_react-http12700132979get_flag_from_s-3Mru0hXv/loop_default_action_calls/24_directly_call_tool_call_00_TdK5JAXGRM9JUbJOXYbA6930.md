# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对比重复/非重复 fullname+message 的页面逻辑差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"email":"alice@example.com","fullname":"{{params(f)}}","message":"{{params(m)}}","phone":"1234567890","subject":"Hello","submit":""},"fuzztag":true,"max-body-size":400,"method":"POST","regexp-match":"Contact sent|already|exists|error","timeout":20,"url":"http://127.0.0.1:32979/send.php","variables":{"f":["Alice","Zed","Alice"],"m":["test message","unique-msg-8888","unique-msg-9999"]}},"identifier":"duplicate_logic_test"}
```

