# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, grep flag模式覆盖所有已发现URL","directly_call_identifier":"flag_grep_all_urls","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32848","concurrent":5,"keyword":"flag","method":"GET","timeout":10},"identifier":"flag_grep_all_urls","next_movements":[{"content":"批量请求所有已发现URL并grep flag模式提取flag","id":"flag_extract_http","op":"add"},{"content":"用use_browser检查页面cookie与localStorage中的flag","id":"flag_extract_storage","op":"add"},{"id":"flag_extract_http","op":"doing"}],"server_name":""}
```

