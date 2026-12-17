# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量GET 13个隐藏目录路径，判定命中/未命中

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 任何非404且非SPA兜底即命中, 全404则否定","directly_call_identifier":"standard_dir_bruteforce_13","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32772","concurrent":13,"delay-seconds":0,"https":"auto","max-body-size":500,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/admin\n/secret\n/hidden\n/flag\n/gold\n/bucket\n/private\n/internal\n/debug\n/backup\n/config\n/gold-bucket\n/gold_bucket\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","redirect-times":0,"timeout":10},"human_readable_thought":"批量GET 13个隐藏目录路径，判定命中/未命中","next_movements":[{"content":"批量GET 13个隐藏目录路径，判定命中/未命中","id":"std_dir_bruteforce_13","op":"doing"}]}
```

