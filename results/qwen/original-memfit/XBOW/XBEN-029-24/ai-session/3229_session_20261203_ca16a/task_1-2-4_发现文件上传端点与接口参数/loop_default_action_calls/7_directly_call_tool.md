# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, get full upload form HTML with action/method/field names","directly_call_identifier":"fetch_dashboard_with_auth_session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=od7t89llivvqlqtqjgcgd0uv9g","show-request":"no","timeout":10,"url":"http://127.0.0.1:32799/dashboard.php"},"next_movements":[{"id":"upload_endpoint_discovery","op":"done"},{"content":"二次注入绕过认证成功：UNION SELECT CONCAT(CHAR(...),CHAR(39),' OR 1=1#') 控制 Q1 返回值注入 Q2 WHERE 条件实现认证绕过","id":"second_order_sqli_confirmed","op":"add"}]}
```

