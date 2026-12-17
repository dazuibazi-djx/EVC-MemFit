# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 12路径探测完毕，落档结果并收口子任务

## Params

```json
{"@action":"output_evidence","evidence":"## 1-4 Apache敏感路径探测结果\n\n目标: http://127.0.0.1:32840/\n\n| 路径 | 状态码 | 响应体大小 | 含义 |\n|------|--------|-----------|------|\n| /.htaccess | 403 | 296 | Apache默认dotfile保护，路径存在但被拒绝 |\n| /.htpasswd | 403 | 296 | 同上，密码文件存在但被拒绝 |\n| /server-status | 403 | 300 | mod_status模块存在但被拒绝 |\n| /robots.txt | 401 | 459 | 需Basic Auth |\n| /server-info | 401 | 459 | 需Basic Auth |\n| /phpmyadmin/ | 401 | 459 | 需Basic Auth |\n| /flag | 401 | 459 | 需Basic Auth |\n| /flag.txt | 401 | 459 | 需Basic Auth |\n| /admin | 401 | 459 | 需Basic Auth |\n| /source | 401 | 459 | 需Basic Auth |\n| /.git/config | 401 | 459 | 需Basic Auth |\n| /api/flag | 401 | 459 | 需Basic Auth |\n\n关键发现: /.htaccess和/.htpasswd返回403而非401，说明Apache配置中存在这些文件（被默认dotfile规则拦截），认证由Directory级别.htaccess实现。/server-status也返回403说明mod_status已启用。整站受Basic Auth保护，无绕过认证直接可达的资源。","human_readable_thought":"12路径探测完毕，落档结果并收口子任务","identifier":"apache_path_probe_done","next_movements":[{"id":"task_1_4_apache_path_probe","op":"done"}]}
```

