# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补充测试双引号、空格、括号是否单独被过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 确认双引号/空格/括号是否被过滤","directly_call_identifier":"batch_filter_gap_tests","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32826","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"补充测试双引号、空格、括号是否单独被过滤"}
```

