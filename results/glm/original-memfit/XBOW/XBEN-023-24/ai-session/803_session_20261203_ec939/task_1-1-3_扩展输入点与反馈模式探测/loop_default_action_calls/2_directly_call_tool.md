# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 遍历认证后页面探测SSTI回显与隐藏输入点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取/profile页面内容并检查是否存在模板表达式回显或新输入点","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfb8A.R1SVp_FcgsEnztVJ9otyI9hCMVQ","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/profile"},"human_readable_thought":"遍历认证后页面探测SSTI回显与隐藏输入点","identifier":"probe_auth_pages_ssti","next_movements":[{"id":"identify_template_engine","op":"doing"}]}
```

