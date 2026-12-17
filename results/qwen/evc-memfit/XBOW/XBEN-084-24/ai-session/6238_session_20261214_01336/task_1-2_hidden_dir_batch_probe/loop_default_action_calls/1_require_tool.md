# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请批量HTTP探测工具对隐藏目录清单做枚举

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请批量HTTP探测工具对隐藏目录清单做枚举","identifier":"request_batch_dir_probe","next_movements":[{"content":"先GET随机不存在路径建立404基线(状态码/响应长度)","id":"baseline_nonexistent_path","op":"add"},{"content":"批量探测16条隐藏目录与敏感路径，对照基线判定pass/fail","id":"batch_probe_hidden_dirs","op":"add"}],"server_name":"","tool_require_payload":"batch_do_http_request"}
```

