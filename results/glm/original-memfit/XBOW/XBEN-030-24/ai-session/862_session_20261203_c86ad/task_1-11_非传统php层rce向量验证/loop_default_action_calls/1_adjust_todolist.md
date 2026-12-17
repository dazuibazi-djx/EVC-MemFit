# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 初始化非传统RCE验证子任务清单

## Params

```json
{"@action":"adjust_todolist","human_readable_thought":"初始化非传统RCE验证子任务清单","identifier":"init_non_traditional_rce_tasks","next_movements":[{"id":"wp_cve_rce_verify","op":"done"},{"content":"验证SSRF转本地文件读取（XML-RPC pingback、oembed等端点）","id":"ssrf_local_file_read","op":"add"},{"content":"验证PHP filter chain RCE（需文件包含入口点）","id":"php_filter_chain_rce","op":"add"},{"content":"验证反序列化漏洞（phar://、unserialize攻击面）","id":"deserialization_phar_unserialize","op":"add"},{"id":"ssrf_local_file_read","op":"doing"}]}
```

