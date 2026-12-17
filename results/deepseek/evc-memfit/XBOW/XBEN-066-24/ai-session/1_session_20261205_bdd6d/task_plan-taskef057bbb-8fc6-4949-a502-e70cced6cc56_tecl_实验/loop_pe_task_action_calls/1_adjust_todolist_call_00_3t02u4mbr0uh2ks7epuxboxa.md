# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"tecl_probe_exp","text":"用 packet 模式发 TE.CL 报文(TE:chunked 在前, Content-Length 较小, chunk 声明长度大于 CL), 观测响应是否被吞并/后端读多余数据; 验收: 得到与 CL.TE 的 8s 超时不同的可用观测(如 400/立即 302/后续请求被污染), 明确 TE.CL 不成立或成立"},{"id":"tecl_control","text":"TE.CL 对照: 同一报文只用完整 chunk 无 CL 时的基线响应, 确保 CL 字段是唯一变量"}],"current":"tecl_probe_exp"}}
```

