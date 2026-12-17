# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察原始响应是否含模板渲染","directly_call_identifier":"root_get_no_redirect","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"49","method":"GET","query-params":"name={{7*7}}","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32849/"},"identifier":"root_probe_no_redirect","next_movements":[{"content":"对 GET / 注入 {{7*7}} 等基础 payload 验证 Jinja SSTI","id":"root_ssti_basic","op":"doing"}],"server_name":""}
```

