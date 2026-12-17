# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 结构化记录","directly_call_identifier":"risk_static_resource_call","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"path / static","payload":"GET /static/css/bootstrap.min.css","severity":"info","summary":"对 FACTS 中爬虫发现的 / (GET -\u003e 200/302)、/login (200)、/static/css/bootstrap.min.css (200, Bootstrap v5.3.0-alpha1, 220780 bytes) 直接请求验证，均正常可达且无敏感信息泄露；路径遍历 /static/../etc/passwd、app.py、config.py、.env、proc/self/environ 等探测均 404。该对象无安全漏洞，作为否定结论记录覆盖 FACTS 静态资源对象。","target":"http://127.0.0.1:32854/","title":"根路径与静态资源可达性否定结论 / Root \u0026 Static Resource Reachability (No Leak)","type":"info-exposure"},"identifier":"risk_static_resource_call","next_movements":[{"id":"risk_static_resource","op":"done"},{"id":"risk_port_scan_anomaly","op":"doing"}],"server_name":""}
```

