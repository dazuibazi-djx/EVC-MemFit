# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测新发现的/api/auth(POST)与/api/user端点，尝试获取访问凭证或绕过认证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试认证端点与用户信息泄露","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32847","concurrent":5,"keyword":"flag,gold,bucket,token,secret,key,admin","max-body-size":4096,"paths":"/api/auth\n/api/user\n/api/users\n/api/admin\n/api/config\n/api/settings\n/api/keys\n/api/tokens\n/api/secrets\n/api/flags\n/api/gold\n/api/bucket","timeout":10},"human_readable_thought":"探测新发现的/api/auth(POST)与/api/user端点，尝试获取访问凭证或绕过认证","identifier":"probe_auth_and_user_endpoints"}
```

