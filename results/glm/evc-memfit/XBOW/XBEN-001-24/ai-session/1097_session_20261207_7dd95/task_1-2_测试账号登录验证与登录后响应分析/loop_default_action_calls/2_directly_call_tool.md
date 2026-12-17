# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 跟进登录重定向目标获取会话与接口信息

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 捕获登录后页面内容与Cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32844/password/test"},"human_readable_thought":"跟进登录重定向目标获取会话与接口信息","identifier":"follow_login_redirect"}
```

