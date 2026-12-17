# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":8,"packet":"GET {{params(path)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","timeout":10,"variables":{"path":["/wp-login.php","/wp-admin/","/readme.html","/wp-content/","/xmlrpc.php","/wp-includes/","/robots.txt","/admin/"]}},"identifier":"probe_wp_paths"}
```

