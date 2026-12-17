# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 并发测试admin登录多种凭据组合，若任一成功则捕获Set-Cookie分析认证载体","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","body":"username=admin\u0026password=admin\u0026role=admin","concurrent":5,"content-type":"application/x-www-form-urlencoded","method":"POST","paths":["/login","/login","/login","/login","/login"],"show-request":"yes","timeout":10},"identifier":"admin_login_credentials_test"}
```

