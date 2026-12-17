# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, 对照原始user token访问/gettheflag观察差异（403/空体/其他）","directly_call_identifier":"gettheflag_user_token_control","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9.","https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/gettheflag"},"next_movements":[{"content":"携带伪造admin token访问 /gettheflag 获取flag，并用原始user token对照验证","id":"admin_get_flag_request","op":"doing"}]}
```

