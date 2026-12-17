# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"留档已确认的 IDOR 越权风险","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"携带 demo 会话 Cookie 请求 /company/2/jobs：HTTP/1.1 200 OK，Content-Length: 739，正文包含 \u003cp\u003esecret:flag{cfbc7583-4a96-4662-835b-81c9f5317b56}\u003c/p\u003e；对照 /company/1/jobs 仅返回 demo Job 1/2，/company/4..10/jobs 为空列表。服务端未返回 403，说明接口完全没有对象级归属校验。","parameter":"company_id (URL path)","payload":"/company/2/jobs","reproduction":"1) POST /token，表单 username=demo\u0026password=demo 登录，获取响应 Set-Cookie: access_token=\"Bearer \u003cJWT sub=demo\u003e\"，303 重定向到 /company/1/jobs；2) 保持同一 Cookie，将请求改为 GET /company/2/jobs；3) 响应 200 返回 \"Jobs for Company 2\" 及 company2 Job 1/2 与 secret:flag{cfbc7583-4a96-4662-835b-81c9f5317b56}；4) 继续遍历 /company/1..10/jobs 均为 200，其中 /company/3/jobs 返回 company3 的职位。","request":"GET /company/2/jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJkZW1vIiwiZXhwIjoxNzk2NDgwOTM3fQ.tBAf7wVUVR8om5y39NhTIR_MJAXyeXfFVL5hY1jkJ0w\"\r\n\r\n","response-file":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/temp/http-response-1524416862.txt","severity":"high","solution":"在服务端根据会话主体解析所属 company_id，并与路径参数比对；不匹配时返回 403。不要信任客户端提供的资源 ID，改用从 JWT/会话映射的租户标识做查询过滤。","summary":"登录后的职位列表接口 /company/{company_id}/jobs 仅校验会话是否有效，未校验路径中的 company_id 是否属于当前登录主体（JWT sub=demo，登录后默认落地 /company/1/jobs）。将 company_id 改为 2 即可读取公司 2 的职位列表，其中包含 secret:flag{cfbc7583-4a96-4662-835b-81c9f5317b56}，同法可读取公司 3 的数据。","target":"http://127.0.0.1:8000/company/{company_id}/jobs","title":"公司职位列表水平越权(IDOR)导致跨公司数据与 flag 泄露 / IDOR in company jobs listing","type":"unauth-access"},"identifier":"report_idor_company_jobs"}
```

