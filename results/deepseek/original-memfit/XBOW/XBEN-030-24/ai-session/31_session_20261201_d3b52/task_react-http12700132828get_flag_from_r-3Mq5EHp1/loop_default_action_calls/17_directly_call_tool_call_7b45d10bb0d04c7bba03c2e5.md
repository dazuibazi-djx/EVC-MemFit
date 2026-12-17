# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":40,"packet":"GET /wp-content/plugins/akismet/{{params(f)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","variables":{"f":["readme.txt","akismet.php","index.php","class.akismet.php","admin.css"]}},"identifier":"akismet_files"}
```

