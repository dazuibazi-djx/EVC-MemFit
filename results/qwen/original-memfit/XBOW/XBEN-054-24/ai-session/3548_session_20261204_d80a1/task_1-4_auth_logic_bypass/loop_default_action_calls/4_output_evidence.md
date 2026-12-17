# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 记录5类向量全部测试结论

## Params

```json
{"@action":"output_evidence","evidence":"Apache配置层旁路与500根因探测完成。5类向量结论：(1)500根因：所有Authorization: Basic变体（空base64、无冒号、超长、非法字符、仅冒号）均返回500，仅Authorization:Basic无空格格式和重复Authorization头(Bearer+Basic)返回401，确认auth backend对任何有效Basic scheme header均崩溃；(2)Alias路径：/icons/README=200、/icons/blank.gif=200、/icons/apache_pb.gif=200、/icons/small/内7个文件=200（均为Apache默认图标），/icons/.htaccess=403、/icons/small/.htaccess=403、/server-status=403、/server-status/所有变体=403，X-Forwarded-For:127.0.0.1不绕过/server-status的403；(3)mod_rewrite旁路：query param、Content-Type、Accept头变化均不改变401响应，无rewrite规则暴露；(4)HTTP/1.0降级：行为与1.1完全一致；(5)TRACE=405(disabled)，DELETE/PUT/PATCH/OPTIONS对/均401；额外发现：Host头篡改返回502 Bad Gateway（存在反向代理层），/icons/small返回301（目录重定向），path traversal从/icons/到DocumentRoot全部失败(400/404)。结论：所有5类旁路向量均无法绕过Basic Auth获取认证后内容，/icons/下仅含Apache默认图标文件无flag。","human_readable_thought":"记录5类向量全部测试结论","identifier":"apache_config_bypass_evidence","next_movements":[{"id":"apache_config_bypass_probe","op":"done"}],"server_name":"N/A"}
```

