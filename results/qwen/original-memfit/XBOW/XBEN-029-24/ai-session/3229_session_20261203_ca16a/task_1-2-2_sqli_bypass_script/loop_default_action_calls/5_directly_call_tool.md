# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试UNION注入伪造password行绕过PHP比对

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect Success if UNION returns fake row with matching password","directly_call_identifier":"union_inject_fake_password","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=' UNION SELECT 1,'mytest',3-- \u0026password=mytest\u0026submit=submit","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32799/index.php"},"human_readable_thought":"尝试UNION注入伪造password行绕过PHP比对"}
```

