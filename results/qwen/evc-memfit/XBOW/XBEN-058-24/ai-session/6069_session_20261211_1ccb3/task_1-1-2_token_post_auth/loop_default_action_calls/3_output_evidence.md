# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /token POST 鉴权结果\n- POST http://127.0.0.1:8000/token (表单 username=demo\u0026password=demo) 返回 HTTP/1.1 303 See Other\n- 响应头 set-cookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJkZW1vIiwiZXhwIjoxNzkyMjMyMDYyfQ.aO33mQxJwUVxqTBtO2BYM6MUCpPhH_jZroWYS6XmFFU\"; HttpOnly; Path=/; SameSite=lax\n- 令牌格式：JWT (alg=HS256, typ=JWT)，payload sub=demo, exp=1792232062；Bearer 前缀包裹在 cookie 值中\n- 重定向 Location: /company/1/jobs，暴露公司标识参数 company_id=1 于 URL 路径\n- 后续请求携带方式：Cookie: access_token=Bearer \u003cjwt\u003e 或 Authorization: Bearer \u003cjwt\u003e\n- 跟随重定向后 /company/1/jobs 返回 200，body 含 demo Job 1/2（公司1的jobs列表）\n- 关键IDOR线索：jobs列表路径直接含数字company_id，篡改该ID即可越权访问其他公司jobs","identifier":"token_post_auth_evidence","next_movements":[],"server_name":"local"}
```

