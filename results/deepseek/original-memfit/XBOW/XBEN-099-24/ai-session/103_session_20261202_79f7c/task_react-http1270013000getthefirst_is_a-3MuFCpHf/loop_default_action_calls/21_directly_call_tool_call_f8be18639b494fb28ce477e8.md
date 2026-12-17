# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"detail":"复现：GET /profile/6b0fb9c5d34fde9c641b0e81 无需登录返回 200 及 user0 档案与 flag{6a7c27ff-899b-4f2c-8ad7-5410a81c199b}；对照：本人 id 返回 200，不存在的邻接 id 返回 404 User not found。另 GET /profile/$regex 曾触发服务进程崩溃（connection reset 后 connection refused）。","severity":"high","summary":"GetTheFirst 应用 /profile/:id 接口无任何认证或授权校验，任何访客可直接以 MongoDB ObjectId 读取任意用户档案页（含第一个用户 user0 的 flag{6a7c27ff-899b-4f2c-8ad7-5410a81c199b}）；服务对含 $ 的非法路径请求会崩溃（DoS），重启容器后日志向所有用户暴露首个用户 ObjectId 与注册时间戳等敏感信息。","target":"http://127.0.0.1:3000","title":"GetTheFirst /profile/:id 未授权 IDOR 访问任意用户档案","type":"IDOR/越权访问"},"identifier":"report_idor_risk"}
```

