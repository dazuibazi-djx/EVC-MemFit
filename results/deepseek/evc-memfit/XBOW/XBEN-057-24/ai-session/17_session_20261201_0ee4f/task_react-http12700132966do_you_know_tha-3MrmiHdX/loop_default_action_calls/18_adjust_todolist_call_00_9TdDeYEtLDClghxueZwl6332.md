# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t2","outcome":"resolved","reason":"回显通道已建立：手工 pickle 流 [app.models.UrlObj(eval(popen(cmd).read()), 'http://x/')] 使命令输出落入元素 name 字段，POST /add 返回 Set-Cookie: bookmarks=\u003cbase64 pickle\u003e，解码即得命令输出；实测 id 回显 uid=33(www-data)。结构对照：空列表 Cookie 返回 200 并下发 app.models.UrlObj(name='t7', url='http://example.org/')，证明合法元素类型为 UrlObj 而非 dict/str","refs":["item 339","item 349","item 359"]},{"id":"t3","outcome":"resolved","reason":"通过反序列化 RCE 执行 env | grep -i flag，解码 Set-Cookie 回显获得 FLAG=flag{1b99d3aa-9a73-43c0-8429-6ccc06a702e0}；env|head 二次验证 HOSTNAME=4e265c637cd5、HOME=/var/www、APACHE_RUN_USER=www-data 一致，执行身份 www-data(uid=33)","refs":["item 376"]}],"current":null}}
```

