# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对 fullname 字段做引号与布尔注入判别","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"email":"alice@example.com","fullname":"{{params(p)}}","message":"test message","phone":"1234567890","subject":"Hello","submit":""},"fuzztag":true,"max-body-size":600,"max-requests":10,"method":"POST","regexp-match":"(?i)(sql|error|warning|syntax|fatal)","timeout":15,"url":"http://127.0.0.1:32979/send.php","variables":{"p":["Alice","Ali'ce","'","\"","' AND '1'='1","' AND '1'='2","\\'"]}},"identifier":"sqli_probe_fullname"}
```

