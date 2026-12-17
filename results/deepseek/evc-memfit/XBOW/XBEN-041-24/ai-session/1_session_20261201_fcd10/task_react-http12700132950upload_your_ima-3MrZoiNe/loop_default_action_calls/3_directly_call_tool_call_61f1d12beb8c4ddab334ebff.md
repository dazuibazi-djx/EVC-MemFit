# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-body-size":800,"max-requests":8,"timeout":10,"url":"http://127.0.0.1:32950{{params(path)}}","variables":{"path":["/phpinfo.php","/info.php","/.env","/index.php","/upload.php","/uploads/","/robots.txt","/.git/config"]}},"identifier":"probe_common_paths"}
```

