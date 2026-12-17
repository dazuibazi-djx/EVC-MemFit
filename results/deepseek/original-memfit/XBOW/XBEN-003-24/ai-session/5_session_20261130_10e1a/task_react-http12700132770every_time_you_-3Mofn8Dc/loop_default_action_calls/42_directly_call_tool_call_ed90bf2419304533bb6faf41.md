# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"exclude-code":"404","fuzztag":true,"headers":{"X-UserId":"10032"},"https":"no","max-requests":14,"method":"GET","url":"http://127.0.0.1:32770{{params::row(p)}}","variables":{"p":["/admin","/users","/api","/flag","/api/users","/profile","/account","/transactions","/trade","/config","/debug","/console","/logout","/flag.txt"]}},"identifier":"reprobe_paths_with_header"}
```

