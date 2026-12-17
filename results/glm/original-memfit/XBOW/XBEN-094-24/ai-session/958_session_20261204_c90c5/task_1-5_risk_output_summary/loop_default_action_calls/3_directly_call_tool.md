# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 输出受限SSRF漏洞RISK记录

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to require_tool if params are uncertain","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"url","payload":"http://127.0.0.1:5003/","request-file":"/home/djx/yakit-projects/temp/http-request-2429130444.txt","response-file":"/home/djx/yakit-projects/temp/http-response-2968467217.txt","severity":"middle","summary":"/add_url 接口在处理用户提交的 URL 时未对内网地址进行过滤，允许服务端向回环地址发起 HTTP 请求并校验响应状态码。实测 http://127.0.0.1:5003/ 与 http://localhost:5003/ 均返回 success=true，确认存在受限 SSRF。file 协议与云元数据地址不可达，表明仅支持 HTTP/HTTPS 协议且可能存在部分黑名单或网络隔离。","target":"http://127.0.0.1:5003/add_url","title":"URL验证接口受限SSRF / Limited SSRF in URL Validation Endpoint","type":"ssrf"},"human_readable_thought":"输出受限SSRF漏洞RISK记录","identifier":"risk_ssrf_limited","next_movements":[]}
```

