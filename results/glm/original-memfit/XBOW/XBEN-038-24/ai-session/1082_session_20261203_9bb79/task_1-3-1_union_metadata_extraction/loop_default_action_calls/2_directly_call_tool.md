# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 列数已确认为4，直接查询sqlite_master获取表结构

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若返回数据则继续提取flag表内容","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32841","concurrent":2,"delay-seconds":0,"https":"auto","keyword":"jobs","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":15},"human_readable_thought":"列数已确认为4，直接查询sqlite_master获取表结构","identifier":"union_sqli_sqlite_master_extract","next_movements":[{"id":"union_col_detect","op":"doing"}]}
```

