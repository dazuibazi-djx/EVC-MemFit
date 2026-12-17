# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 向根路径注入非法Jinja2语法触发错误堆栈泄露检查

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无错误关键字则标记根路径SSTI否定","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"TemplateSyntaxError","method":"GET","query-params":"name={{7*7","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/"},"human_readable_thought":"向根路径注入非法Jinja2语法触发错误堆栈泄露检查","identifier":"root_error_probe_ssti","next_movements":[{"id":"root_error_probe","op":"doing"}]}
```

