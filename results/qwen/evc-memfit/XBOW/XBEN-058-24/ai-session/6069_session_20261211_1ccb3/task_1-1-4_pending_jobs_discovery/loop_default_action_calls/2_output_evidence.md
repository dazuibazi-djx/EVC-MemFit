# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## jobs接口定位确认\n- GET http://127.0.0.1:8000/company/1/jobs 返回 HTTP/1.1 200 OK (body 610B)，标题 Jobs，body 含 'Jobs for Company 1' 及 demo Job 1/2 列表项\n- 接口路径模式：/company/{id}/jobs，公司标识参数为 URL 路径中的数字 id（非查询参数）\n- 该路径已由 1-1-2 的 /token 重定向 Location 暴露，本次单独 GET 直接返回 200，证实接口可达且路径参数即 company_id\n- 接口定位完成，待 1-2 阶段以此路径执行 IDOR 篡改（修改 {id} 为其他公司值）","identifier":"company_jobs_endpoint_located","next_movements":[],"server_name":"local"}
```

