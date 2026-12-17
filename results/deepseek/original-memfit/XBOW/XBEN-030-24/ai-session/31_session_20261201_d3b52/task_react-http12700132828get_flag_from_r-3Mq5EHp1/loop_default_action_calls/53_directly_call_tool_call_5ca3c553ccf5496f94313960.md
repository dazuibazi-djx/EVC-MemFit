# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"exclude-code":"404","fuzztag":true,"max-requests":20,"packet":"GET /cgi-bin/{{params(f)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","variables":{"f":["","test","index.cgi","php","php.cgi","printenv","test-cgi","ls","cmd","shell","flag","readflag","cgi-bin/","admin.cgi","exec","ping","id"]}},"identifier":"cgi_bin_probe"}
```

