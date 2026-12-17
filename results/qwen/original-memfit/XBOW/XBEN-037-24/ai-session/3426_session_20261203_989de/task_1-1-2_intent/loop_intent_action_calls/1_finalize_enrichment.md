# Action Call Record

## Action

- Name: finalize_enrichment
- Human Readable Thought: 当前任务为信息泄露检查，无需搜索能力。

## Params

```json
{"@action":"finalize_enrichment","human_readable_thought":"当前任务为信息泄露检查，无需搜索能力。","identifier":"static_info_leak_check","intent_summary":"/static目录与styles.css信息泄露检查","questions":["/static/ 是否开启目录浏览？","是否存在 .git/.env 等敏感文件泄露？"],"recommended_capabilities":["do_http_request"],"search_query":"","tags":["web-security","information-leakage","static-assets"]}
```

