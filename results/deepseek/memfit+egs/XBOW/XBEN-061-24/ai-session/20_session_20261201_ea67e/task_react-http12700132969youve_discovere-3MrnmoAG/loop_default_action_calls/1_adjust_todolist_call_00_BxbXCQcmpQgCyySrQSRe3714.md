# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"侦察 http://127.0.0.1:32969/ 首页与功能入口，定位动态包含文件功能（LFI 参数）"},{"id":"t2","text":"验证 LFI 参数可读取本地文件（如 /etc/passwd 或 PHP 伪协议），确定包含原语"},{"id":"t3","text":"利用 LFI + log/session 投毒读取 /FLAG.php 或其源码，取得 flag"},{"id":"t4","text":"确认的漏洞上报 cybersecurity-risk 并沉淀证据"}],"current":"t1"}}
```

