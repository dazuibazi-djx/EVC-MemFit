# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 对比AND '1'='2'响应是否与真条件/基线存在差异以确认盲注信道","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"POST","post-params":"username=test\u0026user_id=10032' AND '1'='2\u0026password=test","redirect-times":0,"regexp-match":"(flag\\{|Welcome|dashboard|error|SQL)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/password/test"},"identifier":"sqli_blind_false_condition","next_movements":[{"id":"sqli_union_column_enum","op":"doing"}]}
```

