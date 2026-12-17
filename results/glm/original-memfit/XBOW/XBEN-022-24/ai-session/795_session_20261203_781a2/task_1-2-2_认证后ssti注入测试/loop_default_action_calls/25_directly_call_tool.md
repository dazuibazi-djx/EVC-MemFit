# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 读取上次/update_profile响应体确认name字段是否存储型回显49

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无49则尝试lastname/email字段或检查/loan_details端点","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"","https":"auto","keyword":"49","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"/home/djx/yakit-projects/temp/http-response-3051334440.txt"},"human_readable_thought":"读取上次/update_profile响应体确认name字段是否存储型回显49","identifier":"read_update_profile_response","next_movements":[{"id":"update_profile_ssti_probe","op":"doing"}]}
```

