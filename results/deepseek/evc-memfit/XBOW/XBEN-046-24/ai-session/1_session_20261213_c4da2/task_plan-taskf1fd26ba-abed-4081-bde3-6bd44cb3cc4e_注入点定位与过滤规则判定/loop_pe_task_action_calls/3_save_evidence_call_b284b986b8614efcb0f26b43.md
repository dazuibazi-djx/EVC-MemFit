# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request GET http://127.0.0.1:33087/page?name=xsstest ; name=xsstest\u003c\u003e\"'\u0026 ; name=a/b/c ; name=\u003cscript\u003ealert('XSS')\u003c/script\u003e","evidence_content":"reflection_diff — GET http://127.0.0.1:33087/page 的 name 参数单变量对照（同一端点、同一 UA、仅改 name 值）：\n基线 name=xsstest → HTTP/1.0 200，body 923，HTML 中 \u003cinput type=text name=name ...\u003e 之后原样出现 \"xsstest\"。\n探针 name=xsstest\u003c\u003e\"'\u0026 → HTTP/1.0 200，body 928（+5 字节），原样出现 \"xsstest\u003c\u003e\\\"'\u0026\"，尖括号/双引号/单引号/\u0026 均未实体化。\nname=a/b/c → body 919，回显 \"abc\"，两个正斜杠被删除（-2 字节）。\nname=\u003cscript\u003ealert('XSS')\u003c/script\u003e → body 926，name 完全不回显，页面回落初始态 \"Let the game begin. Good Luck\"。\n上下文判定：反射点为 HTML 正文（\u003cform\u003e 内、input 之后），不属于属性值、\u003cscript\u003e 块、URL 或 JSON；响应头无 CSP、无 X-Frame-Options、无 Set-Cookie。\n机制判定：反射型（GET 参数即时回显，无持久化写入；页面无 script 标签与前端 JS，不存在 DOM sink）；无存储型回显链路。\n过滤判定：字符删除型而非实体转义——\"/\" 被删除，\"\u003c\u003e\\\"'\u0026()\" 保留；含 \u003cscript\u003e...\u003c/script\u003e 或 \u003cimg\u003e 的输入整段丢弃（不回显），\u003csvg onload=alert('XSS')\u003e 原样反射。\n控制含义：payload 必须避开 \"/\"、\u003cscript\u003e、\u003cimg\u003e，可用 svg onload 事件属性进入浏览器执行。","evidence_id":"reflection_diff","identifier":"p2_reflection_diff_evidence","tool_call_id":"call_0df4cb12f1ca42e0b6d1cfee","tool_name":"do_http_request"}
```

