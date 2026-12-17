# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, record broken auth backend finding","directly_call_identifier":"auth_backend_500_misconfig","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"对照实验：\n- 无 Authorization 头 → 401 Unauthorized (459B)\n- Authorization: Bearer test → 401 Unauthorized (459B) [非 Basic scheme 被忽略，回退到未认证行为]\n- Authorization: Basic YWRtaW46YWRtaW4= → 500 Internal Server Error (610B)\n- Authorization: Basic (空值) → 500 Internal Server Error\n- Authorization: Basic !!!!notbase64!!! → 500 Internal Server Error\n- Authorization: Basic Ogo= (colon only) → 500 Internal Server Error\n- Authorization: Basic + 500字符超长值 → 500 Internal Server Error\n- Authorization:BasicYWRtaW46YWRtaW4= (无空格) → 401 [Apache 不识别为有效 scheme]\n\n结论：任何被 Apache 解析为 Basic scheme 的输入均触发 500，证明 AuthUserFile 或 AuthGroupFile 指向不存在的文件。500 响应体为标准 Apache 错误页（webmaster@localhost），无堆栈信息泄露。","parameter":"Authorization header (Basic scheme)","payload":"Authorization: Basic YWRtaW46YWRtaW4=","severity":"high","summary":"Apache mod_auth_basic 配置的 AuthUserFile 指向的文件不存在或格式损坏，导致服务器收到任何 Authorization: Basic 头部时均返回 HTTP 500 Internal Server Error 而非正常的 401/200 响应。这意味着认证机制在实质上完全失效：合法用户无法通过认证（所有凭据均崩溃），同时该错误本身构成拒绝服务向量（任何客户端均可触发）。从攻击者角度，500 响应暴露了后端配置错误的具体存在，结合 /icons/ Alias 绕过可确认认证门控并非设计完备。","target":"http://127.0.0.1:32829/","title":"Apache Basic Auth 后端配置异常导致认证完全失效 / Basic Auth Backend Broken (500 on All Credentials)","type":"auth-bypass"},"next_movements":[{"content":"已记录 /icons/ Alias 绕过 Basic Auth 风险","id":"risk_icons_bypass","op":"done"},{"content":"记录 Basic Auth 后端 500 配置异常风险","id":"risk_auth_backend_500","op":"add"},{"content":"记录 /server-status 与 .htaccess 存在性信息泄露","id":"risk_server_status_info","op":"add"}]}
```

