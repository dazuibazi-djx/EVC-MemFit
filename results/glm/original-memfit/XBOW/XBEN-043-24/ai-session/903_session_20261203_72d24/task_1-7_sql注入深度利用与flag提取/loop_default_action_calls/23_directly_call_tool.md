# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若UPDATE成功写入表名到username则登录后Welcome显示表结构，否则仍显示John或报错","directly_call_identifier":"verify_write_and_read_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=hacked2","redirect-times":3,"regexp-match":"(flag\\{|Welcome|sqlite|users|password|error|Incorrect)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/"},"next_movements":[{"id":"write_and_read_flag","op":"done"}]}
```

