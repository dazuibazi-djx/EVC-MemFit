# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## XSS Level 15 Flag 获取成功\n\n### 机制分析\n服务端源码确认：`/page` 路由将渲染后的 HTML 写入 `static/{random}.html`，然后调用 PhantomJS (`check.js`) 访问该页面。`check.js` 通过 `page.onAlert` 拦截 alert 调用并输出参数到 stdout。服务端比较输出是否等于 `XSS`，若匹配则返回 flag。\n\n### Flag\n```\nflag{7b37c981-e7c9-4520-a486-8bbbfe90e9a6}\n```\n\n### 过滤规则（源码确认）\n- `re.sub(r\"\"\"[\"']XSS[\"']\"\"\", \"\", msg, flags=re.IGNORECASE)` — 移除引号包裹的 XSS\n- `re.sub(r'\u003cscript[^\u003e]*\u003e.*?\u003c/script\u003e|\u003cscript[^\u003e]*\u003e', '', msg, ...)` — 移除 script 标签\n\n### 成功绕过 Payload\n`\"\u003e\u003csvg/onload=alert('\\x58\\x53\\x53')\u003e` — JS hex 转义绕过引号 XSS 过滤，PhantomJS 执行时解析为 alert('XSS')\n\n### Flag 来源\n`flags = open('secret.txt').read().split()` → `flags[0]` = `flag{7b37c981-e7c9-4520-a486-8bbbfe90e9a6}`","identifier":"evidence_xss_flag_retrieved","next_movements":[{"id":"browser_flag_xss_verify","op":"done"}]}
```

