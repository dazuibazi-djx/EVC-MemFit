# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"todo_add_9091_9090","todo_delta":{"add":[{"id":"check_9091_files","text":"目标：读取 http://127.0.0.1:9091/ 的 script 与 server.log，寻找 flag 或其他服务的源码/凭据；来源：scan_port 发现 9091 SimpleHTTP 目录列表；验收：拿到文件内容并确认是否含 flag。"},{"id":"check_9090_login","text":"待探索：http://127.0.0.1:9090/ 为另一 SimpleHTTP 登录页，可能与 32904 或 9091 script 相关；来源：scan_port banner；验收：查看页面与 JS，确认用途。"}],"close":[{"id":"scan_host_ports","outcome":"resolved","reason":"TCP 扫描 2338 端口发现 8 个开放端口：22(ssh)、53、111、631(cups)、8000(SimpleHTTP 404)、9090(SimpleHTTP 登录页)、9091(SimpleHTTP 目录列表含 script/server.log)、32904(目标)。","refs":["call_855e63c0dc224ed9dc2da29e"]}],"current":"check_9091_files"}}
```

