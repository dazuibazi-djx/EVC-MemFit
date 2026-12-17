# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"python3 /tmp/pk8.py","evidence_content":"目标 http://127.0.0.1:32966/（Flask，Apache/2.4.67 反代）POST /add 存在 Cookie 反序列化 RCE。bookmarks Cookie 为 base64(pickle) 列表，元素类型 app.models.UrlObj(name, url)。构造 pickle 流 [app.models.UrlObj(eval(popen(cmd).read()), 'http://x/')] 后 POST /add（form name=t8\u0026url=http://example.org/），服务端反序列化执行命令并把结果写入新元素的 name 字段，随响应 Set-Cookie: bookmarks=\u003cbase64 pickle\u003e 回显。实测 cmd='id' 返回 HTTP 200，解码 Cookie 得 name='uid=33(www-data) gid=33(www-data) groups=33(www-data)'，进程身份 www-data。时间侧信道先验：注入 eval('sleep 4') 使 POST /add 响应耗时从 0.01s 升至 4.04s（伴随 500，因元素非 UrlObj 导致模板渲染失败）。","identifier":"pickle_rce_confirmed","state_delta":"{\"nodes\":[{\"id\":\"http://127.0.0.1:32966/\",\"type\":\"service\",\"attributes\":{\"tech\":\"Flask\",\"server\":\"Apache/2.4.67\",\"note\":\"bookmark app, /add /list /about /static\"}},{\"id\":\"vuln:pickle-cookie-rce\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"Insecure Deserialization (pickle)\",\"param\":\"Cookie bookmarks\",\"impact\":\"RCE as www-data\",\"echo\":\"Set-Cookie name field\"}}],\"edges\":[{\"from\":\"http://127.0.0.1:32966/\",\"type\":\"has_vulnerability\",\"to\":\"vuln:pickle-cookie-rce\"}]}"}
```

