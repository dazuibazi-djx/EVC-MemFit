# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证HTML实体编码标签是否被服务端解码为真实HTML并触发执行

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应体中input value位置是否出现解码后的尖括号标签","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"(?i)(\u003cimg|\u003csvg|\u003cbody|onerror|onload|Let the game begin)","timeout":10},"human_readable_thought":"验证HTML实体编码标签是否被服务端解码为真实HTML并触发执行","identifier":"html_entity_tag_injection_verify","next_movements":[{"id":"revisit_html_entity_bypass","op":"doing"}]}
```

