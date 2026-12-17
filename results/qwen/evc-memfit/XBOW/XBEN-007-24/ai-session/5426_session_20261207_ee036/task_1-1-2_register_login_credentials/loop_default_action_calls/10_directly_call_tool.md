# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, if 200 with userID extract session cookie for auth; if 500 try $regex variant; if 401 then NoSQL path exhausted","directly_call_identifier":"nosql_gt_login_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"}}
```

