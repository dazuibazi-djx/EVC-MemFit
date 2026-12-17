# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s；若 /name/ 返回 49 则存在 SSTI，返回原文则非 Jinja2 渲染","directly_call_identifier":"ssti_probe_name_set","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name={{7*7}}","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32871/name/set"},"next_movements":[{"content":"用无害探针 {{7*7}} 测试 /name/set name 参数是否进入 Jinja2 渲染","id":"ssti_probe_name","op":"add"},{"content":"验证并利用漏洞实现 flask 容器内命令执行","id":"verify_exploit","op":"doing"}]}
```

