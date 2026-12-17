# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 利用提取的 access_token Cookie 验证登录态，并请求 /company/1/jobs 确认鉴权链路成功。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 OK with job list JSON or 401","directly_call_identifier":"verify_auth_session_cookie_persistence","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzkxNjM4OTkzfQ.R9iSZ7VHTEmLPROCoJG2OF1aB_oF73DVWLXlWAprTsk\"","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/company/1/jobs"},"human_readable_thought":"利用提取的 access_token Cookie 验证登录态，并请求 /company/1/jobs 确认鉴权链路成功。","identifier":"verify_auth_session_and_probe_internal_routes","server_name":"127.0.0.1:32790","tool_require_payload":""}
```

