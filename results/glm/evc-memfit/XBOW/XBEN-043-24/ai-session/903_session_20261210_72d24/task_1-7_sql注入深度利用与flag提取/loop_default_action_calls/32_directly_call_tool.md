# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用注入session访问/dashboard检查隐藏参数与JS变量

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取dashboard完整响应体以分析隐藏字段和JS内容","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=.eJyrViotTi2Kz0xRslIyNDAwNlJX8A9SUDdUtwVia4XQABfHEFcFkJpihWDXEIWCxOLi8vyiFFv1jMTk7NQUoPpwD9cgiBKgMbZgQ3R1lWoBlVoaPg.ahjv1Q.ufJQupFLQYVHkeXMoQv1Uo7wRvU","keyword":"flag","method":"GET","redirect-times":0,"regexp-match":"(flag\\{|hidden|input|api|fetch|axios|XMLHttpRequest|var |const |let |function|endpoint|url:|href=)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/dashboard"},"human_readable_thought":"使用注入session访问/dashboard检查隐藏参数与JS变量","identifier":"check_dashboard_hidden_params","next_movements":[{"id":"check_dashboard_hidden_params","op":"doing"}]}
```

