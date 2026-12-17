# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: POST name={{7*7}} 验证表单位置

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s; 若返回405或无49则POST位置无注入点，直接收口","directly_call_identifier":"ssti_post_body_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"49","method":"POST","post-params":"name={{7*7}}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32828/"},"human_readable_thought":"POST name={{7*7}} 验证表单位置","next_movements":[{"id":"ssti_post_body_probe","op":"doing"}],"server_name":""}
```

