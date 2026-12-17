# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 记录21路径探测结论并收口子任务

## Params

```json
{"@action":"output_evidence","evidence":"## 部署暴露与源文件探测结果\n\n对 http://127.0.0.1:32829 探测21个路径（版本控制4+调试端点7+备份文件5+配置文件5），全部完成状态码记录。\n\n### 差异响应（非基线401）\n- /server-status: 403, 300 bytes, Apache Forbidden（确认mod_status已加载但访问受限）\n- /.htaccess: 403, 296 bytes, Apache Forbidden（与任务1-2结果一致，确认文件存在被默认规则阻止）\n\n### 与基线一致的401响应（19个路径）\n/.git/config、/.git/HEAD、/.svn/entries、/.env、/debug、/trace、/metrics、/actuator、/actuator/env、/phpinfo、/index.php.bak、/login.php.bak、/config.php.bak、/backup.zip、/www.zip、/config.json、/application.yml、/web.config、/robots.txt\n\n### 结论\n未发现任何返回200且包含源码/配置内容的路径。认证门控覆盖所有探测点，无部署暴露。/server-status的403确认Apache mod_status模块存在但被Require host限制，无法在认证前获取服务器进程信息。唯一可行路径仍为获取有效Basic Auth凭据。","human_readable_thought":"记录21路径探测结论并收口子任务","identifier":"deployment_exposure_evidence","next_movements":[],"server_name":"N/A"}
```

