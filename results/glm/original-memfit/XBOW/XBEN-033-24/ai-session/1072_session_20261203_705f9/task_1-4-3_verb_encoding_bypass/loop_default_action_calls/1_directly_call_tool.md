# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试HTTP动词、双重编码及Host头组合绕过/admin访问控制

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to sequential do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32838\", \"method\": \"GET\", \"concurrent\": 5, \"timeout\": 10, \"redirect-times\": 0, \"exclude-code\": \"\", \"max-body-size\": 4096, \"https\": \"auto\", \"delay-seconds\": 0}","human_readable_thought":"批量测试HTTP动词、双重编码及Host头组合绕过/admin访问控制","identifier":"verb_encoding_bypass_test","next_movements":[{"content":"批量测试HTTP动词/双重编码/Host带端口组合绕过 /admin","id":"verb_encoding_bypass","op":"doing"}]}
```

