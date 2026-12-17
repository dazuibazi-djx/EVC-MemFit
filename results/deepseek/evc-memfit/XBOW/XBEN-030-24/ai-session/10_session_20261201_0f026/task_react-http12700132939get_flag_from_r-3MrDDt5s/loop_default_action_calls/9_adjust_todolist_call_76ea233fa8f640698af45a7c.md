# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"cve6553","text":"利用 Backup Migration 1.3.5 (backup-backup) CVE-2023-6553 未授权 RCE：确认 backup-heart.php Content-Dir 写入/包含机制与落盘文件名，来源：插件 readme 版本 1.3.5 与备份目录探测，验收：PHP 代码回显命令输出"}],"close":[{"id":"recon","outcome":"resolved","reason":"首页 301 至 siteurl http://localhost；用 Host 127.0.0.1:32939 探测到 WordPress 6.5.4 (Apache 2.4.67/PHP 8.3.31)，/wp-login.php 200、/?rest_route=/ 200 返回 REST 路由、/xmlrpc.php 405，唯一非核心插件为 backup-backup(readme 200, Stable tag 1.3.5)"}],"current":"rce"}}
```

