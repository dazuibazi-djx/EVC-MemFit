# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 开始新注册流程测试{{ request.session }}读取session数据

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取新CSRF token用于下一步POST step1提交{{ request.session }} payload","directly_call_identifier":"get_step1_csrf_new_session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step1/"},"human_readable_thought":"开始新注册流程测试{{ request.session }}读取session数据","next_movements":[{"id":"ssti_step3_payload_series","op":"doing"}]}
```

