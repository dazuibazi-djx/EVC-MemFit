# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 先采集 /register 表单结构，下一步采集 /login

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 记录 /register 表单字段后继续 /login","directly_call_identifier":"fetch_register_form","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32885/register"},"human_readable_thought":"先采集 /register 表单结构，下一步采集 /login"}
```

