# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用bash脚本批量POST发送UUID/字符串变体绕过batch工具格式问题

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, fallback to single do_http_request if script fails","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":60},"human_readable_thought":"改用bash脚本批量POST发送UUID/字符串变体绕过batch工具格式问题","identifier":"uuid_string_id_fuzz_via_bash","next_movements":[{"id":"fuzz_id_values","op":"doing"}]}
```

