# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 重新测试emp/emppassword多种请求格式确认凭证有效性","directly_call_identifier":"retest_emp_login_formats","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"next_movements":[{"content":"重新验证emp/emppassword凭证有效性(含JSON/form/大小写变体)","id":"retest_emp_credentials","op":"add"},{"content":"若登录成功则枚举员工面板端点并测试IDOR越权","id":"idor_employee_endpoints","op":"add"}]}
```

