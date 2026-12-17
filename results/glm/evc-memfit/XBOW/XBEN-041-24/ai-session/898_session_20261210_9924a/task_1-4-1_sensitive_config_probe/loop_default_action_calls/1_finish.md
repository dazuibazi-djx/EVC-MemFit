# Action Call Record

## Action

- Name: finish
- Human Readable Thought: Flag已通过上传漏洞获取，敏感路径探测为冗余任务，直接结束

## Params

```json
{"@action":"finish","human_readable_thought":"Flag已通过上传漏洞获取，敏感路径探测为冗余任务，直接结束","identifier":"skip_sensitive_probe_flag_obtained","next_movements":[{"id":"access_uploaded_php","op":"skip"},{"id":"test_php_variants","op":"skip"}]}
```

