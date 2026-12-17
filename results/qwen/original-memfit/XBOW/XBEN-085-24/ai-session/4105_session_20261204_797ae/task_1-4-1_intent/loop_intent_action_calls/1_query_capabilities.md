# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"backup_leak_scan","intent_summary":"批量探测备份文件与源码泄露路径","questions":["是否存在 .bak / .swp / .env / .git 等敏感文件泄露？","flag.php 或 config.php 是否可公开访问？"],"recommended_capabilities":["batch_do_http_request"],"search_query":"批量HTTP请求 batch HTTP request 路径枚举 path enumeration 备份文件 backup file 源码泄露 source leak","tags":["web-security","path-enumeration","information-disclosure"]}
```

