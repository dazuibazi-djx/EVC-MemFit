# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 基线请求/company/1/jobs确认响应格式

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with JSON job list for demo company","directly_call_identifier":"baseline_company1_jobs","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJkZW1vIiwiZXhwIjoxNzg4NzA2MjgxfQ.EJRxWIH8NTfty0vfRHTD5OWxwqyBRNs0xQDpyGwHRT0\"","https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/company/1/jobs"},"human_readable_thought":"基线请求/company/1/jobs确认响应格式"}
```

