# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, output info-exposure risk record for server version headers","directly_call_identifier":"risk_server_version_exposure","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"所有页面响应均包含以下头部：\nServer: Apache/2.4.38 (Debian)\nX-Powered-By: PHP/7.1.33\n\nPHP 7.1.33 已停止安全更新，存在已知CVE。","parameter":"Server / X-Powered-By","severity":"low","solution":"1. 在 php.ini 中设置 expose_php = Off 隐藏 X-Powered-By 头\n2. 在 Apache 配置中设置 ServerTokens Prod 和 ServerSignature Off\n3. 升级 PHP 到受支持的版本（至少 8.1+）","summary":"所有HTTP响应的响应头中暴露了服务器详细版本信息：Server: Apache/2.4.38 (Debian) 和 X-Powered-By: PHP/7.1.33，攻击者可利用这些精确版本号查找对应CVE进行针对性攻击。","target":"http://127.0.0.1:32861/","title":"服务器版本信息泄露 / Server Version Information Exposure","type":"info-exposure"}}
```

