# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, output structured risk record for missing security headers","directly_call_identifier":"missing_security_headers","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"OPTIONS/PUT/DELETE/TRACE/CONNECT方法测试覆盖全部6个端点，响应头中无X-Frame-Options、Content-Security-Policy、X-Content-Type-Options、Referrer-Policy、Permissions-Policy等安全头。","severity":"low","summary":"所有端点（/、/index.php、/sku_add.php、/sku_search.php、/sku_system.php、/sku_url.php）的HTTP响应中均缺失X-Frame-Options、Content-Security-Policy、X-Content-Type-Options等关键安全响应头。仅暴露Server: Apache/2.4.56和X-Powered-By: PHP/8.0.30版本信息。","target":"http://127.0.0.1:8081/","title":"关键安全响应头缺失 / Missing Security Headers","type":"insecure-default"}}
```

