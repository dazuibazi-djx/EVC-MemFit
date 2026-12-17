# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: file:// SSRF读取app.py源码，FLAG已获取

## Params

```json
{"@action":"output_evidence","evidence":"## SSRF file:// 协议读取源码获取Flag\n\n**主体**: POST /convert, url=file:///proc/self/cwd/app.py\n**动作**: 通过 /convert 端点的 SSRF 向量使用 file:// 协议读取 Flask 应用源码\n**观测**: 返回 200 OK，响应体包含完整 app.py 源码。源码中确认:\n- `FLAG = \"flag{cbf59a8d-b5f1-4a8e-8286-0c249b14d682}\"`\n- `/admin` 路由使用 `request.remote_addr != '127.0.0.1'` 判定，不经过 ProxyFix，因此 HTTP 头伪造无效\n- 应用实际监听 `port=80`（Docker 映射到外部 32803），容器内 remote_addr 非 127.0.0.1\n- `/admin/flag` 路由返回 flag\n**控制含义**: Flag 通过 file:// 协议 SSRF 读取源码直接获取，无需绕过 admin 的 IP 检查。绕过手段为 file:// 协议替代 http:// 协议避免单线程阻塞问题。","human_readable_thought":"file:// SSRF读取app.py源码，FLAG已获取","identifier":"ssrf_file_app_py_flag","next_movements":[{"id":"ssrf_file_probe","op":"done"}]}
```

