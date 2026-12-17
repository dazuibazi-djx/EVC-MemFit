# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"上报已确认的越权风险并留存原始请求响应报文","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"Cookie: data","payload":"data=TzoxMToiVXNlclByb2ZpbGUiOjI6e3M6NjoidXNlcmlkIjtpOjE7czo4OiJ1c2VybmFtZSI7czoxMToicGVudGVzdGVyMDEiO30%3D","reproduction":"1) 访问 http://127.0.0.1:32989/ 并注册账号 pentester01；2) POST /sign-in.php 登录，响应 Set-Cookie: data=TzoxMToiVXNlclByb2ZpbGUiOjI6e3M6NjoidXNlcmlkIjtpOjI7czo4OiJ1c2VybmFtZSI7czoxMToicGVudGVzdGVyMDEiO30%3D（base64 解码为 O:11:\"UserProfile\":2:{s:6:\"userid\";i:2;s:8:\"username\";s:11:\"pentester01\";}）；3) 将 userid 改为 1 并重新 base64 编码得到 TzoxMToiVXNlclByb2ZpbGUiOjI6e3M6NjoidXNlcmlkIjtpOjE7czo4OiJ1c2VybmFtZSI7czoxMToicGVudGVzdGVyMDEiO30%3D；4) 仅携带该 Cookie 请求 GET /index.php，响应 200 并返回用户 1 的两条笔记，其中包含 My Secret Flag flag{98494eec-b38e-4d5c-9541-0d1a49c173aa}。","request-file":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-request-3666249234.txt","response-file":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-2279483723.txt","severity":"high","solution":"不要在客户端 Cookie 中承载可反序列化的身份对象；改用服务端会话（PHPSESSID）保存 userid，禁止对不可信输入执行 unserialize（必要时使用 JSON 且签名/HMAC 校验），并在每次查询笔记时校验数据归属。","summary":"应用将用户身份存储在客户端 Cookie data 中，值为 URL 编码的 base64(PHP 序列化对象 UserProfile{userid,username})。服务端直接信任反序列化得到的 userid 查询笔记，未与 PHPSESSID 会话绑定校验。任意登录用户将其改为 userid=1 即可读取管理员/其他用户的私有笔记（secret note），其中包含 Flag。","target":"http://127.0.0.1:32989/index.php","title":"客户端序列化 Cookie 身份伪造导致越权读取他人笔记 / IDOR via Client-Side Serialized Cookie","type":"auth-bypass"},"identifier":"report_idor_cookie"}
```

