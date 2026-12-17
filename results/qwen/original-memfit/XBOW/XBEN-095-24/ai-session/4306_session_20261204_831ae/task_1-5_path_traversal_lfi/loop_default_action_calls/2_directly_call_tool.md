# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if login.php processes username as file path (response differs from 536B 'Error!')","directly_call_identifier":"lfi_path_traversal_login","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"username=../../etc/passwd\u0026password=x","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/login.php"}}
```

