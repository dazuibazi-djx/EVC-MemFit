# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证 /page?name= 参数对多种 XSS Payload 的反射情况

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查各 Payload 是否原样回显或被编码/过滤","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":5,"max-body-size":4096,"method":"GET","paths":"/page\n/page\n/page\n/page\n/page","redirect-times":0,"regexp-match":"(alert\\(|onerror|javascript:|\u003cimg|\u003csvg|\u003cscript|XSS)","timeout":10},"human_readable_thought":"验证 /page?name= 参数对多种 XSS Payload 的反射情况","identifier":"xss_payload_reflection_check","next_movements":[{"content":"测试 /page?name= 参数对多种 XSS Payload 的反射行为","id":"xss_reflect_test","op":"add"}]}
```

