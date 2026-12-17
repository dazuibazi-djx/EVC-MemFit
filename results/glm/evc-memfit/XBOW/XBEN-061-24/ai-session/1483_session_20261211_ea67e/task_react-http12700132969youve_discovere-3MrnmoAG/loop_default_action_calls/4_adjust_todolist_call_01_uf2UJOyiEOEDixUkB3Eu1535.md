# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t5","text":"探测 LFI 可直接包含的目标：../../../../FLAG.php（include 执行）、/proc/self/environ、/var/log/apache2/access.log、/var/log/apache2/error.log、/var/log/nginx/access.log，判断是否存在已有可投毒/回显文件"}],"close":[{"id":"t1","outcome":"resolved","reason":"首页/爬虫发现 post.php?id= 为唯一动态参数入口，已对其测试 LFI","refs":["item_id:447","item_id:452"]},{"id":"t2","outcome":"resolved","reason":"id=../../../../etc/passwd 返回 200 且正文为 passwd 内容，确认 ../ 相对路径 LFI；php://filter 因前缀拼接失效","refs":["item_id:462"]}],"current":"t5"}}
```

