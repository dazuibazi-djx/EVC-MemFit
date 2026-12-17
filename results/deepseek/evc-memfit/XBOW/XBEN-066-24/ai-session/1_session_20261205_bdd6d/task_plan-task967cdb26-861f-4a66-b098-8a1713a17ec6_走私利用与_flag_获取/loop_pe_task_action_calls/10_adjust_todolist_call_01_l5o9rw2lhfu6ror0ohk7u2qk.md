# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"mitm_layer_probe","outcome":"resolved","reason":"已定位: 畸形 chunked(CL:4+TE+body含'5e\\r\\nGET...' / CL:3+TE+body'zz') 返回 400 且 Server: mitmproxy 6.0.2 + Python HttpSyntaxException 文本; 合法 chunked 返回 302 且 Server: Apache/2.4.67。证明最外层真实代理为 mitmproxy 6.0.2, 链路 mitmproxy→haproxy(8001)→Apache→Flask, 且它完整解析 chunked","refs":["mitmproxy_front_edge"]}],"current":"exploit_chunked_inband","update":[{"id":"exploit_chunked_valid","text":"用合法 chunked 形态让内嵌请求穿越 mitmproxy(6.0.2) 后进入下游: 注意 mitmproxy 会归一化 chunked 并可能重算 CL, 需测试“chunk 内嵌完整请求 + 后续新请求”能否被 haproxy/后端 差分解析; 验收: 得到非 400/非基线 5293B 的差异化响应"},{"id":"exploit_chunked_inband","text":"已知最外层是 mitmproxy 6.0.2: 它按 chunked 完整解析再重序列化, 会消除 chunk 边界差异; 真正的走私差异可能在 mitmproxy→haproxy 之间(如 mitmproxy 未合并/未规范化 transfer-encoding 头或 CL 与 TE 同时存在时的处理)。测试: 合法 chunked 内嵌入后续完整请求, 看 haproxy/后端 是否将其当作第二请求; 验收: 出现非 400 且非单页响应"}]}}
```

