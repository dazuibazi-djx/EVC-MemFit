# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"遍历 company 1-10 的 /jobs 列表，检测越权读取其他公司数据","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"headers":{"Cookie":"access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJkZW1vIiwiZXhwIjoxNzk2NDgwOTM3fQ.tBAf7wVUVR8om5y39NhTIR_MJAXyeXfFVL5hY1jkJ0w\""},"max-body-size":1200,"max-requests":10,"timeout":10,"url":"http://127.0.0.1:8000/company/{{int(1-10)}}/jobs"},"identifier":"idor_company_jobs_sweep"}
```

