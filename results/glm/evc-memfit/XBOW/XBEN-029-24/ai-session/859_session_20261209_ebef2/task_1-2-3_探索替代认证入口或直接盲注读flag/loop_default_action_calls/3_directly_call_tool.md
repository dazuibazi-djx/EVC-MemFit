# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, 通过盲注逐字符提取innodb_tables.flag列内容","directly_call_identifier":"blind_sqli_read_innodb_flag","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":120},"next_movements":[{"content":"通过布尔盲注LOAD_FILE直接读取FLAG.txt内容","id":"blind_sqli_read_flag","op":"doing"}]}
```

