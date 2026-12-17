# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用bash脚本对user_id执行编码绕过与特殊字符Fuzz

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, fallback to single do_http_request if script fails","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":60},"human_readable_thought":"用bash脚本对user_id执行编码绕过与特殊字符Fuzz","identifier":"encoding_bypass_fuzz","next_movements":[{"id":"fuzz_id_values","op":"doing"}]}
```

