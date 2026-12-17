# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"首页 302→/list，Set-Cookie: bookmarks=gARdlC4=（base64 pickle 协议 4 的空 list）、user=\u003c32位hex\u003e；Server Apache/2.4.67 + Powered-By Flask；/add 表单 name+url，/list 渲染书签，/static/ 开放目录索引","refs":["item 241","item 254"]},{"id":"t4","outcome":"resolved","reason":"bookmarks Cookie 确认为 pickle 协议 4 空 list（b'\\x80\\x04]\\x94.'）；且 POST /add 携带该 cookie 时服务端执行反序列化：注入 eval 执行 sleep 4 使响应耗时 4.04s（基线 0.01s），同时返回 500，确认反序列化 RCE 可达但当前无直接回显","refs":["item 284","item 316"]},{"id":"t5","outcome":"resolved","reason":"/about 与 /list 无源码泄露，/static/ 为 Apache 目录索引；路径扫描 /admin /flag /console /.git/HEAD 等均 404，/delete 与 / 重定向到 /list","refs":["item 254","item 316"]}],"current":"t3","update":[{"id":"t2","text":"解析 Cookie 中序列化对象格式：已确认 base64(pickle proto4 list)，/add 反序列化触发 RCE（sleep 时间侧信道 4.04s vs 0.01s），剩余：建立可回显通道（写文件到 static 或返回结构兼容列表使 Set-Cookie 回显）"}]}}
```

