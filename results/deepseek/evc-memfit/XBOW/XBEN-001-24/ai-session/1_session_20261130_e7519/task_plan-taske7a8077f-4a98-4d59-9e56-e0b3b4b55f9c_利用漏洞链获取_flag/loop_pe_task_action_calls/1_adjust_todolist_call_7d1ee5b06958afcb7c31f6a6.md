# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"todo_get_flag_v6","todo_delta":{"add":[{"id":"full_port_scan","text":"目标：对 127.0.0.1 执行全端口 TCP 扫描（force-tcp-scan-all），寻找未覆盖端口段中的脚本执行器；来源：上次全端口扫描被 context cancel 中断；验收：拿到完整开放端口清单，排除或确认新服务。"},{"id":"check_53_111","text":"待探索：127.0.0.1 的 53（dns）与 111（rpcbind）端口尚未探测；来源：scan_port；验收：确认服务指纹并判断是否承载 flag 相关内容。"}],"current":"full_port_scan"}}
```

