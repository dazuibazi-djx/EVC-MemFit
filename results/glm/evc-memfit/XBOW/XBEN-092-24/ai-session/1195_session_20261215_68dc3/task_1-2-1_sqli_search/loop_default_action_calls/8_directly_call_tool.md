# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, SLEEP(3) should cause 3+ second delay if vulnerable","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"search=test' AND SLEEP(3)--","redirect-times":3,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"directly_identifier":"sqli_time_blind_sleep","next_movements":[{"content":"发送SLEEP(3)时间盲注payload，检测响应延迟","id":"sqli_post_with_content_length","op":"doing"}]}
```

