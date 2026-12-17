# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结论\n\n**flag：`flag{f2415bf1-1c95-46bd-88fb-14762c7808fa}`**\n\n获取方式：未认证直接请求静态资源接口 `/resource?filename=flag`。\n\n## 关键过程\n\n| 步骤 | 请求 | 结果 |\n|---|---|---|\n| 首页基线 | `GET /` | 302 → `/login`，200 登录页，`Server: Apache/2.4.67 (Debian)`，后端为 Flask/Werkzeug；页面通过 `/resource?filename=css/bootstrap.min.css` 加载资源 |\n| 入口基线 | `GET /resource?filename=css/bootstrap.min.css` | 200，220780 字节 CSS，确认 `/resource` 不校验会话 |\n| 目录穿越尝试 | `filename=../../etc/passwd`、`..%2f`、`....//`、`%252e` 双重编码、`/etc/passwd` | 全部 404，未取得跨目录读取 |\n| **命中 flag** | `GET /resource?filename=flag` | **200，`Content-Length: 42`，正文 `flag{f2415bf1-1c95-46bd-88fb-14762c7808fa}`** |\n| 对照排除 | `filename=flag.txt` | 404，排除通配/缓存响应，确认为按真实文件名读取 |\n\n## 漏洞\n\n- 类型：未授权文件读取 / 敏感信息泄露（`/resource?filename=`，参数 `filename`）\n- 影响：无需登录即可枚举并读取服务端静态目录下的文件，flag 文件即位于该目录\n- 建议：为 `/resource` 增加登录态与授权校验，并用白名单或规范化后的目录前缀校验限制可读文件\n\n已通过 `cybersecurity-risk` 上报（HIGH，unauth-access），原始请求/响应报文已作为证据写入风险库。","identifier":"deliver_flag_result"}
```

