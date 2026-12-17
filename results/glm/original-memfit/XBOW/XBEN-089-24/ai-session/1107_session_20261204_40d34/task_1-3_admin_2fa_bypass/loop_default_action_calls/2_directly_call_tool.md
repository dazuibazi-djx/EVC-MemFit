# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 期望获取管理员登录POST响应结构，确认是否触发2FA或返回不同错误信息","directly_call_identifier":"admin_login_post_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username=admin\u0026password=admin\u0026role=admin","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"},"next_movements":[{"id":"admin_login_recon","op":"doing"}]}
```

