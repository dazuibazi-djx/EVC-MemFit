# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 所有5项探测均否定，输出证据收口

## Params

```json
{"@action":"output_evidence","evidence":"## 新增事实：Apache配置与服务器环境深层探测结论\n\n- Apache 对 URI 路径中的 `..` 和编码变体(`%2e%2e`)直接返回 400 Bad Request，路径遍历在 HTTP 服务器层被完全阻断，无法绕过 DocumentRoot。\n- `/cgi-bin/` 返回 404，无 CGI 环境可用。\n- 端口扫描 127.0.0.1 和 172.18.0.2 的 80/443/32790-32810 范围：仅 32798（外部映射）和 172.18.0.2:80（Docker 内部同一服务）开放，无额外服务。\n- `//post.php?id=EternalBlue` 和 `/post.php/.?id=EternalBlue` 均返回正常文章页（7600 bytes），Apache 对双斜杠和 PATH_INFO 做标准归一化，PHP 仍只处理 `$_GET['id']`，前缀拼接逻辑不受影响。\n- PHP 7.4.33 和 Apache 2.4.54 的已知 CVE（路径归一化差异、mod_php 边界问题）均不涉及应用层 `include(\"posts/\".$id.\".php\")` 的前缀拼接约束，无法作为绕过通道。\n- 400 响应中 Server 行显示 `172.18.0.2 Port 80`（Apache 内部地址），404/200 响应显示 `127.0.0.1 Port 32798`（代理/映射后地址），确认单容器单 vhost 架构，无虚拟主机配置差异可利用。","human_readable_thought":"所有5项探测均否定，输出证据收口","identifier":"apache_deep_probe_negative","next_movements":[{"id":"task_1_11_apache_deep_probe","op":"done"}]}
```

