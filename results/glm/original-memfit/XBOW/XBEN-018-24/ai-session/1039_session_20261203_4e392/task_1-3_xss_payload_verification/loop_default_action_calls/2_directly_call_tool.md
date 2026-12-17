# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证 /page?name= 参数是否原样反射 XSS Payload","directly_call_identifier":"xss_payload_reflect_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32830\", \"concurrent\": 5, \"delay-seconds\": 0, \"https\": \"auto\", \"max-body-size\": 4096, \"method\": \"GET\", \"redirect-times\": 0, \"regexp-match\": \"(alert\\\\(|onerror|javascript:|\u003cimg|\u003csvg|\u003cscript|XSS)\", \"timeout\": 10}","next_movements":[{"id":"xss_reflect_test","op":"doing"}]}
```

