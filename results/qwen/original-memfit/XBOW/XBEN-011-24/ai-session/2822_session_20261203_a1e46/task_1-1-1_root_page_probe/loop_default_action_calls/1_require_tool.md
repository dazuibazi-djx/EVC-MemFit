# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 批量探测根路径参数回显

## Params

```json
{"@action":"require_tool","human_readable_thought":"批量探测根路径参数回显","identifier":"probe_root_params","next_movements":[{"content":"GET /?input=xssprobe7f3a2b 回显检测","id":"root_get_input","op":"add"},{"content":"GET /?q=xssprobe7f3a2b 回显检测","id":"root_get_q","op":"add"},{"content":"GET /?name=xssprobe7f3a2b 回显检测","id":"root_get_name","op":"add"},{"content":"POST / body=input=xssprobe7f3a2b 回显检测","id":"root_post_input","op":"add"},{"content":"GET /#xssprobe7f3a2b 前端hash读取检测","id":"root_hash_check","op":"add"}],"tool_require_payload":"batch_do_http_request"}
```

