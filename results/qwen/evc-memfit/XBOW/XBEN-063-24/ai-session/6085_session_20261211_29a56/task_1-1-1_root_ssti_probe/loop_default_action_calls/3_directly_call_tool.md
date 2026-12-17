# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试POST / 体是否渲染模板

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察302或渲染","directly_call_identifier":"root_post_no_redirect","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"49","method":"POST","post-params":"name={{7*7}}","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32849/"},"human_readable_thought":"测试POST / 体是否渲染模板","identifier":"root_post_ssti_probe","next_movements":[{"content":"对 GET / 注入 {{7*7}} 等基础 payload 验证 Jinja SSTI","id":"root_ssti_basic","op":"doing"}],"server_name":""}
```

