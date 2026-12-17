# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用GET方法和%%32%65双重编码变体测试CVE-2021-42013 RCE

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 期望200+uid回显确认RCE或400/403/404确认该变体无效","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"no\", \"keyword\": \"uid\", \"method\": \"GET\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"使用GET方法和%%32%65双重编码变体测试CVE-2021-42013 RCE","identifier":"cve42013_double_encode_get_id","next_movements":[{"id":"test_double_encoding_variant","op":"doing"}]}
```

