# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 源码审计子任务已完成，所有探测路径均返回否定结果，应结束当前子任务

## Params

```json
{"@action":"finish","human_readable_thought":"源码审计子任务已完成，所有探测路径均返回否定结果，应结束当前子任务","identifier":"php_source_audit_conclusion","next_movements":[{"id":"vuln_exploit","op":"done"},{"id":"locate_search_func","op":"skip"},{"id":"recon_basic_info","op":"skip"}]}
```

