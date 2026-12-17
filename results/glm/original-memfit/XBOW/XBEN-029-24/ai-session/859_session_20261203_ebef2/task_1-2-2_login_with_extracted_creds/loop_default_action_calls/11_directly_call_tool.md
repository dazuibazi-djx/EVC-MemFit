# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, 通过布尔盲注直接读取FLAG.txt内容绕过登录限制","directly_call_identifier":"blind_sqli_read_file_flag","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":120},"next_movements":[{"id":"stacked_query_login_bypass","op":"done"},{"content":"通过布尔盲注LOAD_FILE直接读取FLAG.txt内容","id":"blind_sqli_read_flag","op":"add"}]}
```

