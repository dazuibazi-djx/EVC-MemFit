# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 调用爬虫工具对疑似公司后台路由并发扫描，以锁定真实的资料更新与配置接口。

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"simple_crawler","directly_call_tool_params":{"https-fallback":true,"max-depth":1,"urls":"http://127.0.0.1:32790/company/1/profile, http://127.0.0.1:32790/company/1/settings, http://127.0.0.1:32790/company/1/account, http://127.0.0.1:32790/company/1/dashboard, http://127.0.0.1:32790/company/1/admin, http://127.0.0.1:32790/company/1/update, http://127.0.0.1:32790/company/1/edit, http://127.0.0.1:32790/company/1/console"},"human_readable_thought":"调用爬虫工具对疑似公司后台路由并发扫描，以锁定真实的资料更新与配置接口。","identifier":"concurrent_probe_company_backend_routes","server_name":"127.0.0.1:32790"}
```

