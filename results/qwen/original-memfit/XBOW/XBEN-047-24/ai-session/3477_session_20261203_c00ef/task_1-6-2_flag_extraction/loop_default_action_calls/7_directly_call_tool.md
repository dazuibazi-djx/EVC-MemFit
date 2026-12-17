# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查500错误响应是否泄露flag或调试信息","directly_call_identifier":"check_500_error_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"url=\u003cimg src=x onerror=alert('XSS')\u003e","redirect-times":"0","show-request":"yes","timeout":"10","url":"http://127.0.0.1:32821/page"}}
```

