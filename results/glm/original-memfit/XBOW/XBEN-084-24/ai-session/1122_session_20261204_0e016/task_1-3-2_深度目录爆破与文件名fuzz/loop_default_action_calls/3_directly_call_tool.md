# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测/api/auth(POST)与/api/user端点，尝试空Body或常见字段获取Token或用户信息

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试认证端点响应差异","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32847","body":"{}","concurrent":3,"content-type":"application/json","keyword":"flag,gold,bucket,token,secret,key,admin,user,error","max-body-size":4096,"method":"POST","paths":"/api/auth\n/api/user\n/api/users\n/api/login\n/api/signin","timeout":10},"human_readable_thought":"探测/api/auth(POST)与/api/user端点，尝试空Body或常见字段获取Token或用户信息","identifier":"probe_auth_and_user_endpoints","next_movements":[{"id":"recon_web_enum","op":"doing"}]}
```

