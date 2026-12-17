# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 请求 /edit_profile/1 查看表单源码以提取可篡改参数。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 OK with form HTML containing input fields","directly_call_identifier":"probe_edit_profile_form_fields","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzkxNjM4OTkzfQ.R9iSZ7VHTEmLPROCoJG2OF1aB_oF73DVWLXlWAprTsk\"","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/edit_profile/1"},"human_readable_thought":"请求 /edit_profile/1 查看表单源码以提取可篡改参数。","identifier":"probe_edit_profile_structure","server_name":"127.0.0.1:32790","tool_require_payload":""}
```

