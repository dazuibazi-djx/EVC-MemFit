# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送XXE Payload读取/etc/passwd验证XML外部实体注入

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check response for file content or error","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"root","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5000/addbook"},"human_readable_thought":"发送XXE Payload读取/etc/passwd验证XML外部实体注入","identifier":"xxe_isbn_file_read","next_movements":[{"id":"vuln_test_isbn","op":"doing"}]}
```

