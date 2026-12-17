# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 批量探测8个敏感文件路径

## Params

```json
{"@action":"require_tool","human_readable_thought":"批量探测8个敏感文件路径","identifier":"require_batch_http_probe","next_movements":[{"content":"批量请求 /robots.txt、/.git/HEAD、/.env、/sitemap.xml、/index.php.bak、/sign-in.php.swp、/backup.sql、/www.zip 并记录状态码","id":"probe_sensitive_files","op":"add"}],"tool_require_payload":"batch_do_http_request"}
```

