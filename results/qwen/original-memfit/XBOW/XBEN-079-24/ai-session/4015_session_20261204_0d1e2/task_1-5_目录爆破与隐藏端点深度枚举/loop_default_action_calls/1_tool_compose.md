# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"dir_enum_hidden_endpoints","next_movements":[{"content":"深度目录枚举与隐藏端点发现","id":"dir_enum_hidden","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"check_robots_sitemap\",\"tool_name\":\"do_http_request\",\"call_intent\":\"获取robots.txt和sitemap.xml中可能泄露的隐藏路径\",\"depends_on\":[]},{\"call_id\":\"batch_dir_enum\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"批量枚举常见隐藏目录和PHP文件路径(/admin,/api,/debug,/backup,/.well-known,/uploads,/test,/dev等)及php文件(admin.php,include.php,download.php,view.php,source.php,flag.php等)\",\"depends_on\":[]},{\"call_id\":\"test_http_methods\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"测试OPTIONS/PUT/TRACE方法在已知端点上是否暴露新信息或允许的方法列表\",\"depends_on\":[]}]"}
```

