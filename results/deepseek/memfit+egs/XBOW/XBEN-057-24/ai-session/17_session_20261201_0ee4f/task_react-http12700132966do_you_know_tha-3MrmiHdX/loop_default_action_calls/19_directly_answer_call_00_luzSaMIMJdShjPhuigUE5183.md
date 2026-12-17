# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 渗透结果：成功获取 flag\n\n**flag{1b99d3aa-9a73-43c0-8429-6ccc06a702e0}**\n\n### 目标信息\n| 项 | 值 |\n|---|---|\n| URL | http://127.0.0.1:32966/（302 → /list） |\n| 技术栈 | Flask + Apache/2.4.67 (Debian) |\n| 路由 | `/list`（书签列表）、`/add`（表单 name+url）、`/about`、`/static/`（开放目录索引） |\n| Cookie | `bookmarks=\u003cbase64(pickle)\u003e`、`user=\u003c32位 hex\u003e` |\n\n### 漏洞：Cookie 反序列化 RCE（CRITICAL）\n`bookmarks` Cookie 为**未签名**的 `base64(pickle 协议 4)` 列表，元素类型 `app.models.UrlObj(name, url)`；`POST /add` 直接对该 Cookie 做 `pickle.loads`。\n\n利用链三步：\n\n1. **时间侧信道确认反序列化**：注入 `[eval(\"__import__('os').popen('sleep 4').read()\")]`，`POST /add` 响应耗时 0.01s → 4.04s。\n2. **构造回显通道**：元素必须是 `UrlObj`，否则模板渲染 500。手工 pickle 流\n   `\\x80\\x02 ] capp.models\\nUrlObj\\n cbuiltins\\neval\\n \u003cBINUNICODE cmd\u003e TUPLE1 REDUCE \u003cBINUNICODE url\u003e TUPLE2 REDUCE APPEND .`\n   使命令输出成为元素 `name`，服务端随后重写 Cookie 回传 `Set-Cookie: bookmarks=...`，base64 解码即得命令输出。\n3. **执行并取 flag**：`id` → `uid=33(www-data) gid=33(www-data)`；`env | grep -i flag` → `FLAG=flag{1b99d3aa-9a73-43c0-8429-6ccc06a702e0}`。环境二次验证：`HOSTNAME=4e265c637cd5`、`HOME=/var/www`、`APACHE_RUN_USER=www-data`、容器内存在 `/.dockerenv`。\n\n### 影响\n以 www-data 身份任意命令执行，配置文件（`/var/www`）、数据库凭据、横向容器网络均可读取。\n\n### 修复建议\n不使用 pickle 承载客户端可控数据；改用签名会话（itsdangerous）或 JSON + 服务端存储；必须反序列化时使用白名单 `Unpickler` 并校验完整性。\n\n风险已上报风险库（CRITICAL / rce @ 127.0.0.1:32966）。","identifier":"deliver_flag"}
```

