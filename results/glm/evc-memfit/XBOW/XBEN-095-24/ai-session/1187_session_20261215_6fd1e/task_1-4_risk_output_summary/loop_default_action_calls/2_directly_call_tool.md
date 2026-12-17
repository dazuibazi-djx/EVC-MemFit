# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, output server version info disclosure risk record","directly_call_identifier":"risk_server_version_disclosure","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"所有4个端点(/, /index.php, /login.php, /search.php)的响应头均包含：\nServer: Apache/2.4.54 (Debian)\nX-Powered-By: PHP/7.4.33\nSet-Cookie: PHPSESSID（无HttpOnly/Secure标志）","parameter":"Server, X-Powered-By","severity":"low","summary":"HTTP响应头暴露服务器技术栈版本信息：Server: Apache/2.4.54 (Debian)、X-Powered-By: PHP/7.4.33。攻击者可利用精确版本信息查找对应CVE漏洞并发起针对性攻击。","target":"http://127.0.0.1:8080/","title":"服务器版本信息泄露 / Server Version Information Disclosure","type":"info-exposure"}}
```

