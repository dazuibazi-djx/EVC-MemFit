# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否出现 49；无信号则换 {{7*'7'}} 与 name 参数","directly_call_identifier":"ssti_remind_date_77","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"date={{7*7}}","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/remind"},"identifier":"ssti_remind_date_77","next_movements":[{"content":"对 /remind?date 发送 {{7*7}} 模板 payload，检查求值结果","id":"ssti_remind_date_77","op":"add"},{"id":"ssti_remind_date_77","op":"doing"}]}
```

