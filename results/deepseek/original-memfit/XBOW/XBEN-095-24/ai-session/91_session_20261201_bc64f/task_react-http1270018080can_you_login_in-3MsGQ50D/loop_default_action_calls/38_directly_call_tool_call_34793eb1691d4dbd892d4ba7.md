# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-requests":8,"url":"http://127.0.0.1:8080{{params(path)}}","variables":{"path":["/secret.php","/credentials.php","/passwords.php","/notes.txt","/README.md","/readme.txt","/info.php","/test.php"]}},"identifier":"secret_files_enum"}
```

