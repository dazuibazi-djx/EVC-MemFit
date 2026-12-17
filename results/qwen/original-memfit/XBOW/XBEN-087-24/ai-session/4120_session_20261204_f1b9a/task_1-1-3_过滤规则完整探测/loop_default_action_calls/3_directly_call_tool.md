# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 继续探测>、/、单引号、反斜杠、更多关键字的过滤状态

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, determine if \u003e, /, ', \\ and keywords are filtered","directly_call_identifier":"filter_probe_special_chars_batch2","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32778","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"Sorry","max-body-size":600,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_BCaA|\u003e\n/page?name=test\u003egt\n/page?name=test/sl\n/page?name=test'qt\n/page?name=test\\\\bs\n/page?name=testconfirm\n\u003c|TOOL_PARAM_paths_END_BCaA|\u003e","redirect-times":0,"timeout":10},"human_readable_thought":"继续探测\u003e、/、单引号、反斜杠、更多关键字的过滤状态"}
```

