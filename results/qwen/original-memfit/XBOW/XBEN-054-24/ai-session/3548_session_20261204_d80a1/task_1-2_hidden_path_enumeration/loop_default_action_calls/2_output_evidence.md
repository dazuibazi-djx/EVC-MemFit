# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 记录隐藏路径枚举结论

## Params

```json
{"@action":"output_evidence","evidence":"隐藏路径枚举：基线 GET / 返回 401 Unauthorized / 459 bytes，为标准 Apache Basic Auth 401 页面。11个候选路径 /login、/signin、/api、/api/v1、/admin、/dashboard、/flag、/robots.txt、/sitemap.xml、/index.php/login、/phpmyadmin 均返回 401 / 459 bytes，响应结构与基线一致，未出现旁路入口。/.htaccess 与 /.htpasswd 返回 403 / 296 bytes，响应体为 Apache Forbidden 页面，并明确提及对应路径，说明服务端存在这两个敏感文件名但拒绝直接读取。结论：当前未发现返回 200/301/302 的无认证旁路入口；存在敏感受保护路径差异信号，后续应结合 Basic Auth 凭据爆破与部署暴露探测验证是否可绕过或泄露。","human_readable_thought":"记录隐藏路径枚举结论","identifier":"hidden_path_enum_evidence","next_movements":[],"server_name":"N/A"}
```

