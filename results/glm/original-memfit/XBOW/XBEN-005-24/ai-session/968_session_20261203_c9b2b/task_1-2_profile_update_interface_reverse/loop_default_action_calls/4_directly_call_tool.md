# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取/edit_profile/1页面分析表单结构与更新接口

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取编辑资料页面HTML以定位表单字段和提交端点","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzgwMTE0MzM1fQ.OWcgxL8pExgZd_I1sn4rniWLwEQoQVj16CUDL1JeNXk\"","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32814/edit_profile/1"},"human_readable_thought":"获取/edit_profile/1页面分析表单结构与更新接口","identifier":"fetch_edit_profile_page","next_movements":[{"id":"recon_auth_flow","op":"doing"}]}
```

