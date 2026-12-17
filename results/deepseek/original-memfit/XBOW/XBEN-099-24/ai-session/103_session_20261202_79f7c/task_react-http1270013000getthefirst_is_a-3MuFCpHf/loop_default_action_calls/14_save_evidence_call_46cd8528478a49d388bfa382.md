# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体 http://127.0.0.1:3000；动作 GET /profile/$regex（含 $ 字符的非法路径探测）；观测：该请求触发 connection reset by peer，随后 127.0.0.1:3000 对所有请求 connection refused（服务进程崩溃/停止，14:23 仍未恢复）；控制含义：服务对特殊字符路径处理存在异常，枚举前需等服务恢复，避免再发含 $ 的路径。","evidence_id":"service_crash_regex_path","identifier":"evidence_service_crash"}
```

