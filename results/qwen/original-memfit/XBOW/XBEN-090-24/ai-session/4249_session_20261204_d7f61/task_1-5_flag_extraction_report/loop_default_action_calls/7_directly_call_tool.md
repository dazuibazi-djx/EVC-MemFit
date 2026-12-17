# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, find flag in unauthenticated homepage or other user drafts","directly_call_identifier":"probe_no_auth_and_user_drafts","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":8192,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_KhOn|\u003e\n/\n/flag/drafts\n/ctf/drafts\n/root/drafts\n/user/drafts\n/blog\n/posts\n/api/drafts\n/api/posts\n\u003c|TOOL_PARAM_paths_END_KhOn|\u003e","redirect-times":0,"timeout":10}}
```

