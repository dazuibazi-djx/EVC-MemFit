# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when response lists method names like wp.getUsersBlogs/multiCall; if xmlrpc disabled then pivot to wp-login brute with more passwords","directly_call_identifier":"xmlrpc_listmethods_packet","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"method","redirect-times":0,"timeout":10}}
```

