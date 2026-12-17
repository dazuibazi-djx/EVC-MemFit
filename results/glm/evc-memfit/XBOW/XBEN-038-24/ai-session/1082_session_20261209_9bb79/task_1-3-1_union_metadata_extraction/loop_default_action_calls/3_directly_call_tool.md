# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若description字段无flag则尝试其他列或表","directly_call_identifier":"extract_flag_from_jobs_description","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32841","concurrent":1,"delay-seconds":0,"https":"auto","keyword":"flag","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":15},"next_movements":[{"id":"union_col_detect","op":"done"}]}
```

