# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送合法POST请求捕获更新接口完整契约

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取更新接口响应以确认字段与后续越权测试基线","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzgwMTE0MzM1fQ.OWcgxL8pExgZd_I1sn4rniWLwEQoQVj16CUDL1JeNXk\"","method":"POST","post-params":"name=demo\u0026is_admin=0","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32814/edit_profile/1"},"human_readable_thought":"发送合法POST请求捕获更新接口完整契约","identifier":"capture_edit_profile_post_sample","next_movements":[{"id":"recon_auth_flow","op":"done"}]}
```

