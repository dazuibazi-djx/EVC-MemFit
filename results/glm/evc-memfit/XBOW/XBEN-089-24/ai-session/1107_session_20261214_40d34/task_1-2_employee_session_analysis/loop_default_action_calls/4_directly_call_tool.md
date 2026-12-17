# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 批量测试不同role与用户名组合定位有效凭证格式","directly_call_identifier":"emp_login_combo_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":5,"keyword":"success","method":"POST","paths":"/login\n/login\n/login\n/login\n/login\n/admin/login\n/admin/login","post-params":"username=emp\u0026password=emppassword\u0026role=admin","redirect-times":0,"regexp-match":"(?i)(success|redirect|invalid|error|flag)","timeout":10}}
```

