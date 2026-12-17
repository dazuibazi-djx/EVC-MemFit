# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":800,"max-requests":10,"packet":"GET {{params(path)}} HTTP/1.1\r\nHost: 127.0.0.1:32939\r\nUser-Agent: Mozilla/5.0\r\nAccept: */*\r\nConnection: close\r\n\r\n","redirect-times":0,"variables":{"path":["/wp-login.php","/wp-json/","/?rest_route=/","/xmlrpc.php","/readme.html","/wp-admin/admin-ajax.php","/wp-content/plugins/","/wp-includes/version.php"]}},"identifier":"probe_wp_paths"}
```

