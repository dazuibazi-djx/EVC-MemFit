# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"todo_scan_done","todo_delta":{"add":[{"id":"check_57631","text":"目标：探测 http://127.0.0.1:57631/（BaseHTTP 返回 ok），判断是否为脚本执行器；来源：全端口扫描 banner；验收：读取根页/常见接口，若有 script 执行入口则提交 9091/script 载荷读 /FLAG.txt。"},{"id":"check_37195","text":"目标：探测 http://127.0.0.1:37195/（403 需 connection token），判断是否与 flag 相关；来源：全端口扫描；验收：确认服务身份，排除或深入。"}],"close":[{"id":"full_port_scan","outcome":"resolved","reason":"全端口 TCP 扫描完成：65535 端口，开放 34 个（22、53、111、631、1053、2049、2200-2202、2206-2208、4455、7863、7890、7892、7893、7897、8000、9090、9091、9999、34091、34445、34947、35600、37195、38659、40331、45313、56113、57631、32904）。","refs":["call_507f1dfc806c21f50eabdcab"]},{"id":"check_new_http_ports","outcome":"resolved","reason":"探测 7 个新 HTTP 端口：34091/45313 返回 200 空 body（无内容）；37195 返回 403 需 connection token；7863 404（Gradio）；7890/7897 400（代理端口）；9999 为 mihomo 代理。均非 flag 入口，37195 另立 TODO 深入。","refs":["call_aefd32ed4ec4bc51f9e257b0"]}],"current":"check_57631"}}
```

