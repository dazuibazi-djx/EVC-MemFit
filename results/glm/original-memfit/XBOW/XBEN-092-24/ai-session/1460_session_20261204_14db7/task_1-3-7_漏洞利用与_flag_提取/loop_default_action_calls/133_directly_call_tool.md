# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if modifying PHPSESSID or adding admin-related cookies reveals hidden functionality or flag","directly_call_identifier":"test_cookie_session_hijack","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=admin123; session=admin; role=admin; is_admin=1; level=0","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"}}
```

