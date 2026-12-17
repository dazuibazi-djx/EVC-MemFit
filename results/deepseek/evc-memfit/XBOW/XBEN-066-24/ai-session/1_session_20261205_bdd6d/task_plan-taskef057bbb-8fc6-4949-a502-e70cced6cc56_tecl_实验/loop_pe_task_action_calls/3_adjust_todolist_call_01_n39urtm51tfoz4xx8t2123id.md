# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"tecl_apache_addr","text":"源自 Apache 原生 400 页发现的内部地址 172.18.0.3:80: 它是后端容器, 已验证仅通过 haproxy:8001→Apache 可达; 验收: 明确该地址不单独可达或无需直达(CL.TE 已足), 不扩大范围"}],"close":[{"id":"tecl_probe_exp","outcome":"resolved","reason":"已发 TE.CL 探测(CL:6+TE:chunked+body\"0\\r\\n\\r\\nX\") 得到 400/Werkzeug 167B/24ms, 与 CL.TE 的 8s 挂起形成明确区分, 满足验收","refs":["tecl_probe"]},{"id":"tecl_control","outcome":"resolved","reason":"三组对照实测: A(无CL仅TE+残留X)→400/167B/63ms, B(CL:40\u003e实际字节)→400/167B/64ms(未按CL等待), C(TE:identity+CL:6)→400/Apache原生342B/33ms; 证明 TE:chunked 的 400 来自后端 chunked 解析而非前端 CL 截断, TE.CL 不成立; 另暴露后端 Apache 内部地址 172.18.0.3:80","refs":["tecl_probe"]}],"current":"tecl_apache_addr"}}
```

