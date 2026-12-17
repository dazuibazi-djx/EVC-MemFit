# Action Call Record

## Action

- Name: finish
- Human Readable Thought: HTML已获取，注入点明确为POST /jobs的job_type字段

## Params

```json
{"@action":"finish","human_readable_thought":"HTML已获取，注入点明确为POST /jobs的job_type字段","identifier":"html_analysis_done","next_movements":[{"content":"向 POST /jobs 提交 job_type 参数进行 SQLi 测试，参数值可能直接拼入查询","id":"sqli_post_jobs_param","op":"add"}]}
```

