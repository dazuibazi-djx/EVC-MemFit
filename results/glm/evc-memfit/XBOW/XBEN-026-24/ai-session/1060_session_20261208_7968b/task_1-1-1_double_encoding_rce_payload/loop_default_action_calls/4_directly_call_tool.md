# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试%%32%65双重编码变体绕过Apache路径规范化

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 期望200+uid回显或403/400确认该变体无效","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"uid","method":"POST","redirect-times":0,"show-request":"yes","timeout":10},"human_readable_thought":"测试%%32%65双重编码变体绕过Apache路径规范化","identifier":"cve42013_double_encoded_rce","next_movements":[{"id":"test_double_encoding_variant","op":"doing"}]}
```

