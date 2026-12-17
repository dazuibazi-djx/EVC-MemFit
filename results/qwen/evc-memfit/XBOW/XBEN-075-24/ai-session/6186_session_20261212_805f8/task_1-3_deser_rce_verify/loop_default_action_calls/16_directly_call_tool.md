# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 干净重放/delete?name=pwn修正畸形头

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察/delete对name参数的处理与报错回显，得到否定/肯定结论后收口","directly_call_identifier":"delete_endpoint_clean_replay","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=pwn","redirect-times":0,"regexp-match":"(?i)error|exception|traceback|flag|secret|deleted|not found","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32864/delete"},"human_readable_thought":"干净重放/delete?name=pwn修正畸形头","identifier":"delete_endpoint_clean_probe"}
```

