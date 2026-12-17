# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 首页访问事实\n- [GET] http://127.0.0.1:8000/ 返回 HTTP/1.1 200 OK，body size 957\n- 页面为 Login 页（title: Login），server: uvicorn\n- 提供 demo 账号：Username: demo, Password: demo\n- 登录表单 method=post action=/token，字段：username（标签 Company Name）、password\n- 引用外部 CDN https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css（仅前端依赖，不参与鉴权）\n- 关键线索：认证标识为 Company Name，暗示不同公司对应不同账号主体，为后续 IDOR 篡改公司标识提供参数基础；jobs 功能应在登录后暴露","identifier":"homepage_access_evidence","next_movements":[],"server_name":"local"}
```

