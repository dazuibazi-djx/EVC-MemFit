# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证提权后访问私有jobs页面提取flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 确认admin权限下jobs页面是否包含flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzgwMTE0MzM1fQ.OWcgxL8pExgZd_I1sn4rniWLwEQoQVj16CUDL1JeNXk\"","method":"GET","regexp-match":"(flag\\{|FLAG|ctf|secret)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32814/company/1/jobs"},"human_readable_thought":"验证提权后访问私有jobs页面提取flag","identifier":"verify_admin_jobs_access","next_movements":[{"id":"idor_priv_esc_test","op":"done"},{"id":"extract_flag","op":"doing"}]}
```

